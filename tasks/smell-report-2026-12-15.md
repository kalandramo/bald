# bald 架构坏味道评审

**范围：** 全仓；重点核对根 module 的包依赖、`internal/appkit`、中间件组合、CLI codegen 与多 module 边界。
**日期：** 2026-12-15
**依据：** `.arch.json`、`AGENTS.md`、设计判据 J1–J9、`bald convention` 的 reuse/judgments/assembly 卡，以及当前源码与 `go list ./...` 包图。

## 总体判断

bald 是带 SPI/适配器与声明式装配的模块化单体，不是普通业务服务。当前包边界由九层架构契约管理，根 module `go list ./...` 覆盖 157 个包；仓库约有 1,219 个 Go 文件（含生成文件、测试及各独立 module）。近期分层收敛已经移除适配器到引擎的反向依赖；历史风险册里 A-5 等候选也有复核关闭记录。`open-items.md` 当前明确写着无开放项。

本轮没有确认 Critical 项。值得优先处理的是统一中间件段重复构造有状态策略；随后是 codegen 中重复模板和重复事实表。CLI manifest 对 AppSpec 的二次读盘存在很窄的快照不一致窗口。建议先处理前三项中的运行期状态问题和模板重复；其余属于代码生成一致性与维护成本优化。以下只把代码证据能支撑的项列为发现，未测量运行性能，因此不声称性能提升。

## 已确认发现

### 1. 统一中间件策略在每个协议链构造时重新实例化

- **类别 / 严重度：** Coupling / 🟡 Warning
- **主要原则：** DRY、Separation of Concerns
- **证据强度 / 信心：** Observed / High
- **位置：** [`unified.go`](../middleware/bundle/standard/unified.go)、[`bundle.go`](../middleware/bundle/bundle.go)、[`bundle.go`](../middleware/bundle/bundle.go)、[`bundle.go`](../middleware/bundle/bundle.go)
- **触发场景：** 应用从同一 Bundle 分别取 Gin、gRPC unary、gRPC stream 链，或重复取同一链。
- **发现：** `unifiedMatcher` 的注释说“启动期一次”，实现却在每个链 getter 内调用。编译规则时会新建 matcher；限流规则在编译时创建新的 token bucket，熔断规则创建新的 breaker。因而每条链有各自的限流额度/熔断状态，重复取链还会重复分配并运行配置校验。
- **影响：** 同一份 `server.unified_middleware` 规则在多个传输面上不是同一个策略状态；如调用方预期统一限流或共享熔断窗口，实际会被拆成多份。该结论由构造路径直接可见，实际流量影响取决于调用方装配了哪些链。
- **最小收敛：** Bundle 在配置固定后只编译一次 matcher 和策略实例，三座协议桥复用编译结果；错误仍在链装配前 fail-fast。若配置允许在构造后被外部修改，先定义冻结/快照边界，避免缓存改变现有语义。
- **验证：** 为限流与熔断规则分别构建三种链，证明其引用同一策略状态；保留 HTTP/unary/stream 桥接、链序和 stream 限制语义。

### 2. 单角色与多角色模板重复生成同一组服务面接线

- **类别 / 严重度：** Code / 🔵 Suggestion
- **主要原则：** DRY、KISS
- **证据强度 / 信心：** Observed / High
- **位置：** [`appspec_tmpl_app.go`](../cli/internal/codegen/appspec_tmpl_app.go)、同文件多角色分支 [`appspec_tmpl_app.go`](../cli/internal/codegen/appspec_tmpl_app.go)
- **触发场景：** 新增或调整 gRPC、HTTP、gateway、cron、asynq、MCP、SSE、WebSocket、Kafka、RabbitMQ 或 health 接线。
- **发现：** 单角色分支和每个角色 case 分别写出同形条件与 Provider/Option 调用。角色拓扑需要保留，但接线形式、依赖注入参数、注释有两套维护点。新增或改一面时容易只更新其中一路，测试虽能兜住一部分，作者仍要理解两份模板。
- **最小收敛：** 抽一个 named template partial 表达服务面接线，由单角色分支和角色 case 分别传入对应的面标志与 role 数据；公共的 broker 接线继续只生成一次。
- **可量化收益：** 模板重复约 50–70 行（估算，按重叠区块计）；生成产物不应因此变化。
- **验证：** 单角色/多角色渲染用例、全部 server-face 标记检查、示例树 `gen app --check` 零差异。

### 3. Server 面名称分散在实现白名单与模板标记表

- **类别 / 严重度：** Code / 🔵 Suggestion
- **主要原则：** DRY
- **证据强度 / 信心：** Observed / High
- **位置：** [`appspec_contract.go`](../cli/internal/codegen/appspec_contract.go)、[`appspec_contract_transport_test.go`](../cli/internal/codegen/appspec_contract_transport_test.go)
- **触发场景：** 增加或移除已接线的 server 面。
- **发现：** `implementedServerFaces` 维护可生成的 10 个面，`serverFaceMarkers` 又维护同批面到模板标记的映射。双向判据能抓到两表漂移，但日常改动仍需维护两组键。模板标记是独立的验证目标，因此不应删掉渲染检查；重复的是这组键集合。
- **最小收敛：** 定义一个 `serverFaceSpec{name, marker}` 清单，由它派生实现白名单并驱动 marker 核验；继续从 proto 描述符和 transport 目录独立核验字段/实现存在性，避免同一份清单自证。
- **验证：** 保留现有“白名单面必须可投影、必须出现在渲染结果”的正反向检查，并用缺少条目/错误标记的变异证明判据仍会失败。

### 4. CLI 生成清单会再次读取 AppSpec 文件

- **类别 / 严重度：** Architecture / 🔵 Suggestion
- **主要原则：** Separation of Concerns、Fail Fast
- **证据强度 / 信心：** Observed / Medium
- **位置：** [`app.go`](../cli/internal/codegen/app.go) 与 [`app.go`](../cli/internal/codegen/app.go)、[`manifest.go`](../cli/internal/codegen/manifest.go)、[`gen_domain.go`](../cli/internal/codegen/gen_domain.go) 与 [`gen_domain.go`](../cli/internal/codegen/gen_domain.go)
- **触发场景：** AppSpec 在一次生成命令执行期间被编辑器、watcher 或并发进程改写。
- **发现：** app/domain pipeline 先读取并解析 `raw` 生成树，再将路径交给 `buildManifest`，后者重新读取文件并用新字节计算 Spec hash。两次读取之间若文件变化，生成物按旧声明、manifest 摘要按新声明，`--check` 可能稳定报漂移，或记录了错误的生成输入。
- **影响：** 少一次小文件 I/O；更关键的是清单和产物绑定到同一输入快照。并发改写不是常规路径，因此严重度低。
- **最小收敛：** `buildManifest` 接收 pipeline 已读取的 `raw []byte` 或预计算 hash，两条路径都复用同一快照。
- **验证：** 针对 manifest 输入快照补一个聚焦用例；现有 app/domain 清单和 `--check` 用例保持通过。

### 5. gRPC 熔断 API 使用 Gin 的配置与包装类型

- **类别 / 严重度：** Coupling / 🔵 Suggestion
- **主要原则：** DIP、Separation of Concerns
- **证据强度 / 信心：** Observed / High
- **位置：** [`circuitbreaker.go`](../middleware/bundle/standard/circuitbreaker.go)、[`circuitbreaker.go`](../middleware/bundle/standard/circuitbreaker.go)、[`bundle.go`](../middleware/bundle/bundle.go)、[`bundle.go`](../middleware/bundle/bundle.go)
- **触发场景：** 维护 gRPC-only 熔断构造、或调整 HTTP 的拒绝状态码语义。
- **发现：** `GRPCCircuitBreakerFromMiddleware` 和 `grpcBreaker` 返回 `*ginmw.CircuitBreaker`，共享工厂也构造 Gin 配置类型；gRPC 链随后从 Gin wrapper 取出 breaker 和 HTTP status，再把状态码逆映射成通用错误码。Gin 的 HTTP 状态语义因此进入 gRPC 装配路径。
- **最小收敛：** 将底层 breaker/config 构造移至协议无关的 middleware 类型；HTTP status code 留在 HTTP adapter。为现有公开构造函数保留别名或委托包装，遵守 J1 的 API 保留纪律。
- **影响边界：** 可减少 gRPC 对 Gin 包的构造知识；不改变双协议共用熔断状态、HTTP 状态映射和 gRPC 固定 UNAVAILABLE 的语义。
- **验证：** API 类型依赖检查、HTTP status 映射用例、gRPC-only 构造用例及旧公开入口兼容用例。

## 候选：先权衡，不按确定缺陷统计

1. `segment/segment.go` 的段族默认 phase 与 `internal/appkit/provider.go:157` 的引擎 phase 校验重复表达部分映射；`plan_hash.go:111` 还需将内部构造时机映射到公开计划阶段。引擎必须校验第三方 Provider，segment 构造器则提供缺省，职责并不相同。共享元数据可能降低漂移，但会把运行阶段概念带进公共契约，收益有限。先考虑加对账判据，不建议为省几行扩大 API。
2. `internal/appkit/bootstrap.go:352-425` 按 database/cache/storage/workflow/broker 特判产品键形状，新增资源域时需要引擎知道其名称。可考虑将键策略声明到 Provider/段族，但目前这可能增加抽象层，只有资源域继续增长或确有扩展痛点时才值得实施。

## 排除项与架构边界

- `app` 与 `assembly` 的薄转发服务不同作者入口；门面重复不构成两份业务规则。
- `cli` 零 `replace` 是独立发布 module 的目的，不建议为短期本地开发便利改掉。
- 计划排序“执行两遍”经风险册后续复核已排除：Provider 子集排序与全量节点排序职责不同；统一排序实现仍是 `orderNodes`。
- `internal/appkit`、`provider.go`、`appspec_validate.go` 的行数本身不是发现；各自集中于装配、Provider 归一或 schema 校验，未据长度判定 God Object。生成的 protobuf 文件也未计入架构债。
- `.arch.json` 是边界判据；本轮包图没有发现应靠放宽层规则解决的问题。`api/imports_guard_test.go` 已限制词汇包不能反向依赖引擎或适配器实现。

## 优化路线

1. **优先：** 统一中间件策略实例化一次并由协议桥共享；先钉住现有状态和链序语义。
2. **低风险维护收敛：** 合并 server-face 模板片段和名称/marker 清单，要求渲染产物零变化。
3. **生成一致性：** manifest 使用解析阶段的 AppSpec 快照。
4. **较大边界调整：** 拆出协议无关熔断器底层；保留兼容公开 API，按版本窗口逐步迁移。
5. **暂缓：** phase 元数据和资源产物键策略两项先积累变更/扩展证据，避免为了架构整齐增加新层。

## 修复状态与验证

- 已修复 1：Bundle 缓存一次统一 matcher；注入配置时克隆快照，Gin、unary、stream 与并发重复取链共享限流/熔断实例。
- 统一熔断状态另有回归断言：Gin 连续 5xx 打开 breaker 后，首次构造的 gRPC unary/stream 链和重复构造的 Gin 链均须拒绝；race 模式重复 20 次通过。
- 已修复 2：单角色和多角色生成模板共用 `serverFaceOptions` named template；模板等价夹具覆盖多种面组合，字节一致。
- 已修复 3：`serverFaceSpec{name, marker}` 成为唯一 server 面名称/标记清单；保留传输目录、proto 字段和渲染产物检查。跨 module docscheck AST 解析器同步改为读取 `name` 字段。
- 已修复 4：app/domain manifest 直接 hash 解析流程已读取的 AppSpec 字节。
- 已修复 5：gRPC 熔断构造改用协议无关的 `circuitbreaker.CircuitBreaker` 和 Sentinel 配置；既有公开 Gin 包装入口保持。
- 验证通过：`task lint`、`task race`、`GOTOOLCHAIN=go1.27.5 task vuln`、`task acceptance`、`task api-diff`、`go test ./internal/docscheck/`、`task example-bald-vet`、`task consumer-verify`、`task consumer-runtime-verify`；生成树检查为 `clean: 25 files in sync with spec`。
- 完成审计补充后再次验证：受影响 middleware/circuitbreaker 包 race 检查、CLI codegen 全包测试、docscheck、`task lint`、`task api-diff` 与 `task acceptance` 均通过。
- 漏洞扫描使用 Go 1.27.5，因为主机默认 Go 1.27.4 的标准库存在已修复安全公告；扫描对所有 module 均报告代码可达漏洞为 0，列出的若干依赖公告不在可达调用路径。
- 未运行性能基准，不声称性能改善。候选项 1、2 仍属职责不同的表达/边界验证，未作为缺陷修改。
