#!/bin/sh
# dep-budget.sh —— 依赖面基线（P0-10）。
#
# 为什么存在：报告 §3.8 判定「根模块 63 条直接依赖、1996 个传递模块」是长期
# 演进债，但没有任何基线可对比——于是「这次改动让依赖面涨了多少」只能靠感觉。
# 本脚本把可比的量固定下来，让「加一个依赖」的代价变成一次 diff。
#
# 稳定性口径（这是本脚本最重要的约定）：
#   STABLE 段  同一提交跑两次必须逐字节一致 → 可入文档快照、可做判据；
#   ADVISORY 段 用墙钟量的（冷构建耗时）→ 不可比，不进快照、不判红。
# 混在一起的后果是判据会因机器负载随机红，然后被人加 continue-on-error 废掉。
#
# 用法：
#   sh scripts/dep-budget.sh            # 打印全部（含 advisory）
#   sh scripts/dep-budget.sh --stable   # 只打印 STABLE 段（判据/快照用）
#   sh scripts/dep-budget.sh --govuln   # 追加 govulncheck 可达漏洞数（需网络）
#
# 二进制体积与链接符号不在这里量：它们只在**真实消费者**上才有意义（生成树 +
# 裁剪后的依赖图），所以由 scripts/consumer-smoke.sh 顺带打印 svc-binary-bytes
# 和关注集成的 linked-symbols，避免同一件事量两遍、也避免这里造一个假的最小 main。
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

mode=all
for arg in "$@"; do
  case $arg in
  --stable) mode=stable ;;
  --govuln) mode=govuln ;;
  *)
    echo "dep-budget: 未知参数 $arg（可用：--stable / --govuln）" >&2
    exit 2
    ;;
  esac
done

# Windows 上 `python3` 可能是应用商店的占位 stub（能 command -v 找到但跑不起来），
# 所以逐个真跑一次验活，再定用哪个。
py=""
for cand in python3 python; do
  if command -v "$cand" >/dev/null 2>&1 && "$cand" -c 'import sys' >/dev/null 2>&1; then
    py=$cand
    break
  fi
done
if [ "$py" = "" ]; then
  echo "dep-budget: 找不到可用的 python（go mod edit -json 的解析靠它）" >&2
  exit 1
fi
commit=$(git rev-parse --short=8 HEAD 2>/dev/null || echo "(no-git)")
dirty=""
if [ -n "$(git status --porcelain 2>/dev/null || true)" ]; then
  dirty="+dirty"
fi

nodes=$(go mod graph | awk '{print $1"\n"$2}' | sort -u | wc -l | tr -d ' ')
edges=$(go mod graph | wc -l | tr -d ' ')
sum_lines=$(wc -l <go.sum | tr -d ' ')

counts=$(go mod edit -json | "$py" -c '
import json, sys
d = json.load(sys.stdin)
req = d.get("Require") or []
direct = len([r for r in req if not r.get("Indirect")])
print(direct, len(req) - direct)
')
direct=$(echo "$counts" | awk '{print $1}')
indirect=$(echo "$counts" | awk '{print $2}')

echo "# dep-budget commit=${commit}${dirty} go=$(go env GOVERSION)"
echo "module-graph-nodes $nodes"
echo "module-graph-edges $edges"
echo "require-direct $direct"
echo "require-indirect $indirect"
echo "go.sum-lines $sum_lines"

if [ "$mode" = "govuln" ]; then
  # 可达漏洞数：govulncheck 只在「代码真的调到」时报告，正是我们关心的口径。
  # 用 -json 数 vuln 条目而不是 grep 文案——文案会随版本改。
  reachable=$(govulncheck -json ./... 2>/dev/null |
    "$py" -c '
import json, sys
seen = set()
for line in sys.stdin:
    try:
        msg = json.loads(line)
    except ValueError:
        continue
    f = msg.get("finding")
    if f and f.get("osv"):
        seen.add(f["osv"])
print(len(seen))
')
  echo "govuln-reachable $reachable"
fi

if [ "$mode" != "stable" ]; then
  # ADVISORY：冷构建耗时。故意放在最后，且带 marker，方便上一条判据忽略它。
  rm -rf "$root/.dev/dep-budget-build" 2>/dev/null || true
  start=$(date +%s)
  go build -o "$root/.dev/dep-budget-build/bin" ./... >/dev/null 2>&1 || true
  end=$(date +%s)
  echo "advisory-cold-build-seconds $((end - start))"
  rm -rf "$root/.dev/dep-budget-build" 2>/dev/null || true
fi
