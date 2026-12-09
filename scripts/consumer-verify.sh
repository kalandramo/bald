#!/bin/sh
# consumer-verify.sh —— 存量真实消费者升级验证（P0-9 的第二条腿）。
#
# 为什么存在：consumer-smoke.sh 验证的是「空目录从零起项目」；存量工程升级是
# **另一条路**——它们用着旧的发布版本、代码里写着旧 API。这条腿在 2026-12-09
# 抓到了一个仓内测试盲区的缺陷：`pkg/appkit.Route` 与 `api.Route` 是两份字段
# 相同却互不兼容的独立类型，生成物 routes 清单与 Domain.RouteTable 在消费者
# 工程里才相遇，build 当场失败——仓内测试永远覆盖不到。没有这条腿，那个缺陷
# 会一直躺到第三个消费者升级时才被发现。
#
# 判据（任一不成立即非零退出）：
#   1. 消费者仓能以 git worktree 取出干净快照（不污染主工作区）；
#   2. `go get bald@<目标版本>` + `go mod tidy` 成功（发布物按 tag 可解析）；
#   3. `go build ./...` 成功——这是「消费者代码 vs 新发布物 API」的**硬判据**，
#      上面那个 Route 缺陷正落在这一步；
#   4. `go vet ./...` 成功。
#
# 不做什么（以及为什么）：
#   - 不跑 `gen app/domain --check`：生成树重派生是升级时的**迁移动作**（模板随
#     CLI 版本变），不是兼容性判据。硬把它算红会让本脚本在每次 CLI 模板变动时
#     误报——那是迁移清单的活，不是验证的活。
#   - 不改消费者仓任何文件：全程在 worktree 里操作，跑完即删。
#
# 用法：
#   sh scripts/consumer-verify.sh              # 目标版本 = 本仓最新 tag
#   sh scripts/consumer-verify.sh v0.68.2      # 指定版本
#   BALD_ADMIN_DIR=/path/to/consumer sh scripts/consumer-verify.sh
#     # 消费者仓缺省取 ../bald-admin（与本仓同级的真实存量工程）
#   BALD_ADMIN_REF=<commit> sh scripts/consumer-verify.sh
#     # 验某个历史提交（缺省 HEAD）——用于回归验活：未迁移的旧代码应当红
#
# 前置：消费者仓存在且是 git 仓；网络可达 Go 代理（或本地有该版本缓存）。
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
ver=${1:-$(git -C "$root" describe --tags --abbrev=0 --match 'v*')}
admin=${BALD_ADMIN_DIR:-$(dirname "$root")/bald-admin}

if [ ! -d "$admin/.git" ] && [ ! -f "$admin/.git" ]; then
  echo "consumer-verify: $admin 不是 git 仓——用 BALD_ADMIN_DIR 指定消费者仓" >&2
  exit 2
fi
if [ -z "$ver" ]; then
  echo "consumer-verify: 取不到目标版本（本仓无 v* tag？）——显式传版本" >&2
  exit 2
fi

tmp=$(mktemp -d)
rmdir "$tmp" # worktree add 要求目标路径不存在
cleanup() { git -C "$admin" worktree remove --force "$tmp" >/dev/null 2>&1 || rm -rf "$tmp"; }
trap cleanup EXIT INT TERM

ref=${BALD_ADMIN_REF:-HEAD}
echo "== consumer: $admin @ $(git -C "$admin" rev-parse --short "$ref")，目标 bald $ver"
git -C "$admin" worktree add --detach "$tmp" "$ref" >/dev/null

cd "$tmp/backend"
echo "== go get bald@$ver =="
go get "github.com/kalandramo/bald@$ver"
go mod tidy
echo "== build（硬判据：消费者代码 vs 新发布物 API）=="
go build ./...
echo "== vet =="
go vet ./...
echo "== 结论：$admin 在 bald $ver 上 build + vet 全通过（存量工程升级兼容）=="