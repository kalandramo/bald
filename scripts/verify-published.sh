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

# 移除同仓 replace。cli 无同仓 replace，保留原样当对照组。
for mod in . bconf cobramcp _example/bald; do
  gm="$tmp/$mod/go.mod"
  [ -f "$gm" ] || continue
  sed '/^replace[[:space:]][[:space:]]*github\.com\/kalandramo\/bald/d' "$gm" > "$gm.next"
  mv "$gm.next" "$gm"
done

# 模块清单从临时树现采（含 go.mod 的目录），不手写第二份名单；
# 空清单必须响，否则门禁会静默绿（§1.2 的一贯判据）。
mods=$(cd "$tmp" && find . -name go.mod -not -path './.git/*' \
  | sed 's|^\./go\.mod$|.|; s|^\./||; s|/go\.mod$||' | sort -u)
if [ -z "$mods" ]; then
  echo "verify-published: 模块清单派生为空，门禁未覆盖任何 module" >&2
  exit 1
fi

failed=""
for mod in $mods; do
  echo "=== published-form: $mod ==="
  if ! (cd "$tmp/$mod" && GOWORK=off go mod download \
      && GOWORK=off go build ./... \
      && GOWORK=off go test -short -timeout 5m ./...); then
    failed="$failed $mod"
  fi
done
if [ -n "$failed" ]; then
  echo "verify-published: 发布形态判据失败:$failed" >&2
  exit 1
fi
echo "verify-published: 全部 module 按 go.mod 声明版本构建通过（cli 零 replace 对照组保留）"
