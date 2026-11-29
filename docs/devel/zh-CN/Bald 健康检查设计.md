# Bald 健康检查设计

> Title: health——三态健康检查：并发聚合 + K8s 双探针端点，零依赖纯标准库
>
> Author(s): bald 团队
>
> Status: Accepted（对应实现 `health` module；tag 已发且消费方引 `health/v0.1.1`）

## 摘要

health 是 bald 的健康检查 module：一个接口、三态状态机、两层出口。核心是
`Checker` 接口（`Check(ctx) Result`）与 `Health` 聚合器——并发执行全部已
注册检查器、单次全局超时、按「Down 传染 > Unknown 传染 > 全 Up」聚合；
出口层把聚合结果暴露为两个 HTTP 端点：readiness（依赖检查，Down 返回 503）
与 liveness（恒 200）。整个 module 只有一个承诺：**零第三方依赖——纯标准
库，实现 `http.Handler` 而非 gin handler，任何服务形态都能挂**。

## 背景与动机

### K8s 探针需要一个诚实的出口

服务跑在 Kubernetes 里，编排器会周期性打两个端点：`livenessProbe`（进程
该不该重启）与 `readinessProbe`（该不该摘流量）。两个问题语义不同，但简
陋实现经常把它们混成一个 `/healthz`——依赖挂了 liveness 也失败，K8s 重启
进程，而重启解决不了 Redis 断连，只制造重启风暴。

### 模块边界

S2 扁平化后 `health` 是聚合根内的**包**（此前是独立 module `github.com/kalandramo/bald/health`，最后 tag `v0.1.1`；现值判据 `find . -name go.mod` 只有 5 个，`rg 'kalandramo/bald/health' go.mod */go.mod` 为空）；
探针与就绪的装配由 `transport/grpc/contract`/`appkit` 承担（`transport/grpc` 协议实现本身不含健康检查域），见本文「探针与就绪的归属」。

## 设计

### 总览：一个接口、三态状态机、两层出口

```
Checker（接口）──Register──→ Health（聚合器）──Check──→ Result
                                 │
                                 ├─ Handler（readiness）→ 200 / 503 + JSON 明细
                                 └─ livenessHandler    → 恒 200
```

五个概念各司其职：`Status` 三态枚举、`Checker` 检查接口、`Result` 单次结
果、`Health` 并发聚合、两个 handler 分别对接 K8s 双探针。

### Status：三态，零值 Unknown

```go
const (
    StatusUnknown Status = iota // 尚未检查或检查结果不确定
    StatusUp                    // 正常运行
    StatusDown                  // 不可用
)
```

三态是本设计的地基：`Down` 是「依赖确证不可用」，`Unknown` 是「检查没跑
成或结果不确定」——前者该摘流量，后者不该。零值取 `Unknown` 而非 `Up`：
零值健康会让「忘了跑检查」伪装成「检查通过」。

### Checker 与 PingFunc：函数即检查器

```go
type Checker interface {
    Check(ctx context.Context) Result
}

type PingFunc func(ctx context.Context) error // nil→Up，err→Down
```

绝大多数依赖（Redis/DB/对象存储）已有 `Ping(ctx) error` 形态的方法，
`PingFunc` 让它们零适配直接注册。注意 `PingFunc` 无法产出 `Unknown`——
error 只有二态；`Unknown` 留给「检查器自身故障」（如 nil checker）与自定
义 `Checker` 表达。

### Health：并发聚合 + 单次全局超时

```go
h := health.New(health.WithTimeout(2 * time.Second)) // 默认 5s
h.Register("redis", health.PingFunc(redisClient.Ping))
h.Register("tcp-db", health.TCP("db.internal:5432", 2*time.Second))
r := h.Check(ctx) // Result{Status, Details: {"redis": {...}, "tcp-db": {...}}}
```

聚合规则三条，按传染性排序：

1. 任一 `Down` → 整体 `Down`；
2. 否则任一 `Unknown` → 整体 `Unknown`；
3. 全 `Up` → 整体 `Up`。零个检查器 → `Up`（裸进程 readiness 直接通过）。

执行模型：每次 `Check` 先对注册表做快照（读锁内复制，持锁不执行检查器），
然后每个检查器一个 goroutine 并发执行，全部受同一次 `WithTimeout(ctx,
timeout)` 约束。每个检查器再被一层 `select { done, checkCtx.Done() }` 兜
底——**检查器不遵守 ctx 也不会拖死聚合**，超时者记为
`checker %q timed out` 的 `Down`。

注册表是 `sync.RWMutex` 保护的 map，`Register`（同名替换）/`Deregister`
（缺省空操作）运行期可用。

### 内置检查器与组合子

| 检查器 | 语义 | 适用 |
|---|---|---|
| `TCP(addr, timeout)` | TCP 拨号成功即 Up | DB/缓存/队列等 TCP 依赖 |
| `HTTP(url, timeout)` | GET 响应 2xx/3xx 即 Up | 下游服务、外部 API |
| `AllCheckers(cs...)` | 全过才 Up，遇 Down 短路 | 一个名字下聚合多项子检查 |
| `AnyCheckers(cs...)` | 任一过即 Up | 高可用多副本（一活即可） |

`All` 的价值在**命名粒度**：`Health` 聚合本身就是全 AND，但那是「检查器
之间」的关系；`All` 让「storage」这一个名字内部再组合「DB + Redis」两项，
失败消息定位到 `checker[i]`。`Any` 是聚合器表达不了的 OR——多副本依赖
（redis-1/redis-2）挂一个不算故障。

### Handler：readiness 与 liveness 是两个问题

```go
mux.Handle("/healthz", health.NewLivenessHandler()) // 进程活着即 200
mux.Handle("/readyz",  health.NewHandler(h))        // 依赖检查，Down → 503
```

（handler 是标准 `http.Handler`；gin 侧需 `gin.WrapH` 适配，签名不同不可直传——
见《Bald 健康检查》第 1 节。）

readiness 的响应映射只有一条：`Down → 503`，`Up/Unknown → 200`。响应体
JSON 带全量明细：

```json
{ "status": "down",
  "checks": { "redis": { "status": "down", "message": "connection refused" } } }
```

liveness 是独立类型、恒 200、不持有 `Health`——它回答的唯一问题是「HTTP
服务器还在响应吗」，与任何依赖无关。

## 理由与取舍

**决策①：三态而非二态。** 多数健康检查库只有 up/down 二态，`error` 恰好
也是二态。我们保留 `Unknown`，因为「检查器自己没跑成」与「依赖确证挂了」
需要不同出口——前者摘流量过于激进（可能是检查器 bug、配置漏了、启动竞
态）。被放弃：二态 + `error` 返回值——省一个枚举，但表达力不够，且零值
语义失控。

**决策②：Down → 503，Unknown/空表 → 200——宁可乐观。** readiness 探针
失败即摘流量，误报的代价（无流量服务被摘、级联影响）高于漏报（故障实例
多活一个探针周期）。零检查器 = `Up` 同理：不强制业务注册依赖才配拥有
readiness。被放弃：Unknown/空表也 503——严格但脆弱，启动窗口期服务会被
误摘。

**决策③：liveness 恒 200，绝不检查依赖。** liveness 失败的后果是重启进
程，而重启解决不了外部依赖故障，只会制造重启风暴与雪崩。依赖故障的正确
出口是 readiness 摘流量、等依赖恢复。被放弃：liveness 复用 `Health.Check`
——实现省一个类型，语义灾难。

**决策④：双层超时兜底。** `Health.timeout` 约束整体，但检查器实现不受
我们控制——`c.Check(checkCtx)` 若无视 ctx，外层 `select` 到期即记超时
`Down`，聚合照常返回。诚实代价：无视 ctx 的检查器 goroutine 会继续跑到
自然结束（`done` channel 带 1 缓冲防阻塞）——有界泄漏，等价于该检查器自
身 bug，不该由聚合器陪葬。被放弃：只靠 ctx 传递、不做 select 兜底——
一个坏检查器拖死整个探针端点，K8s 超时判死。

**决策⑤：零第三方依赖，实现 `http.Handler`。** 只 import 标准库；出口
是 `http.Handler` 而非 `gin.HandlerFunc`——gin、标准库 `http.Server`、
grpc-gateway 都能直接挂，module 不反向依赖任何 web 框架。被放弃：
gRPC 健康检查协议（`grpc.health.v1`）——只覆盖 gRPC 面，且把零依赖
module 绑上 grpc；gin 专属 handler——省一个适配，绑定框架。

**决策⑥：显式 Register，不用 init() 自注册。** 对齐 bald 全家决策（见
《Bald 声明式装配设计》与《设计判据》J5）：注册了什么，代码里看得见。

**决策⑦：每次探针实时执行，不缓存、不后台轮询。** K8s `periodSeconds`
本身控制探测频率，缓存只会引入陈旧窗口（依赖恢复/故障晚一个周期被发
现）。被放弃：后台定时刷新 + 读缓存——省探针时的执行开销，换来一致性
复杂度；探针频率本来就不高，实时开销可忽略。

## 兼容性

（扁平化前是独立 module。）**消费者状态（2026-11-29 复核）**：已不再是「无消费者」——现役消费者是 `pkg/appkit`（`pkg/appkit/health.go`）、
`transport/grpc/contract` 与 `transport/gateway/contract`（`rg -l 'kalandramo/bald/health"' -g '!*_test.go'`），`_example/bald` 经生成树间接用。
新增消费者不构成破坏性变更（纯增量），但「无消费者、纯增量」的表述已过时。
测试 24 例全绿（状态/三态
适配/注册表/聚合/超时/组合子/双 handler/TCP/HTTP/并发安全）。

已知代价与遗留（诚实列出）：

- `httpClient()` 是**未导出**函数（`health/http_helper.go`，首字母小写），
  与文件内注释「函数名导出以便未来可注入自定义客户端」不符——注释描述的意图
  尚未落地。当前无注入 API，HTTPChecker 只能用默认 5s 客户端（自身 timeout
  字段已可覆盖单请求超时）。**文档与注释均高估了该函数的可见性。**
- `Check` 聚合时把检查器 `Details` 展平合并进同一 map——检查器 Details
  若含 `status`/`message` 键会覆盖结构化字段（同名冲突）。当前无内置检
  查器产出这两个键，属约定内边界。
- 组合子构造函数名 `AllCheckers/AnyCheckers` 与类型名 `All/Any` 不对称
  （避开 `All` 既是类型又是构造的歧义），略拗口但可用。

## 实现现状

**已落地**，4 个源文件 + 1 个测试文件（24 例）：

| 文件 | 内容 |
|---|---|
| `health.go` | `Status`/`Result`/`Checker`/`PingFunc`/`Health`（聚合器全套） |
| `checkers.go` | `TCPChecker`/`HTTPChecker`/`All`/`Any` 组合子 |
| `handler.go` | readiness `Handler` + liveness `Handler` |
| `http_helper.go` | 默认 HTTP 客户端与请求构造（预留注入位） |

依赖图定位：与底层叶子模块（berrors/bconf/log/bconfig）同级——甚至更
纯，连间接第三方 require 都没有（berrors module 因 grpcerr 带 grpc）。
接入方式（当前设计为纯库，用户两行挂路由）：

```go
h := health.New()
h.Register("db", health.TCP(cfg.DB.Addr, 2*time.Second))
mux.Handle("/readyz", health.NewHandler(h))
```

**已完成**：发 tag（当前消费方引 `health/v0.1.1`）、根模块 require、`bootstrapv1`
契约段与装配层接线均已完成——见下节。

## 探针与就绪的归属

健康检查横跨「零件」与「接线」两层。边界一句话：**协议实现里没有健康检查，健康检查里没有协议依赖**——`transport` 根包与 `health` module 都保持零 require，`health` 不 import grpc。

### 归位表

| 关注点 | 归属 | 说明 |
|---|---|---|
| 生命周期（`Start`/`Stop`/`Endpoint`） | `transport.Server` | 不含健康语义 |
| gRPC 标准健康服务注册 | `transport/grpc` | 只注册不判断（`grpc.health.v1` 是生态标配，见《设计判据》J6） |
| 状态推送（`health.Check` → `SetServingStatus`） | `transport/grpc/contract` 的 `NewHealthServer` 叠加器（S3 起，此前住 `bootstrap` 组合服务器） | 需要 import grpc，故不进 `health` |
| gRPC reflection 注册 | `transport/grpc/contract` | 按契约 `Server.Grpc.reflection` 注册，业务勿重复注册 |
| HTTP 双探针路由 | `appkit.WithHealth` 或业务 | 用 `ServeMux` 包住业务 handler |
| 探针/聚合/明细 | `health` | 本文前述能力 + `Health.Readiness(ctx) error` 适配 |

### HTTP：包装而非内嵌

装配层把业务 handler 包一层探针 mux：

```go
func WithProbes(business http.Handler, h *health.Health, live, ready string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle(live, health.NewLivenessHandler()) // 恒 200
	mux.Handle(ready, health.NewHandler(h))       // Down → 503 + JSON 明细
	mux.Handle("/", business)                     // 业务路由兜底
	return mux
}
```

业务手工组装等价于在自己路由里加两行（gin 侧用 `gin.WrapH`）：

```go
router.GET("/healthz", gin.WrapH(health.NewLivenessHandler()))
router.GET("/readyz",  gin.WrapH(health.NewHandler(h)))
```

`NewHTTPServer(cfg, handler)` / `NewGRPCServer(cfg, srv, register)` 等协议构造函数**不接受探针参数**，也不注册任何框架路由。

### gRPC：标准服务在位，状态由外部推

`transport/grpc` 注册 `health.NewServer()` 并暴露只读访问器 `HealthServer() *health.Server`；状态推送由 `transport/grpc/contract.NewHealthServer(srv, h, interval)` 承担（S3 起；旧名 `bootstrap.NewGRPCHealthServer` 已删除，不留转发——admin 与 cli 模板实测零消费）——启动后立即探一次并按间隔同步，判据与 HTTP `/readyz` 同源（`StatusDown` → `NOT_SERVING`，否则 `SERVING`）。`Serve` 返回即停止轮询，不泄漏 goroutine。

### 一行装配

```go
appkit.WithHealth(h)                              // /healthz + /readyz + gRPC 联动
appkit.WithHealth(h, appkit.WithProbePaths("/livez", "/readyz"),
	appkit.WithHealthPollInterval(2*time.Second))
```

同样的三个值可以不写代码、只在 YAML 里表态——它们是契约 `app` 段的字段：

```yaml
app:
  probe_live_path: /livez          # 默认 /healthz
  probe_ready_path: /readyz        # 默认 /readyz；与上一行相同即装配期报错
  health_poll_interval: 2s         # 默认 2s；Duration 字段，显式 0s 按非法值拒绝
```

env 同一条链也通，前缀按《Bald 配置系统》的口径取 `<APP_NAME>_`：应用名为 `demo-api` 时写 `DEMO_API_APP_PROBE_LIVE_PATH=/livez`、`DEMO_API_APP_PROBE_READY_PATH=/readyz`（两条一起注入是常态，键折叠按分支各自折回规范名，见 §7.43）。次序仍是契约先应用、代码显式 Option 覆盖：`WithProbePaths` 只在传了非空路径时算表态，`WithHealthPollInterval` 只在传了正数时算表态。

三个字段都**只在代码声明了 `WithHealth` 时生效**——健康源是注入对象，契约构造不出它。配了字段却没声明 `WithHealth` 会在装配期 fail-fast（不静默丢掉），`--plan` 预检给出同一条报错；路径相同、路径不以 `/` 开头、间隔非正三种非法值同样提前到装配期报错，而不是留到 server 构造期 panic。

不声明 `WithHealth` 则框架**不挂任何探针**。K8s 下这会让 `livenessProbe` 拿到 404 并反复重启——部署清单必须要么使用 `WithHealth`，要么由业务自挂 handler。

## 附录：FAQ

**为什么 readiness 不返回 503 时也带明细？** 排障需要：`checks` 里每个
检查器的状态与失败消息一眼可见，不用进容器看日志。探针端点对外暴露依赖
拓扑是可接受的（K8s NetworkPolicy 通常已限制探针来源）。

**`PingFunc` 什么时候不够用？** 需要产出 `Unknown`、或需要附带 Details
（如连接池水位）时，实现自定义 `Checker` 返回完整 `Result`。

**HTTP 检查器为什么 3xx 也算健康？** 探测目标通常是内部服务域名，重定向
（如 trailing slash）在健康语境下不是故障信号；4xx/5xx 才是——与负载均
衡器的健康判定惯例一致。
