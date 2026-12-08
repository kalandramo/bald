#!/bin/sh
# api-diff.sh —— 门面 API 快照的读写入口（P1-6）。
#
# 快照本体在 docs/参考/门面 API 快照.txt，判据在 internal/docscheck 的
# TestFacadeAPISnapshot（随 `go test ./...` 在 CI 跑）。
#
# 为什么脚本只是薄壳：真正的比较逻辑必须与「跑测试」同一处，否则会出现
# 「脚本说没变、CI 说变了」的双轨。这里只做两件事——
#   --write  重生成快照（供有意改动 API 时使用，产出必须进 PR 一起评审）
#   默认     跑判据（等价于手敲那条 go test）
#
# 覆盖范围：两个门面（app / assembly）+ 稳定档适配器契约（transport）。
# 扩面的口径是**稳定性档位**不是「所有适配器根包」——Experimental 档承诺形状
# 可在小版本内变，把它们纳入快照等于给每次形状变更加一道红，与那档承诺相反。
# 实测 transport 只贡献 2 行（Server 接口 + Extract），快照总共 43 行，可读。
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

if [ "${1:-}" = "--write" ]; then
  echo "重生成门面 API 快照 → docs/参考/门面 API 快照.txt"
  exec go test ./internal/docscheck/ -run TestFacadeAPISnapshot -update-api-snapshot -count=1 -v
fi

echo "核对门面 API 快照（差异即失败：删符号 / 改签名 / 改接口方法都会显形）"
exec go test ./internal/docscheck/ -run TestFacadeAPISnapshot -count=1