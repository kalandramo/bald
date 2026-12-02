#!/usr/bin/env python3
"""dup-ratio.py —— 两两比较源文件的行级相似度，给出可复跑的重复口径。

用法：
    python scripts/dup-ratio.py FILE [FILE...]

对每对文件，用 difflib.SequenceMatcher 在「行」粒度上求匹配行数 M 与总行数 T，
输出 2M/T 作为相似度（同一段代码在两侧各算一次，与 jscpd 的 token 口径方向
一致，但只看行、不建语法树）。空白行与纯注释行不计入 T，避免注释长度
稀释结论。

成功退出 0；参数不足退出 2。这是度量工具而非门禁，调用方自行决定阈值。
"""
import difflib
import sys
from itertools import combinations


def substantive_lines(path):
    """读取文件，去掉空白行与纯注释行（// 与 # 开头）。"""
    out = []
    with open(path, encoding="utf-8") as f:
        for line in f:
            s = line.strip()
            if not s or s.startswith("//") or s.startswith("#"):
                continue
            out.append(s)
    return out


def ratio(a, b):
    sm = difflib.SequenceMatcher(None, a, b, autojunk=False)
    matched = sum(block.size for block in sm.get_matching_blocks())
    total = len(a) + len(b)
    return (2.0 * matched / total if total else 1.0), matched, total


def main(argv):
    if len(argv) < 3:
        print("用法: python scripts/dup-ratio.py FILE [FILE...]", file=sys.stderr)
        return 2
    cache = {p: substantive_lines(p) for p in argv[1:]}
    for x, y in combinations(argv[1:], 2):
        r, m, t = ratio(cache[x], cache[y])
        print(f"{x}  <->  {y}: {r * 100:.1f}% 相同（匹配 {m} / 总 {t} 实质行）")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
