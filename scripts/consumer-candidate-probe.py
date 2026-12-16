#!/usr/bin/env python3
"""Compare HEAD and the current worktree as external Go module consumers.

Both snapshots are served by a temporary file GOPROXY. The generated consumer
uses GOWORK=off and no replace directive. Logs and measurements are retained.
"""

import datetime
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import zipfile

MODULE = "github.com/kalandramo/bald"
EVIDENCE_FILE = "docs/devel/zh-CN/框架目标-G6-候选验证.json"
METRICS = {
    "binary_bytes": r"^== svc-binary-bytes (\d+)$",
    "packages": r"^== build-dependencies packages=(\d+) modules=\d+$",
    "closure_modules": r"^== build-dependencies packages=\d+ modules=(\d+)$",
    "mvs_modules": r"^== selected-modules (\d+)$",
    "version": r"^== library-version (\S+)$",
    "target": r"^== build-target (.+)$",
    "symbols": r"^== linked-symbols (.+)$",
}


def run(args, cwd, env):
    subprocess.run(args, cwd=cwd, env=env, check=True)


def module_files(source, root, tracked_only):
    nested = [p.parent.relative_to(source) for p in source.rglob("go.mod")
              if p != source / "go.mod"]
    if tracked_only:
        names = subprocess.check_output(
            ["git", "ls-tree", "-r", "--name-only", "HEAD"], cwd=root, text=True
        ).splitlines()
    else:
        names = subprocess.check_output(
            ["git", "ls-files", "-co", "--exclude-standard", "-z"], cwd=root
        ).decode().split("\0")
    files = []
    for name in names:
        if not name:
            continue
        rel = Path(name)
        path = source / rel
        # This record carries the resulting candidate ZIP digest. Excluding it
        # avoids a self-referential hash while leaving all build inputs intact.
        if name == EVIDENCE_FILE:
            continue
        if not path.is_file() or path.is_symlink() or ".git" in rel.parts or "vendor" in rel.parts:
            continue
        if any(rel == mod or mod in rel.parents for mod in nested):
            continue
        files.append((name, path))
    return files


def write_proxy(proxy, version, files):
    directory = proxy / MODULE / "@v"
    directory.mkdir(parents=True, exist_ok=True)
    mod = next(path for name, path in files if name == "go.mod")
    mod_text = mod.read_bytes()
    if re.search(rb"(?m)^require\s+github\.com/kalandramo/bald\s+", mod_text):
        raise ValueError("root go.mod requires itself; remove that invalid requirement")
    (directory / (version + ".mod")).write_bytes(mod_text)
    (directory / (version + ".info")).write_text(json.dumps({
        "Version": version,
        "Time": datetime.datetime.now(datetime.timezone.utc).isoformat(),
    }))
    archive = directory / (version + ".zip")
    with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as output:
        for name, path in files:
            output.write(path, f"{MODULE}@{version}/{name}")
    return archive


def measure(log, expected_version):
    text = log.read_text()
    result = {}
    for name, pattern in METRICS.items():
        values = re.findall(pattern, text, re.MULTILINE)
        if len(values) != 1:
            raise ValueError(f"missing unique {name} measurement in {log}")
        result[name] = int(values[0]) if name in {
            "binary_bytes", "packages", "closure_modules", "mvs_modules"
        } else values[0].strip()
    if result["version"] != expected_version:
        raise ValueError(f"selected {result['version']}, expected {expected_version}")
    for marker in ("== /healthz = 200", "== /readyz = 200", "== /v1/hello = 200",
                   "== 组件扩展：正常启动/停机释放与后续启动失败回滚清理均通过"):
        if marker not in text:
            raise ValueError(f"consumer behavior check missing {marker!r} in {log}")
    return result


def main():
    root = Path(__file__).resolve().parent.parent
    work = Path(tempfile.mkdtemp(prefix="bald-consumer-candidate-")).resolve()
    head = work / "head"
    head.mkdir()
    with (work / "head.tar").open("wb") as output:
        subprocess.run(["git", "archive", "HEAD"], cwd=root, stdout=output, check=True)
    subprocess.run(["tar", "-xf", str(work / "head.tar"), "-C", str(head)], check=True)

    stamp = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%d%H%M%S")
    versions = [f"v0.0.0-g6.{stamp}.0", f"v0.0.0-g6.{stamp}.1"]
    base_zip = write_proxy(work / "proxy", versions[0], module_files(head, root, True))
    candidate_zip = write_proxy(work / "proxy", versions[1], module_files(root, root, False))

    build_env = dict(os.environ, GOWORK="off", GOFLAGS="-trimpath")
    base_cli = work / "bald-head"
    candidate_cli = work / "bald-candidate"
    run(["go", "build", "-o", str(base_cli), "./cmd/bald"], head / "cli", build_env)
    run(["go", "build", "-o", str(candidate_cli), "./cmd/bald"], root / "cli", build_env)
    upstream = subprocess.check_output(["go", "env", "GOPROXY"], text=True).strip()
    proxy = (work / "proxy").as_uri() + "," + upstream

    results = {}
    for label, version, cli in (("baseline", versions[0], base_cli),
                                ("candidate", versions[1], candidate_cli)):
        env = dict(os.environ, GOWORK="off", GOFLAGS="-trimpath", GOPROXY=proxy,
                   GONOSUMDB=MODULE, BALD_CLI=str(cli), BALD_LIB_VERSION=version)
        log = work / (label + ".log")
        with log.open("w") as output:
            subprocess.run(["sh", str(root / "scripts/consumer-smoke.sh")], cwd=root,
                           env=env, stdout=output, stderr=subprocess.STDOUT, check=True)
        results[label] = measure(log, version)

    baseline, candidate = results["baseline"], results["candidate"]
    if baseline["target"] != candidate["target"]:
        raise ValueError("baseline and candidate used different Go targets")
    for name in ("sentinel", "prometheus", "viewer"):
        match = re.search(rf"(?:^|\s){name}=(\d+)/(\d+)", baseline["symbols"])
        if not match or int(match.group(1)) == 0:
            raise ValueError(f"baseline did not link {name}")
    if not candidate["symbols"].startswith("sentinel=0/0 prometheus=0/0 viewer=0/0"):
        raise ValueError("candidate binary still links an optional integration")
    if not (candidate["packages"] < baseline["packages"]
            and candidate["closure_modules"] < baseline["closure_modules"]
            and candidate["mvs_modules"] < baseline["mvs_modules"]
            and candidate["binary_bytes"] < baseline["binary_bytes"]):
        raise ValueError("candidate did not reduce every tracked consumer metric")
    delta = {key: baseline[key] - candidate[key] for key in
             ("packages", "closure_modules", "mvs_modules", "binary_bytes")}
    evidence = {
        "head": subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip(),
        "go_version": subprocess.check_output(["go", "version"], text=True).strip(),
        "go_flags": "-trimpath",
        "target": baseline["target"],
        "harness_sha256": hashlib.sha256((root / "scripts/consumer-smoke.sh").read_bytes()).hexdigest(),
        "baseline_zip_sha256": hashlib.sha256(base_zip.read_bytes()).hexdigest(),
        "candidate_zip_sha256": hashlib.sha256(candidate_zip.read_bytes()).hexdigest(),
        "measurements": results,
        "baseline_minus_candidate": delta,
        "retained_work": str(work),
    }
    result_file = work / "results.json"
    result_file.write_text(json.dumps(evidence, indent=2, ensure_ascii=False) + "\n")
    print(json.dumps(evidence, indent=2, ensure_ascii=False))
    print(f"evidence: {result_file}")


if __name__ == "__main__":
    main()
