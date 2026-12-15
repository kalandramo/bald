#!/usr/bin/env python3
"""G6 依赖边隔离实验；只改临时快照，不产生可发布的兼容实现。

用法：GOTOOLCHAIN=go1.27.4 python3 scripts/consumer-isolation-probe.py [--ref HEAD]
顺序占用 consumer-smoke 的 8080 端口，请勿与其他消费者 smoke 并发。
产物保留在打印的临时目录中；失败日志也保留，不清理、不提交、不发布。
"""

import argparse
import datetime
import difflib
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import zipfile


MODULE = "github.com/kalandramo/bald"
AUTHN = "middleware/authn.go"
BREAKER = "middleware/gin/circuitbreaker.go"


def run(args, cwd, env, log=None):
    if log is None:
        return subprocess.check_output(args, cwd=cwd, env=env, text=True).strip()
    print(f"== log {log}", flush=True)
    with log.open("w") as output:
        subprocess.run(args, cwd=cwd, env=env, stdout=output,
                       stderr=subprocess.STDOUT, check=True)


def replace_once(text, old, new):
    if text.count(old) != 1:
        raise ValueError(f"实验前提已变，需重新审阅隔离方法：{old[:100]!r}")
    return text.replace(old, new, 1)


def cut_viewer(text):
    text = replace_once(text, '\t"github.com/kalandramo/bald/crudbridge"\n', "")
    return replace_once(text,
                        '\t\t\tctx = crudbridge.InjectViewerFromIdentity(ctx,\n'
                        '\t\t\t\tclaims.Subject, claims.TenantID, contextx.TraceIDFromContext(ctx),\n'
                        '\t\t\t\tclaims.Scopes, claims.Roles, claims.Platform)\n', "")


def cut_sentinel(text):
    for line in ('\t"sync/atomic"\n',
                 '\t"github.com/kalandramo/bald/circuitbreaker/sentinel"\n',
                 '\tsentinelapi "github.com/alibaba/sentinel-golang/api"\n',
                 '\tscb "github.com/alibaba/sentinel-golang/core/circuitbreaker"\n'):
        text = replace_once(text, line, "")
    start = "// cbResourceSeq "
    end = "// CircuitBreaker 持有"
    if text.count(start) != 1 or text.count(end) != 1:
        raise ValueError("实验前提已变：Sentinel 运行时区段")
    before, rest = text.split(start)
    _, after = rest.split(end)
    text = before + end + after
    start = "func NewCircuitBreaker(cfg CircuitBreakerConfig) (*CircuitBreaker, error) {"
    end = "// Breaker 暴露"
    if text.count(start) != 1 or text.count(end) != 1:
        raise ValueError("实验前提已变：Sentinel 构造区段")
    before, rest = text.split(start)
    _, after = rest.split(end)
    return (before + start + '\n\treturn nil, fmt.Errorf("G6 experiment: circuit breaker unavailable")\n}\n\n'
            + end + after)


def metrics(log):
    text = log.read_text()
    patterns = {
        "binary_bytes": r"^== svc-binary-bytes (\d+)$",
        "packages": r"^== build-dependencies packages=(\d+) modules=\d+$",
        "closure_modules": r"^== build-dependencies packages=\d+ modules=(\d+)$",
        "mvs_modules": r"^== selected-modules (\d+)$",
        "version": r"^== library-version (\S+)$",
        "target": r"^== build-target (.+)$",
        "symbols": r"^== linked-symbols (sentinel=\d+/\d+ prometheus=\d+/\d+ viewer=\d+/\d+)$",
    }
    result = {}
    for key, pattern in patterns.items():
        matches = re.findall(pattern, text, re.MULTILINE)
        if len(matches) != 1:
            raise ValueError(f"缺少唯一 {key} 测量，见 {log}")
        result[key] = int(matches[0]) if key.endswith("bytes") or key in (
            "packages", "closure_modules", "mvs_modules") else matches[0].strip()
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ref", default="HEAD", help="被测根库和 CLI 的已提交源码")
    args = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    env = dict(os.environ, GOWORK="off", GOFLAGS="-trimpath")
    commit = run(["git", "rev-parse", "--verify", "--end-of-options",
                  args.ref + "^{commit}"], root, env)
    work = Path(tempfile.mkdtemp(prefix="bald-g6-probe-")).resolve()
    print(f"== retained-work {work}\n== source {commit}", flush=True)
    source = work / "source"
    source.mkdir()
    archive = work / "source.tar"
    with archive.open("wb") as output:
        subprocess.run(["git", "archive", commit], cwd=root, stdout=output, check=True)
    run(["tar", "-xf", str(archive), "-C", str(source)], root, env)
    # 发布形态不能保留根库的仓内 bconf replace；不改 require。
    run(["go", "mod", "edit", "-dropreplace=" + MODULE + "/bconf"], source, env)
    cli = work / "bald"
    run(["go", "build", "-o", str(cli), "./cmd/bald"], source / "cli", env,
        work / "cli-build.log")
    nested = [p.parent for p in source.rglob("go.mod") if p.parent != source]
    files = sorted(p for p in source.rglob("*") if p.is_file() and not p.is_symlink()
                   and "vendor" not in p.relative_to(source).parts
                   and not any(n == p.parent or n in p.parents for n in nested))
    original = {name: (source / name).read_text() for name in (AUTHN, BREAKER)}
    # 提前校验所有变换，未知源码形态不允许静默得到另一种实验。
    viewer = cut_viewer(original[AUTHN])
    sentinel = cut_sentinel(original[BREAKER])
    proxy = work / "proxy" / MODULE / "@v"
    proxy.mkdir(parents=True)
    stamp = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%d%H%M%S")
    # 独立缓存既不污染用户模块缓存，也避免合成版本与已有缓存相混。
    env.update(GOMODCACHE=str(work / "modcache"),
               GOPROXY=(work / "proxy").as_uri() + "," + run(["go", "env", "GOPROXY"], root, env),
               GONOSUMDB=MODULE, BALD_CLI=str(cli))
    # 固定本次消费者负载，保留脚本及教程原文，运行期间不受工作树编辑影响。
    harness_root = work / "harness"
    for name in ("scripts/consumer-smoke.sh", "docs/guide/zh-CN/quickstart/README.md"):
        target = harness_root / name
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes((root / name).read_bytes())
    harness = harness_root / "scripts/consumer-smoke.sh"
    evidence = {"source_commit": commit, "goflags": env["GOFLAGS"],
                "harness_sha256": hashlib.sha256(harness.read_bytes()).hexdigest(),
                "quickstart_sha256": hashlib.sha256((harness_root / "docs/guide/zh-CN/quickstart/README.md").read_bytes()).hexdigest(),
                "variants": {}}
    for index, (label, changes) in enumerate([
        ("baseline", {}), ("viewer", {AUTHN: viewer}),
        ("sentinel", {BREAKER: sentinel}),
        ("both", {AUTHN: viewer, BREAKER: sentinel}),
    ]):
        # 仅供本地代理解析；编号等长以避免版本字符串长度干扰体积比较。
        version = f"v0.0.0-g6.{stamp}.{index}"
        (proxy / (version + ".mod")).write_bytes((source / "go.mod").read_bytes())
        (proxy / (version + ".info")).write_text(json.dumps({
            "Version": version, "Time": datetime.datetime.now(datetime.timezone.utc).isoformat()}))
        with zipfile.ZipFile(proxy / (version + ".zip"), "w", zipfile.ZIP_DEFLATED) as output:
            for path in files:
                name = path.relative_to(source).as_posix()
                output.writestr(f"{MODULE}@{version}/{name}",
                                changes[name].encode() if name in changes else path.read_bytes())
        patch = "".join("".join(difflib.unified_diff(original[name].splitlines(True),
                         text.splitlines(True), fromfile="a/" + name, tofile="b/" + name))
                        for name, text in changes.items())
        (work / (label + ".patch")).write_text(patch)
        print(f"== variant {label} {version}", flush=True)
        log = work / (label + ".log")
        run(["sh", str(harness)], root, dict(env, BALD_LIB_VERSION=version), log)
        result = metrics(log)
        if result["version"] != version:
            raise ValueError(f"候选库被其他版本覆盖：{result['version']} != {version}")
        if index and result["target"] != evidence["variants"]["baseline"]["target"]:
            raise ValueError("四组实验的工具链或目标平台不一致")
        if AUTHN in changes and not result["symbols"].endswith("viewer=0/0"):
            raise ValueError("viewer 仍有链接符号，实验隔离前提不成立")
        if BREAKER in changes and not result["symbols"].startswith("sentinel=0/0 prometheus=0/0"):
            raise ValueError("Sentinel 或 Prometheus 仍有链接符号，实验隔离前提不成立")
        evidence["variants"][label] = result
        (work / "results.json").write_text(json.dumps(evidence, indent=2, ensure_ascii=False) + "\n")
        print(json.dumps({label: result}, ensure_ascii=False), flush=True)
    print(f"== 完成四组临时实验；兼容行为未验收，不能发布。结果：{work / 'results.json'}", flush=True)


if __name__ == "__main__":
    main()
