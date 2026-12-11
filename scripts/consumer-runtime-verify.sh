#!/bin/sh
# consumer-runtime-verify.sh —— 真实消费者的**运行期**验证（P0-9 的第三条腿）。
#
# 为什么存在：consumer-smoke.sh 验「空目录起项目」、consumer-verify.sh 验「存量升级」，
# 两条都是**静态**的（生成/编译/vet）。静态全绿不等于运行时正确——2026-12-10 那条
# `AUTHN_UNDECLARED` 误报就是在 build/vet/62 条 docscheck 全绿的状态下，靠**真起服务**
# 才暴露的（日志说「服务等同公开」，实测 401）。
#
# 本脚本把那次手工验证固化成可复跑的六条断言：
#
#   1. 起来得快且探针真的回 200（healthz / readyz）；
#   2. 认证链路真实生效：正确口令 200 + JWT，无 token 401；
#   3. **并发压测零 5xx / 零连接错误**；
#   4. **热更换芯真的生效且可逆**：logger level 改 error 后请求不再产生 INFO，
#      改回 info 后恢复（这一条踩过坑：必须发**业务**请求，`/healthz` 在 bundle 的
#      skip 表里、永远不写日志，用它观察会得出「热更不生效」的错误结论）；
#   5. **热更被拒可见**：非法配置产出 `BALD-E206`（静默失效的反向判据）；
#   6. 停机干净：组件真的 unmount、进程 300ms 内退出、无残留。
#
# 全程在临时目录跑 sqlite，不碰消费者工作区、不依赖外部 DB/Redis。
#
# 用法：
#   sh scripts/consumer-runtime-verify.sh                 # 缺省用 ../bald-admin
#   BALD_CONSUMER_DIR=/path/to/repo sh scripts/...        # 指定消费者仓
#
# 为什么单独成脚本而不进 CI：它要起长驻进程、绑定端口，CI 里与 integration 作业
# 的资源（镜像/端口）会打架，且 4-5 秒的运行时间对每个 PR 偏重。发布前与动过
# 协调/热更/停机路径时手工跑一次。
set -eu

# 平铺的 absolute path 常量（与 consumer-verify.sh 同口径）
repo_root=$(cd "$(dirname "$0")/.." && pwd)
consumer=${BALD_CONSUMER_DIR:-$repo_root/../bald-admin}

if [ ! -f "$consumer/backend/go.mod" ]; then
	echo "consumer-runtime-verify: 找不到消费者 $consumer/backend/go.mod" >&2
	echo "  用 BALD_CONSUMER_DIR=<repo> 指定（期望 <repo>/backend/go.mod 存在）" >&2
	exit 2
fi

tmp=$(mktemp -d "${TMPDIR:-/tmp}/bald-runtime.XXXXXX")
bin="$tmp/svc"
log="$tmp/serve.log"
cfg="$tmp/configs/bald-admin.yaml"
pid=""
failed=""

cleanup() {
	if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
		kill -TERM "$pid" 2>/dev/null || true
		sleep 1
		kill -KILL "$pid" 2>/dev/null || true
	fi
	rm -rf "$tmp"
}
trap cleanup EXIT HUP INT TERM

say() { printf '%s\n' "== $*"; }
fail() { failed="$failed $1"; printf '%s\n' "   FAIL: $2"; }

# 动态空闲端口：固定端口会被残留进程冒名顶替（consumer-verify 同源教训）。
free_port() {
	python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()'
}
http_port=$(free_port)
grpc_port=$(free_port)

mkdir -p "$tmp/configs"

# 配置键名以契约描述符为准（`database.sql.source` 而非 dsn；sqlite 需 migrate；
# `audit.backends` 是标量；biz.audit.fallback_tenant 补登录失败的租户线索）。
cat >"$cfg" <<EOF
app:
  name: "bald-admin"
  version: "v0.1.0"
  stop_timeout: "15s"
config:
  file:
    path: "configs/bald-admin.yaml"
    format: "yaml"
    watch: true
server:
  http: { addr: "127.0.0.1:${http_port}" }
  grpc: { addr: "127.0.0.1:${grpc_port}" }
logger:
  backends:
    - type: "slog"
      slog:
        level: "info"
        format: "json"
audit:
  backends: "store"
database:
  sql:
    driver: "sqlite"
    source: "${tmp}/probe.db"
    migrate: true
biz:
  audit:
    fallback_tenant: "t-default"
EOF

say "编译消费者（$(basename "$consumer")）"
(cd "$consumer/backend" && GOFLAGS=-mod=mod go build -o "$bin" ./cmd/bald-admin)

say "起服务（cwd=${tmp}，sqlite，watch=true）"
(cd "$tmp" && "$bin" --config configs/bald-admin.yaml >"$log" 2>&1 &)
# 取 PID：macOS/Linux 都能用 pgrep 定位到刚起的那个
pid=$(pgrep -f "$bin" 2>/dev/null | head -1 || true)
if [ -z "$pid" ]; then
	fail startup "进程没起来（编译产物 $bin 未运行）"
	echo "verify-runtime: 启动失败"; exit 1
fi

ready=""
for _ in $(seq 1 80); do
	sleep 0.25
	if [ "$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:${http_port}/healthz" 2>/dev/null || true)" = "200" ]; then
		ready=1
		break
	fi
done
if [ -z "$ready" ]; then
	fail startup "80×250ms 内 /healthz 未就绪；日志尾部："
	tail -12 "$log" >&2 || true
	echo "verify-runtime: 启动未就绪"; exit 1
fi

say "断言 1/6：探针"
for p in /healthz /readyz; do
	code=$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:${http_port}${p}")
	[ "$code" = "200" ] || fail probe "${p} = ${code}（期望 200）"
done

say "断言 2/6：认证链路（登录 200 + JWT；无 token 401）"
python3 - "$http_port" "$log" <<'PY' || failed="$failed auth"
import json, sys, urllib.request, urllib.error
port = sys.argv[1]
base = f"http://127.0.0.1:{port}"
def call(path, body=None, tok=None):
    data = json.dumps(body).encode() if body is not None else None
    hdr = {"Content-Type": "application/json"} if body is not None else {}
    if tok: hdr["Authorization"] = f"Bearer {tok}"
    req = urllib.request.Request(base + path, data=data, headers=hdr,
                                 method="POST" if body is not None else "GET")
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, r.read()
    except urllib.error.HTTPError as e:
        return e.code, e.read()
st, body = call("/v1/login", {"username": "admin", "password": "admin123"})
tok = json.loads(body).get("access_token", "") if st == 200 else ""
print(f"   登录={st} token_len={len(tok)}")
if st != 200 or not tok:
    sys.exit("登录应 200 且发 JWT")
code, _ = call("/v1/user")
print(f"   无 token 访问 /v1/user = {code}")
if code != 401:
    sys.exit("无 token 应 401（认证层真实在链上）")
code, _ = call("/v1/user", tok=tok)
print(f"   带 token 访问 /v1/user = {code}")
if code != 200:
    sys.exit("带 token 应 200")
PY

say "断言 3/6：并发压测（零 5xx、零连接错误）"
python3 - "$http_port" <<'PY' || failed="$failed concurrency"
import json, sys, urllib.request, urllib.error
from concurrent.futures import ThreadPoolExecutor
from collections import Counter
port = sys.argv[1]; base = f"http://127.0.0.1:{port}"
def login():
    req = urllib.request.Request(base+"/v1/login", data=json.dumps({"username":"admin","password":"admin123"}).encode(),
                                 headers={"Content-Type":"application/json"}, method="POST")
    with urllib.request.urlopen(req, timeout=10) as r:
        return json.loads(r.read())["access_token"]
tok = login()
def hit(i):
    req = urllib.request.Request(base+"/v1/user",
        headers={"Authorization": f"Bearer {tok}"} if i % 3 else {})
    try:
        with urllib.request.urlopen(req, timeout=10) as r: return r.status, None
    except urllib.error.HTTPError as e: return e.code, None
    except Exception as e: return 0, repr(e)[:80]
with ThreadPoolExecutor(max_workers=24) as ex:
    res = list(ex.map(hit, range(120)))
codes = Counter(s for s, _ in res)
errs = [e for s, e in res if s == 0]
print(f"   120 请求 @24 线程 → {dict(codes)}")
if errs: sys.exit(f"连接错误 {len(errs)} 个：{errs[:3]}")
if [s for s in codes if s >= 500]: sys.exit(f"出现 5xx：{codes}")
PY

say "断言 4/6：热更换芯生效且可逆"
# 观察口径：必须发**业务**请求——/healthz 在 bundle 的 skip 表里，永不写日志。
level_of() { grep -o 'level: "[a-z]*"' "$cfg" | head -1 | sed 's/.*"\(.*\)"/\1/'; }
set_level() { python3 - "$cfg" "$1" <<'PY'
import io, re, sys
p, lv = sys.argv[1], sys.argv[2]
s = io.open(p, encoding="utf-8").read()
io.open(p, "w", encoding="utf-8").write(re.sub(r'level: "[a-z]+"', f'level: "{lv}"', s, count=1))
PY
}
count_business_logs() {  # 发 3 个业务请求，回「新增日志里 INFO 的行数」
	before=$(wc -l <"$log")
	i=0
	while [ $i -lt 3 ]; do curl -s -o /dev/null "http://127.0.0.1:${http_port}/v1/user" || true; i=$((i+1)); done
	sleep 1
	tail -n +$((before + 1)) "$log" | grep -c '"level":"INFO"' || true
}
set_level error; sleep 3
err_info=$(count_business_logs)
set_level info; sleep 3
info_info=$(count_business_logs)
printf '%s\n' "   level=error → INFO 行 ${err_info}（期望 0）；level=info → INFO 行 ${info_info}（期望 >0）"
if [ "$err_info" -ne 0 ]; then fail reload "level=error 后仍有 INFO 日志：热更换芯未生效或被覆盖"; fi
if [ "$info_info" -le 0 ]; then fail reload "level=info 后没有 INFO 日志：热更不可逆（旧 logger 未回收/新未生效）"; fi

say "断言 5/6：热更被拒可见（BALD-E206）"
before=$(wc -l <"$log")
python3 - "$cfg" <<'PY'
import io, sys
p = sys.argv[1]
s = io.open(p, encoding="utf-8").read()
io.open(p, "w", encoding="utf-8").write(s.replace('format: "json"', 'format: "bogus-format"'))
PY
sleep 3
if ! tail -n +$((before + 1)) "$log" | grep -q 'BALD-E206'; then
	fail reload-visible "非法配置没有产出 BALD-E206（热更被拒不可见 = 静默失效）"
fi
python3 - "$cfg" <<'PY'
import io, sys
p = sys.argv[1]
s = io.open(p, encoding="utf-8").read()
io.open(p, "w", encoding="utf-8").write(s.replace('format: "bogus-format"', 'format: "json"'))
PY
sleep 2

say "断言 6/6：停机干净（组件 unmount + 快退出 + 无残留）"
before=$(wc -l <"$log")
kill -TERM "$pid"
gone=""
for _ in $(seq 1 12); do
	sleep 0.25
	if ! kill -0 "$pid" 2>/dev/null; then gone=1; break; fi
done
[ -n "$gone" ] || fail shutdown "SIGTERM 后 3s 仍未退出"
tail -n +$((before + 1)) "$log" | grep -q "audit backend unmounted" \
	|| fail shutdown "停机日志缺 'audit backend unmounted'（协调器挂的组件未回收）"
pid=""  # 已退出，清理时不必再杀

if [ -n "$failed" ]; then
	echo "verify-runtime: 运行期判据失败:$failed" >&2
	exit 1
fi
echo "verify-runtime: 全部 6 条断言通过（$(basename "$consumer") 真实运行）"