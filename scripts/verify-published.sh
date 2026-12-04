#!/bin/sh
# verify-published.sh —— 发布形态门禁（R-4）
#
# CI 里仅设 GOWORK=off 只能挡住本机 go.work；入库 go.mod 里的同仓 replace
# 仍会把「按声明版本解析依赖」偷换成「吃检出目录里的磁盘代码」。本脚本在
# 临时树里移除全部同仓 replace，再按各 go.mod 声明的版本 build + test：
# 模块声明指向未发布版本、或代码只在 replace 形态下能编译时，本门禁判红。
#
# cli 本来就是零 replace 独立 module（AGENTS.md），作为 dogfooding 对照组
# 保留在同一个循环里，不特殊豁免。
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/bald-published.XXXXXX")
trap 'rm -rf "$tmp"' EXIT HUP INT TERM

# 只取已提交内容（干净检出语义）：本地未跟踪文件与 go.work 不得混进判据。
(cd "$repo_root" && git archive HEAD) | (cd "$tmp" && tar -xf -)

# 模块清单从临时树现采（含 go.mod 的目录），不手写第二份名单。
# _example/bald 除外：它的 api/gen 是 buf 生成物、不入版本库，干净检出里
# 必然编译失败；示例由 ci.yml 的 example 作业（装 buf 后 buf generate）覆盖。
# 与 scripts/list-modules.sh 的 -not -path './_example*' 同口径。
mods=$(cd "$tmp" && find . -name go.mod -type f -not -path './.git/*' \
  -not -path './_example*' | sed 's|^\./go\.mod$|.|; s|^\./||; s|/go\.mod$||' | sort -u)
if [ -z "$mods" ]; then
  echo "verify-published: 模块清单派生为空，门禁未覆盖任何 module" >&2
  exit 1
fi
if [ ! -f "$tmp/go.mod" ]; then
  echo "verify-published: git archive 未取到根 go.mod，干净树提取失败" >&2
  exit 1
fi

# 从同一份派生清单统一移除同仓 replace（cli 无同仓 replace，保留当对照组）。
for mod in $mods; do
  gm="$tmp/$mod/go.mod"
  sed '/^replace[[:space:]][[:space:]]*github\.com\/kalandramo\/bald/d' "$gm" > "$gm.next"
  mv "$gm.next" "$gm"
done
# 后置断言：漏删就别让门禁假装跑的是发布形态。只查纳入判据的模块——
# 被排除的 _example 保留同仓 replace 不影响本次发布形态结论。
replace_left=0
for mod in $mods; do
  if grep '^replace[[:space:]]*github\.com/kalandramo/bald' "$tmp/$mod/go.mod" >/dev/null 2>&1; then
    replace_left=1
  fi
done
if [ "$replace_left" -ne 0 ]; then
  echo "verify-published: 同仓 replace 未清干净，发布形态判据无效" >&2
  exit 1
fi

failed=""
for mod in $mods; do
  echo "=== published-form: $mod ==="
  # 无 replace 副本里先 tidy 一遍：入库 go.sum 在 replace 形态下 tidy 不出
  # 发布版条目（tidy 认为其冗余），要求人工预置又会让 test 门的 tidy -diff
  # 判红——两条门禁此前互斥（cobramcp published 红的根因）。副本内补齐，
  # 发布形态解析与 sum 校验自洽，仓库 go.sum 保持 replace 形态的 tidy 结果。
  if ! (cd "$tmp/$mod" && GOWORK=off go mod tidy); then
    echo "verify-published: $mod 发布形态 tidy 失败（声明版本不可解析？）" >&2
    failed="$failed $mod:tidy"
    continue
  fi
  # 下载瞬断与判据失败分开记账（与 ci.yml 其余作业同口径）。
  n=0
  downloaded=0
  while true; do
    if (cd "$tmp/$mod" && GOWORK=off go mod download); then downloaded=1; break; fi
    n=$((n + 1))
    if [ "$n" -ge 3 ]; then break; fi
    sleep 15
  done
  if [ "$downloaded" -ne 1 ]; then
    echo "verify-published: $mod 依赖下载失败（3 次重试后）" >&2
    failed="$failed $mod:download"
    continue
  fi
  if ! (cd "$tmp/$mod" && GOWORK=off go build ./... \
      && GOWORK=off go test -short -timeout 5m ./...); then
    failed="$failed $mod:build-test"
  fi
done
if [ -n "$failed" ]; then
  echo "verify-published: 发布形态判据失败:$failed" >&2
  exit 1
fi
echo "verify-published: 全部 module 按 go.mod 声明版本构建通过（cli 零 replace 对照组保留）"
