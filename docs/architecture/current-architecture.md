# bald 当前架构（现状视图）

> 读者：需要在 bald 上做改动的人（框架接手者、消费方服务作者）。
> 范围：**当前状态**，不含目标态，也不含演进史。历史叙述见[分层前全文快照](../历史/迁移/当前架构-分层前全文快照.md)。
> 核对方式：文中 `路径:行号` 由 `docs/architecture/tools/check_cites.py` 抽出后逐条回读源文件，闸门是 `task check-cites`；`.dot` 与 `.dsl` 均已真实渲染/解析校验。
> 最近核对：2026-12-06。数量口径全部实跑：`find . -name go.mod` = 5、`scripts/list-modules.sh` = 4、根模块 `go list ./...` = **157**、`find . -type d -name contract` = **37**。

配套文件：
- `bald-c4.dsl` — C4 结构源（landscape / 服务视角 / 模块视角），供 Structurizr/DSL 预览打开
- `module-deps.dot` — 模块依赖分层图（含跨层回边高亮），供 DOT 预览打开
- `flows.dot` + `flows.md` — 调用/消息/生命周期流
- `risk-review.md` — 风险登记册

---

## 1. 一句话架构

bald 是一个 **SPI + 适配器 + 声明式装配** 的 Go 框架：契约层只定义接口（`transport.Server`、`broker.Broker`、`cache.Cache`、`registry.Registrar`/`Discovery`…），每种协议/后端各占一个**包**实现契约；`bconf` 用 protobuf 把「服务该怎么装配」固化成强类型配置，`bootstrap` 做分层合并，`internal/appkit` 的 **v2 Provider** 把声明解析成执行计划（Plan）再逐个构建（Build），最终由 `appkit.Run` 统一启动与停机。

仓库有 **5 个 `go.mod`**（`find . -name go.mod`，含 `_example/bald` 样例），派生出 **4 个发布/验证单元**（`scripts/list-modules.sh`，排除 `_example*`）：`.` / `bconf` / `cli` / `cobramcp`。库面全部住在根模块——`go get github.com/kalandramo/bald@vX.Y.Z` 一条 require 即可导入 appkit/store/authn/transport/contrib 全部能力包。

跨 module 的 require 边五条（`go mod edit -json` 实测）：根 → `bconf`（`v0.34.0`）、`cli` → `bconf`（`v0.33.1`）、`cli` → `cobramcp`（`v0.5.0`）、`cli` → 根（`v0.57.0`，indirect）、`cobramcp` → 根（`v0.63.0`）。本地 `replace` 共 4 条：根 1、`cobramcp` 2、`bconf` 1 条自指——**`cli` 是 0 条**，它只能按 tag 消费，这是它区别于仓库根的唯一理由（风险评审 §3.4）。

库包之间的边界不靠 module 划分，由仓根 `.arch.json` 九层契约 + `internal/archgate` 原生门禁守住。仓内无 `go.work`：CI 与 Taskfile 共用同一条模块派生（`scripts/list-modules.sh`，内部是 `find`）。本机联合开发可以临时建 `go.work`，但它已进 `.gitignore`，且 Taskfile 顶层与 CI 都把 `GOWORK` 置 `off`：`verify-modules` 开头有一条 `[ "$(go env GOWORK)" = "off" ]` 自检，一旦 workspace 生效就地让任务失败，避免逐模块判据从「发布形态」静默退化成「本机形态」。

## 2. 分层与模块清单

| 层 | 模块 | 角色 | 证据 |
|---|---|---|---|
| 库模块 | `github.com/kalandramo/bald`（根） | **单一库面**：appkit、store、audit、authn、authz、middleware、contextx、id、crudbridge、validation、testkit、metricshttp 连同 transport/cache/registry/contrib 全部住在这里；独立子模块只剩 bconf/cli/cobramcp | `go.mod:1` |
| 本仓工具包 | `internal/{docscheck,archgate}`（根模块内） | 文档与架构制品的机器闸门 + 分层方向门禁。现值：**157 个包**、311 条 require 行（`go mod edit -json`，含 indirect）、1 条本地 `replace` | `go list ./...`、`go.mod:322` |
| 配置契约 | `bconf` | protobuf 生成的强类型配置契约（`bootstrapv1.BootstrapConfig`、`appspec/v1`） | `bconf/proto/`、`bconf/gen/`、Taskfile `proto-contract`（`Taskfile.yml:63-67`） |
| 配置源 | `bconfig` | 配置「从哪里读」：Reader/Watcher/Decoder + 10 个源包（`bconfig/{file,fs,env,http,etcd,consul,nacos,kubernetes,vault,apollo}`） | `bconfig/bconfig.go:3-16` |
| 装配桥 | `bootstrap` | 分层合并内核 + `logger` 段映射 + 远程配置驱动；契约 `config` 段源工厂住在 `bconfig/<x>/contract`，`server` 段工厂住在各 transport 的 `contract`——内核零实现包依赖 | `bootstrap/config/config.go:1-17`、`bootstrap/log.go`、`bconfig/etcd/contract/etcd.go`、`transport/http/contract/contract.go:55` |
| 词汇层 | `api`（+ `segment`/`mech`） | 声明词汇单一事实源：`Option`/`Decl`/`Provider`（Build 产 `Products`）/`ApplyScope`/`Node`/`Plan` 数据/`Key[T]`/`Domain`——适配器只依赖本层（families→engine 反向边为 0） | `api/decl.go:41`、`api/provider.go`、`api/imports_guard_test.go` |
| 组合层 | `internal/appkit`（引擎根包）+ `internal/appkit/{std,backends,appcli}` | 引擎：`Run`/`stopAll`/计划编译/热更编排；backends：内置 server 面装配（捆绑 transport contract 工厂，引擎不 import）；std：`Standard()` 默认打包；appcli：CLI 宿主 | `internal/appkit/appkit.go:210-565`、`internal/appkit/backends/server.go`、`internal/appkit/std/std.go` |
| 横切层 | `middleware`（统一契约 + 三桥 + `{bundle,gin,grpc}`） | 统一 `Handler`/`Middleware` 契约经三桥（GinHandler/Unary/StreamServerInterceptor）服务双协议，内置件一份实现（含 Observability）；gin/grpc 子包委托统一件，`bundle.Gin()`/`GRPCInterceptors()` 为 deprecated 兼容门面（方案 S） | `middleware/handler.go:13-16`、`middleware/bundle/bundle.go` |
| SPI | `transport` `broker` `cache` `metrics` `registry` `ratelimit` `circuitbreaker` `retry` `encoding` `log` `health` `berrors` | 只有接口与少量通用工具 | `transport/server.go:14-22`、`broker/broker.go:9-33`、`cache/cache.go:28-69`、`registry/registry.go:62-75` |
| 适配器 | `transport/*`(14) `broker/*`(2) `cache/*`(3) `registry/*`(4) `log/*`(5) `metrics/*`(2) `encoding/*`(3) `ratelimit/*`(2) `circuitbreaker/*`(1) `oss/s3`(1) `workflow/argo`(1) | 每个后端一个**包**，全部同属根模块；`cobramcp` 是唯一仍是独立 module 的适配器。存在但仓内无人调用的面见 §6 | `ls transport`、`scripts/list-modules.sh` |
| 接入子包 | `*/contract`（实测 **37** 个，判据 `find . -type d -name contract`） | 把适配器注册成 v2 Provider（词汇在 `api`）——**这是适配器与装配层唯一的接缝** | `api/imports_guard_test.go`、`bconfig/etcd/contract/etcd.go` |
| 扩展 | `contrib/*`（9 个包，全属根模块） | store-gorm/mongo、audit-*、authn-jwt、authz-casbin、config-nacos、observability-otlp、validation-protovalidate；`contrib/database` 只是目录（无 `.go` 也无 `go.mod`） | `contrib/store-gorm/conn.go` |
| 代码生成 + 发布工具 | `github.com/kalandramo/bald/cli`（`cli/cmd/bald` + `cli/internal/{codegen,release}`） | `gen` 的 `app` / `domain` / `proto` / `store` 子命令从 `appspec.json` 产出 owned/seeded 文件树；`release plan/sync/changelog/tag` 驱动 4 单元的 tag 发布。该 module 的 `go.mod` **零 `replace`**、按 tag 消费 `bconf`——这是它区别于仓库根的唯一目的（风险评审 §3.4） | `cli/go.mod`、`cli/internal/codegen/appspec_tmpl_*.go` |
| 样例 | `_example/bald` | 生成树的真实消费方 | `_example/bald/internal/bootstrap/assemble.gen.go:1-7,42-47` |

`transport/` 与 `transport/grpc` 的区别是理解本仓库的钥匙：前者是 **接口**（`Server`：`Start(ctx)/Stop(ctx)/Endpoint()`），后者是 **一个实现**。`transport/gateway` 是复合体——它内嵌 `*httpserver.HTTPServer` 再加 grpc→REST 反向代理（`transport/gateway/gateway_server.go:25`），`transport/mcp` 则直接包装 `mark3labs/mcp-go`，但同样实现了 `Start/Stop/Endpoint`（`transport/mcp/server.go:106,186,233`）。

<details>
<summary>完整 module 清单（4 个发布单元，与 <code>scripts/list-modules.sh</code> 同源）</summary>

下面这块是**机器校验的**：`internal/docscheck` 的 `TestModuleListMatchesDerivation`
把它逐行与 `scripts/list-modules.sh` 的派生结果比对（同一条谓词：仓库内含 `go.mod`
的目录，排除 `.git/` 与 `_example*`）。新增 module 没同步这里，`go test ./...` 就响。
根模块写作 `.`。

```module-list
.
bconf
cli
cobramcp
```

</details>

**分层门禁的覆盖范围**：仓库的九层契约与三条 forbid 以 `.arch.json` 为唯一真相源，由 `internal/archgate` 在 `go test ./internal/archgate/` 中判定。包图只在根模块执行 `go list ./...`，**不含任何子 module**——`bconf`/`cli`/`cobramcp` 与样例 `_example/bald` 已在 `.arch.json` 的 `meta.excluded_modules` 中显式标外（`TestSubmoduleScopeExplicit` 逐项核对磁盘上的 `go.mod` 目录，新增 module 未登记即红）。子模块的边界由各自的发布形态门禁（`task verify-published`）与测试覆盖。

**`tooling` 层豁免**：`internal/*` 与 `tools/*` 归 tooling 层，其 `allow` 放行全部层、`forbid.from` 不含 tooling——这是**显式豁免而非漏洞**：`internal/archgate`、`internal/docscheck` 均为 test-only 包（仅 `_test` 文件，不进入生产构建图），`tools/coverage-merge` 是独立 main；它们必须认识各层才能完成解析与校验。该豁免不允许生产包（kernel/engine/kit/families/leaf）绕过分层——把违规代码移进 `internal/` 不改变其生产归属，仍由 allow 矩阵与三条 forbid 判定。整体豁免钩子 `ignore` 未启用，若填入须逐条登记于本文档并由 `TestIgnoreHookRequiresDocumentation` 校验。`globMatch` 尾部 `*` 走段边界（`contrib*` 命中 `contrib` 与 `contrib/…`，不命中 `contribfoo`）——这是**本仓定义的权威语义**，写在 `.arch.json` 的 `meta.glob_match` 并由 `TestGlobMatchSegmentBoundary` 钉死；任何外部实现须对齐它，反过来的同步不再是本仓的挂账项（`CHECK-ARCH-SYNC` 已于 2026-12-12 关闭，理由见 `open-items.md` 的关闭留痕）。

## 3. 装配主干（配置 → 计划 → 运行）

```
appspec.json / bconf 契约
   └─ cli/internal/codegen  ──生成──▶  internal/bootstrap/assemble.gen.go   (owned)
                                        │  声明 api.Option / Domain / VariantImpl
                                        ▼
              bconf (强类型 BootstrapConfig)  +  bconfig (远程配置源)
                                        ▼
              bootstrap/config  分层合并：flag > env > file > contract source > remote bridge
                                        ▼
              internal/appkit  v2 Provider
                   Plan(ctx, PlanScope)   → []Node（Kahn 拓扑序 + 段覆盖闸门）
                   Build(ctx, ApplyScope, Node) → (any, Cleanup, error)
                                        ▼
              appkit.Run  → errgroup 并发 Start 所有 transport.Server
                          → waitForEndpoints（`:0` 解析）→ register 到发现服务
                          → signal → deregister → stopAll（五阶段，逐阶段超时）
```

关键接缝：
- 协议服务器段工厂 `Provider(opts ...Option) func(ctx, *bootstrapv1.Server) (transport.Server, func(), error)`：`transport/http/contract`（`transport/http/contract/contract.go:55`，配 `WithHandler`）与 `transport/grpc/contract`（`transport/grpc/contract/contract.go:91`，配 `WithRegister`/`WithUnaryFunc`/`WithHealth`）。bootstrap 零 transport import 由 `.arch.json` forbid `kernel ↛ transport/{http,grpc}*` 锁死，触发能力由 `internal/archgate` 变异测试判红钉住。
- `api.Provider` 接口（`internal/appkit/provider.go:1-24`）：`Option` + `Segments()` + `Plan()` + `Build()`。**只有 v2 一套**，无 v1 兼容面。
- 变体（Q7）：`AppSpec.Variant.when` 用 `go/build/constraint` 表达式，命中后 effects 并入真实装配；`variantImpls`/`WithVariantImpl` 与声明在 plan 期对账（I12）。
- 自定义接线（Q9）：`customOptions(role)` / `customVariantOpts(name)` / `customSubcommands()` 三个 seeded 钩子承载声明表达不了的接线，`assemble.gen.go` 把 `customOptions` 放最后 → last-wins。

## 4. 拓扑事实：`pkg` 包树是「枢纽」（单向扇入，无环）

**这是本架构最需要理解的一点。** 装配层与能力包住在根模块的 `pkg/` 包树里：`pkg` 不认识任何适配器包，适配器只经各自的 `*/contract` 单向 import `internal/appkit`——这条**方向**就是「枢纽」的全部内容。

```
pkg 包树侧（根模块内 import）
  bconf / berrors / bootstrap / health / log / ratelimit(+tokenbucket) /
  registry / transport / transport{/,/grpc,/http,/web}
  internal/appkit/provider.go          ──▶ bootstrap 契约 + bconf/gen
  middleware/bundle           ──▶ transport{,grpc,http,web}（经 std 装配）

适配器侧（单向指回 pkg，pkg 不认识它们；全部同属根模块）
  transport/gateway/contract/provider.go  import github.com/kalandramo/bald/internal/appkit
  registry/etcd/contract/provider.go      import github.com/kalandramo/bald/internal/appkit
```

import 装配词汇层 `api` 的接缝消费者（可复跑判据：`find . -type d -name contract | wc -l` = **37**）：`transport/*`(11，含 `client/contract` 这个出站面)、`broker/*`(2)、`cache/{local,redis}`(2)、`registry/{etcd,nacos}`(2)、`metrics/{otel,prometheus}`(2)、`log/{aliyun,loki,tencent}`(3)、`oss/s3`、`workflow/argo`、`contrib/*`(4)。families→engine 反向边为 **0**（`go list` 包图判据，`.arch.json` allow 矩阵执法）：contract 包只见 api；引擎消费者只剩同层组合包（`internal/appkit/{std,backends,appcli}`）与生成物（`_example/bald/internal/bootstrap`、`cli` 模板发射的接线）。

`transport/{sse,asynq,gateway,cron,websocket,mcp,kafka,rabbitmq,http,grpc}` 十面各有 `contract` 包把 `appkit` 带进来。`transport`（根 SPI 包）与 `transport/{web,subscribe}` 不需要 `pkg`——它们只依赖 `transport`/`encoding`/`broker`/`berrors`/`log` 这些叶子契约包。

扇入的代价：

- `pkg` 的 API 变更对**仓内** 28 个 `contract` 包编译期就炸（同一个 module，`go build ./...` 直接判红）；对**仓外**按 tag 消费的消费者仍是只在打 tag 时暴露，发版顺序是人工约束。
- `cmd/bald` 与 `internal/{codegen,release}` 只有本仓工具在用，它们改动不再产出适配器必须追的 tag。

严重度评估见 `risk-review.md` §3.1。

## 5. SPI 契约清单

| SPI | 位置 | 方法 | 实现数 |
|---|---|---|---|
| `transport.Server` | `transport/server.go:14-22` | `Start(ctx)` `Stop(ctx)` `Endpoint()` | 10 个 server 面：`transport/{http,grpc,sse,cron,asynq,mcp,gateway,websocket,kafka,rabbitmq}`（与 Gate2 白名单同源；`mcp` 同样实现 `transport/mcp/server.go:106,186,233`，`transport/{web,client,subscribe}` 不是 server 包） |
| `transport.Endpoint` 解析 | `transport/endpoint.go:26` `Extract` | 支持 `:0` 动态端口 | 由 `appkit.waitForEndpoints` 消费（`appkit.go:432-441`） |
| `broker.Broker` | `broker/broker.go:9-33` | `Name/Options/Address/Init/Connect/Disconnect/Publish/Subscribe` + 泛型 `Subscribe[T]`(:36) | kafka/rabbitmq（`broker/redis` 不在仓内） |
| `cache.Cache` | `cache/cache.go:28-69` | `Get/Set/SetNX/GetMulti/Delete…` | local/redis（loadable 是**读穿组合器**，不是后端） |
| `registry.Registrar` + `registry.Discovery` | `registry/registry.go:62`、`:70` | `Registrar`: `Register`/`Deregister`；`Discovery`: `GetService`/`Watch`（返回 `Watcher`，:78）。根包**没有一个叫 `Registry` 的类型**（后端实现侧有：`registry/{etcd,consul,nacos,kubernetes}` 各自的 `Registry` 结构体）——两面分开，注册端不必实现发现 | etcd/nacos（`registry/inmemory` 是测试替身、`registry/cache` 是给 `Discovery` 套的读缓存） |
| `bconfig.Reader/Watcher/Decoder` | `bconfig/bconfig.go:3-16` | 配置源抽象 | 10 个源包（逐名见 §2 `bconfig` 行） |
| `metrics.Metrics` | `metrics/metrics.go:15-19` | `Counter`/`Histogram` | otel/prometheus |
| `encoding.Codec` | `encoding/` + 3 个格式包（json/proto/yaml） | 编解码注册表，`broker.Marshal` 缺 codec 时 fail-fast（`broker/encoding.go:34`） | 3 |
| `api.Provider` (v2) | `internal/appkit/provider.go:1-24` | `Option`+`Segments`+`Plan`+`Build` | `std` + 28 个 `*/contract` 包 + 业务自定义 |

## 6. 未接线面（reference-only：存在但仓内无人调用）

置信度 **high**。口径：**这些按 reference-only 保留**——不删除、不降级为示例、不假装已接线；文档与 README 明确标未接线，改动它们时以「仓外消费方可能存在」为前提。接了线的项从本清单移出。

判据可复现（属主包之外的每个包都算一次 importer）：

```bash
find . -name '*.go' ! -name '*_test.go' -not -path './.git/*' -not -path './<pkg>/*' \
  | xargs grep -l 'kalandramo/bald/<pkg>' | grep -v '^./<pkg>/'
```

- `workflow/argo`、`oss/s3` —— 有 `*/contract` Provider，仓内零消费者、零示例。
- 三个 broker 型 transport 后端（`transport/{kafka,rabbitmq}`）**仍是「仓内零消费者」**：装配面（服务器面的 `contract` 工厂）齐全，业务侧「一行 `AppProvider` + 一段 YAML」就能起这台服务器，剩下的只是本仓没有这样的业务进程。`transport/{mcp,websocket}` 同在此列。（`graphql`/`tcp`/`http3`/`webrtc`/`redis` 这五个面已随 2026-11 精简整体下线，契约段字段在 v0.69.0 一并从 proto 删除。）**生成接线也已通**：`server.kafka`/`server.rabbitmq`/`server.sse`/`server.websocket` 四面在 AppSpec 各有开关（`bconf/proto/bald/appspec/v1/appspec.proto:248`），`bald gen app` 直接发射对应 `AppProvider()` 并按角色投影该段（kafka/rabbitmq 因需要真 broker 不起在离线示例里，接线由 codegen fixture 判据覆盖）。
- 中间件依赖未注入即整层省略：`bundle.New()` 不给 `Authn` 时链中静默无认证层（风险 §6.1）。现已要求显式表态——`bundle.Public()` 声明有意公开，否则 `Bundle.Verify()` 报错、出链时告警（`middleware/bundle/bundle.go` 的 `Verify`）；生成脚手架默认写出 `bundle.Public()` 并留 TODO。
- 中间件链上仍未接线的只有 **stream 面的形状**：`GRPCStreamInterceptors()` 出的链是 `Error → RateLimit`——超时按口径不默认挂（unary 的 `default_timeout_ms` 套在流上会静默变成「流的最大存活时长」），认证/授权/审计只有 unary 形态。`server.grpc.middleware` 的 `recovery`/`logging`/`tracing`/`validate` 四段是空 message，`FromGRPCMiddleware` **不翻译**它们（写了不改变任何行为，别当配置面）。契约侧也没有 `authn` 段：认证姿态是业务代码里的一行显式声明（`bundle.Public()` 或 `bundle.Authn(...)`），见 §6.1 与《Bald 中间件设计》。

哪些面已经接线、接在哪儿，见 `flows.md`；某一面是怎么接上去的（迁移过程与验收证据），见[分层前全文快照](../历史/迁移/当前架构-分层前全文快照.md)的「已接线的原未接线项」。

## 7. 阅读顺序建议

1. 先读 §1 与 §5 建立「契约 vs 适配器」的直觉；
2. 想加一个新后端 → 读 §2 的 `*/contract` 说明 + `internal/appkit/provider.go`；
3. 想改配置语义 → 读 `bconf/proto` → `bootstrap/config/config.go` → `internal/appkit` 的 Resolve；
4. 想知道请求怎么流 → `flows.md`；
5. 想动 `pkg` 包树的对外 API → 先读 §4 与 `risk-review.md` §3.1。

## 8. 假设与缺口

| 项 | 置信度 | 说明 |
|---|---|---|
| 服务间调用默认走配置地址直连 | high | gateway 用契约 `Grpc.addr` 拨号（`transport/gateway/gateway_server.go:170`，地址由 `transport/gateway/contract/contract.go` 从契约 `server.gateway.backend_grpc_addr` 传入，缺省回退 `server.grpc.addr`）。该地址可写 `discovery:///<服务名>` 并经装配作用域解析（§6），直连仍是默认。外部消费方（bald-admin）实际采用面未在本文核验 |
| 「库面的真实可运行面远小于发布面」（根模块实测 157 个包，发布单元只有 4 个） | high | 见 §1、§6 与 `risk-review.md` §2 |
| Windows 周界 | unknown | `.github/workflows/windows.yml` 每周一/手动 dispatch；该面未验证 |
| 运行时拓扑（进程实际部署形态、副本、网络边界） | unknown | 仓内无 IaC/清单，未做 `deployment-topology-analyzer` |