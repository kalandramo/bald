#!/bin/sh
# consumer-smoke.sh —— 仓外消费者端到端判据（P0-9）。
#
# 为什么存在：README 承诺「5 分钟从空目录跑到 /healthz 200」，而仓库自己跑的
# 是 `_example/bald` —— 它在仓内，go.mod 里有 `replace => ../..`，所以**从来
# 没有验证过「外部消费者按 tag 解析」这条路**。2026-12-06 实测这条路是断的：
# 生成树的 import 是 `github.com/kalandramo/bald/pkg/...`，而扁平化前的独立模块
# （bald/pkg、bald/health、bald/transport …）仍在 Go 代理上提供同名前缀，于是
# `go mod tidy` 直接以 ambiguous import 失败。本脚本就是那条路的守卫。
#
# 判据（任一不成立即非零退出）：
#   1. 空目录 + `go mod init` + 最小 appspec → `bald gen app` 落树成功；
#   2. `go mod tidy` 成功，且 go.mod 里**没有**扁平化前的旧子模块；
#   3. `go build` 成功；
#   4. 起进程后 `/healthz` 返回 200；
#   5. 收到 SIGTERM 后退出码 0 且日志出现 `appkit stopped`（优雅停机）。
# 全程 GOWORK=off、消费者 go.mod 内无 replace、不引用仓内相对路径。
#
# 用法：
#   sh scripts/consumer-smoke.sh              # 用仓内源码构建的 CLI（抓模板漂移）
#   BALD_CLI=bald sh scripts/consumer-smoke.sh # 用 PATH 上已发布的 CLI（抓线上真值）
#
# Windows（MSYS/Cygwin）说明：`kill -TERM` 对原生进程是硬杀，拿不到优雅停机
# 证据。该腿在 Windows 上显式 SKIP（并打印原因），其余四条照判——CI 在
# ubuntu 上跑全五条。
set -eu

# --- README 同步块（逐字）：下面的命令必须原样出现在 README「第一步」的 bash
# 围栏里，由 docscheck 的 TestReadmeFirstRunMatchesConsumerSmoke 对账。
# 纸面路径与判据路径一旦分叉，「5 分钟能跑通」就重新变成承诺而不是事实。
# README-CMD go mod init github.com/you/demo-svc
# README-CMD bald gen app --spec appspec.json
# README-CMD go mod tidy
# README-CMD go build -o demo-svc ./cmd/demo-svc
# README-CMD ./demo-svc
# README-CMD curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/healthz

root=$(cd "$(dirname "$0")/.." && pwd)

work=$(mktemp -d "${TMPDIR:-/tmp}/bald-consumer.XXXXXX")
trap 'rm -rf "$work"' EXIT HUP INT TERM

# 1. CLI：默认用仓内源码构建，确保「模板改了什么」在合并前就被判。
if [ "${BALD_CLI:-}" != "" ]; then
  cli=$BALD_CLI
  echo "== cli: $cli（外部给定）"
else
  cli=$work/bald
  echo "== cli: 由仓内 cli/ 源码构建"
  (cd "$root/cli" && go build -o "$cli" ./cmd/bald)
fi
"$cli" gen --help >/dev/null

# 2. 消费者目录：模拟一个与 bald 仓库毫无关系的项目。
mkdir -p "$work/svc"
cd "$work/svc"

# README「第一步」里这几条命令必须与本脚本逐字一致（docscheck 的
# TestReadmeFirstRunMatchesConsumerSmoke 对账）——纸面路径与判据路径一旦分叉，
# 「5 分钟能跑通」就又是承诺而不是事实。
go mod init github.com/you/demo-svc

# 最小 appspec：只需 meta + bootstrap.server（README 第一屏的同一份形状）。
cat > appspec.json <<'JSON'
{
  "meta": {
    "name": "demo-svc",
    "module": "github.com/you/demo-svc",
    "desc": "我的第一个 bald 服务"
  },
  "bootstrap": {
    "server": {
      "http": {"addr": ":8080"},
      "grpc": {"addr": ":9090"}
    }
  }
}
JSON

"$cli" gen app --spec appspec.json >gen.log 2>&1 || {
  echo "::error::bald gen app 失败于空目录"; cat gen.log; exit 1
}

# 判据 1 的附加项：生成器必须落一个至少能定向解析的 go.mod。
grep -q 'github.com/kalandramo/bald' go.mod || {
  echo "::error::生成的 go.mod 没有根模块 require —— 消费者会在 pkg/audit 上撞 ambiguous import"
  cat go.mod
  exit 1
}

# 3. 发布形态：关掉工作区，按 go.mod 声明的版本解析。
GOWORK=off go mod tidy >tidy.log 2>&1 || {
  echo "::error::go mod tidy 失败（消费者拿不到可编译骨架）"; cat tidy.log; exit 1
}

# 判据 2 的硬项：扁平化前的独立模块不得回到构建列表。
#
# `bald/bconf` 是**仍然存在**的独立模块（契约 proto），不在清理范围；
# 其余 `github.com/kalandramo/bald/<x>` 形式的 require 都只可能来自扁平化前
# 那批已下线模块（它们在代理上仍可解析，正是 ambiguous 的来源）。
legacy=$(grep -Eo 'github\.com/kalandramo/bald/[a-z0-9_-]+ ' go.mod \
  | grep -v 'github\.com/kalandramo/bald/bconf ' \
  | sort -u || true)
if [ "$legacy" != "" ]; then
  echo "::error::go.mod 里出现扁平化前的旧子模块："
  echo "$legacy"
  echo "这些模块仍在代理上提供 pkg/... 命名空间，会让解析分裂到扁平化前的快照。"
  exit 1
fi

# 4. 构建。
GOWORK=off go build -o demo-svc ./cmd/demo-svc >build.log 2>&1 || {
  echo "::error::go build 失败"; cat build.log; exit 1
}

# 依赖面基线的「用户侧成本」指标：真实消费者二进制有多大。它只在这里量——
# 仓内量不到（仓内树有 replace，依赖图不是发布形态）。
# 依赖面（直接 require / 模块节点 / go.sum）在 scripts/dep-budget.sh。
echo "== svc-binary-bytes $(wc -c <./demo-svc | tr -d ' ')"

# 5. 起进程 + 探活。
./demo-svc >run.log 2>&1 &
pid=$!

code=""
i=0
while [ "$i" -lt 60 ]; do
  i=$((i + 1))
  sleep 1
  if ! kill -0 "$pid" 2>/dev/null; then
    echo "::error::进程在探活前就退出了"; cat run.log; exit 1
  fi
  code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 2 http://127.0.0.1:8080/healthz 2>/dev/null || true)
  if [ "$code" = "200" ]; then
    echo "== /healthz = 200（等待 ${i}s）"
    break
  fi
done
if [ "$code" != "200" ]; then
  echo "::error::/healthz 在 60s 内没有返回 200（最后得到 ${code:-无响应}）"
  cat run.log
  kill -9 "$pid" 2>/dev/null || true
  exit 1
fi

# 6. 优雅停机（Windows 拿不到信号语义，显式跳过并说明）。
case $(uname -s) in
MINGW* | MSYS* | CYGWIN*)
  echo "== SKIP 优雅停机腿：Windows 的 kill -TERM 对原生进程是硬杀（拿不到 rc=0 与信号日志），停机腿仅 CI 判"
  kill -9 "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  echo "== 结论：生成→tidy→build→探活 四腿通过（停机腿仅 CI 判）"
  exit 0
  ;;
esac

kill -TERM "$pid"
set +e
start=$(date +%s)
wait "$pid"
stop_rc=$?
set -e
elapsed=$(( $(date +%s) - start ))

# 判据一：退出码 0。未被处理的 SIGTERM 会以 128+15=143 结束；得到 0 只可能是
# 信号被接管、服务器排空、Run 正常返回——这就是「优雅停机」最硬的可观测面。
if [ "$stop_rc" != "0" ]; then
  echo "::error::SIGTERM 后退出码是 $stop_rc，期望 0（优雅停机；143 = 信号没被接管）"
  cat run.log
  exit 1
fi

# 判据二：必须在停机预算内退出（默认 stop_timeout 15s）。挂死同样能拿到 rc=0，
# 但那要靠编排系统 SIGKILL 收尾，对使用者不是优雅。
if [ "$elapsed" -gt 30 ]; then
  echo "::error::SIGTERM 后 ${elapsed}s 才退出，超过停机预算（默认 15s）的合理上界 30s"
  cat run.log
  exit 1
fi

# 判据三：日志里必须能看到信号路径，以及（取决生成树锚定的库版本）收尾日志。
#
# received signal 在配置 logger 仍存活时打印，能证明信号走的是框架路径而不只是
# 进程被收尾；appkit stopped 在全部资源回收之后打印，它能被看到就说明 logger
# 是最后关闭的那一个。
grep -q 'appkit received signal, shutting down' run.log || {
  echo "::error::日志里没有「appkit received signal, shutting down」——信号没走框架的信号路径"
  cat run.log
  exit 1
}

# 收尾日志的判据要跟「这一腿用的是谁的代码」对齐。本脚本生成的应用链接的是
# **已发布**的库（正是这个作业存在的意义），所以它只能要求已发布版本已承诺的
# 行为：v0.64.0 发布时收尾日志仍落在恢复后的 nop logger 上，修复在其后入库。
#
# 写成按版本号切换而不是注释里的 TODO：等 defaultLibVersion 随下一个 tag 越过
# v0.64.0，这条断言会自动生效，不需要谁记得回来改。
# 仓内代码上的同一条判据由 TestShutdown_StoppedLogReachesConfiguredBackend 守。
# go mod tidy 会把 require 重排成块，所以只认「模块路径 + 版本」这一对，不认行首；
# 模式里的 'bald v' 天然排除掉 bald/bconf 这类同前缀子模块。
pinned=$(grep -oE 'github\.com/kalandramo/bald v[0-9]+\.[0-9]+\.[0-9]+' go.mod | head -1 | awk '{print $2}')
if [ "$pinned" = "v0.64.0" ]; then
  echo "== 注：生成树锚定 $pinned（发布时收尾日志尚未可见），stopped 断言在后续版本启用"
else
  grep -q 'appkit stopped' run.log || {
    echo "::error::日志里没有「appkit stopped」——收尾日志没有到达配置后端（生成树锚定 ${pinned:-未知}）"
    cat run.log
    exit 1
  }
  echo "== 收尾日志可见（生成树锚定 ${pinned:-未知}）"
fi

echo "== SIGTERM 后 ${elapsed}s 退出，rc=0，停机会话判据通过"
echo "== 结论：空目录生成 → tidy → build → /healthz 200 → SIGTERM 优雅停机 全通过"