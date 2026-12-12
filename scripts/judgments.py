#!/usr/bin/env python3
"""judgments.py —— 从判据源码派生「仓库判据索引」。

用法：
    python3 scripts/judgments.py            # 打印到 stdout
    python3 scripts/judgments.py --write    # 写入 docs/devel/zh-CN/判据索引.md

为什么是派生而不是手写：`internal/docscheck` 有 60+ 条判据，手抄一份清单等于
维护第二份事实（`docs/参考/README.md` 准入规则第 3 条明令禁止）。本脚本从
`func Test...` 及其紧邻注释生成索引，`TestJudgmentsIndexMatchesCode` 对账
「文件内容 == 生成结果」——新增判据不写注释、或改了注释没重生成，都会判红。

扫描范围：`internal/docscheck`（文档/契约判据）、`internal/archgate`（分层与架构门禁）、
`cli/cmd/bald`（命令面/MCP 面判据）。
cli 的 `internal/codegen` 是功能测试而非「判据」，不在索引内——索引回答的是
「我被 --- FAIL: TestXxx 拦住了，这是什么」，不是「所有测试列表」。
"""
import io
import os
import re
import sys

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TARGETS = [
    "internal/docscheck",
    "internal/archgate",
    "cli/cmd/bald",
]
OUT = "docs/devel/zh-CN/判据索引.md"

TEST_RE = re.compile(r"^func (Test[A-Za-z0-9_]+)\(")


def collect(path):
    """返回 [(判据名, 说明或 None)]，保持文件内顺序。

    说明取法：紧邻注释块拼接**到第一个句末标点为止**（最多三行）。只取首行会
    把句子截断（「被快照的包必须全部出现在稳定性」这种），读者看不出盯的是什么。
    判据名本身会剥掉——注释的惯例写法是 `// TestXxx 说明…`，表格已有「判据」列。
    """
    lines = io.open(path, encoding="utf-8").read().split("\n")
    out = []
    for i, line in enumerate(lines):
        m = TEST_RE.match(line)
        if not m:
            continue
        name = m.group(1)
        # 往上收集紧邻注释块（中间不允许空行）
        j = i - 1
        block = []
        while j >= 0 and lines[j].lstrip().startswith("//"):
            block.append(lines[j].lstrip()[2:].strip())
            j -= 1
        block.reverse()
        doc = None
        if block:
            parts = []
            for seg in block[:3]:
                if not seg:
                    break
                parts.append(seg)
                if seg.endswith("。") or seg.endswith("."):
                    break
            doc = "".join(parts)
            # 剥掉开头的判据名（`// TestXxx 说明` 的惯例写法）
            if doc.startswith(name):
                doc = doc[len(name):].lstrip(" ：:")
        out.append((name, doc or None))
    return out


def main():
    write = "--write" in sys.argv
    groups = []
    total = undocumented = 0
    for target in TARGETS:
        full = os.path.join(REPO, target)
        if not os.path.isdir(full):
            continue
        for fn in sorted(os.listdir(full)):
            if not fn.endswith("_test.go"):
                continue
            rows = collect(os.path.join(full, fn))
            if not rows:
                continue
            groups.append((target + "/" + fn, rows))
            total += len(rows)
            undocumented += sum(1 for _, d in rows if d is None)

    buf = []
    buf.append("# 仓库判据索引")
    buf.append("")
    buf.append("> **由 `scripts/judgments.py` 从判据源码派生，不要手改**：")
    buf.append("> `go test ./internal/docscheck/ -run TestJudgmentsIndexMatchesCode` 对账「本文 == 生成结果」，")
    buf.append("> 新增判据不写紧邻注释、或改了注释没重生成，都会判红。")
    buf.append(">")
    buf.append("> 什么时候查这里：`go test` 打出 `--- FAIL: TestXxx` 时。本表回答「这条判据盯住什么」，")
    buf.append("> 再由判据源码里的完整注释给出「为什么」与修法。**跑什么门禁**见 `AGENTS.md` 的闸门表。")
    buf.append("")
    buf.append(f"共 **{total}** 条判据，分布于 **{len(groups)}** 个测试文件。")
    if undocumented:
        buf.append("")
        buf.append(f"> ⚠️ 其中 **{undocumented}** 条没有紧邻注释——索引里显示为「（缺注释）」。")
        buf.append("> 补一条注释说明它盯住什么，是新增判据的最低要求。")
    buf.append("")
    for header, rows in groups:
        buf.append(f"## `{header}`")
        buf.append("")
        buf.append("| 判据 | 盯住什么 |")
        buf.append("|---|---|")
        for name, doc in rows:
            buf.append(f"| `{name}` | {doc if doc else '（缺注释）'} |")
        buf.append("")

    text = "\n".join(buf).rstrip() + "\n"
    if write:
        path = os.path.join(REPO, OUT)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        io.open(path, "w", encoding="utf-8").write(text)
        print("写入 %s（%d 条判据）" % (OUT, total))
    else:
        sys.stdout.write(text)


if __name__ == "__main__":
    main()
