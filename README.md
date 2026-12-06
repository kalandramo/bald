# bald

[![release](https://img.shields.io/github/v/tag/kalandramo/bald?sort=semver&label=latest%20tag)](https://github.com/kalandramo/bald/releases)
[![license](https://img.shields.io/github/license/kalandramo/bald)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/kalandramo/bald.svg)](https://pkg.go.dev/github.com/kalandramo/bald)

**Bald 是一个面向 Go 服务的声明式装配与生命周期框架。** 你用一份 `appspec.json` 声明服务需要哪些 HTTP / gRPC 面、配置源与基础设施能力，Bald 生成可维护的应用骨架，并在启动前把配置、依赖和装配拓扑检查一遍——配置键拼错、声明的段没人消费、拓扑成环，都在进程跑起来之前报出来。

三条贯穿全仓的设计：

- **计划先于构建**：Provider 先把声明算成可打印、可比较的装配计划（Plan），再构建运行时资源（Build）；副作用只发生在 Build / Start / Reconcile / Cleanup。
- **生成物三态**：owned 由生成器确定性重写、seeded 首次生成后归你、user 生成器不碰；`bald gen … --check` 必须零差异。
- **配置 fail-closed**：未知键、无人消费的顶层段、未显式放行的业务段，启动即失败，不静默退化成零值。

**适合**：要把 HTTP / gRPC / SSE / WebSocket、配置、服务发现、消息、缓存、存储统一装配起来的 Go 服务，尤其是装配拓扑需要被 review、多人协作的服务。
**不适合**：只想要一个最小 HTTP 路由库的项目——直接用 `net/http` 或 Gin 更轻；只想要依赖注入容器的项目，Bald 的装配面比它宽得多。

与常见框架的分工：Gin 是 HTTP 路由与中间件库（Bald 的 web 流水线默认就绑 Gin），Bald 管它之下的装配与生命周期；Kratos 以 proto 为中心组织微服务，Bald 的重心是「声明 → 计划 → 构建」这条链和生成物归属，协议只是能力包之一。

## 第一步：生成并跑起一个服务（约 5 分钟）

这一节不是示意：`scripts/consumer-smoke.sh` 在**空目录**里逐字跑它（CI 的
`consumer` 作业），断言 `go mod tidy` 通过、`go build` 通过、`/healthz` 返回 200、
`SIGTERM` 后退出码 0。命令一旦对不上，`docscheck` 判红。

**1. 装 CLI**（它住在独立 module，零 `replace`，所以 `go install` 装得上）：

```bash
go install github.com/kalandramo/bald/cli/cmd/bald@latest
```

把 `@latest` 换成具体 tag 就钉住生成器行为。只有要改生成器本身、或你的代理还没索引到
新 tag 时才需要源码检出：`git clone https://github.com/kalandramo/bald.git && cd bald/cli && go install ./cmd/bald`。

**2. 在你的服务目录里写一份最小声明** `appspec.json`（只需 `meta` + `bootstrap.server`）：

```json
{
  "meta": {
    "name": "demo-svc",
    "module": "github.com/you/demo-svc",
    "desc": "我的第一个 bald 服务"
  },
  "bootstrap": {
    "server": {
      "http": { "addr": ":8080" },
      "grpc": { "addr": ":9090" }
    }
  }
}
```

**3. 生成、构建、跑起来**：

```bash
go mod init github.com/you/demo-svc
bald gen app --spec appspec.json
go mod tidy
go build -o demo-svc ./cmd/demo-svc
./demo-svc
```

生成器会把根模块 `github.com/kalandramo/bald` 的 require 直接写进 `go.mod`——那不是版本
映射，是**布局锚点**：不锚的话 `go mod tidy` 会命中代理上扁平化前的旧子模块，直接在
`pkg/audit` 上报 ambiguous import。其余依赖仍由 `go mod tidy` 自己推导。库面只有根模块
一条 require（`bconf` 契约 proto 与 `cobramcp` MCP 桥接仍需单独 require），`cli` 是工具
module，不进 `go.mod`。

**4. 验两件事**：

```bash
curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/healthz   # 200

bald gen app --check      # 零写入：生成物与声明不一致就报差异，退出码非 0
```

审计、组件、能力、业务域等更完整的声明见[快速入门](docs/guide/zh-CN/quickstart/README.md)与[用 bald CLI 起步新服务](docs/guide/zh-CN/用%20bald%20CLI%20起步新服务.md)。

## 文档导览

| 层 | 回答什么 | 入口 |
|---|---|---|
| 认知层 | bald 是什么、为什么这样设计 | [Bald 入门简介](docs/guide/zh-CN/introduction/README.md) |
| 设计层 | 设计与决策（为什么长成现在的形状） | [开发手册 docs/devel/zh-CN/](docs/devel/zh-CN/) |
| 使用层 | 怎么用（分页操作手册） | [用户手册 docs/guide/zh-CN/](docs/guide/zh-CN/) |

## 仓库结构

```
bald/                                # 根模块 github.com/kalandramo/bald（v0.57.0 起单一依赖面）
├── app/                            # 公开门面（业务应用）：MustRun + 声明构造器 + Standard
├── assembly/                       # 公开门面（适配器）：Provider / Plan / Node / Products 词汇
├── pkg/appkit/                     # 装配编排（MustServe + 段驱动 Provider + Domain + mech + segment）
│                                   #   与 store/authn/authz/audit/metrics/middleware 等能力包
├── transport/                      # 协议层：Server 契约 + grpc/http/gateway 实现子包 + web 流水线（强绑定 gin）+ mcp
├── registry/                       # 注册/发现契约（inmemory 内置；etcd/nacos 直连 SDK）
├── retry/  ratelimit/  broker/  circuitbreaker/   # 契约 + 多实现
├── bootstrap/                      # 装配期载体与配置装载内核（config/ 子包：层模型装载器；
│                                   #   服务器工厂已迁 transport/{http,grpc}/contract）
├── bconfig/                        # 配置源 provider（apollo/consul/env/etcd/file/…）
├── contrib/                        # 第三方桥接（authn-jwt / store-gorm / authz-casbin / audit-gorm /
│                                   #   audit-stream / observability-otlp / database）
├── bconf/                          # 独立 module（github.com/kalandramo/bald/bconf）：契约 proto 单一真相源
├── cobramcp/                       # 独立 module（github.com/kalandramo/bald/cobramcp）：Cobra → MCP 工具桥接
├── cli/                            # 官方 CLI 独立 module（github.com/kalandramo/bald/cli）：cmd/bald
│                                   #   （gen proto / store / app / domain + release）与 internal/{codegen,release}；
│                                   #   go.mod 零 replace，这是它区别于仓库根的唯一目的（风险评审 §3.4）
├── internal/docscheck/             # 文档与架构制品的机器闸门（不构成对外 API）
└── _example/bald/                  # 最小示例（MustServe + std + 域声明，HTTP/gRPC 双协议）
```

多 module 仓库：在每个 `go.mod` 所在目录内 `go test ./...`。

质量门禁：`task lint` / `task vuln` / `task race` 与 CI 共用同一条模块派生（`scripts/list-modules.sh`），新增 module 不用顺手改清单；每个 module 跑 `golangci-lint`（根 `.golangci.yml`）与 `govulncheck`（只拦代码可达漏洞）。主循环跑 `go test -short`，**非 `-short` 的集成用例由 CI 的 `integration` 作业注入真 etcd/consul/redis/mongo 跑，registry 的 kubernetes 后端另由 `integration-kubernetes` 作业起真 kind 集群跑**（registry / store / 队列三条接缝），并先探活、后逐条断言判据真的 `--- PASS`——服务没起来是作业失败，不是二十几条 Skip。改 `.github/workflows/*.yml` 后先跑 `task ci-workflow-lint`（CI 侧是同内容的 `workflow-lint` 作业）：GitHub 在编译期解析作业文件，一个未登记的键（比如 `services` 下的 `args`）会让整个文件被拒，只留「workflow file issue」和 0 个 job，本地 YAML 解析器看不出任何问题。

**未接线能力（reference-only）**：`workflow/argo` 在仓内没有消费方。它们照常随仓库发布、按 reference-only 保留——不删除，也不在文档里假装已接线。清单与可复现判据见[当前架构 §6](docs/architecture/current-architecture.md)。**2026-11 精简**：一批 reference-only 件已整体下线——`transport/{graphql,http3,tcp,webrtc}`、`encoding/{avro,bson,cbor,flatbuffers,gob,msgpack,thrift,toml,xml}`、`metrics/datadog`、`registry/{consul,kubernetes}`、`circuitbreaker/{vegas,sres}`、`ratelimit/bbr`、`log/{charm,sentry}`、`oss/minio`（S3 兼容面由 `oss/s3` 以自定义 endpoint 覆盖）、`broker/redis`（保留 kafka/rabbitmq，段驱动接线改走 `broker/kafka/contract.AppProvider`）、`contrib/{store-mongo,database/mongodb}`（MongoDB 段与 OSS minio 段等契约字段已 reserved 退役）；`log/charm` 以 `bslog.WithHandler` 注入任意 slog.Handler 的方式覆盖。`retry` 已不在这份清单里：它的退避原语（`retry.ExponentialBackoff` + `EqualJitter`/`FullJitter`）由 `broker/kafka` 的订阅退避与 `registry/etcd` 的重注册退避消费，而 etcd 那条曲线现在也能写进配置——契约段 `registry.etcd.backoff`（`bootstrap.v1.Backoff`：`initial`/`factor`/`step`/`max` + `curve` + `jitter`，缺段即沿用默认），但 `retry.Retrier` 的重试循环仍未接线。

**熔断已接进入口链**：`server.http.middleware.circuit_breaker` / `server.grpc.middleware.circuit_breaker` 写上一段，两面就各挂一层熔断（底层 `circuitbreaker/sentinel`——sentinel-golang 错误比例策略，按实例派生唯一资源名注册进进程级规则表；HTTP 拒绝回 503、gRPC 回 `UNAVAILABLE` + `Reason=CIRCUIT_OPEN`），缺段即不挂这一层。链序固定在授权之后、限流之内、超时之外——由 `pkg/middleware/bundle` 构造，不靠业务遵守文档。gRPC 的 stream 面刻意不挂（一条流的「失败」没有一致答案）。最小写法：

```yaml
server:
  http:
    middleware:
      circuit_breaker:
        error_threshold: 0.5   # 窗内失败率过此值开窗
        min_requests: 20       # 窗内样本不足时不开窗（地板保护）
        open_duration_ms: 5000 # 开窗后的休眠时长，到期转半开放一个探针
        window_ms: 10000       # 失败率统计滑窗时长
  grpc:
    middleware:
      circuit_breaker:         # 字段同上，没有 status_code——gRPC 的拒绝码是协议的一部分
        error_threshold: 0.5
```

上面四个值是底层默认值，写出来只为示意字段；段内任何字段留 0 都读作「用默认」（proto3 分不出「写了 0」和「没写」），只有负值、`error_threshold > 1`、`status_code` 非 5xx 才是配置错误——启动期直接失败，不静默降级。

换算法仍属代码级注入：`bundle.CircuitBreaker` 接受任意 `circuitbreaker.CircuitBreaker` 实现。仓内熔断后端已收敛为 sentinel 一个——`circuitbreaker/hystrix`（自研滑窗）随 2026-11 的后端精简退役，其契约四字段与 sentinel 错误比例策略一一映射，契约段零改动。

**服务发现已接线**：`registry.Discovery` 不再是「只注册不解析」——gRPC 反向代理的后端地址写成 `discovery:///<服务名>` 即由注册中心解析端点（写 `host:port` 仍走直连），段驱动装配会自动取装配好的注册中心，消费方只改一行配置。服务名按后端的真实命名写：内存与 etcd 用注册时的 `Name`，nacos 用 `<名>.grpc`。示例可当场跑：

```bash
cd _example/bald

# 内存注册中心：完整起一个应用，REST 经转码面打到 gRPC 面（无需外部服务）
go test ./internal/bootstrap/ -run TestGatewayBackendViaDiscovery -v

# 真注册中心（opt-in，起容器后可跑；不可达即 Skip，不算失败）
bald compose up etcd        # 镜像/端口/env 与 CI integration 作业同源，不用手抄 docker run
go test ./internal/bootstrap/ -run TestGatewayDiscoveryEtcd -v

bald compose up nacos       # 9848 一起映射（SDK v2 的 naming 走 gRPC，漏了会静默注册不上）
go test ./internal/bootstrap/ -run 'TestGatewayDiscoveryNacos|TestNacosDiscovery' -v

bald compose status         # docker compose ps；down 删除整个 bald-infra 项目
```

`bald compose list` 给出全部可起服务与本地地址（etcd / redis / nacos，逐项对齐 CI integration 作业），
`bald compose config` 打印 compose 定义（`--out` 落盘定制，再 `--file` 指回去），
`--dry-run` 只打印 docker argv——审计与无 docker 环境下的命令装配验证都靠它。

见[当前架构 §6](docs/architecture/current-architecture.md) 与[流程快照 §③](docs/architecture/flows.md)。

## 可运行示例

| 目录 | 定位 |
|---|---|
| [`_example/bald`](_example/bald) | 最小能力示例：HTTP/gRPC 双协议、配置四源、内存↔GORM 切换、web 流水线（绑定/校验/响应） |
| [kalandramo/bald-admin](https://github.com/kalandramo/bald-admin) | 官方参考范例（独立 monorepo）：真实业务端到端验证段驱动装配与域化 |

## 设计文档

- 全部设计篇目索引：[docs/devel/zh-CN/README.md](docs/devel/zh-CN/README.md)
- 收敛后文档层只有三类：**设计文档 41 篇 + 索引**（[docs/devel/zh-CN/](docs/devel/zh-CN/README.md)）、
  **架构制品 7 篇 + 索引**（[docs/architecture/](docs/architecture/README.md)）、
  **使用手册 6 篇 + 索引**（[docs/guide/zh-CN/](docs/guide/zh-CN/README.md)）。2026-11-29 把每子系统
  一篇的操作手册（11 篇 3,287 行）与一次性架构过程稿（6 篇 1,636 行）并回设计文档与蒸馏卡——
  `docs/` 的 markdown 从 74 篇 / 21,412 行收到 **57 篇 / 16,621 行**（连图源与校验工具共 70 个非 jar
  文件 / 18,451 行；两端都按 `find docs -name '*.md' -print0 | xargs -0 wc -l` 现测）。该读哪份的判据：**启动报错里印出的 `see: docs/...` 就是权威出口**，其余先
  `bald convention get <卡id>`；被删原文用 `git log --diff-filter=D -- <路径>` 取回。
- 公开契约速查：[框架契约总览](docs/devel/zh-CN/框架契约总览.md)
- 装配系统的设计与取舍：[Bald 声明式装配设计](docs/devel/zh-CN/Bald%20声明式装配设计.md)
