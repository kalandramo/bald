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
#   1. 空目录 + HTTP-only 最小 appspec → `bald gen app` 落树并补齐 go.mod；
#   2. `go mod tidy` 成功，且 go.mod 里**没有**扁平化前的旧子模块；
#   3. `go build` 成功；
#   4. 起进程后 `/healthz`、`/readyz` 和按 quickstart 加的业务路由返回 200；
#   5. 消费者 `api.Component` 扩展正常启动，SIGTERM 时资源关闭；
#   6. 后注册组件启动失败时进程非零退出，先前已启动组件完成清理；
#   7. 正常 SIGTERM 后退出码 0 且日志出现 `appkit stopped`。
# 全程 GOWORK=off、消费者 go.mod 内无 replace、不引用仓内相对路径。
#
# 用法：
#   sh scripts/consumer-smoke.sh              # 用仓内源码构建的 CLI（抓模板漂移）
#   BALD_CLI=bald sh scripts/consumer-smoke.sh # 用 PATH 上已发布的 CLI（抓线上真值）
#   BALD_LIB_VERSION=v0.81.1 sh scripts/consumer-smoke.sh
#     # 覆盖消费者根库依赖；也接受 Go 能解析的提交引用，输出实际选中的完整版本。
#     # 用于候选库的兼容与依赖比较，不能代替未覆盖版本的默认首跑判据。
#   BALD_PROVIDER_SMOKE=1 sh scripts/consumer-smoke.sh
#     # 增加仓外 api.Provider 生命周期验证；默认测量腿不变。
#
# Windows（MSYS/Cygwin）说明：`kill -TERM` 对原生进程是硬杀，拿不到优雅停机
# 证据。该腿及依赖信号的资源释放腿在 Windows 上显式 SKIP；CI 在 ubuntu 上跑完整生命周期判据。
set -eu
export GOWORK=off

# --- README 同步块（逐字）：下面的命令必须原样出现在 README「第一步」的 bash
# 围栏里，由 docscheck 的 TestReadmeFirstRunMatchesConsumerSmoke 对账。
# 纸面路径与判据路径一旦分叉，「5 分钟能跑通」就重新变成承诺而不是事实。
# README-CMD bald gen app --spec appspec.json
# README-CMD go mod tidy
# README-CMD go build -o demo-svc ./cmd/demo-svc
# README-CMD ./demo-svc
# README-CMD curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/healthz

root=$(cd "$(dirname "$0")/.." && pwd)

work=$(mktemp -d "${TMPDIR:-/tmp}/bald-consumer.XXXXXX")
pid=
failure_pid=
cleanup() {
  if [ -n "$pid" ]; then
    kill -TERM "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
  if [ -n "$failure_pid" ]; then
    kill -TERM "$failure_pid" 2>/dev/null || true
    wait "$failure_pid" 2>/dev/null || true
  fi
  rm -rf "$work"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

# 1. CLI：默认用仓内源码构建，确保「模板改了什么」在合并前就被判。
if [ "${BALD_CLI:-}" != "" ]; then
  cli=$BALD_CLI
  echo "== cli: ${cli}（外部给定）"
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
# 最小 appspec：只需 meta + bootstrap.server（README 第一屏的同一份形状）。
cat > appspec.json <<'JSON'
{
  "meta": {
    "name": "demo-svc",
    "module": "github.com/you/demo-svc"
  },
  "bootstrap": {
    "server": {
      "http": {"addr": ":8080"}
    }
  }
}
JSON
if [ "${BALD_PROVIDER_SMOKE:-}" = "1" ]; then
  python3 - <<'PY'
import json
from pathlib import Path
path = Path("appspec.json")
spec = json.loads(path.read_text())
spec["bootstrap"]["cache"] = {"local": {}}
spec["bootstrap"]["tracer"] = {}
path.write_text(json.dumps(spec, indent=2) + "\n")
PY
fi

"$cli" gen app --spec appspec.json >gen.log 2>&1 || {
  echo "::error::bald gen app 失败于空目录"; cat gen.log; exit 1
}
if grep -Eq '^[[:space:]]*replace([[:space:]]|\()' go.mod; then
  echo "::error::生成的消费者 go.mod 含 replace，不能证明纯发布版依赖可用"; cat go.mod; exit 1
fi

# 路由代码直接取 quickstart 的第一个 Go 围栏，插入 seeded 文件的用户编辑位置。
# 这条腿验证用户照教程加路由后真能访问，而不只验证一个空探针服务。
awk '
  /^```go$/ { copying = 1; next }
  copying && /^```$/ { exit }
  copying { print }
' "$root/docs/guide/zh-CN/quickstart/README.md" >"$work/route.go.txt"
test -s "$work/route.go.txt" || { echo "::error::quickstart 缺少 Go 路由示例"; exit 1; }
router=internal/apiserver/apiserver.go
awk '
  FNR == NR { route = route $0 ORS; next }
  /return router, closeChain, nil/ { printf "%s", route }
  { print }
' "$work/route.go.txt" "$router" >"$work/router.go"
mv "$work/router.go" "$router"

# 通过生成器预留的 custom.go 接入公开组件接口，并实现一个持有文件句柄的消费者组件。
custom=internal/bootstrap/custom.go
awk '
  /"github.com\/kalandramo\/bald\/api"/ {
    print
    print "\t\"github.com/kalandramo/bald/mech\""
    next
  }
  /return nil/ {
    print "\treturn []api.Option{mech.Components(&consumerComponent{name: \"first\"}, &consumerComponent{name: \"second\"})}"
    next
  }
  { print }
' "$custom" >"$work/custom.go"
mv "$work/custom.go" "$custom"
if [ "${BALD_PROVIDER_SMOKE:-}" = "1" ]; then
  cp "$root/scripts/testdata/consumer-provider/provider.go.txt" internal/bootstrap/consumer_provider.go
  python3 - <<'PY'
from pathlib import Path
path = Path("internal/bootstrap/custom.go")
source = path.read_text()
source = source.replace('mech.Components(&consumerComponent{name: "first"}, &consumerComponent{name: "second"})', 'mech.Components(&consumerComponent{name: "first"}, &consumerComponent{name: "second"}), api.Providers(consumerProviders()...)', 1)
path.write_text(source)
PY
fi
cat >internal/bootstrap/consumer_component.go <<'GO'
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type consumerComponent struct {
	name string
	file *os.File
}

func (c *consumerComponent) Name() string { return "consumer." + c.name }

func (c *consumerComponent) Start(context.Context) error {
	stateDir := os.Getenv("BALD_SMOKE_STATE_DIR")
	if stateDir == "" {
		return errors.New("BALD_SMOKE_STATE_DIR is required")
	}
	if err := c.record(stateDir, "start"); err != nil {
		return err
	}
	if os.Getenv("BALD_SMOKE_FAIL_COMPONENT") == c.name {
		return errors.New("consumer component startup rejected")
	}
	file, err := os.Create(filepath.Join(stateDir, c.name+".resource"))
	if err != nil {
		return fmt.Errorf("create component resource: %w", err)
	}
	c.file = file
	return nil
}

func (c *consumerComponent) Dispose(context.Context) error {
	if c.file == nil {
		return nil
	}
	if err := c.file.Close(); err != nil {
		return err
	}
	if _, err := c.file.Write([]byte("closed")); err == nil {
		return errors.New("component resource remained writable after Dispose")
	}
	stateDir := os.Getenv("BALD_SMOKE_STATE_DIR")
	if err := os.WriteFile(filepath.Join(stateDir, c.name+".disposed"), []byte("ok"), 0o600); err != nil {
		return err
	}
	return c.record(stateDir, "dispose")
}

func (c *consumerComponent) record(stateDir, event string) error {
	log, err := os.OpenFile(filepath.Join(stateDir, "lifecycle.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()
	_, err = fmt.Fprintf(log, "%s:%s\n", event, c.name)
	return err
}
GO

"$cli" gen app --spec appspec.json --check >check.log 2>&1 || {
  echo "::error::用户编辑 seeded 路由后生成树自证失败"; cat check.log; exit 1
}

# 判据 1 的附加项：生成器必须落一个至少能定向解析的 go.mod。
grep -q 'github.com/kalandramo/bald' go.mod || {
  echo "::error::生成的 go.mod 没有根模块 require —— 消费者会在 pkg/audit 上撞 ambiguous import"
  cat go.mod
  exit 1
}

# 3. 发布形态：关掉工作区，按 go.mod 声明的版本解析。
# 默认腿严格使用生成器钉住的发布库；显式指定候选版本时仍走 Go 模块解析，
# 不加 replace。记录最终版本而非输入引用（提交引用可能解析为伪版本），
# 避免把当前 CLI 的验证误当成工作树中未发布库代码的验证。
if [ "${BALD_LIB_VERSION:-}" != "" ]; then
  GOWORK=off go get "github.com/kalandramo/bald@$BALD_LIB_VERSION" >library.log 2>&1 || {
    echo "::error::候选 bald 库解析失败：$BALD_LIB_VERSION"; cat library.log; exit 1
  }
fi
GOWORK=off go mod tidy >tidy.log 2>&1 || {
  echo "::error::go mod tidy 失败（消费者拿不到可编译骨架）"; cat tidy.log; exit 1
}
if grep -Eq '^[[:space:]]*replace([[:space:]]|\()' go.mod; then
  echo "::error::解析后的消费者 go.mod 含 replace，版本对比无效"; cat go.mod; exit 1
fi
pinned=$(GOWORK=off go list -m -f '{{.Version}}' github.com/kalandramo/bald)
echo "== library-version $pinned"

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
# 同时统计几个当前关注集成的链接符号数与符号字节；这是链接结果的比较指标，
# 不等于二进制净体积变化。依赖面（直接 require / 模块节点 / go.sum）在
# scripts/dep-budget.sh。
echo "== svc-binary-bytes $(wc -c <./demo-svc | tr -d ' ')"
GOWORK=off go list -deps -f '{{.ImportPath}} {{if .Module}}{{.Module.Path}}{{end}}' ./cmd/demo-svc >"$work/build-deps"
GOWORK=off go list -m all >"$work/selected-modules"
awk '
  { packages++; if ($2 != "") modules[$2] = 1 }
  END {
    for (module in modules) module_count++
    printf "== build-dependencies packages=%d modules=%d\n", packages, module_count
  }
' "$work/build-deps"
echo "== selected-modules $(wc -l <"$work/selected-modules" | tr -d ' ')"
echo "== build-target $(go env GOVERSION GOOS GOARCH | tr '\n' ' ')"
if nm_output=$(go tool nm -size ./demo-svc 2>/dev/null); then
  printf '%s\n' "$nm_output" | awk '
    NF >= 4 {
      name = $4
      if (index(name, "github.com/alibaba/sentinel-golang/")) {
        sentinel_count++; sentinel_bytes += $2
      }
      if (index(name, "github.com/prometheus/client_golang/")) {
        prometheus_count++; prometheus_bytes += $2
      }
      if (index(name, "github.com/kalandramo/bald-crud/viewer")) {
        viewer_count++; viewer_bytes += $2
      }
    }
    END {
      printf "== linked-symbols sentinel=%d/%d prometheus=%d/%d viewer=%d/%d\n", sentinel_count, sentinel_bytes, prometheus_count, prometheus_bytes, viewer_count, viewer_bytes
    }
  '
else
  echo "== linked-symbols SKIP（go tool nm 不支持当前目标二进制）"
fi

if [ "${BALD_PROVIDER_SMOKE:-}" = "1" ]; then
  mkdir -p "$work/state-plan"
  for plan in plan-first.json plan-second.json; do
    BALD_SMOKE_STATE_DIR="$work/state-plan" ./demo-svc --plan --plan-format=json >"$plan" 2>plan.log || {
      echo "::error::仓外 Provider 计划编译失败"; cat plan.log; exit 1
    }
  done
  cmp -s plan-first.json plan-second.json || {
    echo "::error::仓外 Provider 计划不稳定"; exit 1
  }
  test -z "$(ls -A "$work/state-plan")" || {
    echo "::error::计划编译执行了 Provider Build 或组件副作用"; exit 1
  }
  python3 - <<'PY'
import json
from pathlib import Path
nodes = {node["key"]: node for node in json.loads(Path("plan-first.json").read_text())["nodes"]}
assert nodes["cache.local"]["phase"] == "bootstrap", nodes
assert nodes["tracer"]["dependsOn"] == ["cache.local"], nodes
PY
fi

# 5. 起进程 + 探活。
mkdir -p "$work/state-good"
BALD_SMOKE_STATE_DIR="$work/state-good" ./demo-svc >run.log 2>&1 &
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

for endpoint in readyz v1/hello; do
  code=$(curl -sS -o "$work/response" -w '%{http_code}' --max-time 2 "http://127.0.0.1:8080/$endpoint") || {
    echo "::error::/$endpoint 请求失败"; cat run.log; exit 1
  }
  if [ "$code" != "200" ]; then
    echo "::error::/$endpoint = ${code}，期望 200"; cat "$work/response"; cat run.log; exit 1
  fi
  if [ "$endpoint" = "v1/hello" ] && [ "$(cat "$work/response")" != "hello from bald" ]; then
    echo "::error::业务路由响应与 quickstart 不一致"; cat "$work/response"; exit 1
  fi
  echo "== /$endpoint = 200"
done

# 6. 优雅停机（Windows 拿不到信号语义，显式跳过并说明）。
case $(uname -s) in
MINGW* | MSYS* | CYGWIN*)
  echo "== SKIP 生命周期收尾腿：Windows 的 kill -TERM 对原生进程是硬杀，CI 在 ubuntu 上判"
  kill -9 "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  pid=
  echo "== 结论：生成→tidy→build→探活与组件启动通过（生命周期收尾腿仅 CI 判）"
  exit 0
  ;;
esac

kill -TERM "$pid"
set +e
start=$(date +%s)
wait "$pid"
stop_rc=$?
pid=
set -e
elapsed=$(( $(date +%s) - start ))

# 判据一：退出码 0。未被处理的 SIGTERM 会以 128+15=143 结束；得到 0 只可能是
# 信号被接管、服务器排空、Run 正常返回——这就是「优雅停机」最硬的可观测面。
if [ "$stop_rc" != "0" ]; then
  echo "::error::SIGTERM 后退出码是 ${stop_rc}，期望 0（优雅停机；143 = 信号没被接管）"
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
# pinned 来自上面的 go list -m，保留完整伪版本并对应实际选中的消费者库。
if [ "$pinned" = "v0.64.0" ]; then
  echo "== 注：生成树锚定 ${pinned}（发布时收尾日志尚未可见），stopped 断言在后续版本启用"
else
  grep -q 'appkit stopped' run.log || {
    echo "::error::日志里没有「appkit stopped」——收尾日志没有到达配置后端（生成树锚定 ${pinned:-未知}）"
    cat run.log
    exit 1
  }
  echo "== 收尾日志可见（生成树锚定 ${pinned:-未知}）"
fi

echo "== SIGTERM 后 ${elapsed}s 退出，rc=0，停机会话判据通过"
test -f "$work/state-good/first.disposed" && test -f "$work/state-good/second.disposed" || {
  echo "::error::消费者组件未在正常停机时完成资源释放"; cat run.log; exit 1
}
cat >"$work/expected-good-lifecycle" <<'EVENTS'
start:first
start:second
dispose:second
dispose:first
EVENTS
cmp -s "$work/expected-good-lifecycle" "$work/state-good/lifecycle.log" || {
  echo "::error::组件生命周期未按声明顺序启动并逆序释放"; cat "$work/state-good/lifecycle.log"; exit 1
}

# 后注册组件启动失败时，应用必须失败退出，并释放此前成功启动的组件。
mkdir -p "$work/state-failure"
BALD_SMOKE_STATE_DIR="$work/state-failure" BALD_SMOKE_FAIL_COMPONENT=second ./demo-svc >failure.log 2>&1 &
failure_pid=$!
i=0
while kill -0 "$failure_pid" 2>/dev/null && [ "$i" -lt 30 ]; do
  i=$((i + 1))
  sleep 1
done
if kill -0 "$failure_pid" 2>/dev/null; then
  kill -TERM "$failure_pid" 2>/dev/null || true
  wait "$failure_pid" 2>/dev/null || true
  echo "::error::组件启动失败后服务仍未退出"; cat failure.log; exit 1
fi
set +e
wait "$failure_pid"
failure_rc=$?
failure_pid=
set -e
if [ "$failure_rc" = "0" ]; then
  echo "::error::消费者组件启动失败却以 0 退出"; cat failure.log; exit 1
fi
test -f "$work/state-failure/first.disposed" || {
  echo "::error::后续组件启动失败后，先前成功启动的组件未释放"; cat failure.log; exit 1
}
cat >"$work/expected-failure-lifecycle" <<'EVENTS'
start:first
start:second
dispose:first
EVENTS
cmp -s "$work/expected-failure-lifecycle" "$work/state-failure/lifecycle.log" || {
  echo "::error::启动失败后的组件回滚清理顺序不正确"; cat "$work/state-failure/lifecycle.log"; exit 1
}
test ! -e "$work/state-failure/second.disposed" || {
  echo "::error::启动失败的组件不应进入已启动组件的清理序列"; cat failure.log; exit 1
}
echo "== 组件扩展：正常启动/停机释放与后续启动失败回滚清理均通过"
if [ "${BALD_PROVIDER_SMOKE:-}" = "1" ]; then
  cat >"$work/expected-provider-good" <<'EVENTS'
build:cache
build:tracer
cleanup:tracer
cleanup:cache
EVENTS
  for state in state-good state-failure; do
    cmp -s "$work/expected-provider-good" "$work/$state/provider.log" || {
      echo "::error::Provider 正常停机或后续组件失败时未逆序释放（$state）"; cat "$work/$state/provider.log"; exit 1
    }
  done
  mkdir -p "$work/state-provider-failure"
  BALD_SMOKE_STATE_DIR="$work/state-provider-failure" BALD_SMOKE_FAIL_PROVIDER=tracer ./demo-svc >provider-failure.log 2>&1 &
  failure_pid=$!
  i=0
  while kill -0 "$failure_pid" 2>/dev/null && [ "$i" -lt 30 ]; do
    i=$((i + 1))
    sleep 1
  done
  if kill -0 "$failure_pid" 2>/dev/null; then
    echo "::error::Provider Build 失败后服务仍未退出"; cat provider-failure.log; exit 1
  fi
  set +e
  wait "$failure_pid"
  failure_rc=$?
  failure_pid=
  set -e
  if [ "$failure_rc" = "0" ]; then
    echo "::error::Provider Build 失败却以 0 退出"; cat provider-failure.log; exit 1
  fi
  grep -q 'consumer provider startup rejected' provider-failure.log || {
    echo "::error::进程未因预期的 Provider Build 失败退出"; cat provider-failure.log; exit 1
  }
  cat >"$work/expected-provider-failure" <<'EVENTS'
build:cache
build:tracer
cleanup:cache
EVENTS
  cmp -s "$work/expected-provider-failure" "$work/state-provider-failure/provider.log" || {
    echo "::error::Provider Build 失败后未恰好清理成功构造的先前资源"; cat "$work/state-provider-failure/provider.log"; exit 1
  }
  echo "== Provider 扩展：纯 Plan、类型化依赖、正常停机及 Build/组件失败回滚均通过"
fi
echo "== 结论：外部组件接口、HTTP-only 服务与两条生命周期收尾路径全通过"
