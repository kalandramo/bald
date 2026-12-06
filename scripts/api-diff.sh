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
# 覆盖范围：当前只有 app 与 assembly 两个门面。transport 等稳定包的签名面更大、
# 仍在演进，扩面前先确认快照体积可读（P1-6 的关闭判据只要求先覆盖门面）。
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

if [ "${1:-}" = "--write" ]; then
  echo "重生成门面 API 快照 → docs/参考/门面 API 快照.txt"
  exec go test ./internal/docscheck/ -run TestFacadeAPISnapshot -update-api-snapshot -count=1 -v
fi

echo "核对门面 API 快照（差异即失败：删符号 / 改签名 / 改接口方法都会显形）"
exec go test ./internal/docscheck/ -run TestFacadeAPISnapshot -count=1