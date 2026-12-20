# 变更日志

本文件由 `bald release changelog` 从提交历史生成：每个模块一节，版本按发布时间倒序。
条目取自该版本区间内的提交标题（Conventional Commits），不要手工调整顺序。
发布流程见 [多模块发布与变更日志](docs/devel/zh-CN/多模块发布与变更日志.md)。

## 2026-12-20

### bald v0.85.1

- `adea4cdf` fix(config): 保持顶层业务环境变量路径语义
- `18a729b6` fix(appkit): 修复严格契约业务路径环境变量
- `8b2433c0` chore: 发布 CLI v0.27.2

### bconf v0.36.3

- `18a729b6` fix(appkit): 修复严格契约业务路径环境变量

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.85.1` | `bconf` → `v0.36.3` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-18

### cli v0.27.2

- `42bc2265` experiment: parallelize full-repository Go AST parsing with bounded worker pool
- `16621d1a` perf(cli): 优化规范检查性能
- `be09c2ad` docs: 清理并精简框架文档
- `f2f98fda` docs: 对齐当前仓库门禁与发布命令

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.27.2` | `bald` → `v0.83.0`, `bconf` → `v0.36.1`, `cobramcp` → `v0.6.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.85.0

- `fb55cd01` experiment: skip empty config overlay merges
- `970cbd06` experiment: use p2c immutable state snapshots
- `6efe4cd5` experiment: skip p2c steady prune read lock
- `ee15eed5` experiment: fast path single slog backend
- `ad3a64a7` experiment: remove alias fallback candidate slice
- `8b8c6b22` experiment: remove redundant read lock from immutable authz alias snapshots
- `475b7c4d` experiment: decode websocket binary frame header directly without buffer allocation
- `1f263cb2` experiment: replace per-fire keywatch mutex recheck with atomic generation validation
- `7a4533a5` experiment: use cached keywatch path lookup in dispatch hot path
- `51fa263e` experiment: use a small stack buffer for keywatch fire events
- `983f8c38` experiment: add string fast path to cached keywatch reads
- `a0bd447b` experiment: split cached path traversal loop and retain measured 1314.00 ns/op gain
- `446a8d78` experiment: cache keywatch path segments and traverse them directly
- `297903af` fix: 防止空配置回调触发 panic
- `d0b2f73e` fix: 收口资源索引并发边界
- `a0674f65` fix: 补齐嵌套资源前缀索引
- `6b1c4beb` experiment: use maps.Clone for recursive configuration subtree copies
- `7c4f1dc7` experiment: pre-size the remerge top-level map from layer key counts
- `bff39055` experiment: merge configuration layers into one private result tree
- `85b25158` experiment: inline maps.Clone in resource lookup
- `46a4a6f7` experiment: use optimized maps.Clone for resource snapshot copies
- `a876aaa8` experiment: cache resource top-level child index and invalidate it on resource writes
- `216663d8` experiment: avoid temporary resource prefix string during top-level snapshot lookup
- `f9de08a1` experiment: avoid changed-key dispatch slice and repeated watcher scan
- `775a028b` experiment: 消除配置路径查询分配
- `22dfd9ce` chore(release): 准备 cobramcp v0.7.1
- 新增导出声明：bootstrap/config.Store.GetStringParts

### bconf v0.36.2

- `f820c0bf` experiment: use fixed unknown path stack
- `1b8f6b18` experiment: skip empty bconf whitelist map
- `b9595e73` experiment: reuse package-level protojson unmarshal options
- `4209541d` perf(bconf): 优化配置校验热点

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.85.0` | `bconf` → `v0.36.2` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-17

### cobramcp v0.7.1

- `b76b825c` fix(cobramcp): 检查进程内错误写入

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cobramcp` | `v0.7.1` | `bald` → `v0.84.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.84.0

- `2f7e028e` fix: 修复 cobramcp 工具执行与清单问题
- `be09c2ad` docs: 清理并精简框架文档
- `f2f98fda` docs: 对齐当前仓库门禁与发布命令
- `38291314` chore(release): 刷新 CLI v0.27.1 变更记录
- `ac39bf9b` chore(release): 准备 CLI v0.27.1 发布
- 新增导出声明：transport/mcp.Server.RegisterResourceTemplate

### cobramcp v0.7.0

- `2f7e028e` fix: 修复 cobramcp 工具执行与清单问题
- `b64770e6` chore(release): 准备 bald v0.83.0 发布
- `469ef382` chore(release): 准备 bald 0.82.4
- `fbdd3302` chore(release): 发布 bald v0.82.3
- `8171277f` chore(release): 发布 bald v0.82.2
- `309d3aec` chore(release): 发布 bald v0.82.1
- 新增导出声明：cobramcp.ManifestSearchTemplateURI

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.84.0` | `bconf` → `v0.36.1` |
| `cobramcp` | `v0.7.0` | `bald` → `v0.84.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### cli v0.27.1

- `aff7630b` fix(cli): 对齐生成模板所需框架版本
- `7f8e4bde` fix(release): 正确识别兼容别名 API
- `651b7bd4` refactor: 收敛框架依赖与装配边界
- `1f0623ef` chore(deps): 升级 CLI 框架依赖

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.27.1` | `bald` → `v0.83.0`, `bconf` → `v0.36.1`, `cobramcp` → `v0.6.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.83.0

- `f37a6d73` fix(ci): 修复示例装配并移除失效引用门禁
- `70ebdc30` chore(release): 刷新 v0.83.0 变更记录
- `b64770e6` chore(release): 准备 bald v0.83.0 发布
- `7f8e4bde` fix(release): 正确识别兼容别名 API
- `651b7bd4` refactor: 收敛框架依赖与装配边界
- `59fd0b10` fix(mcp): 隔离监听器关闭标记并修复并发停机误报
- `9c63e6a1` docs: 记录消费者运行期验证结果
- `7a50bc40` docs: 同步消费者最新发布单元证据
- `fe37052f` docs: 回填存量消费者升级证据
- `d92ac71b` docs: 记录 v0.82.4 存量消费者验证
- `ccefa04e` docs: 补充 Cron 消费者设计复核
- `23822845` docs: 补充 Asynq 消费者设计复核
- `a4714084` docs: 记录 bald 0.82.4 发布证据
- 新增导出声明：circuitbreaker/sentinel.Config, circuitbreaker/sentinel.Config.Validate, circuitbreaker/sentinel.NewConfigured, middleware/authnviewer.BundleOption, middleware/bundle.WithAuthClaimsEnricher, middleware/bundle/sentinel.Factory, middleware/bundle/sentinel.FromGRPCMiddleware, middleware/bundle/sentinel.FromMiddleware, middleware/bundle/standard.Audit, middleware/bundle/standard.Authn, middleware/bundle/standard.AuthnExternal, middleware/bundle/standard.AuthnWithOptions, middleware/bundle/standard.Authz, middleware/bundle/standard.AuthzExternal, middleware/bundle/standard.Bundle, middleware/bundle/standard.Bundle.Close, middleware/bundle/standard.Bundle.GRPCChain, middleware/bundle/standard.Bundle.GRPCInterceptors, middleware/bundle/standard.Bundle.GRPCStreamInterceptors, middleware/bundle/standard.Bundle.Gin, middleware/bundle/standard.Bundle.Verify, middleware/bundle/standard.CORS, middleware/bundle/standard.CircuitBreaker, middleware/bundle/standard.CircuitBreakerFactory, middleware/bundle/standard.CircuitBreakerSettings, middleware/bundle/standard.CircuitBreakerSettings.Validate, middleware/bundle/standard.CircuitBreakerSettingsFromMiddleware, middleware/bundle/standard.FromGRPCMiddleware, middleware/bundle/standard.FromGRPCMiddlewareWithCircuitBreakerFactory, middleware/bundle/standard.FromMiddleware, middleware/bundle/standard.FromMiddlewareWithCircuitBreakerFactory, middleware/bundle/standard.GRPCCircuitBreaker, middleware/bundle/standard.GRPCCircuitBreakerSettingsFromMiddleware, middleware/bundle/standard.GRPCRateLimit, middleware/bundle/standard.GRPCRateLimitFromMiddleware, middleware/bundle/standard.GRPCTimeout, middleware/bundle/standard.Logging, middleware/bundle/standard.Metrics, middleware/bundle/standard.New, middleware/bundle/standard.NoLogging, middleware/bundle/standard.Option, middleware/bundle/standard.Public, middleware/bundle/standard.RateLimit, middleware/bundle/standard.RateLimitFromMiddleware, middleware/bundle/standard.Raw, middleware/bundle/standard.Recovery, middleware/bundle/standard.RequestID, middleware/bundle/standard.Secure, middleware/bundle/standard.Timeout, middleware/bundle/standard.Tracing, middleware/bundle/standard.WithAuthClaimsEnricher, middleware/bundle/standard.WithCircuitBreakerFactory, middleware/bundle/standard.WithUnifiedMiddleware, middleware/bundle/standard.WithUnifiedValidator

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.83.0` | `bconf` → `v0.36.1` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-16

### bald v0.82.4

- `4883fa0c` fix(asynq): 校验契约配置值域
- `3dc3381c` docs: 更新设计目标发布证据

### bconf v0.36.1

- `4883fa0c` fix(asynq): 校验契约配置值域

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.82.4` | `bconf` → `v0.36.1` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.82.3

- `5fa0a521` fix(asynq): 拒绝无效队列声明
- `186b5696` docs: 记录 Asynq 连接配置核对
- `fe4a0321` docs(asynq): 修正 Redis URI 支持说明
- `c98ace06` docs: 记录 Provider 消费者依赖测量
- `ce7ec252` docs(asynq): 澄清作用域编解码器注册

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.82.3` | `bconf` → `v0.36.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-15

### bald v0.82.2

- `583fd554` fix(asynq): 未注册编解码器构造期报错

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.82.2` | `bconf` → `v0.36.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.82.1

- `62b247de` fix: 让 SSE 契约 TLS 配置生效
- `5f8ee86a` docs: 统一Provider公开扩展范式
- `b4ae1f02` test: 验证仓外Provider扩展生命周期
- `2734ab21` docs: 补充默认传输构造面复核
- `709fec62` docs: 记录 G6 正式发布与消费者验证
- `961b1d22` chore(release): 发布 CLI v0.27.0

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.82.1` | `bconf` → `v0.36.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### cli v0.27.0

- `f1113374` chore(deps): CLI 归位本批正式发布依赖
- `1b03374e` feat(middleware)!: 显式接入可选 viewer 并升级 Go 最低版本 **(breaking)**
- `b8eacb2d` feat: 隔离可选熔断后端依赖
- `1c929cda` chore(deps): cli 归位 bald v0.81.1
- `ef40c68c` chore(deps): cli 归位 bald v0.81.0
- `d6626fb2` chore(deps): 升 golang.org/x/net v0.64.0、工具链 pin 1.27.5——清掉 govulncheck 六条可达漏洞

#### 迁移

- `1b03374e` middleware.Authn 不再默认注入 bald-crud viewer；依赖 viewer context 的消费者需添加 crudbridge/middleware.AuthnWithViewer()。所有发布 module 的最低 Go 版本升至 1.27.5。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.27.0` | `bald` → `v0.82.0`, `bconf` → `v0.36.0`, `cobramcp` → `v0.6.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.82.0

- `97a0a5da` fix(ci): 清理只读候选模块缓存
- `96eb5690` fix(ci): 复用依赖缓存并清理候选版本条目
- `837b171f` ci: 用候选模块包验证同批依赖发布形态
- `47c987ec` fix(middleware): 保留认证入口签名并校准候选消费者验证
- `1b03374e` feat(middleware)!: 显式接入可选 viewer 并升级 Go 最低版本 **(breaking)**
- `b8eacb2d` feat: 隔离可选熔断后端依赖
- `deb117d6` test: 守住通用Gin中间件依赖边界
- `49fad0e8` refactor: 提取Gin通用中间件包
- `2f6c8a16` test: 固化可选集成隔离实验与消费者收益
- `7231272c` docs: 收敛首跑路径并支持候选库消费者验证
- `fb697488` docs: 固化消费者依赖闭包基线
- `56039977` docs(architecture): 明确框架设计目标与跟进清单
- `31634a3a` chore: 账目——外部评审复核（跨协议误拒 / 启动候选提交时点 / 拓扑比较 Kind）
- `8371d530` fix(appkit): 启动拓扑比较纳入节点 Kind，并钉住「值变化不算漂移」的对偶
- `ee174fc9` fix(appkit): 启动被拒绝的那一轮不再先写活契约与身份
- `9d15b534` fix(appkit): 静态链段冻结按「哪一面真有钩子」收窄
- `61982a20` chore: 账目——发布 bald v0.81.1（351161b5）与消费者迁移（03ba96e）
- 移除导出声明 **(breaking)**：middleware/gin.CORSConfig.Validate
- 新增导出声明：crudbridge/middleware.AuthnWithViewer, middleware.AuthnWithContextEnricher, middleware/bundle.AuthnWithOptions, middleware/bundle.Bundle.Close, middleware/bundle.CircuitBreakerBackend, middleware/bundle.CircuitBreakerConfig, middleware/bundle.CircuitBreakerConfig.Validate, middleware/bundle.CircuitBreakerFactory, middleware/bundle.CircuitBreakerFactoryFunc, middleware/bundle.CircuitBreakerFactoryFunc.NewCircuitBreaker, middleware/bundle.WithCircuitBreakerFactory, middleware/bundle/gin.SentinelFactory, middleware/gin/standard.CORS, middleware/gin/standard.CORSConfig, middleware/gin/standard.CORSConfig.Validate, middleware/gin/standard.DefaultCORS, middleware/gin/standard.DefaultMaxBufferBytes, middleware/gin/standard.DefaultTimeoutStatusCode, middleware/gin/standard.InjectBoth, middleware/gin/standard.InjectNone, middleware/gin/standard.InjectTraceIDOnly, middleware/gin/standard.InjectW3CTraceContext, middleware/gin/standard.Observability, middleware/gin/standard.ObservabilityOptions, middleware/gin/standard.Option, middleware/gin/standard.Recovery, middleware/gin/standard.RecoveryConfig, middleware/gin/standard.RequestIDConfig, middleware/gin/standard.RequestIDHeaderKey, middleware/gin/standard.RequestIDMiddleware, middleware/gin/standard.Secure, middleware/gin/standard.Timeout, middleware/gin/standard.TimeoutConfig, middleware/gin/standard.TraceIDHeaderKey, middleware/gin/standard.TraceInjectionMode, middleware/gin/standard.TraceParentHeaderKey, middleware/gin/standard.TraceStateHeaderKey, middleware/gin/standard.Tracing, middleware/gin/standard.WithLogger, middleware/gin/standard.WithSkipMetrics, middleware/gin/standard.WithSkipPaths

#### 迁移

- `1b03374e` middleware.Authn 不再默认注入 bald-crud viewer；依赖 viewer context 的消费者需添加 crudbridge/middleware.AuthnWithViewer()。所有发布 module 的最低 Go 版本升至 1.27.5。

### bconf v0.36.0

- `1b03374e` feat(middleware)!: 显式接入可选 viewer 并升级 Go 最低版本 **(breaking)**

#### 迁移

- `1b03374e` middleware.Authn 不再默认注入 bald-crud viewer；依赖 viewer context 的消费者需添加 crudbridge/middleware.AuthnWithViewer()。所有发布 module 的最低 Go 版本升至 1.27.5。

### cobramcp v0.6.0

- `1b03374e` feat(middleware)!: 显式接入可选 viewer 并升级 Go 最低版本 **(breaking)**
- `351161b5` chore(release): 发布 bald v0.81.1（MCP 启动失败不再泄漏监听器）+ 依赖归位
- `c900d439` chore(release): 发布 bald v0.81.0（启动期两条语义收紧：E104 拓扑定型 / E207 静态链段）+ 依赖归位
- `d6626fb2` chore(deps): 升 golang.org/x/net v0.64.0、工具链 pin 1.27.5——清掉 govulncheck 六条可达漏洞
- `a1c5b439` chore(release): 发布 bald v0.80.0（app 门面补引擎能力转发）+ 依赖归位
- `d36d5818` chore(release): 发布 bald v0.79.0（pkg/ 物理迁移，breaking）+ 依赖归位
- `3deed380` chore(release): 发布 bald v0.78.0（合并重复 testapi + 索引纳入 archgate）
- `15e5c75a` chore(release): 发布 bald v0.77.0（app 门面补全 + 依赖归位）
- `ee4cb6e0` chore(release): 发布 bald v0.76.0（pkg/ 能力包归位 + 依赖归位）
- `f733c30b` chore(release): 发布 bald v0.75.0（broker WithCodec 空名语义 + 依赖归位）
- `e54728de` chore(release): 发布 bald v0.74.0（retry 非法值 panic + 依赖归位）
- `bd2bbf60` chore(release): 发布 bald v0.73.0（OnRole 注册序 fail-fast + 依赖归位）
- `3ca2fa64` chore(release): 发布 bald v0.72.0（bundle.AuthzExternal + 授权姿态检查 + 模板 TODO 配套）
- `13b03225` chore(release): 发布 bald v0.71.0（bundle.AuthnExternal + 依赖归位）
- `a051250f` chore(release): 发布 bald v0.70.0（app 门面补全 + 热更可观测 + 判据索引）
- `97f686f1` chore(release): 发布 bald v0.69.2（gin 越预算判定确定化 + 依赖归位）
- `5e30f1f3` chore(release): 发布 bald v0.69.1（修 CI flaky：gin 非正超时确定性 + 依赖归位）
- `ab00c2e5` chore(release): 发布 bald v0.69.0 + bconf v0.35.0（proto 裁剪打破性窗口 + 依赖归位）
- `1801378a` chore(release): 发布 bald v0.68.2（CHANGELOG + 依赖归位）
- `1414b0e9` chore(release): 发布 bald v0.68.1（CHANGELOG + 内部依赖归位）
- `6d5187a8` chore(release): 发布 bald v0.68.0（CHANGELOG + 内部依赖归位）
- `600b79ce` chore(release): 发布 bald v0.67.0（错误码注册表），消费者 require 归位
- `706c0bbd` chore(release): 发布 bald v0.66.0（生成树改从 app 门面起步的文档与示例面）
- `528d6e84` chore(release): 发布 bald v0.65.0（公开门面 app / assembly），消费者 require 归位
- `adb69609` chore(release): 发布 bald v0.64.0（Q1 架构优化批：文档分层 / 语义收紧 / 消费者判据），消费者 require 归位
- `7983e2b5` chore(release): 发布 bald v0.63.0（SEG9 架构收敛批：词汇下沉 api/九层无环/Products/驱动归位），消费者 require 归位
- `968822e7` chore: 发布 bald v0.62.0、bconf v0.34.0——dx-flatten 收口（4 发布单元整合、broker 接口拆分、tlsconf.Files、metrics 契约测试）+ 消费者归位
- `4dc622c1` chore(release): 发布 bald v0.61.0 与 bconf v0.33.1
- `2e162613` chore(release): 发布 bald v0.60.0 与 cli v0.21.1
- `db01b89d` chore(release): 发布 bald v0.59.0 与 cli v0.21.0
- `b711914f` chore(release): 发布 bald v0.58.0 与 cli v0.20.0

#### 迁移

- `1b03374e` middleware.Authn 不再默认注入 bald-crud viewer；依赖 viewer context 的消费者需添加 crudbridge/middleware.AuthnWithViewer()。所有发布 module 的最低 Go 版本升至 1.27.5。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.82.0` | `bconf` → `v0.36.0` |
| `cobramcp` | `v0.6.0` | `bald` → `v0.82.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-13

### bald v0.81.1

- `304f2d33` chore: 账目——example 作业 flake 的两段根因与收口（dc7ada2c / baf2d601）
- `baf2d601` test(example): e2e 的每个面向外端口都显式分配——进程内不再有 ":0" 竞争者
- `dc7ada2c` fix(transport/mcp): 取消先于绑定时不再泄漏监听器——启动失败不再级联
- `9c45da31` chore: 账目改正——bald-admin 迁移块的 CI 取证结论（首跑 vuln 红→工具链 1.27.5 后全绿）
- `1ba06f47` chore: 账目——bald-admin 迁移到 v0.81.0（527ad61）与它 CI vuln 的两层根因（942e3dc）
- `655c61de` chore: 账目——发布 bald v0.81.0（c900d439）与 example 作业 flake 的定性

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.81.1` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.81.0

- `70a02d6a` chore: 账目——依赖升版（d6626fb2）与 E207 静态链段（eb631f1c）+ 消费者 e2e flake 的定性判据
- `eb631f1c` fix(appkit)!: 静态链所读的 middleware 段被后加载层改写时明确失败（BALD-E207） **(breaking)**
- `d6626fb2` chore(deps): 升 golang.org/x/net v0.64.0、工具链 pin 1.27.5——清掉 govulncheck 六条可达漏洞
- `e8ec0567` docs(devel): 生成目录路径从仓库根锚定——干净检出不再把 api/gen 判成幽灵能力面
- `25962d89` chore: 账目——装配边界收口三笔（5f583e29 / 796bc74d / 387abf5e）与未发版说明
- `387abf5e` fix(appkit)!: 启动拓扑定型——终态快照改变节点集时明确失败，不再展示没人执行的计划 **(breaking)**
- `796bc74d` fix(appkit): 推导不再改写调用方的配置快照——变体补丁落在引擎拥有的有效副本上
- `5f583e29` fix(appkit): 契约钩子返回 nil handler 时不再丢掉随成功返回值交还的 closeFn
- `b4df0c53` chore: 账目——装配边界两个 PR（007d4c88 / 828b4e73）与未发版说明
- `828b4e73` refactor(appkit): HTTP/gRPC 启动路径消费推导出的计划，不再重新推导（PR2）
- `007d4c88` fix(appkit): 契约钩子批次所有权——中途失败时已取得的资源不再失去所有者
- `42979c52` chore: 账目——CHECK-ARCH-SYNC 关闭，open-items 首次清空
- `ca734a3c` docs(archgate): 关闭 CHECK-ARCH-SYNC——把语义发布成规范，不再为不可达的外部脚本挂账
- `313b7d77` chore: 账目——pkg/ 物理迁移收口（ADR-0009，v0.79.0 / v0.80.0 / cli v0.26.0）+ open-items 移除 ADR-PKG
- `aaa1c5a3` chore(release): 发布 cli v0.26.0（生成物路径跟 ADR-0009）
- 新增导出声明：errcode.CodeLateLayerRewroteChain, errcode.CodeStartupTopology

#### 迁移（启动期两条语义收紧：执行前失败，而不是静默）

本批两条 `fix(appkit)!` 都是**原本能启动的服务现在启动失败**，且都发生在「配置分阶段
到达」的边界上——它们修的是同一个毛病的两个面：框架展示的计划/配置，与它真正执行的那份
不是同一份。两条都不需要改代码，只需让「决定执行形状的配置」在正确的层里出现。

**① 终态快照改变节点拓扑 → `BALD-E104`**（`387abf5e`）

装配按预装载快照（本地配置文件 + env）推导计划，`BeforeStart` 再合并配置源层（远程配置
中心）与 flag 层。若合并后**节点集变了**（新增/消失 `server.*` 或 `<族>.<后端>` 段），
旧行为是：App 报告新计划，执行却仍走装配期那份节点表——新节点没人构建，进程照常宣布
「已启动」。现在在执行这些节点之前失败并点名是哪一项变了。

迁移：① 把决定拓扑的段放进预装载可见的层（本地文件 / 声明默认值）；② 想让节点随配置
增删，就把它做成 `reload: reconcile` 节点，交给配置协调路径。**只改值**的覆盖不受影响
（判据刻意不用整份配置哈希）。

**② 契约钩子链所读的 `server.*.middleware` 被后加载层改写 → `BALD-E207`（热更侧 `BALD-E206`）**
（`eb631f1c`）

`WithHTTPContract` / `WithGRPCOptionsContract` 在构建阶段把这两段求值成中间件链，链不再
重造；配置源层/flag 层晚于它到达。旧行为是静默：配置里写着限流、进程里没有对应链路，
`doctor` 还说一切一致。现在冷启动失败并点名段与差异形态，热更拒绝该次候选（旧链继续
生效）。

迁移：把 `server.http.middleware` / `server.grpc.middleware` 放进预装载可见的层（本地
配置文件 / env）；要让链随配置变，就得在契约钩子之外自己重建。**范围只有这两段**——
其它段（`server.grpc.addr`、`logger` 等）被源层覆盖照常生效。

**升级动作**：`go mod tidy` 即可。本批同时把 `golang.org/x/net` 提到 `v0.64.0`（清六条
可达漏洞），构建工具链要求 **go1.27.5**——`go` 指令未变，但用旧补丁版本工具链构建仍会
被 `govulncheck` 判红。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.81.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-12

### cli v0.26.0

- `98d7ef2c` fix(cli): 生成物 ldflags 路径跟进 appcli——旧 pkg/appkit/appcli 已迁移
- `e066811f` feat(app): 补 4 个引擎能力转发——迁移后消费者的真实缺口（ADR-0009）
- `7a3c527f` refactor!: pkg/ 物理迁移 批 5/5——appkit 家族归位，pkg/ 消失（ADR-0009） **(breaking)**
- `3a886a4e` refactor!: pkg/ 物理迁移 批 4/5——middleware 族真身归位（ADR-0009） **(breaking)**
- `6a1d6e3c` refactor!: pkg/ 物理迁移 批 3/5——store 族真身归位（ADR-0009） **(breaking)**
- `8aeadeb1` refactor!: pkg/ 物理迁移 批 2/5——5 个中层包 + pkg/metrics 改名 requestmetrics（ADR-0009） **(breaking)**
- `daa43e41` refactor!: pkg/ 物理迁移 批 1/5——7 个叶子能力包真身归位（ADR-0009） **(breaking)**
- `aad2df47` chore(deps): cli 归位 bald v0.78.0
- `349f3f83` chore(deps): cli 归位 bald v0.77.0
- `e4cd175c` feat(app): 补 6 个应用作者必需项 + 脚手架产物只 import app
- `d9249f59` chore(deps): cli 归位 bald v0.76.0
- `3563e4d4` chore(deps): cli 归位 bald v0.75.0
- `da2cf94b` chore(deps): cli 归位 bald v0.74.0
- `fcbd501c` chore(deps): cli 归位 bald v0.73.0

#### 迁移（生成物路径跟 ADR-0009）

`bald gen app` / `gen domain` 生成的装配文件 import 已同步迁移：

- `github.com/kalandramo/bald/pkg/appkit/api` → `github.com/kalandramo/bald/api`
- `github.com/kalandramo/bald/pkg/appkit/appcli` → `github.com/kalandramo/bald/appcli`
- `github.com/kalandramo/bald/pkg/appkit/mech` → `github.com/kalandramo/bald/mech`
- 生成物里的 `-ldflags -X` 路径同样改为 `github.com/kalandramo/bald/appcli.Version`

**存量工程**：重跑一次 `bald gen app --adopt` 即可（生成物归 bald 维护，用户不用手改）；
但 `appspec.json` 里 `domains[].deps.imports[]` 声明的路径是**用户声明**，需一并改成新
路径（否则重生成会照搬旧路径——这是本次迁移唯一需要人动的地方）。`--check` 会把这些
差异报出来。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.26.0` | `bald` → `v0.80.0`, `bconf` → `v0.35.0`, `cobramcp` → `v0.5.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.80.0

- `e066811f` feat(app): 补 4 个引擎能力转发——迁移后消费者的真实缺口（ADR-0009）
- 新增导出声明：app.NewHarness, app.NewReconcileCtx, app.ReconcileCtx, app.StandardLoggerProvider

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.80.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.79.0

- `28f4a8a9` docs(adr): ADR-0009 回填 5 批实现提交号
- `7a3c527f` refactor!: pkg/ 物理迁移 批 5/5——appkit 家族归位，pkg/ 消失（ADR-0009） **(breaking)**
- `3a886a4e` refactor!: pkg/ 物理迁移 批 4/5——middleware 族真身归位（ADR-0009） **(breaking)**
- `6a1d6e3c` refactor!: pkg/ 物理迁移 批 3/5——store 族真身归位（ADR-0009） **(breaking)**
- `8aeadeb1` refactor!: pkg/ 物理迁移 批 2/5——5 个中层包 + pkg/metrics 改名 requestmetrics（ADR-0009） **(breaking)**
- `daa43e41` refactor!: pkg/ 物理迁移 批 1/5——7 个叶子能力包真身归位（ADR-0009） **(breaking)**
- `685013ac` chore: 账目——边界修正（934ccf8f）
- `934ccf8f` docs: 划清「本仓承诺」与「消费者自持」的边界（两处失真修正）
- `87971e86` chore: 账目——包精简结论与 v0.78.0
- 移除导出声明 **(breaking)**：pkg/appkit.App, pkg/appkit.App.Auditor, pkg/appkit.App.Codecs, pkg/appkit.App.CurrentLogger, pkg/appkit.App.Done, pkg/appkit.App.Drift, pkg/appkit.App.Err, pkg/appkit.App.HTTPHandler, pkg/appkit.App.ListComponents, pkg/appkit.App.Logger, pkg/appkit.App.LookupResource, pkg/appkit.App.Metrics, pkg/appkit.App.MountComponent, pkg/appkit.App.ReconcileNow, pkg/appkit.App.Registrar, pkg/appkit.App.Resolve, pkg/appkit.App.Run, pkg/appkit.App.SetRegistrar, pkg/appkit.App.Settings, pkg/appkit.App.UndoEffects, pkg/appkit.App.UnmountComponent, pkg/appkit.ApplyLogFlagOverrides, pkg/appkit.Bind, pkg/appkit.BuildTags, pkg/appkit.Compile, pkg/appkit.DiagnosticChange, pkg/appkit.Doctor, pkg/appkit.Drift, pkg/appkit.DriftKind, pkg/appkit.DriftMissing, pkg/appkit.DriftRejected, pkg/appkit.DriftReloadRejected, pkg/appkit.DriftStale, pkg/appkit.DriftUnexpected, pkg/appkit.DynamicAuditor, pkg/appkit.DynamicAuditor.Load, pkg/appkit.DynamicAuditor.Record, pkg/appkit.DynamicAuditor.Store, pkg/appkit.DynamicAuditorOption, pkg/appkit.ErrAlreadyRunning, pkg/appkit.ErrNotRunning, pkg/appkit.EvaluateBuildConstraint, pkg/appkit.HasBuildTags, pkg/appkit.ImperativeChange, pkg/appkit.LogFlagNames, pkg/appkit.MustServe, pkg/appkit.NewApp, pkg/appkit.NewDynamicAuditor, pkg/appkit.NewHarness, pkg/appkit.NewReconcileCtx, pkg/appkit.NodeChange, pkg/appkit.NodeReconciler, pkg/appkit.PlainBinder, pkg/appkit.PlanChange, pkg/appkit.PlanChange.Empty, pkg/appkit.ReconcileCtx, pkg/appkit.ReconcileCtx.Has, pkg/appkit.ReconcileCtx.Mount, pkg/appkit.ReconcileCtx.Mounted, pkg/appkit.ReconcileCtx.Name, pkg/appkit.ReconcileCtx.Replace, pkg/appkit.ReconcileCtx.Settings, pkg/appkit.ReconcileCtx.String, pkg/appkit.ReconcileCtx.StringSlice, pkg/appkit.ReconcileCtx.Unmount, pkg/appkit.Route, pkg/appkit.RouteChange, pkg/appkit.Serve, pkg/appkit.StandardAuditProvider, pkg/appkit.StandardLoggerProvider, pkg/appkit.VariantChange, pkg/appkit.WithAuditTransform, pkg/appkit.WithPlanCache, pkg/appkit.WithProbes, pkg/appkit/api.AfterStart, pkg/appkit/api.AfterStop, pkg/appkit/api.Ambient, pkg/appkit/api.AppMeta, pkg/appkit/api.ApplyScope, pkg/appkit/api.ApplyScope.Discovery, pkg/appkit/api.AuditProvider, pkg/appkit/api.AuditTypeLog, pkg/appkit/api.AuditTypeStore, pkg/appkit/api.AuditTypeStream, pkg/appkit/api.BeforeStart, pkg/appkit/api.BeforeStop, pkg/appkit/api.Bind, pkg/appkit/api.BindDecl, pkg/appkit/api.Cleanup, pkg/appkit/api.CleanupFrom, pkg/appkit/api.Component, pkg/appkit/api.ConfigFile, pkg/appkit/api.ConfigLayers, pkg/appkit/api.Decl, pkg/appkit/api.Decl.HasHTTPFace, pkg/appkit/api.DefaultHealthPath, pkg/appkit/api.DefaultReadyPath, pkg/appkit/api.DiagWarn, pkg/appkit/api.Diagnostic, pkg/appkit/api.DiagnosticLevel, pkg/appkit/api.Domain, pkg/appkit/api.Domain.Apply, pkg/appkit/api.DriverGRPCGateway, pkg/appkit/api.EffectDecl, pkg/appkit/api.Env, pkg/appkit/api.GRPCOptionsContractFunc, pkg/appkit/api.HTTPContractFunc, pkg/appkit/api.HealthCheckTimeouter, pkg/appkit/api.HealthChecker, pkg/appkit/api.ID, pkg/appkit/api.Identity, pkg/appkit/api.IdentityFunc, pkg/appkit/api.Imperative, pkg/appkit/api.Imperative.Key, pkg/appkit/api.Key, pkg/appkit/api.Key.Name, pkg/appkit/api.Key.Resource, pkg/appkit/api.KeyWatchDecl, pkg/appkit/api.MetricsExposure, pkg/appkit/api.MetricsProvider, pkg/appkit/api.Name, pkg/appkit/api.NewKey, pkg/appkit/api.NewProducts, pkg/appkit/api.Node, pkg/appkit/api.OnConfigChange, pkg/appkit/api.OnRole, pkg/appkit/api.Option, pkg/appkit/api.Origin, pkg/appkit/api.OriginApp, pkg/appkit/api.OriginDomain, pkg/appkit/api.OriginProvider, pkg/appkit/api.OriginStd, pkg/appkit/api.OriginVariant, pkg/appkit/api.OverrideSegment, pkg/appkit/api.Phase, pkg/appkit/api.Phase.MarshalText, pkg/appkit/api.Phase.String, pkg/appkit/api.Phase.UnmarshalText, pkg/appkit/api.PhaseBootstrap, pkg/appkit/api.PhaseConfigure, pkg/appkit/api.PhaseDrain, pkg/appkit/api.PhaseServe, pkg/appkit/api.PhaseTeardown, pkg/appkit/api.PhaseWire, pkg/appkit/api.PlainBinder, pkg/appkit/api.Plan, pkg/appkit/api.Plan.Explain, pkg/appkit/api.Plan.Hash, pkg/appkit/api.Plan.JSON, pkg/appkit/api.PlanScope, pkg/appkit/api.PriorityAudit, pkg/appkit/api.PriorityBroker, pkg/appkit/api.PriorityCache, pkg/appkit/api.PriorityClient, pkg/appkit/api.PriorityDatabase, pkg/appkit/api.PriorityLogger, pkg/appkit/api.PriorityMetrics, pkg/appkit/api.PriorityRegistry, pkg/appkit/api.PriorityStorage, pkg/appkit/api.PriorityTracer, pkg/appkit/api.PriorityWorkflow, pkg/appkit/api.Product, pkg/appkit/api.ProductKey, pkg/appkit/api.ProductValue, pkg/appkit/api.Products, pkg/appkit/api.Products.Entries, pkg/appkit/api.Products.List, pkg/appkit/api.Provider, pkg/appkit/api.Providers, pkg/appkit/api.Put, pkg/appkit/api.ReconcileDecl, pkg/appkit/api.ReconcileFunc, pkg/appkit/api.Reconciler, pkg/appkit/api.Registrar, pkg/appkit/api.ReloadPolicy, pkg/appkit/api.ReloadPolicy.MarshalText, pkg/appkit/api.ReloadPolicy.String, pkg/appkit/api.ReloadPolicy.UnmarshalText, pkg/appkit/api.ReloadReconcile, pkg/appkit/api.ReloadReject, pkg/appkit/api.ReloadRestart, pkg/appkit/api.ReloadStatic, pkg/appkit/api.RemoteConfig, pkg/appkit/api.RequireDecl, pkg/appkit/api.ResourceKey, pkg/appkit/api.Route, pkg/appkit/api.Runtime, pkg/appkit/api.RuntimeDeps, pkg/appkit/api.SegmentLogger, pkg/appkit/api.SegmentOverride, pkg/appkit/api.SegmentPath, pkg/appkit/api.SegmentPathsToStrings, pkg/appkit/api.SegmentRegistry, pkg/appkit/api.SegmentServerGRPC, pkg/appkit/api.SegmentServerHTTP, pkg/appkit/api.SegmentUse, pkg/appkit/api.Servers, pkg/appkit/api.ServersProduct, pkg/appkit/api.Setting, pkg/appkit/api.Setting.IsSet, pkg/appkit/api.Setting.Value, pkg/appkit/api.Setting.ValueOr, pkg/appkit/api.StdBackend, pkg/appkit/api.StopTimeout, pkg/appkit/api.Strategy, pkg/appkit/api.Strategy.MarshalText, pkg/appkit/api.Strategy.String, pkg/appkit/api.Strategy.UnmarshalText, pkg/appkit/api.StrategyInPlace, pkg/appkit/api.StrategyReplace, pkg/appkit/api.StrictContract, pkg/appkit/api.TracerProvider, pkg/appkit/api.VariantComponent, pkg/appkit/api.VariantDecl, pkg/appkit/api.VariantEffect, pkg/appkit/api.VariantEffectLines, pkg/appkit/api.VariantImpl, pkg/appkit/api.VariantPatch, pkg/appkit/api.VariantRoute, pkg/appkit/api.VariantWhenLabel, pkg/appkit/api.Version, pkg/appkit/api.WatchConfigFile, pkg/appkit/api.WithAmbient, pkg/appkit/api.WithCodecs, pkg/appkit/api.WithExtraServerFunc, pkg/appkit/api.WithGRPC, pkg/appkit/api.WithGRPCOptions, pkg/appkit/api.WithGRPCOptionsContract, pkg/appkit/api.WithHTTP, pkg/appkit/api.WithHTTPContract, pkg/appkit/api.WithHealth, pkg/appkit/api.WithHealthPollInterval, pkg/appkit/api.WithOpaqueBudget, pkg/appkit/api.WithPlanCache, pkg/appkit/api.WithProbePaths, pkg/appkit/api.WithProbes, pkg/appkit/api.WithRole, pkg/appkit/api.WithUnimplementedSegments, pkg/appkit/api.WithVariantDecls, pkg/appkit/api.WithVariantImpl, pkg/appkit/appcli.BuildRoot, pkg/appkit/appcli.Main, pkg/appkit/appcli.Option, pkg/appkit/appcli.Version, pkg/appkit/appcli.WithArgs, pkg/appkit/appcli.WithDescription, pkg/appkit/appcli.WithDoctor, pkg/appkit/appcli.WithPluginPrefix, pkg/appkit/appcli.WithPlugins, pkg/appkit/appcli.WithSubcommands, pkg/appkit/appcli.WithVersion, pkg/appkit/backends.StandardGRPCProvider, pkg/appkit/backends.StandardHTTPProvider, pkg/appkit/mech.ComponentFunc, pkg/appkit/mech.ComponentTimeout, pkg/appkit/mech.Components, pkg/appkit/mech.DiffStrings, pkg/appkit/mech.Effect, pkg/appkit/mech.EffectTimeout, pkg/appkit/mech.NewRegistry, pkg/appkit/mech.OnKeyChange, pkg/appkit/mech.Provides, pkg/appkit/mech.Reconcile, pkg/appkit/mech.Registry, pkg/appkit/mech.Requires, pkg/appkit/segment.At, pkg/appkit/segment.BuildFunc, pkg/appkit/segment.DependsOn, pkg/appkit/segment.Effect, pkg/appkit/segment.Key, pkg/appkit/segment.Kind, pkg/appkit/segment.New, pkg/appkit/segment.Opaque, pkg/appkit/segment.Opt, pkg/appkit/segment.Priority, pkg/appkit/segment.Reload, pkg/appkit/segment.Segments, pkg/appkit/segment.TeardownAfter, pkg/appkit/std.Standard, pkg/audit.AuditEvent, pkg/audit.Auditor, pkg/audit.Compose, pkg/audit.ComposeError, pkg/audit.ComposeError.Error, pkg/audit.ComposeError.Unwrap, pkg/audit.ErrDuplicateBackend, pkg/audit.LoggerAuditor, pkg/audit.LoggerAuditor.Record, pkg/audit.MultiAuditor, pkg/audit.MultiAuditor.Record, pkg/audit.NamedBackend, pkg/audit.NewLoggerAuditor, pkg/audit.NewMultiAuditor, pkg/audit.NopAuditor, pkg/audit.Result, pkg/audit.ResultAllow, pkg/audit.ResultDeny, pkg/audit.ResultError, pkg/authn.AuthClaims, pkg/authn.AuthClaims.Expired, pkg/authn.AuthClaims.HasRole, pkg/authn.AuthClaims.HasScope, pkg/authn.AuthClaimsFromContext, pkg/authn.Authenticator, pkg/authn.ContextWithAuthClaims, pkg/authn.ContextWithToken, pkg/authn.TokenExtractor, pkg/authn.TokenFromContext, pkg/authz.ActionResolver, pkg/authz.AllowAll, pkg/authz.Authorizer, pkg/authz.AuthorizerFunc, pkg/authz.AuthorizerFunc.Authorize, pkg/authz.DefaultGRPCAction, pkg/authz.DefaultGRPCObject, pkg/authz.DefaultHTTPAction, pkg/authz.DefaultHTTPActionFromOperation, pkg/authz.DefaultHTTPObject, pkg/authz.DefaultHTTPObjectFromOperation, pkg/authz.DenyAll, pkg/authz.Func, pkg/authz.Func.Authorize, pkg/authz.ObjectResolver, pkg/authz.Reload, pkg/authz.ReloadableAuthorizer, pkg/contextx.PlatformFromContext, pkg/contextx.RequestIDFromContext, pkg/contextx.TenantIDFromContext, pkg/contextx.TraceIDFromContext, pkg/contextx.UserIDFromContext, pkg/contextx.UsernameFromContext, pkg/contextx.WithPlatform, pkg/contextx.WithRequestID, pkg/contextx.WithTenantID, pkg/contextx.WithTraceID, pkg/contextx.WithUserID, pkg/contextx.WithUsername, pkg/crudbridge.DataScopeFields, pkg/crudbridge.DataScopeFilter, pkg/crudbridge.InjectViewer, pkg/crudbridge.InjectViewerFromContext, pkg/crudbridge.InjectViewerFromIdentity, pkg/crudbridge.RegisterDataScope, pkg/crudbridge.SimpleViewer, pkg/crudbridge.SimpleViewer.DataScope, pkg/crudbridge.SimpleViewer.HasPermission, pkg/crudbridge.SimpleViewer.IsPlatformContext, pkg/crudbridge.SimpleViewer.IsSystemContext, pkg/crudbridge.SimpleViewer.IsTenantContext, pkg/crudbridge.SimpleViewer.OrgUnitID, pkg/crudbridge.SimpleViewer.Permissions, pkg/crudbridge.SimpleViewer.Roles, pkg/crudbridge.SimpleViewer.ShouldAudit, pkg/crudbridge.SimpleViewer.TenantID, pkg/crudbridge.SimpleViewer.TraceID, pkg/crudbridge.SimpleViewer.UserID, pkg/crudbridge.ViewerFromContext, pkg/crudbridge.ViewerFromIdentity, pkg/fieldmaskutil.Filter, pkg/fieldmaskutil.FilterByFieldMask, pkg/fieldmaskutil.NestedMask, pkg/fieldmaskutil.NestedMask.Filter, pkg/fieldmaskutil.NestedMask.Overwrite, pkg/fieldmaskutil.NestedMask.Prune, pkg/fieldmaskutil.NestedMask.Validate, pkg/fieldmaskutil.NestedMaskFromPaths, pkg/fieldmaskutil.NilValuePaths, pkg/fieldmaskutil.NormalizeFieldMaskPaths, pkg/fieldmaskutil.NormalizePaths, pkg/fieldmaskutil.Overwrite, pkg/fieldmaskutil.OverwriteByFieldMask, pkg/fieldmaskutil.PathsFromFieldNumbers, pkg/fieldmaskutil.Prune, pkg/fieldmaskutil.PruneByFieldMask, pkg/fieldmaskutil.Validate, pkg/fieldmaskutil.ValidateFieldMask, pkg/grpcdiscovery.New, pkg/grpcdiscovery.Scheme, pkg/grpcdiscovery.UsesTarget, pkg/id.NewGUIDv4, pkg/id.NewGUIDv7, pkg/metrics.Event, pkg/metrics.New, pkg/metrics.NopRecorder, pkg/metrics.Recorder, pkg/metrics.RequestInfo, pkg/metrics.Transport, pkg/metrics.TransportGRPC, pkg/metrics.TransportHTTP, pkg/metricshttp.DefaultAddr, pkg/metricshttp.DefaultPath, pkg/metricshttp.Server, pkg/metricshttp.Server.Stop, pkg/metricshttp.Start, pkg/middleware.Audit, pkg/middleware.AuditOption, pkg/middleware.AuditWithActionResolver, pkg/middleware.AuditWithAuditor, pkg/middleware.AuditWithMetrics, pkg/middleware.AuditWithObjectResolver, pkg/middleware.AuditWithSubjectResolver, pkg/middleware.Authn, pkg/middleware.AuthnOption, pkg/middleware.AuthnWithAuditor, pkg/middleware.Authz, pkg/middleware.AuthzOption, pkg/middleware.Chain, pkg/middleware.CircuitBreaker, pkg/middleware.CircuitBreakerOption, pkg/middleware.Defaulter, pkg/middleware.FromGin, pkg/middleware.FromServerContext, pkg/middleware.GinHandler, pkg/middleware.Handler, pkg/middleware.Header, pkg/middleware.InjectBoth, pkg/middleware.InjectNone, pkg/middleware.InjectTrace, pkg/middleware.InjectTraceIDOnly, pkg/middleware.InjectW3CTraceContext, pkg/middleware.IsFailureCode, pkg/middleware.Kind, pkg/middleware.Kind.String, pkg/middleware.KindGRPC, pkg/middleware.KindHTTP, pkg/middleware.LogTraceIDs, pkg/middleware.MatchWildcard, pkg/middleware.MessageValidator, pkg/middleware.Middleware, pkg/middleware.NewHTTPHeader, pkg/middleware.NewMetadataHeader, pkg/middleware.NewServerContext, pkg/middleware.NewTransporter, pkg/middleware.Observability, pkg/middleware.ObservabilityOption, pkg/middleware.ObservabilityWithDisableBodyLog, pkg/middleware.ObservabilityWithLogger, pkg/middleware.ObservabilityWithSkip, pkg/middleware.ObservabilityWithStream, pkg/middleware.ObservabilityWithTraceInjection, pkg/middleware.ObservabilityWithTracer, pkg/middleware.Passthrough, pkg/middleware.RateLimit, pkg/middleware.ReasonRateLimited, pkg/middleware.Recovery, pkg/middleware.ReleaseTransporter, pkg/middleware.RequestDefaulter, pkg/middleware.RequestID, pkg/middleware.RequestIDConfig, pkg/middleware.RequestIDHeaderKey, pkg/middleware.StreamServerInterceptor, pkg/middleware.Timeout, pkg/middleware.TraceIDHeaderKey, pkg/middleware.TraceInjectionMode, pkg/middleware.TraceParentHeaderKey, pkg/middleware.TraceStateHeaderKey, pkg/middleware.TransportOption, pkg/middleware.Transporter, pkg/middleware.UnaryServerInterceptor, pkg/middleware.Validator, pkg/middleware.WithActionResolver, pkg/middleware.WithHTTPRequest, pkg/middleware.WithObjectResolver, pkg/middleware.WithOpenCode, pkg/middleware.WithSubjectResolver, pkg/middleware/bundle.Audit, pkg/middleware/bundle.Authn, pkg/middleware/bundle.AuthnExternal, pkg/middleware/bundle.Authz, pkg/middleware/bundle.AuthzExternal, pkg/middleware/bundle.Bundle, pkg/middleware/bundle.Bundle.GRPCChain, pkg/middleware/bundle.Bundle.GRPCInterceptors, pkg/middleware/bundle.Bundle.GRPCStreamInterceptors, pkg/middleware/bundle.Bundle.Gin, pkg/middleware/bundle.Bundle.Verify, pkg/middleware/bundle.CORS, pkg/middleware/bundle.CircuitBreaker, pkg/middleware/bundle.CircuitBreakerFromMiddleware, pkg/middleware/bundle.FromGRPCMiddleware, pkg/middleware/bundle.FromMiddleware, pkg/middleware/bundle.GRPCCircuitBreaker, pkg/middleware/bundle.GRPCCircuitBreakerFromMiddleware, pkg/middleware/bundle.GRPCRateLimit, pkg/middleware/bundle.GRPCRateLimitFromMiddleware, pkg/middleware/bundle.GRPCTimeout, pkg/middleware/bundle.Logging, pkg/middleware/bundle.Metrics, pkg/middleware/bundle.New, pkg/middleware/bundle.NoLogging, pkg/middleware/bundle.Option, pkg/middleware/bundle.Public, pkg/middleware/bundle.RateLimit, pkg/middleware/bundle.RateLimitFromMiddleware, pkg/middleware/bundle.Raw, pkg/middleware/bundle.Recovery, pkg/middleware/bundle.RequestID, pkg/middleware/bundle.Secure, pkg/middleware/bundle.Timeout, pkg/middleware/bundle.Tracing, pkg/middleware/bundle.WithUnifiedMiddleware, pkg/middleware/bundle.WithUnifiedValidator, pkg/middleware/gin.CORS, pkg/middleware/gin.CORSConfig, pkg/middleware/gin.CORSConfig.Validate, pkg/middleware/gin.CircuitBreaker, pkg/middleware/gin.CircuitBreaker.Breaker, pkg/middleware/gin.CircuitBreaker.Close, pkg/middleware/gin.CircuitBreaker.StatusCode, pkg/middleware/gin.CircuitBreakerConfig, pkg/middleware/gin.CircuitBreakerConfig.Validate, pkg/middleware/gin.DefaultCORS, pkg/middleware/gin.DefaultCircuitBreakerStatusCode, pkg/middleware/gin.DefaultMaxBufferBytes, pkg/middleware/gin.DefaultTimeoutStatusCode, pkg/middleware/gin.InjectBoth, pkg/middleware/gin.InjectNone, pkg/middleware/gin.InjectTraceIDOnly, pkg/middleware/gin.InjectW3CTraceContext, pkg/middleware/gin.NewCircuitBreaker, pkg/middleware/gin.Observability, pkg/middleware/gin.ObservabilityOptions, pkg/middleware/gin.Option, pkg/middleware/gin.Recovery, pkg/middleware/gin.RecoveryConfig, pkg/middleware/gin.RequestIDConfig, pkg/middleware/gin.RequestIDHeaderKey, pkg/middleware/gin.RequestIDMiddleware, pkg/middleware/gin.Secure, pkg/middleware/gin.Timeout, pkg/middleware/gin.TimeoutConfig, pkg/middleware/gin.TraceIDHeaderKey, pkg/middleware/gin.TraceInjectionMode, pkg/middleware/gin.TraceParentHeaderKey, pkg/middleware/gin.TraceStateHeaderKey, pkg/middleware/gin.Tracing, pkg/middleware/gin.WithLogger, pkg/middleware/gin.WithSkipMetrics, pkg/middleware/gin.WithSkipPaths, pkg/middleware/grpc.ErrorInterceptor, pkg/middleware/grpc.ErrorStreamInterceptor, pkg/middleware/grpc.InjectBoth, pkg/middleware/grpc.InjectNone, pkg/middleware/grpc.InjectTraceIDOnly, pkg/middleware/grpc.InjectW3CTraceContext, pkg/middleware/grpc.ObservabilityOptions, pkg/middleware/grpc.Option, pkg/middleware/grpc.RequestIDHeaderKey, pkg/middleware/grpc.StreamObservability, pkg/middleware/grpc.TraceIDHeaderKey, pkg/middleware/grpc.TraceInjectionMode, pkg/middleware/grpc.TraceParentHeaderKey, pkg/middleware/grpc.TraceStateHeaderKey, pkg/middleware/grpc.UnaryObservability, pkg/middleware/grpc.WithLogger, pkg/middleware/matcher.Match, pkg/middleware/matcher.Matcher, pkg/middleware/matcher.Matcher.Add, pkg/middleware/matcher.Matcher.Match, pkg/middleware/matcher.Matcher.Use, pkg/middleware/matcher.New, pkg/middleware/response.ErrorInfoBody, pkg/middleware/response.RenderError, pkg/middleware/response.StatusBody, pkg/middleware/response.StatusOf, pkg/semconv.ActiveRequestAttrs, pkg/semconv.ErrorReasonKey, pkg/semconv.GRPCStatusCodeName, pkg/semconv.HTTPMetricAttrs, pkg/semconv.HTTPSpanAttrs, pkg/semconv.RPCAttrs, pkg/store.And, pkg/store.Cond, pkg/store.Contains, pkg/store.CopierMapper, pkg/store.DBProvider, pkg/store.DataScopeExprFunc, pkg/store.DataScopeFunc, pkg/store.DefaultPageSize, pkg/store.DefaultTenantFunc, pkg/store.Eq, pkg/store.ErrConflict, pkg/store.ErrInvalidToken, pkg/store.ErrMissingTenant, pkg/store.ErrNotFound, pkg/store.FromLogger, pkg/store.Gt, pkg/store.Gte, pkg/store.In, pkg/store.Like, pkg/store.Logger, pkg/store.Lt, pkg/store.Lte, pkg/store.Mapper, pkg/store.MaxPageSize, pkg/store.Ne, pkg/store.NewCopierMapper, pkg/store.NewStore, pkg/store.Nin, pkg/store.NopLogger, pkg/store.NopLogger.Error, pkg/store.NopLogger.Info, pkg/store.Option, pkg/store.Or, pkg/store.Paginator, pkg/store.PagingResult, pkg/store.Queryable, pkg/store.RegisterDataScope, pkg/store.RegisterDataScopeExpr, pkg/store.RegisterDataScopeExprWithDisposer, pkg/store.RegisterDataScopeWithDisposer, pkg/store.RegisterTenant, pkg/store.ResetDataScopes, pkg/store.Sort, pkg/store.SortDesc, pkg/store.Store, pkg/store.TenantValueFunc, pkg/store.UnregisterTenant, pkg/store.Where, pkg/store.Where.T, pkg/store.WithLogger, pkg/store.WithMaxPageSize, pkg/store.WithPageSize, pkg/store.WithPlatformLevel, pkg/store/inmemory.KeyFunc, pkg/store/inmemory.NewProvider, pkg/store/inmemory.Provider, pkg/storeerr.ToBError, pkg/stringcase.ContainsFn, pkg/stringcase.IsSnakeCase, pkg/stringcase.SnakeCase, pkg/stringcase.Split, pkg/stringcase.SplitByNonAlphanumeric, pkg/stringcase.ToSnakeCase, pkg/stringcase.UpperSnakeCase, pkg/testkit.FreeAddr, pkg/validation.NewValidator, pkg/validation.RequestTypeName, pkg/validation.ValidPattern, pkg/validation.ValidRange, pkg/validation.ValidRequired, pkg/validation.Validator, pkg/validation.Validator.Register, pkg/validation.Validator.Validate
- 新增导出声明：api.AfterStart, api.AfterStop, api.Ambient, api.AppMeta, api.ApplyScope, api.ApplyScope.Discovery, api.AuditProvider, api.AuditTypeLog, api.AuditTypeStore, api.AuditTypeStream, api.BeforeStart, api.BeforeStop, api.Bind, api.BindDecl, api.Cleanup, api.CleanupFrom, api.Component, api.ConfigFile, api.ConfigLayers, api.Decl, api.Decl.HasHTTPFace, api.DefaultHealthPath, api.DefaultReadyPath, api.DiagWarn, api.Diagnostic, api.DiagnosticLevel, api.Domain, api.Domain.Apply, api.DriverGRPCGateway, api.EffectDecl, api.Env, api.GRPCOptionsContractFunc, api.HTTPContractFunc, api.HealthCheckTimeouter, api.HealthChecker, api.ID, api.Identity, api.IdentityFunc, api.Imperative, api.Imperative.Key, api.Key, api.Key.Name, api.Key.Resource, api.KeyWatchDecl, api.MetricsExposure, api.MetricsProvider, api.Name, api.NewKey, api.NewProducts, api.Node, api.OnConfigChange, api.OnRole, api.Option, api.Origin, api.OriginApp, api.OriginDomain, api.OriginProvider, api.OriginStd, api.OriginVariant, api.OverrideSegment, api.Phase, api.Phase.MarshalText, api.Phase.String, api.Phase.UnmarshalText, api.PhaseBootstrap, api.PhaseConfigure, api.PhaseDrain, api.PhaseServe, api.PhaseTeardown, api.PhaseWire, api.PlainBinder, api.Plan, api.Plan.Explain, api.Plan.Hash, api.Plan.JSON, api.PlanScope, api.PriorityAudit, api.PriorityBroker, api.PriorityCache, api.PriorityClient, api.PriorityDatabase, api.PriorityLogger, api.PriorityMetrics, api.PriorityRegistry, api.PriorityStorage, api.PriorityTracer, api.PriorityWorkflow, api.Product, api.ProductKey, api.ProductValue, api.Products, api.Products.Entries, api.Products.List, api.Provider, api.Providers, api.Put, api.ReconcileDecl, api.ReconcileFunc, api.Reconciler, api.Registrar, api.ReloadPolicy, api.ReloadPolicy.MarshalText, api.ReloadPolicy.String, api.ReloadPolicy.UnmarshalText, api.ReloadReconcile, api.ReloadReject, api.ReloadRestart, api.ReloadStatic, api.RemoteConfig, api.RequireDecl, api.ResourceKey, api.Route, api.Runtime, api.RuntimeDeps, api.SegmentLogger, api.SegmentOverride, api.SegmentPath, api.SegmentPathsToStrings, api.SegmentRegistry, api.SegmentServerGRPC, api.SegmentServerHTTP, api.SegmentUse, api.Servers, api.ServersProduct, api.Setting, api.Setting.IsSet, api.Setting.Value, api.Setting.ValueOr, api.StdBackend, api.StopTimeout, api.Strategy, api.Strategy.MarshalText, api.Strategy.String, api.Strategy.UnmarshalText, api.StrategyInPlace, api.StrategyReplace, api.StrictContract, api.TracerProvider, api.VariantComponent, api.VariantDecl, api.VariantEffect, api.VariantEffectLines, api.VariantImpl, api.VariantPatch, api.VariantRoute, api.VariantWhenLabel, api.Version, api.WatchConfigFile, api.WithAmbient, api.WithCodecs, api.WithExtraServerFunc, api.WithGRPC, api.WithGRPCOptions, api.WithGRPCOptionsContract, api.WithHTTP, api.WithHTTPContract, api.WithHealth, api.WithHealthPollInterval, api.WithOpaqueBudget, api.WithPlanCache, api.WithProbePaths, api.WithProbes, api.WithRole, api.WithUnimplementedSegments, api.WithVariantDecls, api.WithVariantImpl, appcli.BuildRoot, appcli.Main, appcli.Option, appcli.Version, appcli.WithArgs, appcli.WithDescription, appcli.WithDoctor, appcli.WithPluginPrefix, appcli.WithPlugins, appcli.WithSubcommands, appcli.WithVersion, audit.ComposeError.Error, audit.ComposeError.Unwrap, audit.LoggerAuditor.Record, audit.MultiAuditor.Record, authn.AuthClaims.Expired, authn.AuthClaims.HasRole, authn.AuthClaims.HasScope, authz.AuthorizerFunc.Authorize, authz.Func.Authorize, crudbridge.SimpleViewer.DataScope, crudbridge.SimpleViewer.HasPermission, crudbridge.SimpleViewer.IsPlatformContext, crudbridge.SimpleViewer.IsSystemContext, crudbridge.SimpleViewer.IsTenantContext, crudbridge.SimpleViewer.OrgUnitID, crudbridge.SimpleViewer.Permissions, crudbridge.SimpleViewer.Roles, crudbridge.SimpleViewer.ShouldAudit, crudbridge.SimpleViewer.TenantID, crudbridge.SimpleViewer.TraceID, crudbridge.SimpleViewer.UserID, fieldmaskutil.NestedMask.Filter, fieldmaskutil.NestedMask.Overwrite, fieldmaskutil.NestedMask.Prune, fieldmaskutil.NestedMask.Validate, mech.ComponentFunc, mech.ComponentTimeout, mech.Components, mech.DiffStrings, mech.Effect, mech.EffectTimeout, mech.NewRegistry, mech.OnKeyChange, mech.Provides, mech.Reconcile, mech.Registry, mech.Requires, metricshttp.Server.Stop, middleware.Kind.String, middleware/bundle.Audit, middleware/bundle.Authn, middleware/bundle.AuthnExternal, middleware/bundle.Authz, middleware/bundle.AuthzExternal, middleware/bundle.Bundle, middleware/bundle.Bundle.GRPCChain, middleware/bundle.Bundle.GRPCInterceptors, middleware/bundle.Bundle.GRPCStreamInterceptors, middleware/bundle.Bundle.Gin, middleware/bundle.Bundle.Verify, middleware/bundle.CORS, middleware/bundle.CircuitBreaker, middleware/bundle.CircuitBreakerFromMiddleware, middleware/bundle.FromGRPCMiddleware, middleware/bundle.FromMiddleware, middleware/bundle.GRPCCircuitBreaker, middleware/bundle.GRPCCircuitBreakerFromMiddleware, middleware/bundle.GRPCRateLimit, middleware/bundle.GRPCRateLimitFromMiddleware, middleware/bundle.GRPCTimeout, middleware/bundle.Logging, middleware/bundle.Metrics, middleware/bundle.New, middleware/bundle.NoLogging, middleware/bundle.Option, middleware/bundle.Public, middleware/bundle.RateLimit, middleware/bundle.RateLimitFromMiddleware, middleware/bundle.Raw, middleware/bundle.Recovery, middleware/bundle.RequestID, middleware/bundle.Secure, middleware/bundle.Timeout, middleware/bundle.Tracing, middleware/bundle.WithUnifiedMiddleware, middleware/bundle.WithUnifiedValidator, middleware/gin.CORS, middleware/gin.CORSConfig, middleware/gin.CORSConfig.Validate, middleware/gin.CircuitBreaker, middleware/gin.CircuitBreaker.Breaker, middleware/gin.CircuitBreaker.Close, middleware/gin.CircuitBreaker.StatusCode, middleware/gin.CircuitBreakerConfig, middleware/gin.CircuitBreakerConfig.Validate, middleware/gin.DefaultCORS, middleware/gin.DefaultCircuitBreakerStatusCode, middleware/gin.DefaultMaxBufferBytes, middleware/gin.DefaultTimeoutStatusCode, middleware/gin.InjectBoth, middleware/gin.InjectNone, middleware/gin.InjectTraceIDOnly, middleware/gin.InjectW3CTraceContext, middleware/gin.NewCircuitBreaker, middleware/gin.Observability, middleware/gin.ObservabilityOptions, middleware/gin.Option, middleware/gin.Recovery, middleware/gin.RecoveryConfig, middleware/gin.RequestIDConfig, middleware/gin.RequestIDHeaderKey, middleware/gin.RequestIDMiddleware, middleware/gin.Secure, middleware/gin.Timeout, middleware/gin.TimeoutConfig, middleware/gin.TraceIDHeaderKey, middleware/gin.TraceInjectionMode, middleware/gin.TraceParentHeaderKey, middleware/gin.TraceStateHeaderKey, middleware/gin.Tracing, middleware/gin.WithLogger, middleware/gin.WithSkipMetrics, middleware/gin.WithSkipPaths, middleware/grpc.ErrorInterceptor, middleware/grpc.ErrorStreamInterceptor, middleware/grpc.InjectBoth, middleware/grpc.InjectNone, middleware/grpc.InjectTraceIDOnly, middleware/grpc.InjectW3CTraceContext, middleware/grpc.ObservabilityOptions, middleware/grpc.Option, middleware/grpc.RequestIDHeaderKey, middleware/grpc.StreamObservability, middleware/grpc.TraceIDHeaderKey, middleware/grpc.TraceInjectionMode, middleware/grpc.TraceParentHeaderKey, middleware/grpc.TraceStateHeaderKey, middleware/grpc.UnaryObservability, middleware/grpc.WithLogger, middleware/matcher.Match, middleware/matcher.Matcher, middleware/matcher.Matcher.Add, middleware/matcher.Matcher.Match, middleware/matcher.Matcher.Use, middleware/matcher.New, middleware/response.ErrorInfoBody, middleware/response.RenderError, middleware/response.StatusBody, middleware/response.StatusOf, requestmetrics.Event, requestmetrics.New, requestmetrics.NopRecorder, requestmetrics.Recorder, requestmetrics.RequestInfo, requestmetrics.Transport, requestmetrics.TransportGRPC, requestmetrics.TransportHTTP, store.NopLogger.Error, store.NopLogger.Info, store.Where.T, store/inmemory.KeyFunc, store/inmemory.NewProvider, store/inmemory.Provider, validation.Validator.Register, validation.Validator.Validate

#### 迁移（`pkg/` 物理迁移，ADR-0009——**全仓 import 需改路径**）

`pkg/` 已不存在。下面左列是**旧路径**（本版起失效），右列是**新路径**。除了
`metrics` 那一行，**包名一律不变**，所以代码里的限定符（`audit.X`、`store.X`…）不用改，
只改 import 行：

| 旧 | 新 |
|---|---|
| `bald/pkg/audit` | `bald/audit` |
| `bald/pkg/authn` | `bald/authn` |
| `bald/pkg/authz` | `bald/authz` |
| `bald/pkg/contextx` | `bald/contextx` |
| `bald/pkg/crudbridge` | `bald/crudbridge` |
| `bald/pkg/fieldmaskutil` | `bald/fieldmaskutil` |
| `bald/pkg/grpcdiscovery` | `bald/grpcdiscovery` |
| `bald/pkg/id` | `bald/id` |
| `bald/pkg/metrics` | `bald/requestmetrics`（**包名也变**：`metrics.X` → `requestmetrics.X`） |
| `bald/pkg/metricshttp` | `bald/metricshttp` |
| `bald/pkg/middleware`（含 `bundle`/`gin`/`grpc`/`matcher`/`response` 子包） | `bald/middleware/...` |
| `bald/pkg/semconv` | `bald/semconv` |
| `bald/pkg/store`（含 `inmemory`） | `bald/store/...` |
| `bald/pkg/storeerr` | `bald/storeerr` |
| `bald/pkg/stringcase` | `bald/stringcase` |
| `bald/pkg/testkit` | `bald/testkit` |
| `bald/pkg/validation` | `bald/validation` |
| `bald/pkg/appkit/api` | `bald/api`（装配词汇层） |
| `bald/pkg/appkit/segment` | `bald/segment` |
| `bald/pkg/appkit/mech` | `bald/mech` |
| `bald/pkg/appkit/appcli` | `bald/appcli` |
| `bald/pkg/appkit`（引擎） | **`bald/internal/appkit`** —— 消费者改用 `app.App` / `app.Compile` / `app.Doctor` |
| `bald/pkg/appkit/std` | `bald/internal/appkit/std`（消费者用 `app.Standard()`） |
| `bald/pkg/appkit/backends` | `bald/internal/appkit/backends` |

两条要点：

1. **引擎进了 `internal/`**：`bald/internal/appkit` 只能被本仓模块内的包 import。
   外部消费者必须走 `app` 门面（`app.App` / `app.Compile` / `app.Doctor` / `app.Standard`
   都在 v0.77.0 补齐了）。这一步是有意的——「直接用引擎」现在在编译期就报错。
2. **`requestmetrics` 与 `metrics` 是两个东西**：`bald/metrics` 未动（传输级指标原语），
   请求级那个改名为 `bald/requestmetrics`。两者同名不同义，别再混用。

机械迁移：`go mod tidy` 后按上表批量改 import 路径即可；`bald-admin` 的 284 处已在同一
窗口内迁移完毕（见该仓 `chore(deps)` 提交）。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.79.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.78.0

- `8e4480fc` refactor(transport)!: 合并两处重复的 testapi 到 internal/testmsg；判据索引纳入 archgate **(breaking)**
- `b09da298` chore: 账目——app 门面补全与 v0.77.0
- 移除导出声明 **(breaking)**：transport/kafka/testapi.Hygrothermograph, transport/rabbitmq/testapi.Hygrothermograph

> **迁移**：这两处是**测试辅助**（示例消息结构体，两个适配器里逐字节相同），从未在稳定性分级
> 登记，实测零仓外引用。若你的工程 import 了它们来写 broker 集成测试：把该结构体复制进你自己的
> 测试文件即可——它本来就是示例数据形状，不是框架承诺的契约。合并后的
> `transport/internal/testmsg` 属 internal，**仓外不可用**（这是刻意的：消息体是业务数据形状，
> 框架不替使用者规定）。同一批还把 `scripts/judgments.py` 的扫描范围补上 `internal/archgate`
> （索引 72 → 84 条），那部分不影响任何公开面。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.78.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-11

### bald v0.77.0

- `e4cd175c` feat(app): 补 6 个应用作者必需项 + 脚手架产物只 import app
- `730deb17` docs(adr): ADR-0008 实现记录与外部实证（v0.76.0）
- 新增导出声明：app.App, app.Bind, app.Compile, app.Doctor, app.NewApp, app.Registrar, app.WithHTTPContract

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.77.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.76.0

- `b6bb53d0` docs(adr): ADR-0008 回填实现提交号（73ff0d3c）
- `73ff0d3c` feat: pkg/ 能力包归位——17 个顶层转发壳（ADR-0008）
- `6c7836a1` chore: 账目——消费者运行期验证（a17df254）
- `a17df254` feat(scripts): 消费者运行期验证——第三条腿，真起服务断言六件事
- `2130382d` chore: 账目——判据可信度体检与 v0.75.0 发布
- `04a94478` fix(docscheck): 补「checker 必须被某张卡声明」判据 + 卡片下限贴紧实测
- 新增导出声明：audit.AuditEvent, audit.Auditor, audit.Compose, audit.ComposeError, audit.ErrDuplicateBackend, audit.LoggerAuditor, audit.MultiAuditor, audit.NamedBackend, audit.NewLoggerAuditor, audit.NewMultiAuditor, audit.NopAuditor, audit.Result, audit.ResultAllow, audit.ResultDeny, audit.ResultError, authn.AuthClaims, authn.AuthClaimsFromContext, authn.Authenticator, authn.ContextWithAuthClaims, authn.ContextWithToken, authn.TokenExtractor, authn.TokenFromContext, authz.ActionResolver, authz.AllowAll, authz.Authorizer, authz.AuthorizerFunc, authz.DefaultGRPCAction, authz.DefaultGRPCObject, authz.DefaultHTTPAction, authz.DefaultHTTPActionFromOperation, authz.DefaultHTTPObject, authz.DefaultHTTPObjectFromOperation, authz.DenyAll, authz.Func, authz.ObjectResolver, authz.Reload, authz.ReloadableAuthorizer, contextx.PlatformFromContext, contextx.RequestIDFromContext, contextx.TenantIDFromContext, contextx.TraceIDFromContext, contextx.UserIDFromContext, contextx.UsernameFromContext, contextx.WithPlatform, contextx.WithRequestID, contextx.WithTenantID, contextx.WithTraceID, contextx.WithUserID, contextx.WithUsername, crudbridge.DataScopeFields, crudbridge.DataScopeFilter, crudbridge.InjectViewer, crudbridge.InjectViewerFromContext, crudbridge.InjectViewerFromIdentity, crudbridge.RegisterDataScope, crudbridge.SimpleViewer, crudbridge.ViewerFromContext, crudbridge.ViewerFromIdentity, fieldmaskutil.Filter, fieldmaskutil.FilterByFieldMask, fieldmaskutil.NestedMask, fieldmaskutil.NestedMaskFromPaths, fieldmaskutil.NilValuePaths, fieldmaskutil.NormalizeFieldMaskPaths, fieldmaskutil.NormalizePaths, fieldmaskutil.Overwrite, fieldmaskutil.OverwriteByFieldMask, fieldmaskutil.PathsFromFieldNumbers, fieldmaskutil.Prune, fieldmaskutil.PruneByFieldMask, fieldmaskutil.Validate, fieldmaskutil.ValidateFieldMask, grpcdiscovery.New, grpcdiscovery.Scheme, grpcdiscovery.UsesTarget, id.NewGUIDv4, id.NewGUIDv7, metricshttp.DefaultAddr, metricshttp.DefaultPath, metricshttp.Server, metricshttp.Start, middleware.Audit, middleware.AuditOption, middleware.AuditWithActionResolver, middleware.AuditWithAuditor, middleware.AuditWithMetrics, middleware.AuditWithObjectResolver, middleware.AuditWithSubjectResolver, middleware.Authn, middleware.AuthnOption, middleware.AuthnWithAuditor, middleware.Authz, middleware.AuthzOption, middleware.Chain, middleware.CircuitBreaker, middleware.CircuitBreakerOption, middleware.Defaulter, middleware.FromGin, middleware.FromServerContext, middleware.GinHandler, middleware.Handler, middleware.Header, middleware.InjectBoth, middleware.InjectNone, middleware.InjectTrace, middleware.InjectTraceIDOnly, middleware.InjectW3CTraceContext, middleware.IsFailureCode, middleware.Kind, middleware.KindGRPC, middleware.KindHTTP, middleware.LogTraceIDs, middleware.MatchWildcard, middleware.MessageValidator, middleware.Middleware, middleware.NewHTTPHeader, middleware.NewMetadataHeader, middleware.NewServerContext, middleware.NewTransporter, middleware.Observability, middleware.ObservabilityOption, middleware.ObservabilityWithDisableBodyLog, middleware.ObservabilityWithLogger, middleware.ObservabilityWithSkip, middleware.ObservabilityWithStream, middleware.ObservabilityWithTraceInjection, middleware.ObservabilityWithTracer, middleware.Passthrough, middleware.RateLimit, middleware.ReasonRateLimited, middleware.Recovery, middleware.ReleaseTransporter, middleware.RequestDefaulter, middleware.RequestID, middleware.RequestIDConfig, middleware.RequestIDHeaderKey, middleware.StreamServerInterceptor, middleware.Timeout, middleware.TraceIDHeaderKey, middleware.TraceInjectionMode, middleware.TraceParentHeaderKey, middleware.TraceStateHeaderKey, middleware.TransportOption, middleware.Transporter, middleware.UnaryServerInterceptor, middleware.Validator, middleware.WithActionResolver, middleware.WithHTTPRequest, middleware.WithObjectResolver, middleware.WithOpenCode, middleware.WithSubjectResolver, segment.At, segment.BuildFunc, segment.DependsOn, segment.Effect, segment.Key, segment.Kind, segment.New, segment.Opaque, segment.Opt, segment.Priority, segment.Reload, segment.Segments, segment.TeardownAfter, semconv.ActiveRequestAttrs, semconv.ErrorReasonKey, semconv.GRPCStatusCodeName, semconv.HTTPMetricAttrs, semconv.HTTPSpanAttrs, semconv.RPCAttrs, store.And, store.Cond, store.Contains, store.CopierMapper, store.DBProvider, store.DataScopeExprFunc, store.DataScopeFunc, store.DefaultPageSize, store.DefaultTenantFunc, store.Eq, store.ErrConflict, store.ErrInvalidToken, store.ErrMissingTenant, store.ErrNotFound, store.FromLogger, store.Gt, store.Gte, store.In, store.Like, store.Logger, store.Lt, store.Lte, store.Mapper, store.MaxPageSize, store.Ne, store.NewCopierMapper, store.NewStore, store.Nin, store.NopLogger, store.Option, store.Or, store.Paginator, store.PagingResult, store.Queryable, store.RegisterDataScope, store.RegisterDataScopeExpr, store.RegisterDataScopeExprWithDisposer, store.RegisterDataScopeWithDisposer, store.RegisterTenant, store.ResetDataScopes, store.Sort, store.SortDesc, store.Store, store.TenantValueFunc, store.UnregisterTenant, store.Where, store.WithLogger, store.WithMaxPageSize, store.WithPageSize, store.WithPlatformLevel, storeerr.ToBError, stringcase.ContainsFn, stringcase.IsSnakeCase, stringcase.SnakeCase, stringcase.Split, stringcase.SplitByNonAlphanumeric, stringcase.ToSnakeCase, stringcase.UpperSnakeCase, testkit.FreeAddr, validation.NewValidator, validation.RequestTypeName, validation.ValidPattern, validation.ValidRange, validation.ValidRequired, validation.Validator

> **上面 235 个「新增导出」都是转发壳，不是新实现**（ADR-0008）：17 个顶层包
> （`bald/audit`、`bald/authn`、`bald/store`、`bald/middleware` …）只有类型别名与函数转发，
> 真身仍在 `pkg/` 下，两边是同一类型。**`pkg/` 路径继续可用，没有迁移窗口**——
> 新增路径只是给「业务能力」一个正名入口，与 `app`/`assembly` 同一套路。
> 刻意不归位两类：`pkg/appkit*`（装配引擎，`app`/`assembly` 是它的门面）与 `pkg/metrics`
> （与顶层 `bald/metrics` 同名不同义：请求级 vs 传输级）。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.76.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.75.0

- `858218af` fix(broker)!: WithCodec 空名不再清空默认 codec（跨族一致性体检） **(breaking)**
- `7c7b4335` chore: 账目——retry 族选项体检（v0.74.0）

#### 迁移

- `858218af` broker.WithCodec("") 不再清空默认 codec（此前会把 Codec 置 nil，直到首次编解码才失败）。依赖「空名清空」的调用不存在——那是故障而非能力。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.75.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-10

### bald v0.74.0

- `e1182b41` fix(retry)!: 三处「非法值被静默改掉」改为构造期 panic；体检扩到 retry 族 **(breaking)**
- `62c400a3` chore: 账目——api 层选项体检与 OnRole 注册序修复（v0.73.0）

#### 迁移

- `e1182b41` retry.WithMaxAttempts(n<1) / WithBackupMaxRetries(n<1) / NewHedger(delay<=0) 现在 panic（此前静默回落或钳制）。修法：不重试写 WithMaxAttempts(1)；不对冲就不构造 Hedger；hedge delay 必须给正数。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.74.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.73.0

- `34a80512` fix(appkit)!: OnRole 在角色声明前应用改为 fail-fast；体检扩到 api 层 39 个 Option **(breaking)**
- `1319fdbe` chore: 账目——选项语义体检方法固化（875d5e73）
- `875d5e73` docs(bundle): 选项语义体检——三个问题 + 23 项结论 + 双向对账判据
- `71329dd9` chore: 账目——bundle Option 语义体检（v0.72.0 / cli v0.25.1）
- `9fd61d17` chore(release): 发布 cli v0.25.1（脚手架认证 TODO 提示）

#### 迁移

- `34a80512` 先 OnRole 后 WithRole 的声明现在会在计划期报错（此前静默丢弃包内选项）。修法二选一：把 WithRole 移到 OnRole 之前，或单角色应用删掉 OnRole（它永远不会落地）。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.73.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### cli v0.25.1

- `7d3bc42f` fix(cli): 脚手架认证 TODO 补齐「公开端点」提示——并让模板改动可发布
- `5f5aaf3b` chore(deps): cli 归位 bald v0.72.0
- `3ca2fa64` chore(release): 发布 bald v0.72.0（bundle.AuthzExternal + 授权姿态检查 + 模板 TODO 配套）
- `88d5a72e` chore(deps): cli 归位 bald v0.71.0
- `e23a136a` chore(deps): cli 归位 bald v0.70.0（宿主 require 于 tag 落地后归位）
- `e3268fd4` chore(deps): cli 归位 bald v0.69.2（宿主 require 于 tag 落地后归位）
- `fcce81b3` chore(deps): cli 归位 bald v0.69.1（宿主 require 于 tag 落地后归位）
- `16f94d86` chore(deps): cli 归位 bald v0.69.0 / bconf v0.35.0（宿主 require 于 tag 落地后归位）
- `9cf658aa` docs(adr6): 大版本 proto 裁剪清单升级为可机器校验（open-items 唯一依据）

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.25.1` | `bald` → `v0.72.0`, `bconf` → `v0.35.0`, `cobramcp` → `v0.5.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.72.0

- `3ca2fa64` chore(release): 发布 bald v0.72.0（bundle.AuthzExternal + 授权姿态检查 + 模板 TODO 配套）
- `f171c63b` feat(bundle)!: AuthzExternal + 授权姿态检查；修 Logging 后写覆盖失效 **(breaking)**
- `5cc51995` chore: 账目——真实消费者实跑与 bundle.AuthnExternal（v0.71.0）
- 新增导出声明：pkg/middleware/bundle.AuthzExternal

#### 迁移

- `f171c63b` 只注入 bundle.Authn() 而不表态授权的工程，升级后 Bundle.Verify() 会返回 AUTHZ_UNDECLARED。显式调用 Verify 并 fail-fast 的装配会在启动期失败（这是意图：缺授权层不该静默通过）；只依赖产出链告警的工程只会多一条 WARN，行为不变。修法二选一：bundle.Authz(<authorizer>) 接授权，或 bundle.AuthzExternal("授权在哪/为何不需要") 显式声明。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.72.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.71.0

- `2271d12b` feat(bundle): AuthnExternal——认证在域/路由组时不再误报「服务等同公开」
- `18a73dcf` chore: 账目——v0.70.0 发布记录与两类疑点核查
- 新增导出声明：pkg/middleware/bundle.AuthnExternal

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.71.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.70.0

- `652ee6c8` chore: 账目回填——§4.1 判据索引（e35ba59d）
- `e35ba59d` docs(judgments): 判据索引——从判据源码派生，不再手抄第二份清单
- `f71fed26` chore: 账目回填——v0.69 评审收口（做 1–4，其余不做）
- `7b3cb1b7` feat(appkit): 热更被拒要可见——BALD-E206 + Drift reload-rejected 行
- `b8b89435` feat(app): 第一周的两个动作收进 app 门面——Override + 段常量，godoc 列适配器
- `b5febf06` docs(dep-budget): 触发线写成两套口径——根模块维护成本 vs 最小消费者用户成本
- `25d73ae1` fix(appkit): 停旧/卸载按实例身份，不再按名字（ADR-0003 不变量）
- `39b80689` chore: 账目——第二条 CI flaky 修复与 v0.69.2 发布记录
- 新增导出声明：app.Override, app.SegmentLogger, app.SegmentPath, app.SegmentRegistry, app.SegmentServerGRPC, app.SegmentServerHTTP, errcode.CodeHotReloadRejected, pkg/appkit.DriftReloadRejected

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.70.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-09

### bald v0.69.2

- `ac40c8ac` fix(middleware/gin): 越预算判定改用 handler 结束时刻——修第二条 CI flaky
- `0c208fbc` chore: 账目——CI flaky 修复与 v0.69.1 发布记录

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.69.2` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.69.1

- `1f4cc2b9` fix(middleware/gin): 非正超时走确定性路径——修 CI flaky（TimeoutNonPositiveIsOmitted 偶发 200）
- `8f6effda` docs(open-items): 补 ADR-PKG 的「为什么」与三条重开触发线
- `368d668f` docs(adr): 更正三份 ADR 的发布状态 + 新增状态↔CHANGELOG 判据
- `aa4983da` chore: ADR-6 关闭——open-items 移除该行、执行记录回填、判据上限降到「非空」

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.69.1` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.69.0

- `7cf5de03` feat(bconf)!: 大版本 proto 裁剪——删除 21 个「声明有、实现无」的面并 reserved（ADR-6） **(breaking)**
- `3104e98e` feat(scripts): 存量消费者升级验证——P0-9 的第二条腿
- `7fefe627` chore: 账目——真实消费者已迁移到 v0.68.2（bald-admin e0db2b5）
- `80247e42` chore: 账目回填——真实消费者验证与 v0.68.2（cac5004e / 1801378a）

#### 迁移

- `7cf5de03` 旧配置里 server.{http3,graphql,tcp,udp,kcp,thrift,trpc, webtransport,hptimer,signalr,socketio,webrtc,machinery,redis_server,nats,mqtt, pulsar,activemq,azuresb,nsq,sqs} 这些段现在是未知键——装载期直接报错，删掉对应配置段即可启动；代码里引用 Server_Xxx/GetXxx() 的编译期报错同理。字段号与名字已 reserved，永不复活（旧号复活会让「旧配置被静默接受」重新具备条件）。

### bconf v0.35.0

- `7cf5de03` feat(bconf)!: 大版本 proto 裁剪——删除 21 个「声明有、实现无」的面并 reserved（ADR-6） **(breaking)**
- 移除导出声明 **(breaking)**：bconf/gen/go/bootstrap/v1.Server.GetActivemq, bconf/gen/go/bootstrap/v1.Server.GetAzuresb, bconf/gen/go/bootstrap/v1.Server.GetGraphql, bconf/gen/go/bootstrap/v1.Server.GetHptimer, bconf/gen/go/bootstrap/v1.Server.GetHttp3, bconf/gen/go/bootstrap/v1.Server.GetKcp, bconf/gen/go/bootstrap/v1.Server.GetMachinery, bconf/gen/go/bootstrap/v1.Server.GetMqtt, bconf/gen/go/bootstrap/v1.Server.GetNats, bconf/gen/go/bootstrap/v1.Server.GetNsq, bconf/gen/go/bootstrap/v1.Server.GetPulsar, bconf/gen/go/bootstrap/v1.Server.GetRedisServer, bconf/gen/go/bootstrap/v1.Server.GetSignalr, bconf/gen/go/bootstrap/v1.Server.GetSocketio, bconf/gen/go/bootstrap/v1.Server.GetSqs, bconf/gen/go/bootstrap/v1.Server.GetTcp, bconf/gen/go/bootstrap/v1.Server.GetThrift, bconf/gen/go/bootstrap/v1.Server.GetTrpc, bconf/gen/go/bootstrap/v1.Server.GetUdp, bconf/gen/go/bootstrap/v1.Server.GetWebrtc, bconf/gen/go/bootstrap/v1.Server.GetWebtransport, bconf/gen/go/bootstrap/v1.Server_Activemq, bconf/gen/go/bootstrap/v1.Server_Activemq.Descriptor, bconf/gen/go/bootstrap/v1.Server_Activemq.GetAddrs, bconf/gen/go/bootstrap/v1.Server_Activemq.GetCodec, bconf/gen/go/bootstrap/v1.Server_Activemq.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Activemq.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Activemq.Reset, bconf/gen/go/bootstrap/v1.Server_Activemq.String, bconf/gen/go/bootstrap/v1.Server_Azuresb, bconf/gen/go/bootstrap/v1.Server_Azuresb.Descriptor, bconf/gen/go/bootstrap/v1.Server_Azuresb.GetCodec, bconf/gen/go/bootstrap/v1.Server_Azuresb.GetConnectionString, bconf/gen/go/bootstrap/v1.Server_Azuresb.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Azuresb.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Azuresb.Reset, bconf/gen/go/bootstrap/v1.Server_Azuresb.String, bconf/gen/go/bootstrap/v1.Server_Graphql, bconf/gen/go/bootstrap/v1.Server_Graphql.Descriptor, bconf/gen/go/bootstrap/v1.Server_Graphql.GetAddr, bconf/gen/go/bootstrap/v1.Server_Graphql.GetTls, bconf/gen/go/bootstrap/v1.Server_Graphql.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Graphql.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Graphql.Reset, bconf/gen/go/bootstrap/v1.Server_Graphql.String, bconf/gen/go/bootstrap/v1.Server_Hptimer, bconf/gen/go/bootstrap/v1.Server_Hptimer.Descriptor, bconf/gen/go/bootstrap/v1.Server_Hptimer.GetGracefullyShutdown, bconf/gen/go/bootstrap/v1.Server_Hptimer.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Hptimer.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Hptimer.Reset, bconf/gen/go/bootstrap/v1.Server_Hptimer.String, bconf/gen/go/bootstrap/v1.Server_Http3, bconf/gen/go/bootstrap/v1.Server_Http3.Descriptor, bconf/gen/go/bootstrap/v1.Server_Http3.GetAddr, bconf/gen/go/bootstrap/v1.Server_Http3.GetTls, bconf/gen/go/bootstrap/v1.Server_Http3.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Http3.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Http3.Reset, bconf/gen/go/bootstrap/v1.Server_Http3.String, bconf/gen/go/bootstrap/v1.Server_Kcp, bconf/gen/go/bootstrap/v1.Server_Kcp.Descriptor, bconf/gen/go/bootstrap/v1.Server_Kcp.GetAddr, bconf/gen/go/bootstrap/v1.Server_Kcp.GetBlockCryptPassword, bconf/gen/go/bootstrap/v1.Server_Kcp.GetBlockCryptSalt, bconf/gen/go/bootstrap/v1.Server_Kcp.GetDataShards, bconf/gen/go/bootstrap/v1.Server_Kcp.GetParityShards, bconf/gen/go/bootstrap/v1.Server_Kcp.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Kcp.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Kcp.Reset, bconf/gen/go/bootstrap/v1.Server_Kcp.String, bconf/gen/go/bootstrap/v1.Server_Machinery, bconf/gen/go/bootstrap/v1.Server_Machinery.Descriptor, bconf/gen/go/bootstrap/v1.Server_Machinery.GetBrokerAddress, bconf/gen/go/bootstrap/v1.Server_Machinery.GetBrokerType, bconf/gen/go/bootstrap/v1.Server_Machinery.GetDb, bconf/gen/go/bootstrap/v1.Server_Machinery.GetResultBackendAddress, bconf/gen/go/bootstrap/v1.Server_Machinery.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Machinery.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Machinery.Reset, bconf/gen/go/bootstrap/v1.Server_Machinery.String, bconf/gen/go/bootstrap/v1.Server_Mqtt, bconf/gen/go/bootstrap/v1.Server_Mqtt.Descriptor, bconf/gen/go/bootstrap/v1.Server_Mqtt.GetAddrs, bconf/gen/go/bootstrap/v1.Server_Mqtt.GetCodec, bconf/gen/go/bootstrap/v1.Server_Mqtt.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Mqtt.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Mqtt.Reset, bconf/gen/go/bootstrap/v1.Server_Mqtt.String, bconf/gen/go/bootstrap/v1.Server_Nats, bconf/gen/go/bootstrap/v1.Server_Nats.Descriptor, bconf/gen/go/bootstrap/v1.Server_Nats.GetAddrs, bconf/gen/go/bootstrap/v1.Server_Nats.GetCodec, bconf/gen/go/bootstrap/v1.Server_Nats.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Nats.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Nats.Reset, bconf/gen/go/bootstrap/v1.Server_Nats.String, bconf/gen/go/bootstrap/v1.Server_Nsq, bconf/gen/go/bootstrap/v1.Server_Nsq.Descriptor, bconf/gen/go/bootstrap/v1.Server_Nsq.GetAddrs, bconf/gen/go/bootstrap/v1.Server_Nsq.GetCodec, bconf/gen/go/bootstrap/v1.Server_Nsq.GetLookupdAddrs, bconf/gen/go/bootstrap/v1.Server_Nsq.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Nsq.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Nsq.Reset, bconf/gen/go/bootstrap/v1.Server_Nsq.String, bconf/gen/go/bootstrap/v1.Server_Pulsar, bconf/gen/go/bootstrap/v1.Server_Pulsar.Descriptor, bconf/gen/go/bootstrap/v1.Server_Pulsar.GetAddrs, bconf/gen/go/bootstrap/v1.Server_Pulsar.GetCodec, bconf/gen/go/bootstrap/v1.Server_Pulsar.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Pulsar.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Pulsar.Reset, bconf/gen/go/bootstrap/v1.Server_Pulsar.String, bconf/gen/go/bootstrap/v1.Server_RedisServer, bconf/gen/go/bootstrap/v1.Server_RedisServer.Descriptor, bconf/gen/go/bootstrap/v1.Server_RedisServer.GetAddr, bconf/gen/go/bootstrap/v1.Server_RedisServer.GetCodec, bconf/gen/go/bootstrap/v1.Server_RedisServer.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_RedisServer.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_RedisServer.Reset, bconf/gen/go/bootstrap/v1.Server_RedisServer.String, bconf/gen/go/bootstrap/v1.Server_Signalr, bconf/gen/go/bootstrap/v1.Server_Signalr.Descriptor, bconf/gen/go/bootstrap/v1.Server_Signalr.GetAddr, bconf/gen/go/bootstrap/v1.Server_Signalr.GetCodec, bconf/gen/go/bootstrap/v1.Server_Signalr.GetNetwork, bconf/gen/go/bootstrap/v1.Server_Signalr.GetTls, bconf/gen/go/bootstrap/v1.Server_Signalr.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Signalr.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Signalr.Reset, bconf/gen/go/bootstrap/v1.Server_Signalr.String, bconf/gen/go/bootstrap/v1.Server_Socketio, bconf/gen/go/bootstrap/v1.Server_Socketio.Descriptor, bconf/gen/go/bootstrap/v1.Server_Socketio.GetAddr, bconf/gen/go/bootstrap/v1.Server_Socketio.GetCodec, bconf/gen/go/bootstrap/v1.Server_Socketio.GetNetwork, bconf/gen/go/bootstrap/v1.Server_Socketio.GetPath, bconf/gen/go/bootstrap/v1.Server_Socketio.GetTls, bconf/gen/go/bootstrap/v1.Server_Socketio.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Socketio.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Socketio.Reset, bconf/gen/go/bootstrap/v1.Server_Socketio.String, bconf/gen/go/bootstrap/v1.Server_Sqs, bconf/gen/go/bootstrap/v1.Server_Sqs.Descriptor, bconf/gen/go/bootstrap/v1.Server_Sqs.GetCodec, bconf/gen/go/bootstrap/v1.Server_Sqs.GetEndpoint, bconf/gen/go/bootstrap/v1.Server_Sqs.GetQueueUrl, bconf/gen/go/bootstrap/v1.Server_Sqs.GetRegion, bconf/gen/go/bootstrap/v1.Server_Sqs.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Sqs.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Sqs.Reset, bconf/gen/go/bootstrap/v1.Server_Sqs.String, bconf/gen/go/bootstrap/v1.Server_Tcp, bconf/gen/go/bootstrap/v1.Server_Tcp.Descriptor, bconf/gen/go/bootstrap/v1.Server_Tcp.GetAddr, bconf/gen/go/bootstrap/v1.Server_Tcp.GetByteOrder, bconf/gen/go/bootstrap/v1.Server_Tcp.GetTls, bconf/gen/go/bootstrap/v1.Server_Tcp.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Tcp.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Tcp.Reset, bconf/gen/go/bootstrap/v1.Server_Tcp.String, bconf/gen/go/bootstrap/v1.Server_Tcp_BIG, bconf/gen/go/bootstrap/v1.Server_Tcp_BYTE_ORDER_UNSPECIFIED, bconf/gen/go/bootstrap/v1.Server_Tcp_ByteOrder, bconf/gen/go/bootstrap/v1.Server_Tcp_ByteOrder.Descriptor, bconf/gen/go/bootstrap/v1.Server_Tcp_ByteOrder.Enum, bconf/gen/go/bootstrap/v1.Server_Tcp_ByteOrder.EnumDescriptor, bconf/gen/go/bootstrap/v1.Server_Tcp_ByteOrder.Number, bconf/gen/go/bootstrap/v1.Server_Tcp_ByteOrder.String, bconf/gen/go/bootstrap/v1.Server_Tcp_ByteOrder.Type, bconf/gen/go/bootstrap/v1.Server_Tcp_ByteOrder_name, bconf/gen/go/bootstrap/v1.Server_Tcp_ByteOrder_value, bconf/gen/go/bootstrap/v1.Server_Tcp_LITTLE, bconf/gen/go/bootstrap/v1.Server_Thrift, bconf/gen/go/bootstrap/v1.Server_Thrift.Descriptor, bconf/gen/go/bootstrap/v1.Server_Thrift.GetAddr, bconf/gen/go/bootstrap/v1.Server_Thrift.GetBufferSize, bconf/gen/go/bootstrap/v1.Server_Thrift.GetBuffered, bconf/gen/go/bootstrap/v1.Server_Thrift.GetFramed, bconf/gen/go/bootstrap/v1.Server_Thrift.GetProtocol, bconf/gen/go/bootstrap/v1.Server_Thrift.GetTls, bconf/gen/go/bootstrap/v1.Server_Thrift.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Thrift.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Thrift.Reset, bconf/gen/go/bootstrap/v1.Server_Thrift.String, bconf/gen/go/bootstrap/v1.Server_Trpc, bconf/gen/go/bootstrap/v1.Server_Trpc.Descriptor, bconf/gen/go/bootstrap/v1.Server_Trpc.GetAddr, bconf/gen/go/bootstrap/v1.Server_Trpc.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Trpc.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Trpc.Reset, bconf/gen/go/bootstrap/v1.Server_Trpc.String, bconf/gen/go/bootstrap/v1.Server_Udp, bconf/gen/go/bootstrap/v1.Server_Udp.Descriptor, bconf/gen/go/bootstrap/v1.Server_Udp.GetAddr, bconf/gen/go/bootstrap/v1.Server_Udp.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Udp.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Udp.Reset, bconf/gen/go/bootstrap/v1.Server_Udp.String, bconf/gen/go/bootstrap/v1.Server_Webrtc, bconf/gen/go/bootstrap/v1.Server_Webrtc.Descriptor, bconf/gen/go/bootstrap/v1.Server_Webrtc.GetAddr, bconf/gen/go/bootstrap/v1.Server_Webrtc.GetCodec, bconf/gen/go/bootstrap/v1.Server_Webrtc.GetNetwork, bconf/gen/go/bootstrap/v1.Server_Webrtc.GetPath, bconf/gen/go/bootstrap/v1.Server_Webrtc.GetTls, bconf/gen/go/bootstrap/v1.Server_Webrtc.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Webrtc.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Webrtc.Reset, bconf/gen/go/bootstrap/v1.Server_Webrtc.String, bconf/gen/go/bootstrap/v1.Server_Webtransport, bconf/gen/go/bootstrap/v1.Server_Webtransport.Descriptor, bconf/gen/go/bootstrap/v1.Server_Webtransport.GetAddr, bconf/gen/go/bootstrap/v1.Server_Webtransport.GetTls, bconf/gen/go/bootstrap/v1.Server_Webtransport.ProtoMessage, bconf/gen/go/bootstrap/v1.Server_Webtransport.ProtoReflect, bconf/gen/go/bootstrap/v1.Server_Webtransport.Reset, bconf/gen/go/bootstrap/v1.Server_Webtransport.String

#### 迁移

- `7cf5de03` 旧配置里 server.{http3,graphql,tcp,udp,kcp,thrift,trpc, webtransport,hptimer,signalr,socketio,webrtc,machinery,redis_server,nats,mqtt, pulsar,activemq,azuresb,nsq,sqs} 这些段现在是未知键——装载期直接报错，删掉对应配置段即可启动；代码里引用 Server_Xxx/GetXxx() 的编译期报错同理。字段号与名字已 reserved，永不复活（旧号复活会让「旧配置被静默接受」重新具备条件）。

> **怎么读上面那串移除清单**：219 条导出不是 219 个独立决策——它们全部由**21 个面**的删除派生
> （每面约 10 个：`Server_Xxx` 结构体、`GetXxx()`、`Descriptor`/`ProtoReflect`/`Reset`/`String`，
> 以及 `Tcp.ByteOrder` 之类的嵌套枚举）。判定标准只有一条：**你代码里出现过 `bootstrapv1.Server_Xxx`
> 或 `GetXxx()`**，就是这次受影响的调用点；改法见上方迁移段（删配置段 / 不再引用）。
>
#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.69.0` | `bconf` → `v0.35.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-08

### bald v0.68.2

- `cac5004e` fix(appkit): 根包 Route 改为 api.Route 的别名（真实消费者验证发现）

> **本批 fix 的消费者含义**：`pkg/appkit.Route` 此前是独立类型（词汇下沉漏了等号），于是生成物里的 `routes` 清单（`[]appkit.Route`）与 `Domain.RouteTable` 的 `[]api.Route` 不兼容——**任何用生成器产出的域在升级后都会编译失败**。本版把它改为别名（`type Route = api.Route`），旧代码无需改动即可升级。此缺陷由真实消费者（bald-admin）从 v0.60 升级到 v0.68.x 的实测暴露，仓内测试无法覆盖（生成物与 Domain 只在消费者工程相遇）。
>
#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.68.2` | `bconf` → `v0.34.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.68.1

- `bab1749c` chore: 账目回填——审查报告 36 条销账 + ADR-0007（bd8b0dfa）
- `bd8b0dfa` docs(adr): ADR-0007 冻结 Plan/Build/Cleanup 语义（九、十节销账的最后一个 ✅）
- `3a6c74ce` chore: 账目回填——ADR-0006 裁决（f79e7768），NACOS-SNAPSHOT 关闭
- `f79e7768` docs(adr): ADR-0006 裁决 Nacos 快照静默的边界——保留能力、显式化不可观测性
- `bdbfc099` chore: 账目回填——ADR-6 裁剪清单可机器校验（9cf658aa）
- `9cf658aa` docs(adr6): 大版本 proto 裁剪清单升级为可机器校验（open-items 唯一依据）
- `7232368a` chore: 账目回填——ADR-0004 二期收口（e41249df / 22964079），Q2 候补 1–7 全部有结论
- `22964079` docs(adr): ADR-0004 二期收口——logger 一半已落地（含所有权修复）、audit 一半经核实不在范围
- `e41249df` fix(appkit): logger 槽的还原要有所有权（ADR-0004 二期收口）
- `9343393b` chore: 账目回填——概念层闭环（6680c242），下一轮起点 ADR-0004 二期
- `6680c242` docs(概念): 补「生命周期」页——计划/构建/启动/协调/停机五个动词
- `4d373099` docs(stability): Experimental 档加准入约束——ADR-0004 二期收口前不再新增条目
- `16c17649` chore: 账目回填——外部评审收口（c7a06a04 / 88cfda7d）
- `88cfda7d` docs: WithCodecs 语义收紧进累积表；并发不变量写进 ADR（评审收口）
- `c7a06a04` fix(appkit): 协调轮次串行 + 替换与停机互斥（ADR-0003 并发不变量）
- `52870639` chore: 账目回填——bald v0.68.0 / cli v0.25.0 发布记录（6d5187a8 / 7a8f3d84）
- `7a8f3d84` chore(release): 发布 cli v0.25.0（CHANGELOG）

> **本批两条 fix 的运行时含义**（工具有时只列标题，这里补清，便于升级前判断影响面）：
> - `c7a06a04` 协调轮次串行 + 替换与停机互斥：修复两类此前可复现的运行时缺陷——配置变更时同一节点可能被两轮协调重入（可造出两个在役候选）；停机与替换交叠时归属表可指向已 Dispose 实例。升级后**正常路径行为不变**；只有在「停机期间仍触发替换」的路径上，会得到明确的拒绝错误（而非静默错乱）。
> - `e41249df` logger 槽还原所有权：多 App 同进程场景下，一个 App 启动失败不再把另一个在跑 App 的全局日志后端抹成静默。单 App 部署无可见变化。
>
#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.68.1` | `bconf` → `v0.34.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### cli v0.25.0

- `ab880fdf` chore(codegen): 生成树的库锚点跟进 v0.68.0
- `186e8f41` feat(cli): add domain 支持连字符域名——goName 驼峰化 + goPkgSeg 下划线化
- `fd8e6494` feat(cli): 顶层 check/plan/doctor——自证、装配计划与诊断（Q2 候补 2 第三刀）
- `1eee399d` feat(cli): bald add domain——既有生成树一步加业务域（Q2 候补 2 第二刀）
- `74f8f33e` feat(cli): bald new——空目录一步起服务（Q2 候补 2 首刀）
- `6726dc7e` feat(api,assembly): 段路径类型化——SegmentPath 命名类型 + proto 派生常量 + BizSegment（ADR-0002 / Q2 候补 1） **(breaking)**

#### 迁移

- `6726dc7e` Provider.Segments() 返回 []api.SegmentPath（原 []string）、 OverrideSegment 首参为 api.SegmentPath（原 string）、SegmentOverride.Path 为 api.SegmentPath。传 string 变量的调用点需显式转换（api.SegmentPath(s)）或改用框架段常量；字面量调用点零影响。迁移段随下个 minor CHANGELOG 发布。

> 上条末尾的「下个 minor」即本次发布的 `bald v0.68.0`：迁移细则（含哪些签名换了类型、哪类调用点需要显式转换）见今日同批的 **bald v0.68.0** 小节。CLI 侧另有两条使用面变化值得知道：`bald new` / `bald add domain` / 顶层 `check`·`plan`·`doctor` 四个新入口，以及生成树锚点跟进 `v0.68.0`（新 `bald new` 落的树 require 本版库）。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.25.0` | `bald` → `v0.57.0`, `bconf` → `v0.33.1`, `cobramcp` → `v0.5.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.68.0

- `b8f55f94` chore: 账目回填——候补 4 关闭（b2778897）
- `b2778897` docs(adr): 候补 4 裁决——根适配器包不做 Provider 门面（ADR-0005）
- `d6a12703` chore: 账目回填——一期档位归属与符号判据（379f9662）
- `379f9662` docs(stability): 一期新增公开面纳入档位 + 符号存在性判据
- `43e114de` chore: 账目回填——transport 族作用域 codec 接入（700ec32b）
- `700ec32b` feat(transport): 作用域 codec 接入 websocket/sse/asynq——一期覆盖补全（ADR-0004）
- `9794ee21` chore: 账目回填——候补 5 一期收口（88562573）
- `88562573` feat(broker): 作用域 codec 接入 broker 族——WithCodecs 不再只是读取口（ADR-0004 一期收口）
- `d136ac01` chore: 账目回填——框架日志读侧跟随 App（a8e33a75）
- `a8e33a75` feat(log,appkit): 框架日志读侧跟着 App 走——ctx 挂来源而非实例（ADR-0004 一期第 2 步）
- `ae184aa3` chore: 账目回填——容器与 Runtime 四件读取口（d7cb07a5）
- `d7cb07a5` feat(appkit): App 作用域运行时容器 + Runtime 四件读取口（ADR-0004 一期第 3 步）
- `8de6d332` chore: 账目回填——encoding 注册表实例化（e333a588）
- `e333a588` feat(encoding): 注册表实例化——容器可持有编码表（ADR-0004 一期第 1 步前半）
- `186e70b3` chore: 账目回填——候补 6/7 收口与候补 4 挂账（c37ff557）
- `c37ff557` feat(docscheck): 门面快照扩面到 transport + 发布单元拆分裁决（候补 6/7）
- `8173d07e` chore: 账目回填——Reconcile 五策略收口提交号（2c8b2282）
- `2c8b2282` feat(appkit): Reconcile 五策略收口——超时原语/并发压测/折叠判据/错误码（ADR-0003 未做项清零）
- `3348691b` chore: 修正账目笔误（normalizeNode）
- `3d7aae26` chore: 账目回填——Reconcile 五策略与 Replace 原子切换（a7283bf1）
- `a7283bf1` feat(appkit): Reconcile 五策略与 Replace 原子切换（ADR-0003 / Q2 候补 3）
- `56d516e9` chore: 账目回填——连字符域名标识符派生（186e8f41），待修项关闭
- `186e8f41` feat(cli): add domain 支持连字符域名——goName 驼峰化 + goPkgSeg 下划线化
- `e9671ef4` chore: 账目回填——顶层 check/plan/doctor 执行记录（fd8e6494）
- `fd8e6494` feat(cli): 顶层 check/plan/doctor——自证、装配计划与诊断（Q2 候补 2 第三刀）
- `9887cc14` chore: 账目回填——bald add domain 执行记录（1eee399d）
- `1eee399d` feat(cli): bald add domain——既有生成树一步加业务域（Q2 候补 2 第二刀）
- `4e501c5e` chore: 账目回填——bald new 落地记录（74f8f33e）
- `74f8f33e` feat(cli): bald new——空目录一步起服务（Q2 候补 2 首刀）
- `6fea1279` chore: 账目回填——ADR-0002 实现提交号（6726dc7e）
- `6726dc7e` feat(api,assembly): 段路径类型化——SegmentPath 命名类型 + proto 派生常量 + BizSegment（ADR-0002 / Q2 候补 1） **(breaking)**
- `c497f8f1` docs: 季度复盘——§10 四条判据逐条实测全绿（W12 收口，Q1 全季完成）
- `55210803` chore: 账目回填 P1-8 提交号（d6ca0a5e）
- `d6ca0a5e` docs: Q2 立项三份 ADR 草案（P1-8，Q1 排期收口）
- `7928e545` feat(appkit): doctor --json 机读诊断契约，DX-17-DOCTOR-JSON 关闭（P1-5 收口）
- `3f239bca` docs: README 回到产品入口，细节按主题下沉（外部评审修正）
- `43dc4841` chore: 清掉误入库的 Windows 缓存文件，并加 gitignore 守卫
- `3a39d164` chore(release): 发布 cli v0.24.0（gen --check --json、角色解析带码）
- 新增导出声明：assembly.BizSegment, assembly.ProviderID, assembly.SegmentLogger, assembly.SegmentPath, assembly.SegmentRegistry, assembly.SegmentServerGRPC, assembly.SegmentServerHTTP, broker.CodecFromRegistry, broker.WithCodecResolved, broker/kafka/contract.ProviderWithRegistry, broker/rabbitmq/contract.ProviderWithRegistry, encoding.DefaultRegistry, encoding.NewRegistry, encoding.Registry, encoding.Registry.Get, encoding.Registry.MustRegister, encoding.Registry.Names, encoding.Resolve, errcode.CodeStrategyMixed, log.FromContext, log.LoggerFromContext, log.LoggerSource, log.WithLoggerSource, pkg/appkit.App.Auditor, pkg/appkit.App.Codecs, pkg/appkit.App.CurrentLogger, pkg/appkit.App.Logger, pkg/appkit.App.Metrics, pkg/appkit.DriftRejected, pkg/appkit.ReconcileCtx.Replace, pkg/appkit/api.HealthCheckTimeouter, pkg/appkit/api.HealthChecker, pkg/appkit/api.ReloadReject, pkg/appkit/api.RuntimeDeps, pkg/appkit/api.SegmentLogger, pkg/appkit/api.SegmentPath, pkg/appkit/api.SegmentPathsToStrings, pkg/appkit/api.SegmentRegistry, pkg/appkit/api.SegmentServerGRPC, pkg/appkit/api.SegmentServerHTTP, pkg/appkit/api.Strategy, pkg/appkit/api.Strategy.MarshalText, pkg/appkit/api.Strategy.String, pkg/appkit/api.Strategy.UnmarshalText, pkg/appkit/api.StrategyInPlace, pkg/appkit/api.StrategyReplace, pkg/appkit/api.WithCodecs, transport/asynq.WithCodecInstance, transport/asynq/contract.WithCodecs, transport/sse.WithCodecInstance, transport/sse/contract.WithCodecs, transport/websocket.WithCodecInstance, transport/websocket/contract.WithCodecs

#### 迁移

- `6726dc7e` Provider.Segments() 返回 []api.SegmentPath（原 []string）、 OverrideSegment 首参为 api.SegmentPath（原 string）、SegmentOverride.Path 为 api.SegmentPath。传 string 变量的调用点需显式转换（api.SegmentPath(s)）或改用框架段常量；字面量调用点零影响。迁移段随下个 minor CHANGELOG 发布。

> **语义收紧（本区间的提交都没带 `!` 或 `BREAKING CHANGE:` 页脚，所以工具不会给这些条目挂 (breaking) 徽标，破面只能在此显式写）**：`api.WithCodecs(r)` 此前是**配了不生效**——表被 App 持有，但没有任何适配器消费它，实际 codec 一律来自全局表。本批让它对段驱动 Provider 真正生效（broker 的 kafka / rabbitmq、transport 的 websocket / sse / asynq），解析语义是「`r` 非 nil 时只看 `r`，缺名返回 nil，**不跨表回退**」。
>
> 影响面只有一类工程：**给 `WithCodecs` 传了表，但表里没有该适配器需要的 codec（默认名 `json`）**。此前它静默回退全局表因而能跑，本批起启动期 fail-fast（`codec is nil (nothing registered); register one via encoding.MustRegister`）。这是有意为之——配置写了 A 却实际用 B 正是本批要消灭的静默失效（J9）。
>
> 迁移两条，任选其一：**①** 把需要的 codec 注册进那张表（`r.MustRegister(json.New())`）；**②** 不传 `WithCodecs`（`r` 为 nil 即完整回退全局表，行为与本批之前一致）。未使用 `WithCodecs` 的工程零影响；业务侧直接 `NewServer(..., WithCodec(name))` 的函数式接线不在本批范围，仍按全局表解析。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.68.0` | `bconf` → `v0.34.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-06

### cli v0.24.0

- `11e2361e` feat: 错误码注册表 + gen --check --json；门面 API 快照门禁（P1-5 / P1-6）
- `3321c38c` fix(codegen): tag 存在性判据在浅克隆里显式跳过
- `fc7f8809` test(codegen): 库锚点判据放宽为「已发布且不超前」，去掉文档发版的连带跳版

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.24.0` | `bald` → `v0.57.0`, `bconf` → `v0.33.1`, `cobramcp` → `v0.5.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.67.0

- `11e2361e` feat: 错误码注册表 + gen --check --json；门面 API 快照门禁（P1-5 / P1-6）
- `e51d2609` docs: 稳定性分级与 P1 账目回填（P1-7 / P1-9）
- `7999836d` chore(release): 发布 cli v0.23.0（生成树从门面起步 + 角色枚举）
- 新增导出声明：errcode.All, errcode.Code, errcode.CodeAssemblyFailed, errcode.CodeBadOverride, errcode.CodeConfigLoad, errcode.CodeDuplicateSegment, errcode.CodeEmptyAssembly, errcode.CodeGenDrift, errcode.CodeGenSpecInvalid, errcode.CodePlanCompile, errcode.CodeProviderBuild, errcode.CodeUnconsumedSeg, errcode.CodeUnknownKey, errcode.CodeUnknownRole, errcode.Entry, errcode.Error, errcode.Error.Error, errcode.Error.Unwrap, errcode.From, errcode.Lookup, errcode.MustLookup, errcode.Wrap, errcode.WrapIf

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.67.0` | `bconf` → `v0.34.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### cli v0.23.0

- `8b9ced74` feat(codegen): 角色改成类型化枚举，未知角色报可用清单（P1-4）
- `08630e69` feat(codegen): 生成树改从 app 门面起步，quickstart 同步（P1-3）
- `367cb997` test(codegen): buf 缓存钉到模块目录之外（关闭 BUF-CRUD-BUILD）

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.23.0` | `bald` → `v0.57.0`, `bconf` → `v0.33.1`, `cobramcp` → `v0.5.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.66.0

- `08630e69` feat(codegen): 生成树改从 app 门面起步，quickstart 同步（P1-3）

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.66.0` | `bconf` → `v0.34.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.65.0

- `ad381c89` feat: 公开门面 assembly 与 app（P1-1 / P1-2）
- `f21f96d5` fix(ci): 消费者停机腿的 stopped 断言按生成树锚定的库版本启用
- `d992e8ed` docs: 关闭 SHUTDOWN-STOPPED-LOG 与 BUF-CRUD-BUILD
- `07829fbb` fix(appkit): logger 改成 Run 退出时最后关闭（关闭 SHUTDOWN-STOPPED-LOG）
- `073275a6` fix(ci): 消费者停机腿改判可观测语义，登记 SHUTDOWN-STOPPED-LOG
- `c5b824fd` docs: 回填 v0.64.0 / cli v0.22.0 发布结果（ADR-0001 与排期）
- `a7acaa33` chore(release): 发布 cli v0.22.0（生成树锚点修复 + 迁移小节 + 命令面判据）
- 新增导出声明：app.ConfigFile, app.Domain, app.MustRun, app.Option, app.Run, app.Standard, app.StrictContract, app.WatchConfigFile, app.WithGRPC, app.WithHTTP, app.WithHealth, app.WithRole, assembly.ApplyScope, assembly.Cleanup, assembly.Node, assembly.Option, assembly.OverrideSegment, assembly.Phase, assembly.Plan, assembly.PlanScope, assembly.Product, assembly.Products, assembly.Provider, assembly.Providers, assembly.ReloadPolicy, assembly.ReloadReconcile, assembly.ReloadRestart, assembly.ReloadStatic, assembly.Segment, assembly.SegmentOverride

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.65.0` | `bconf` → `v0.34.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### cli v0.22.0

- `77eb7178` chore(codegen): 生成树的库锚点跟进 v0.64.0
- `6a358e32` fix(release): API 差分排在「迁移」小节之前
- `087e0f33` fix(release): 迁移说明的中文续行不再插空格
- `e04b951d` feat(release): CHANGELOG 破坏性变更单列「迁移」小节（P0-13 前置）
- `6a1c3b76` feat(appkit)!: 同段多声明默认报错，覆盖走 api.OverrideSegment（P0-11） **(breaking)**
- `3c762076` fix(codegen): 生成树 go.mod 锚定根模块——修复外部消费者 tidy 失败（P0-9）
- `015bf030` docs: 命令面与依赖各立一份清单并接机器判据（P0-7）；ADR 模板与首份 ADR（P0-8）
- `715db630` docs: 文档分层落地——中文骨架 + 6 份历史账目迁出（P0-4）

#### 迁移

- `6a1c3b76` 同一契约段被两个 Provider 声明时，Compile 直接报错；此前是静默末者胜，不再可用。迁移：给接管方在装配选项里加一行 api.OverrideSegment("<段路径>", "<为什么替换>")（例如 server.http / logger）；不打算接管则删掉重复的那个 Provider，或从 appspec.json 关掉该面。报错文本会列出两个声明者并给出可直接粘贴的该行片段。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.22.0` | `bald` → `v0.57.0`, `bconf` → `v0.33.1`, `cobramcp` → `v0.5.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.64.0

- `37e198ac` fix(docscheck): 依赖面基线判据在发布形态副本里跳过
- `bdf88b09` docs(排期): 回填 P0-9…P0-12 与 P0-13 前置状态
- `250c0403` docs: README 第一步与消费者判据逐字对齐（P0-12）
- `6a1c3b76` feat(appkit)!: 同段多声明默认报错，覆盖走 api.OverrideSegment（P0-11） **(breaking)**
- `87c8f5ea` feat(dep-budget): 依赖面基线入仓并接判据（P0-10）
- `3c762076` fix(codegen): 生成树 go.mod 锚定根模块——修复外部消费者 tidy 失败（P0-9）
- `015bf030` docs: 命令面与依赖各立一份清单并接机器判据（P0-7）；ADR 模板与首份 ADR（P0-8）
- `b5b13e6d` docs: 用户文档清掉内部批次号，依赖口径改四发布单元（P0-6）
- `27143c3a` docs: current-architecture 只写现状，历史叙述整份留档（P0-5）
- `715db630` docs: 文档分层落地——中文骨架 + 6 份历史账目迁出（P0-4）
- `6a40fc8a` docs: 架构优化排期（Q1 12 周 / 28.5 人日）
- `f2ba994e` docs: README 第一屏改为用户任务视角（P0-3 v1）
- `b8652af5` docs: 补治理文件与 PR/issue 模板（P0-2）
- `722182a2` chore: 补 Apache-2.0 LICENSE（版权主体 kalandramo）
- `f4fb4f2a` docs：架构优化文档
- `64f48774` chore(release): 发布 cli v0.21.2（段 9 码模板与门禁判据批次，零 replace 宿主）
- 新增导出声明：pkg/appkit/api.OverrideSegment, pkg/appkit/api.SegmentOverride

#### 迁移

- `6a1c3b76` 同一契约段被两个 Provider 声明时，Compile 直接报错；此前是静默末者胜，不再可用。迁移：给接管方在装配选项里加一行 api.OverrideSegment("<段路径>", "<为什么替换>")（例如 server.http / logger）；不打算接管则删掉重复的那个 Provider，或从 appspec.json 关掉该面。报错文本会列出两个声明者并给出可直接粘贴的该行片段。

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.64.0` | `bconf` → `v0.34.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-12-05

### cli v0.21.2

- `c6adfff6` style(cli): appspec_gen/iostreams_guard gofmt 对齐漂移清理（无逻辑改动）
- `1ffee68c` refactor(gates): .arch.json 九层重划 + archgate 嵌套前缀判据（SEG9-A1 执法面）
- `480e5ef4` refactor(cli): codegen 模板发射 api 词汇 import——脚手架与段 9 词汇下沉同源
- `e6b4d58d` docs(convention): 装配纪律卡新增 assembly-r11——段驱动契约 Provider 经 segment.New 派生节点元数据
- `f103fc9b` fix(governance): 治理资产门禁化与开放项清单
- `660062c8` fix(codegen): 接线 broker.rabbitmq 并将同源守卫改为双向判据
- `0620a20b` fix(codegen): 封堵 layout 路径穿越并加写读侧边界守卫
- `3df9e1e2` experiment: 段8批1（S1/S2）wiring 蒸馏卡 r01 机制换代 + 本批 gofmt：r01 从『context key 读写同源』（引用已删除的三个 *ContextWithValue helper）重写为 Family 同源口径——三个 options 面互不相通、跨面读是编译错误，段 7 Family 迁移已把『19 键错读』缺陷类结构性消灭；option_wiring_test.go gofmt（段 7 批 3 引入的格式债）。2。     hyp: 缺陷类被类型系统消灭后，记录它的蒸馏卡必须随机制换代否则误导新代码     next: 批 2（S3/S4）：Family 并发语义注释 + waitCtx 滞留边界     rollback: 卡与格式各自独立 Result: {"metric":2,"metrics":{"s1_card_stale_helpers":0,"s2_gofmt_dirty":0},"asi":{"hypothesis":"蒸馏卡随机制换代","next_action_hint":"批 2 注释补齐","rollback":"卡与格式独立"}}
- `95188a26` experiment: 批1（D01/D02）cli 幽灵 require 归位 + example 死 replace 清除：appspec_tmpl 的 bald/log、bald/transport/mcp import 实为模板字符串（cli 从不真 import 嵌套 module），v0.6.1 两条 require 是 dx-flatten 收口漏网的永久冻结快照（仓内已无 log/go.mod，该路径无法再发版）；tidy 落 github.com/kalandramo/bald v0.57.0 // indirect（cobramcp v0.5.0 传递，N-1 归位惯例）；_example/bald/go.mod 死 replace（指向非 module 目录 ../../bconfig）删除。配套收口 S2 拓扑闸门：TestAggregateRootRequiresAreIntentional 改 requiresModulePathDirectly——无 // indirect 标记才算入边，闸门语义反而更精确（幽灵在时把记账行掩盖成『无入边』）。12→10。     hyp: 幽灵 require 是 S2 闸门误判的根因——闸门写在幽灵还在的时代，把 indirect 记账行也当入边     next: 批 2（D03）：框架契约总览 §0 模块表/依赖图旧口径刷新为 4 发布单元；改完跑 docscheck 全量     rollback: 闸门改动 requiresModulePathDirectly 独立成函数可回滚；go.mod 两处编辑独立
- `824d8364` chore(deps): cli 归位 bconf v0.33.1（v0.61.0 批次工具宿主延期项）
- `19603477` docs(convention): 新增 wiring 蒸馏卡——接线贯通纪律（审计批7）

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `cli` | `v0.21.2` | `bald` → `v0.57.0`, `bconf` → `v0.33.1`, `cobramcp` → `v0.5.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

### bald v0.63.0

- `dffc9b2f` docs(architecture): §12.2 归因更正——cli published 红灯真因是提交不自洽而非发布次序（CI 1d5d4b20 实证）
- `2c98da78` fix(docscheck): go.work 跟踪判据在无 git 检出（发布形态副本）跳过
- `5dec5efa` fix(ci): 发布形态门禁在副本内自补 go.sum，解开与 tidy 门的互斥（cobramcp published 红灯根因）
- `8eced727` refactor(assembly): 待修五项收口（SEG9-A5…A10，用户指令不留尾巴）
- `2530688c` docs: 词汇下沉与九层归位的叙述收口 + risk-review §12 收账
- `1ffee68c` refactor(gates): .arch.json 九层重划 + archgate 嵌套前缀判据（SEG9-A1 执法面）
- `d379da8d` refactor(assembly): 九驱动归位 bconfig/<x>/contract，内置 server 面拆到 pkg/appkit/backends（SEG9-A1/A4）
- `b4af7c08` docs(architecture): 行号引用随 api 搬家重对位
- `f872ef18` refactor(appkit): 装配词汇下沉 pkg/appkit/api——contract 依赖引擎的 42 条反向边清零（SEG9-A2/A3）
- `69eb1574` docs(architecture): 段 9 架构复审发现登记——risk-review §11 + 开放项清单 SEG9-A1…A10
- `69ae1960` docs(architecture): 架构文档的 appkit.go 行号引用随文件拆分重新对位
- `f0c4b18e` fix(archgate): 测试源码扫描改用 ParseFile，清掉 ParseDir 弃用告警
- `ba697c14` docs(architecture): ADR-8 补记合并 R-5 后的 appkit.go 行数（653 → 707）
- `9be5277e` refactor(broker): brokerprovider 内核改为 segment.New 的薄适配层
- `e6b4d58d` docs(convention): 装配纪律卡新增 assembly-r11——段驱动契约 Provider 经 segment.New 派生节点元数据
- `b7628ca6` docs(guide): Provider 接入指南随段 9 换代——非服务器后端改用 segment.New 范本
- `39bd6b46` refactor(appkit): 注释随机制换代——清理 assemble 重构后残留的 kitOpts/curCleanup 引用（9 处，仅注释）
- `0fe6caf2` docs: 能力地图纠正 Registry 基座口径（bootstrap 已无注册表载体）+ ADR-8 记录 appkit.go 余量收口
- `5e2aeaa2` docs: 同步段9架构收敛后的内部符号口径（CleanupFrom / loggerSlot / reconcileState）
- `27ea91cf` experiment: 段9批8（D7）按职责拆分 pkg/appkit/appkit.go 巨型文件（ADR-8 挂账余量）——配置装载/flag 绑定与 config.Store 生命周期抽至 config_load.go，端点就绪等待与实例注册/反注册抽至 registry_lifecycle.go，appkit.go 回归 App 结构、Option 构造器与 Run/停机编排主线。961→653 行。1→0——段 9 架构收敛闭环。     hyp: 文件边界应与职责边界重合，装载与注册各自成文件后编排主线可一屏读完     next: 全套硬门禁（lint/race/vuln/acceptance/example）后收段     rollback: 纯文件移动，独立可回滚 Result: {"metric":0,"metrics":{"d1_copylocks_bypass":0,"d2_handwritten_contract_plans":0,"d3_assemble_decl_roundtrip":0,"d4_app_god_struct_locks":0,"app_direct_mutexes":2,"d5_logger_slot_and_cleanup_dup":0,"d6_bundle_closer_and_stale_ref":0,"d7_appkit_god_file":0,"appkit_go_lines":653},"asi":{"hypothesis":"文件边界与职责边界重合","next_action_hint":"全套硬门禁后收段","rollback":"纯文件移动可回滚"}}
- `18d56201` experiment: 段9批7（D6）bundle 双契约桥 closerGroup 收敛 + mech/registry.go 过期注释清理——FromMiddleware/FromGRPCMiddleware 共用 closerGroup 消除重复清理聚合闭包，mech/registry.go 注释去掉对已删除旧注册表文件的引用。2→1。     hyp: 契约桥的共享资源释放样板与过期注释同属可读性噪声，抽小类型即可双消     next: 批8（D7）：按职责边界拆分 pkg/appkit/appkit.go（ADR-8 挂账余量，961→≤700 行）     rollback: 两文件独立可回滚 Result: {"metric":1,"metrics":{"d1_copylocks_bypass":0,"d2_handwritten_contract_plans":0,"d3_assemble_decl_roundtrip":0,"d4_app_god_struct_locks":0,"app_direct_mutexes":2,"d5_logger_slot_and_cleanup_dup":0,"d6_bundle_closer_and_stale_ref":0,"d7_appkit_god_file":1,"appkit_go_lines":961},"asi":{"hypothesis":"契约桥清理聚合抽closerGroup、去过期注释","next_action_hint":"批8(D7) 拆分appkit.go巨型文件","rollback":"两文件独立可回滚"}}
- `927e3c2f` experiment: 段9批6（D4）按正交子系统分解 App God-Struct——49 字段/9 把平铺互斥锁重组为 7 个自持锁与状态不变量的值组合子系统（effectLedger/keyWatchState/hotReloadGate/reconcileState/planState/componentState/auditorSlot），各子系统实现与同名文件一一对应，App 自身仅保留 registrarMu/resourcesMu 两把锁。3→2。     hyp: 锁应紧贴其守护的数据，子系统边界由结构体而非注释划定后模块内交互一目了然     next: 批7（D6）：bundle 双契约桥 closer 聚合去重 + mech/registry.go 过期注释     rollback: git revert 单提交独立回滚（纯包内私有字段重组，公开 API 零变化） Result: {"metric":2,"metrics":{"d1_copylocks_bypass":0,"d2_handwritten_contract_plans":0,"d3_assemble_decl_roundtrip":0,"d4_app_god_struct_locks":0,"app_direct_mutexes":2,"d5_logger_slot_and_cleanup_dup":0,"d6_bundle_closer_and_stale_ref":1,"d7_appkit_god_file":1,"appkit_go_lines":961},"asi":{"hypothesis":"锁紧贴数据、子系统边界由结构体划定","next_action_hint":"批7(D6) bundle closer去重+过期注释","rollback":"单提交独立可回滚"}}
- `af7f4007` experiment: 段9批5（D3）消除 assemble 的 Decl→kitOpts→Decl 往返重序列化——buildRuntimeDecl 基于 *spec 直接组装运行期 Decl 后调用 newFromDecl，删除 appendBusinessTailOptions/appendFrameworkTailOptions 与生产面 11 个重复私有 *Opt（包内单测辅助独立收至 mech_opts_test.go），cleanupSlots 直接产出 []EffectDecl。4→3。     hyp: 直接在 Decl 值上合成框架项可从结构上消灭「新增字段漏透传即 Serve 静默丢声明」缺陷类     next: 批6（D4）：按正交子系统分解 App God-Struct（9 把平铺互斥锁→7 个内聚子结构 + App 自身仅 2 锁）     rollback: git revert 单提交独立回滚 Result: {"metric":3,"metrics":{"d1_copylocks_bypass":0,"d2_handwritten_contract_plans":0,"d3_assemble_decl_roundtrip":0,"d4_app_god_struct_locks":1,"app_direct_mutexes":9,"d5_logger_slot_and_cleanup_dup":0,"d6_bundle_closer_and_stale_ref":1,"d7_appkit_god_file":1,"appkit_go_lines":1035},"asi":{"hypothesis":"直接合成Decl消灭漏透传缺陷类","next_action_hint":"批6(D4) 分解App God-Struct","rollback":"单提交独立可回滚"}}
- `8636cb7f` experiment: 段9批4（D5）loggerSlot 封装跨 5 函数裸 atomic.Pointer 透传 + 删除 provider.go 重复 noopCleanup——用 install/swap/restore（Swap 原子防重入）收口阶段 A/热更/回滚/停机的全局 Logger 生命周期，统一清理适配走 CleanupFrom。5→4。     hyp: 跨函数传递裸原子指针既易按值误传又分散状态机，收成自描述值对象后交互一目了然     next: 批5（D3）：消除 assemble 的 Decl→kitOpts→Decl 往返重序列化与 appendBusinessTailOptions     rollback: loggerSlot 与 noopCleanup 删除独立可回滚 Result: {"metric":4,"metrics":{"d1_copylocks_bypass":0,"d2_handwritten_contract_plans":0,"d3_assemble_decl_roundtrip":1,"d4_app_god_struct_locks":1,"app_direct_mutexes":9,"d5_logger_slot_and_cleanup_dup":0,"d6_bundle_closer_and_stale_ref":1,"d7_appkit_god_file":1,"appkit_go_lines":1049},"asi":{"hypothesis":"裸原子指针跨函数透传收口为自描述loggerSlot","next_action_hint":"批5(D3) 消除assemble的Decl往返","rollback":"独立可回滚"}}
- `cc818da1` experiment: 段9批3（D2b）全仓剩余 9 个契约包 10 处手写 Provider 四件套迁至 segment.New——segment.families 补齐 database/config/metrics 三族及单测，broker/{kafka,rabbitmq}、metrics/{otel,prometheus}、oss/s3、registry/nacos、contrib/{config-nacos,observability-otlp,store-gorm} 全部收口；5 处直指私有结构体的测试改走公开 AppProvider() 行为断言。15→5（D2 19→0 彻底清零）。     hyp: 全仓 20 个契约包统一由 segment.New 派生节点元数据，消除 19 份 J2 重复四件套     next: 批4（D5）：loggerSlot 封装跨 5 函数裸 atomic.Pointer 透传 + 删除重复 noopCleanup     rollback: 各契约包 provider 改动彼此独立可回滚 Result: {"metric":5,"metrics":{"d1_copylocks_bypass":0,"d2_handwritten_contract_plans":0,"d3_assemble_decl_roundtrip":1,"d4_app_god_struct_locks":1,"app_direct_mutexes":9,"d5_logger_slot_and_cleanup_dup":1,"d6_bundle_closer_and_stale_ref":1,"d7_appkit_god_file":1,"appkit_go_lines":1049},"asi":{"hypothesis":"全仓契约Provider统一收口segment.New","next_action_hint":"批4(D5) loggerSlot封装+删noopCleanup","rollback":"各契约包独立可回滚"}}
- `0202f6f7` experiment: 段9批2（D2a）transport/* 8 个契约包 9 处手写 Provider 四件套迁至 pkg/appkit/segment.New——消除 asynq/client/gateway(AppProvider+HTTPProvider)/kafka/mcp/rabbitmq/sse/websocket 的重复 Segments/Apply/Plan/Build 样板与冗余 bootstrapv1/transport import，派生节点与既有手写逐字段一致。24→15。     hyp: 同族契约包的四件套元数据应从 segment 段族表单一真相源派生     next: 批3（D2b）：补齐 segment.families(database/config/metrics) 并迁完剩余 9 包 10 处契约 Provider     rollback: 8 个 provider.go 独立可回滚 Result: {"metric":15,"metrics":{"d1_copylocks_bypass":0,"d2_handwritten_contract_plans":10,"d3_assemble_decl_roundtrip":1,"d4_app_god_struct_locks":1,"app_direct_mutexes":9,"d5_logger_slot_and_cleanup_dup":1,"d6_bundle_closer_and_stale_ref":1,"d7_appkit_god_file":1,"appkit_go_lines":1049},"asi":{"hypothesis":"同族契约包四件套收口单一真相源","next_action_hint":"批3(D2b) 迁完剩余9包10处契约Provider","rollback":"8文件独立可回滚"}}
- `7c77e2fc` experiment: 段9批1（D1）恢复根模块默认 go vet copylocks 静态检查——删除 Taskfile.yml 与 .github/workflows/ci.yml 过期的 -copylocks=false 绕过及特判分支（hotReload 早已改用 Reset+Merge，默认 vet 全模块通过）。25→24。     hyp: 过期绕过把全根模块的锁拷贝静态检测永久关闭，清理即恢复安全网     next: 批2（D2a）：transport/* 8个契约包9处手写四件套迁至 segment.New     rollback: git revert 单提交独立回滚 Result: {"metric":24,"metrics":{"d1_copylocks_bypass":0,"d2_handwritten_contract_plans":19,"d3_assemble_decl_roundtrip":1,"d4_app_god_struct_locks":1,"app_direct_mutexes":9,"d5_logger_slot_and_cleanup_dup":1,"d6_bundle_closer_and_stale_ref":1,"d7_appkit_god_file":1,"appkit_go_lines":1049},"asi":{"hypothesis":"过期绕过永久关闭全模块锁拷贝检测","next_action_hint":"批2(D2a) transport contract 迁移 segment.New","rollback":"git revert 独立可回滚"}}
- `50e85c71` chore(gitignore): 忽略本机 .workbuddy 作业目录
- `d903e2eb` docs: 清理交接与账本中的过期陈述，不再保留误导性「未推送/未开始」
- `ea33d7ee` docs(architecture): 回填批 F 关闭状态与实施记录，开放项清空至挂账项
- `e7eb1cb7` fix: 吸收批 F 审阅意见——收窄健康检查拦截面并补齐三处判据缺口
- `c1da934c` refactor(broker): 抽取段驱动装配 kernel，两族只声明差异项
- `4c707e89` fix(appkit): 预检路径贯通严格契约，同一笔误在 --plan 与启动均判红
- `e628c7c1` fix(health): 慢检查器单飞 + 滞留可观测，堵住探测频率线性泄漏
- `02488bef` fix(appkit): Bind 重复 prefix 返回可读错误，派生停机预算随契约重算
- `e6aad4e4` docs(architecture): 回填 R-10 关闭状态与实施记录，开放项移除 R-10
- `bc2f3a65` fix(circuitbreaker): 补失败分类与码值等价判据，清除幻影符号引用
- `4dbf7e06` docs(architecture): 回填 R-9 关闭状态、实施记录与开放项
- `f103fc9b` fix(governance): 治理资产门禁化与开放项清单
- `3655b2e9` docs(architecture): 回填 R-8 关闭状态与实施记录
- `480d3253` fix(archgate): 补全 forbid 触发证据与覆盖范围成文
- `2da26b9b` docs(architecture): 回填 R-7 关闭状态与实施记录
- `7952ed69` docs(ci): 收窄 race 豁免口径并登记覆盖差额清单
- `ae4addad` docs(architecture): 回填 R-4 关闭状态与实施记录
- `2c33aee8` fix(ci): 发布形态门禁排除无生成物的示例并加固挂接判据
- `3b28468e` fix(ci): 增加发布形态门禁与 docscheck 挂接判据
- `7b5430c3` docs(architecture): 回填 R-5 关闭状态与实施记录
- `1d1b87c7` fix(appkit): 为停机阶段与钩子加强制超时上界
- `9f364761` docs(architecture): 回填 R-3/R-6 关闭状态与实施记录
- `660062c8` fix(codegen): 接线 broker.rabbitmq 并将同源守卫改为双向判据
- `302b4c80` docs(architecture): 回填 R-1/R-2 关闭状态与实施记录
- `0fd6b8d3` fix(mcp): Start 上达 Serve 错误并恢复 errgroup 级联停机
- `3643bf66` docs(architecture): 登记 2026-11-30 架构评审与修复排期
- 移除导出声明 **(breaking)**：bootstrap.ApolloProvider, bootstrap.ConfigProvider, bootstrap.ConsulProvider, bootstrap.EnvProvider, bootstrap.EtcdProvider, bootstrap.FileProvider, bootstrap.HttpProvider, bootstrap.KubernetesProvider, bootstrap.NacosProvider, bootstrap.VaultProvider, pkg/appkit.AfterStart, pkg/appkit.AfterStop, pkg/appkit.Ambient, pkg/appkit.AppMeta, pkg/appkit.ApplyScope, pkg/appkit.ApplyScope.Discovery, pkg/appkit.AuditProvider, pkg/appkit.AuditTypeLog, pkg/appkit.AuditTypeStore, pkg/appkit.AuditTypeStream, pkg/appkit.BeforeStart, pkg/appkit.BeforeStop, pkg/appkit.BindDecl, pkg/appkit.Cleanup, pkg/appkit.CleanupFrom, pkg/appkit.Component, pkg/appkit.ConfigFile, pkg/appkit.ConfigLayers, pkg/appkit.Decl, pkg/appkit.Decl.HasHTTPFace, pkg/appkit.DefaultHealthPath, pkg/appkit.DefaultReadyPath, pkg/appkit.DiagWarn, pkg/appkit.Diagnostic, pkg/appkit.DiagnosticLevel, pkg/appkit.Domain, pkg/appkit.Domain.Apply, pkg/appkit.EffectDecl, pkg/appkit.Env, pkg/appkit.GRPCOptionsContractFunc, pkg/appkit.HTTPContractFunc, pkg/appkit.ID, pkg/appkit.Identity, pkg/appkit.IdentityFunc, pkg/appkit.Imperative, pkg/appkit.Imperative.Key, pkg/appkit.Key, pkg/appkit.Key.Name, pkg/appkit.Key.Resource, pkg/appkit.KeyWatchDecl, pkg/appkit.MetricsExposure, pkg/appkit.MetricsProvider, pkg/appkit.Name, pkg/appkit.NewKey, pkg/appkit.Node, pkg/appkit.OnConfigChange, pkg/appkit.OnRole, pkg/appkit.Option, pkg/appkit.Origin, pkg/appkit.OriginApp, pkg/appkit.OriginDomain, pkg/appkit.OriginProvider, pkg/appkit.OriginStd, pkg/appkit.OriginVariant, pkg/appkit.Phase, pkg/appkit.Phase.MarshalText, pkg/appkit.Phase.String, pkg/appkit.Phase.UnmarshalText, pkg/appkit.PhaseBootstrap, pkg/appkit.PhaseConfigure, pkg/appkit.PhaseDrain, pkg/appkit.PhaseServe, pkg/appkit.PhaseTeardown, pkg/appkit.PhaseWire, pkg/appkit.Plan, pkg/appkit.Plan.Explain, pkg/appkit.Plan.Hash, pkg/appkit.Plan.JSON, pkg/appkit.PlanScope, pkg/appkit.PriorityAudit, pkg/appkit.PriorityBroker, pkg/appkit.PriorityCache, pkg/appkit.PriorityClient, pkg/appkit.PriorityDatabase, pkg/appkit.PriorityLogger, pkg/appkit.PriorityMetrics, pkg/appkit.PriorityRegistry, pkg/appkit.PriorityStorage, pkg/appkit.PriorityTracer, pkg/appkit.PriorityWorkflow, pkg/appkit.Provider, pkg/appkit.Providers, pkg/appkit.ReconcileDecl, pkg/appkit.ReconcileFunc, pkg/appkit.Registrar, pkg/appkit.ReloadPolicy, pkg/appkit.ReloadPolicy.MarshalText, pkg/appkit.ReloadPolicy.String, pkg/appkit.ReloadPolicy.UnmarshalText, pkg/appkit.ReloadReconcile, pkg/appkit.ReloadRestart, pkg/appkit.ReloadStatic, pkg/appkit.RemoteConfig, pkg/appkit.RequireDecl, pkg/appkit.ResourceKey, pkg/appkit.SegmentUse, pkg/appkit.Servers, pkg/appkit.StandardGRPCProvider, pkg/appkit.StandardHTTPProvider, pkg/appkit.StopTimeout, pkg/appkit.StrictContract, pkg/appkit.TracerProvider, pkg/appkit.VariantComponent, pkg/appkit.VariantDecl, pkg/appkit.VariantEffect, pkg/appkit.VariantImpl, pkg/appkit.VariantPatch, pkg/appkit.VariantRoute, pkg/appkit.Version, pkg/appkit.WatchConfigFile, pkg/appkit.WithAmbient, pkg/appkit.WithExtraServerFunc, pkg/appkit.WithGRPC, pkg/appkit.WithGRPCOptions, pkg/appkit.WithGRPCOptionsContract, pkg/appkit.WithHTTP, pkg/appkit.WithHTTPContract, pkg/appkit.WithHealth, pkg/appkit.WithHealthPollInterval, pkg/appkit.WithOpaqueBudget, pkg/appkit.WithProbePaths, pkg/appkit.WithRole, pkg/appkit.WithUnimplementedSegments, pkg/appkit.WithVariantDecls, pkg/appkit.WithVariantImpl
- 新增导出声明：bconfig/apollo/contract.Provider, bconfig/consul/contract.Provider, bconfig/env/contract.Provider, bconfig/etcd/contract.Provider, bconfig/file/contract.Provider, bconfig/http/contract.Provider, bconfig/kubernetes/contract.Provider, bconfig/nacos/contract.Provider, bconfig/vault/contract.Provider, bootstrap/config.ConfigProvider, health.Health.Stuck, pkg/appkit.App.LookupResource, pkg/appkit.ReconcileCtx.Name, pkg/appkit.ReconcileCtx.Settings, pkg/appkit/api.AfterStart, pkg/appkit/api.AfterStop, pkg/appkit/api.Ambient, pkg/appkit/api.AppMeta, pkg/appkit/api.ApplyScope, pkg/appkit/api.ApplyScope.Discovery, pkg/appkit/api.AuditProvider, pkg/appkit/api.AuditTypeLog, pkg/appkit/api.AuditTypeStore, pkg/appkit/api.AuditTypeStream, pkg/appkit/api.BeforeStart, pkg/appkit/api.BeforeStop, pkg/appkit/api.Bind, pkg/appkit/api.BindDecl, pkg/appkit/api.Cleanup, pkg/appkit/api.CleanupFrom, pkg/appkit/api.Component, pkg/appkit/api.ConfigFile, pkg/appkit/api.ConfigLayers, pkg/appkit/api.Decl, pkg/appkit/api.Decl.HasHTTPFace, pkg/appkit/api.DefaultHealthPath, pkg/appkit/api.DefaultReadyPath, pkg/appkit/api.DiagWarn, pkg/appkit/api.Diagnostic, pkg/appkit/api.DiagnosticLevel, pkg/appkit/api.Domain, pkg/appkit/api.Domain.Apply, pkg/appkit/api.DriverGRPCGateway, pkg/appkit/api.EffectDecl, pkg/appkit/api.Env, pkg/appkit/api.GRPCOptionsContractFunc, pkg/appkit/api.HTTPContractFunc, pkg/appkit/api.ID, pkg/appkit/api.Identity, pkg/appkit/api.IdentityFunc, pkg/appkit/api.Imperative, pkg/appkit/api.Imperative.Key, pkg/appkit/api.Key, pkg/appkit/api.Key.Name, pkg/appkit/api.Key.Resource, pkg/appkit/api.KeyWatchDecl, pkg/appkit/api.MetricsExposure, pkg/appkit/api.MetricsProvider, pkg/appkit/api.Name, pkg/appkit/api.NewKey, pkg/appkit/api.NewProducts, pkg/appkit/api.Node, pkg/appkit/api.OnConfigChange, pkg/appkit/api.OnRole, pkg/appkit/api.Option, pkg/appkit/api.Origin, pkg/appkit/api.OriginApp, pkg/appkit/api.OriginDomain, pkg/appkit/api.OriginProvider, pkg/appkit/api.OriginStd, pkg/appkit/api.OriginVariant, pkg/appkit/api.Phase, pkg/appkit/api.Phase.MarshalText, pkg/appkit/api.Phase.String, pkg/appkit/api.Phase.UnmarshalText, pkg/appkit/api.PhaseBootstrap, pkg/appkit/api.PhaseConfigure, pkg/appkit/api.PhaseDrain, pkg/appkit/api.PhaseServe, pkg/appkit/api.PhaseTeardown, pkg/appkit/api.PhaseWire, pkg/appkit/api.PlainBinder, pkg/appkit/api.Plan, pkg/appkit/api.Plan.Explain, pkg/appkit/api.Plan.Hash, pkg/appkit/api.Plan.JSON, pkg/appkit/api.PlanScope, pkg/appkit/api.PriorityAudit, pkg/appkit/api.PriorityBroker, pkg/appkit/api.PriorityCache, pkg/appkit/api.PriorityClient, pkg/appkit/api.PriorityDatabase, pkg/appkit/api.PriorityLogger, pkg/appkit/api.PriorityMetrics, pkg/appkit/api.PriorityRegistry, pkg/appkit/api.PriorityStorage, pkg/appkit/api.PriorityTracer, pkg/appkit/api.PriorityWorkflow, pkg/appkit/api.Product, pkg/appkit/api.ProductKey, pkg/appkit/api.ProductValue, pkg/appkit/api.Products, pkg/appkit/api.Products.Entries, pkg/appkit/api.Products.List, pkg/appkit/api.Provider, pkg/appkit/api.Providers, pkg/appkit/api.Put, pkg/appkit/api.ReconcileDecl, pkg/appkit/api.ReconcileFunc, pkg/appkit/api.Reconciler, pkg/appkit/api.Registrar, pkg/appkit/api.ReloadPolicy, pkg/appkit/api.ReloadPolicy.MarshalText, pkg/appkit/api.ReloadPolicy.String, pkg/appkit/api.ReloadPolicy.UnmarshalText, pkg/appkit/api.ReloadReconcile, pkg/appkit/api.ReloadRestart, pkg/appkit/api.ReloadStatic, pkg/appkit/api.RemoteConfig, pkg/appkit/api.RequireDecl, pkg/appkit/api.ResourceKey, pkg/appkit/api.Route, pkg/appkit/api.Runtime, pkg/appkit/api.SegmentUse, pkg/appkit/api.Servers, pkg/appkit/api.ServersProduct, pkg/appkit/api.Setting, pkg/appkit/api.Setting.IsSet, pkg/appkit/api.Setting.Value, pkg/appkit/api.Setting.ValueOr, pkg/appkit/api.StdBackend, pkg/appkit/api.StopTimeout, pkg/appkit/api.StrictContract, pkg/appkit/api.TracerProvider, pkg/appkit/api.VariantComponent, pkg/appkit/api.VariantDecl, pkg/appkit/api.VariantEffect, pkg/appkit/api.VariantEffectLines, pkg/appkit/api.VariantImpl, pkg/appkit/api.VariantPatch, pkg/appkit/api.VariantRoute, pkg/appkit/api.VariantWhenLabel, pkg/appkit/api.Version, pkg/appkit/api.WatchConfigFile, pkg/appkit/api.WithAmbient, pkg/appkit/api.WithExtraServerFunc, pkg/appkit/api.WithGRPC, pkg/appkit/api.WithGRPCOptions, pkg/appkit/api.WithGRPCOptionsContract, pkg/appkit/api.WithHTTP, pkg/appkit/api.WithHTTPContract, pkg/appkit/api.WithHealth, pkg/appkit/api.WithHealthPollInterval, pkg/appkit/api.WithOpaqueBudget, pkg/appkit/api.WithPlanCache, pkg/appkit/api.WithProbePaths, pkg/appkit/api.WithProbes, pkg/appkit/api.WithRole, pkg/appkit/api.WithUnimplementedSegments, pkg/appkit/api.WithVariantDecls, pkg/appkit/api.WithVariantImpl, pkg/appkit/backends.StandardGRPCProvider, pkg/appkit/backends.StandardHTTPProvider

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.63.0` | `bconf` → `v0.34.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-11-30

### bald v0.62.0

- `85c1a625` test(transport/subscribe): 补齐 0 测试模块的字段面契约测试——核销 smell 立项挂账
- `8a11bcc3` experiment: 段8批2（S3/S4）类型化载体的语义注释补齐：三个 Family 字段统一「构造/Init 期写入、运行期只读、并发写未同步」边界（publish 面注明每次调用独立构造）；waitCtx 补滞留边界——fn 必须自带超时/返回上界，无超时实现被取消后后台 goroutine 滞留至自然返回，WithCtx 不放大底层挂起能力；顺修早期规范化把历史名（SubscribeContextWithValue/PublishContextWithValue）误替换进注释的语病。0——修复批代码评审与文档同步闭环。     hyp: 类型安全替代品的语义边界（谁在何时能写、取消后谁负责收尾）必须写进声明处     next: lint 收尾 + 封段     rollback: 注释级改动独立可回滚 Result: {"metric":0,"metrics":{"s3_family_concurrency_doc":0,"s4_waitctx_leak_doc":0},"asi":{"hypothesis":"语义边界写进声明处","next_action_hint":"lint 收尾+封段","rollback":"注释独立"}}
- `3df9e1e2` experiment: 段8批1（S1/S2）wiring 蒸馏卡 r01 机制换代 + 本批 gofmt：r01 从『context key 读写同源』（引用已删除的三个 *ContextWithValue helper）重写为 Family 同源口径——三个 options 面互不相通、跨面读是编译错误，段 7 Family 迁移已把『19 键错读』缺陷类结构性消灭；option_wiring_test.go gofmt（段 7 批 3 引入的格式债）。2。     hyp: 缺陷类被类型系统消灭后，记录它的蒸馏卡必须随机制换代否则误导新代码     next: 批 2（S3/S4）：Family 并发语义注释 + waitCtx 滞留边界     rollback: 卡与格式各自独立 Result: {"metric":2,"metrics":{"s1_card_stale_helpers":0,"s2_gofmt_dirty":0},"asi":{"hypothesis":"蒸馏卡随机制换代","next_action_hint":"批 2 注释补齐","rollback":"卡与格式独立"}}
- `34d7efad` fix(broker): 旧 Broker 接口的 Deprecated 标记降级为指引注释——SA1019 经 brokertype 内嵌 broker.Broker 传播到壳与测试的 22 处在役调用点；Meta/CtxConnector/WithCtx 加法面与指引保留（批6 门禁回归修正）
- `f7b21afa` experiment: 批11（D12）文档卫生收尾：设计判据 J2 两处引用改指 pkg/middleware/traceinject 统一链（原 shared 兼容壳已退场，final 清偿见其头注释）；tasks/dx-flatten-design.md 状态行从『未开工实现』改为『已收口』并指向落地提交与现状口径。0——评审可修项全部闭环。     hyp: 文档引用退场符号是 docscheck 链接守卫的盲区，靠评审批人工收     next: 全套硬门禁（task lint/race/vuln）后收段     rollback: 纯文档 git revert Result: {"metric":0,"metrics":{"d12_doc_hygiene":0},"asi":{"hypothesis":"J2 的引用惯性是蒸馏卡自身也会腐烂的证据","next_action_hint":"全套门禁后收段","rollback":"纯文档 git revert"}}
- `cec63430` experiment: 批10（D11）metrics 契约本体补契约测试（J1 裁决表既定动作）：recordingMetrics 桩编译期钉四原语签名（ctx 首参/value float64/labels map）+ Closer 可选扩展面；正文 MUST 规则（同名指标 label 键集跨调用恒定，Prometheus 类后端首用即冻结）落成可执行文档（同键集合法/首用后新增键记违规）。1。     hyp: 零调用且无测试的导出契约面按 J1 补测试而非删除     next: 批 11（D12）：设计判据 J2 引用已退场 pkg/middleware/shared + dx-flatten 设计稿状态过期——文档卫生收尾     rollback: 测试族独立成文件 Result: {"metric":1,"metrics":{"d11_metrics_contract_test":0},"asi":{"hypothesis":"契约测试=签名钉住+MUST 规则可执行化","next_action_hint":"批 11（D12）文档卫生","rollback":"测试文件独立可回滚"}}
- `0cca4cec` experiment: 批9（D10）websocket/sse TLS 装载收口 bconf/tlsconf：新增 tlsconf.Files(certFile,keyFile) 文件对装载助手（与契约面共用安全基线——补上此前缺失的最低 TLS 1.2），两处 WithTLS 的手写 LoadX509KeyPair 改走单一装载路径（panic 保留在 Option 层 fail-fast 约定）。tlsconf_files_test 钉合法对/坏路径/TLS1.2 基线三判据。2。     hyp: TLS 装载重复税的实质是安全基线分叉（手写路径无 MinVersion）     next: 批 10（D11）：metrics 契约本体补契约测试（J1 裁决表动作）     rollback: tlsconf 助手独立可回滚；两 WithTLS 各一处 Result: {"metric":2,"metrics":{"d10_ws_sse_tls_bypass":0},"asi":{"hypothesis":"TLS 重复税=安全基线分叉","next_action_hint":"批 10（D11）metrics 契约测试","rollback":"助手与两处调用独立可回滚"}}
- `ec4bc17a` experiment: 批8（D09）SDK 逃逸口在契约总览表态：§13 新增『SDK 逃逸口』小节——四处经表态的完整清单（cron.Scheduler/GetEntries、oss/s3 NewClient/SDK/PutObject、cache/redis.Client、log 两云后端 GetProducer）逐项给暴露 SDK 类型与用途边界；gorm 句柄与 gin 面明确为已入契约非逃逸口；新增逃逸口必须登记、未登记按接线缺陷处理。3。     hyp: 逃逸口不可消灭但必须显式化——登记清单把『隐性耦合』变成『表态契约』     next: 批 9（D10）：websocket/sse TLS 装载收口 bconf/tlsconf（去手写 LoadX509KeyPair+panic）     rollback: 纯文档 git revert Result: {"metric":3,"metrics":{"d09_sdk_escape_undocumented":0},"asi":{"hypothesis":"逃逸口显式化=登记清单","next_action_hint":"批 9（D10）TLS 收口 tlsconf","rollback":"纯文档 git revert"}}
- `fbb7140e` experiment: 批7（D08）broker 选项告别 context.WithValue 配置字典：三个 options 面（Options/SubscribeOptions/PublishOptions）各加类型化 Family map 载体 + FamilyValue/Setting 泛型读侧（值接收，map 共享），四个旧 helper（Option/Subscribe/Publish×ContextWithValue）删除、84 处 With* 写入与 79 处 Init/订阅/发布回读全部改走 Family；Context 字段只留取消/超时运行期语义。nil-ctx 兜底测试重写为等价 nil-Family 不变量。破坏性声明：OptionContextWithValue/SubscribeContextWithValue/PublishContextWithValue 删除（changelog 面）。段 3-6 选项覆盖测试族全绿兜底。4。     hyp: 家族专属选项塞 context 是类型不安全+取消语义混载，Family map 键即约定、写入读出同键类型     next: 批 8（D09）：SDK 逃逸口在框架契约总览表态（cron.Scheduler/oss s3.SDK/redis.Client/GetProducer）     rollback: Family 基建+替换一个 commit 整体可回滚；旧 helper 语义等价可复现 Result: {"metric":4,"metrics":{"d08_ctx_as_config_dict":0},"asi":{"hypothesis":"Family map 是不破坏 With*/Init 签名的类型化替代","next_action_hint":"批 8（D09）SDK 逃逸口表态","rollback":"单 commit 整体回滚"}}
- `55ce4f54` experiment: 批6（D07）broker 胖接口加法拆分：Meta 小接口（Name/Options/Address，kafkaBroker/rabbitBroker 编译期断言天然满足）+ CtxConnector（Connect(ctx)/Disconnect(ctx)）+ WithCtx 适配器（等待侧 select 取消，kafka-go/amqp091 拨号 API 本不接 ctx、底层连接随各自超时自灭）；旧 Broker 的三个 getter 与无 ctx 生命周期标 Deprecated（签名保留为存量契约，仓内无接口层调用方零破坏）。测试族 broker_ctx_test.go 三判据（错误透传/连接取消/断开取消）。5。     hyp: Go 无方法重载 ⇒『旧接口保留 + impl 增 ctx 方法』不可行，CtxConnector 接口 + WithCtx 适配器是不破坏存量的唯一诚实路径     next: 批 7（D08）：kafka 选项告别 context.WithValue 字典——transport 侧改为直传选项字段     rollback: broker.go 加法改动独立可回滚；两实现包仅加断言行 Result: {"metric":5,"metrics":{"d07_broker_interface_split":0},"asi":{"hypothesis":"Go 无重载 ⇒ CtxConnector+WithCtx 是不破坏存量的唯一路径","next_action_hint":"批 7（D08）kafka 选项告别 ctx 字典","rollback":"broker.go 加法独立可回滚"}}
- `8bf801cb` experiment: 批5（D06）asynq RegisterSubscriber ctx 版扶正：无 ctx 方法与泛型便捷函数标 Deprecated（指向 RegisterSubscriberWithCtx / 泛型 ctx 版，两版早已存在）；仓内 10 处测试调用全迁 ctx 版（server_test 8 处 + contract/mapping_runtime_test 3 处签名 func(ctx, taskType, payload)）。对外仅 Deprecated 过渡不删签名，存量消费方由 staticcheck SA1019 引导迁移。6。     hyp: asynq 无 ctx 注册是 transport 家族签名分裂的缩影，ctx 版扶正 + Deprecated 是不破坏存量的止血点     next: 批 6（D07）：broker 接口加法拆分——Meta 小接口 + Connect(ctx)/Disconnect(ctx) 变体并存     rollback: server.go 注释级改动独立可回滚；测试迁移独立成 commit 前工作区 Result: {"metric":6,"metrics":{"d06_asynq_ctx_unified":0},"asi":{"hypothesis":"ctx 版扶正 + Deprecated 是签名统一的最低破坏路径","next_action_hint":"批 6（D07）broker 接口加法拆分","rollback":"注释与测试迁移独立可回滚"}}
- `e622a741` experiment: 批4（D05）主仓 quickstart 补多发布单元升级守则：起步新服务 §2 新增显式小节 2.1（三条守则：CHANGELOG 本批版本配套表核对 require 组合 / bald/cli blank import 钉住含代码块 / tag 不可改写+校验和延迟），quickstart §4 加指路一行。此前该心智只在 bald-admin go.mod 注释与本文档折叠 details 块里。7。     hyp: 升级守则埋在折叠块与消费方注释里是外部跟随者踩坑的主因（DX 评审 P1）     next: 批 5（D06）：asynq RegisterSubscriber ctx 版扶正——旧无 ctx 版标 Deprecated     rollback: 纯文档改动，git revert 即可 Result: {"metric":7,"metrics":{"d05_upgrade_guide_missing":0},"asi":{"hypothesis":"升级守则的可见性（折叠块/消费方注释）是摩擦主因","next_action_hint":"批 5（D06）asynq ctx 扶正","rollback":"纯文档 git revert"}}
- `9e3dfe39` experiment: 批3（D04）CreateTopic J3 收口：签名补 ctx 首参（破坏性，仓规 changelog 声明面）+ 裸拨号补 defaultCreateTopicDialTimeout=10s 地板（此前 nil dialer 裸 Dial 无超时上限）；kafka-go Dial/CreateTopics 不接 ctx，取消语义由等待侧 select 兑现、后台连接受拨号超时约束自灭；裸拨号语义保持（dialer 只带超时不带 SASL/TLS，认证集群走 WithSubscribeAutoCreateTopic 的 Init Dialer）。测试族新增 tools_test.go 两判据（拒连 fail-fast、取消不阻塞）+ option_wiring_test 调用点补 ctx。8。     hyp: 公开网络工具无 ctx 无超时是 J3 精神在导出面的漏点，签名收口比删除更符合 J1（能力面保留）     next: 批 4（D05）：quickstart 补多发布单元升级守则（blank import 钉 cli + 版本配套表核对）     rollback: tools.go 独立可回滚；测试族独立成文件 Result: {"metric":8,"metrics":{"d04_kafka_createtopic_bare":0},"asi":{"hypothesis":"公开网络工具无 ctx 无超时是 J3 在导出面的漏点","next_action_hint":"批 4（D05）quickstart 升级守则","rollback":"tools.go 与测试族独立可回滚"}}
- `ceb6779a` experiment: 批2（D03）能力地图模块口径刷新为 4 发布单元：框架契约总览 §0 发布单元表重写（聚合根/bconf/cobramcp/cli）、依赖方向图改为包分层口径（registry/{etcd,nacos} 不再称独立 module）、引言依赖全景句修正、要点『底层四模块』改叶子包口径、§2/§7/§14/§15/§16 五个节头 module→聚合根内包。消除文档内部自相矛盾（开头引言与 API 树已是新口径、§0 表格还是旧口径）。9。     hyp: 能力地图是 AGENTS.md 指定落笔前必查的文档，口径漂移直接误导接线     next: 批 3（D04）：broker/kafka 公开 CreateTopic 无 ctx 无超时——收口到私有 createTopic 的 dialer 路径     rollback: 纯文档改动，git revert 即可 Result: {"metric":9,"metrics":{"d03_capability_map_stale":0},"asi":{"hypothesis":"§0 半更新状态（引言/API 树新、表格/图旧）是 dx-flatten 只改了半篇的证据","next_action_hint":"批 3（D04）CreateTopic J3 收口","rollback":"纯文档 git revert"}}
- `95188a26` experiment: 批1（D01/D02）cli 幽灵 require 归位 + example 死 replace 清除：appspec_tmpl 的 bald/log、bald/transport/mcp import 实为模板字符串（cli 从不真 import 嵌套 module），v0.6.1 两条 require 是 dx-flatten 收口漏网的永久冻结快照（仓内已无 log/go.mod，该路径无法再发版）；tidy 落 github.com/kalandramo/bald v0.57.0 // indirect（cobramcp v0.5.0 传递，N-1 归位惯例）；_example/bald/go.mod 死 replace（指向非 module 目录 ../../bconfig）删除。配套收口 S2 拓扑闸门：TestAggregateRootRequiresAreIntentional 改 requiresModulePathDirectly——无 // indirect 标记才算入边，闸门语义反而更精确（幽灵在时把记账行掩盖成『无入边』）。12→10。     hyp: 幽灵 require 是 S2 闸门误判的根因——闸门写在幽灵还在的时代，把 indirect 记账行也当入边     next: 批 2（D03）：框架契约总览 §0 模块表/依赖图旧口径刷新为 4 发布单元；改完跑 docscheck 全量     rollback: 闸门改动 requiresModulePathDirectly 独立成函数可回滚；go.mod 两处编辑独立
- 移除导出声明 **(breaking)**：broker.OptionContextWithValue, broker.PublishContextWithValue, broker.SubscribeContextWithValue
- 新增导出声明：broker.CtxConnector, broker.FamilySetting, broker.Meta, broker.OptionFamilyValue, broker.Options.FamilyValue, broker.PublishFamilySetting, broker.PublishFamilyValue, broker.PublishOptions.PublishFamilyValue, broker.SubscribeFamilySetting, broker.SubscribeFamilyValue, broker.SubscribeOptions.SubscribeFamilyValue, broker.WithCtx

### bconf v0.34.0

- `0cca4cec` experiment: 批9（D10）websocket/sse TLS 装载收口 bconf/tlsconf：新增 tlsconf.Files(certFile,keyFile) 文件对装载助手（与契约面共用安全基线——补上此前缺失的最低 TLS 1.2），两处 WithTLS 的手写 LoadX509KeyPair 改走单一装载路径（panic 保留在 Option 层 fail-fast 约定）。tlsconf_files_test 钉合法对/坏路径/TLS1.2 基线三判据。2。     hyp: TLS 装载重复税的实质是安全基线分叉（手写路径无 MinVersion）     next: 批 10（D11）：metrics 契约本体补契约测试（J1 裁决表动作）     rollback: tlsconf 助手独立可回滚；两 WithTLS 各一处 Result: {"metric":2,"metrics":{"d10_ws_sse_tls_bypass":0},"asi":{"hypothesis":"TLS 重复税=安全基线分叉","next_action_hint":"批 10（D11）metrics 契约测试","rollback":"助手与两处调用独立可回滚"}}
- 新增导出声明：bconf/tlsconf.Files

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.62.0` | `bconf` → `v0.34.0` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-11-29

### bald v0.61.0

- `ef8ca7ca` chore(release): changelog 纳入 nacos watcher 修复并刷新发布提交内容
- `41f4cc0c` fix(registry/nacos): watcher 健康过滤改客户端侧，保住订阅缓存读语义
- `4dc622c1` chore(release): 发布 bald v0.61.0 与 bconf v0.33.1
- `8392b226` fix(config,docs): 接线审计裁决批——动态层空文档 fail-fast（F15 从严）
- `19603477` docs(convention): 新增 wiring 蒸馏卡——接线贯通纪律（审计批7）
- `b1ff66d6` fix(contrib,workflow,oss): 接线审计批6——外围组件 fail-closed 收口
- `6fb5d5bc` fix(transport,registry,selector,metrics): 接线审计批5——传输面治理接线补齐
- `27c6ceee` fix(config,bconf): 接线审计批4——配置通道低危接线收口
- `f473e34b` fix(config,appkit): 接线审计批3——配置通道高危害面收敛
- `fd464a53` fix(broker): 接线审计批2——rabbitmq 消费面生命周期贯通
- `933cdccb` fix(broker/kafka): 接线审计批1——订阅选项写读面贯通
- `fec70b58` docs(architecture): 修掉 #59 里三条歧义引用——回到基线零新增
- `453e71a2` docs(devel,dev): 发版执行记账——代理索引窗口与发布取证
- **新增导出声明**：oss/s3.ErrNilConfig, transport/client.CallTimeoutDialOptions, transport/client.DefaultCallTimeout, workflow/argo.ErrClosed

### bconf v0.33.1

- `27c6ceee` fix(config,bconf): 接线审计批4——配置通道低危接线收口

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 内部依赖 require 现值 |
|---|---|---|
| `bald` | `v0.61.0` | `bconf` → `v0.33.1` |

本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。

## 2026-11-28

### cli v0.19.0

- `9101509f` chore(deps): cli 归位 bconf v0.32.0 / cobramcp v0.5.0
- `75235f1a` docs(architecture): 4 模块口径同步——README/AGENTS/发布文档/规范卡/拓扑图与引用清账
- `eff62cb4` fix(release): 计划期自锁延期——工具宿主 require 同批未发版本时整模块出批（risk-review #57）
- `642ffcdd` feat(architecture): dx-flatten 收口——95+ 模块折叠为 4 发布单元，四件套生成化，N-1 归位与 archgate 原生门禁
- `cab7a653` refactor(architecture): clearing remaining ADR backlog
- `c2eae816` feat: clearing DX/ADR backlog and adding auth_policy proto option

### bald v0.57.0

- `75235f1a` docs(architecture): 4 模块口径同步——README/AGENTS/发布文档/规范卡/拓扑图与引用清账
- `642ffcdd` feat(architecture): dx-flatten 收口——95+ 模块折叠为 4 发布单元，四件套生成化，N-1 归位与 archgate 原生门禁
- `6a8333a4` fix(deps): tidy transitive modules after otel v1.47.0 upgrade
- `13816044` fix(deps): upgrade OpenTelemetry to v1.47.0 to clear GO-2026-6974
- `cab7a653` refactor(architecture): clearing remaining ADR backlog
- `c2eae816` feat: clearing DX/ADR backlog and adding auth_policy proto option
- `75f46710` docs(architecture): 回填 AR/ADR/DX/OneX 遗留状态——修复证据与挂账项分离
- `56cba369` docs(guide): gen domain 挂载段补生产参考——bald-admin 12 域定型范式
- `92cc2776` chore(release): 发布 cli v0.18.1
- `53253d7f` chore(release): 发布 bconf v0.31.1 / cli v0.18.0
- `52533e49` chore(release): 发布 bconf v0.31.0 / cli v0.17.0
- `9e63b409` docs(guide): gen domain 补 response_status 的声明方式与设计理由
- `e1eab54a` docs: 判据①「3 个手写文件」补最小演示域口径限定
- `4234c647` style: 25 个文件按 gofmt 1.27.4 归一（中文注释空格）
- `9d1e7bec` chore(release): 发布 cli v0.16.0
- `531118ea` docs(guide): 补 gRPC 骨架与契约的分工、流式签名与命名约定
- `e0dc88fa` chore(release): 发布 bconf v0.30.0 / pkg v0.18.0 / transport/web v0.3.0 / validation-protovalidate v0.1.0
- `30091fbb` docs: 修模块清单口径——补 validation-protovalidate、规模 92→69
- `48013407` chore(release): 发布 bconf v0.30.0 / pkg v0.18.0 / transport/web v0.3.0 / validation-protovalidate v0.1.0
- `a03fd42b` feat(contrib/validation-protovalidate): protovalidate → berrors 官方桥
- `bfcb5c0a` feat(transport/web): protojson 选项与响应状态码可配
- `4c356af2` feat(pkg): storeerr 哨兵桥 + appkit.DynamicAuditor
- `219947ec` chore(deps): 9 模块 go.sum 归位（bconfig v0.2.5 / transport/http v0.3.0 批）

### bconf v0.32.0

- `c2eae816` feat: clearing DX/ADR backlog and adding auth_policy proto option

### cobramcp v0.5.0

- `642ffcdd` feat(architecture): dx-flatten 收口——95+ 模块折叠为 4 发布单元，四件套生成化，N-1 归位与 archgate 原生门禁

#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）

| 模块 | 本批版本 | 归位依赖 |
|---|---|---|
| `bald` | `v0.57.0` | `bconf` → `v0.32.0` |
| `cobramcp` | `v0.5.0` | `bald` → `v0.57.0` |

本表取自本批计划的依赖归位清单；未列模块沿用其最近正式 tag。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对 cli 与框架库的版本组合。

## 2026-11-23

### cli v0.18.1

- `97825c09` fix(cli): response_status 合入 opts 的正确形态——append 进 slice 再 spread

## 2026-11-22

### bconf v0.31.0

- `59a64db4` feat(bconf): bald.rest.v1 注解——REST 成功状态码进 proto 契约
- `4234c647` style: 25 个文件按 gofmt 1.27.4 归一（中文注释空格）

### cli v0.17.0

- `dc678ab7` feat(cli): gen domain 派生 response_status → 绑定产物透传 WithStatusCode
- `4234c647` style: 25 个文件按 gofmt 1.27.4 归一（中文注释空格）

### cli v0.16.0

- `40e05ea8` feat(cli): 域依赖接线由 appspec 声明派生 + gen domain 补 gRPC 契约守卫
- `219947ec` chore(deps): 9 模块 go.sum 归位（bconfig v0.2.5 / transport/http v0.3.0 批）

### bconf v0.30.0

- `81284a29` feat(bconf): AppSpec.domains[] 新增 deps 声明域依赖接线

### contrib/validation-protovalidate v0.1.0

- `a03fd42b` feat(contrib/validation-protovalidate): protovalidate → berrors 官方桥

### pkg v0.18.0

- `48013407` chore(release): 发布 bconf v0.30.0 / pkg v0.18.0 / transport/web v0.3.0 / validation-protovalidate v0.1.0
- `4c356af2` feat(pkg): storeerr 哨兵桥 + appkit.DynamicAuditor

### transport/web v0.3.0

- `48013407` chore(release): 发布 bconf v0.30.0 / pkg v0.18.0 / transport/web v0.3.0 / validation-protovalidate v0.1.0
- `bfcb5c0a` feat(transport/web): protojson 选项与响应状态码可配
- `709b8a14` chore(release): 依赖归位与 CHANGELOG——41 个模块升版（bald v0.56.1 / cli v0.15.0 / bconf v0.29.0 / pkg v0.17.0 / transport/http v0.3.0 等）
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

## 2026-11-20

### bald v0.56.1

- `da90f78c` docs(ar): dup-clone 目标 130→290（用户决策，与分层边界数学冲突的结构下限）+ AR-13 早返回半版正式关闭登记（gin Copy 架构约束）
- `23431c3c` fix(ci): example govulncheck 改在 _example/bald module 内跑——仓库根视角的 pattern 对独立 module 报 directory prefix 错误（CI example job 失败根因之二）
- `a24cd888` test(ar-batch5): audit-stream BufferFullFallsBack 改钉 AR-31 后语义——Close 后 Record 全走 fallback（不丢事件），两事件按序保留
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `92605e7b` docs: 节点熔断设计.md 补 AR-7/AR-18 口径——Registry 归属契约与 DoneInfo 分类（批次 3 审阅 B2 遗留的未提交部分）
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `11075cbf` chore(dev): 项 1 判据与度量落账——dup-clone 指标定义（归一化重复行，基线 496→片1 后 320，目标 130）
- `49f3b4ad` docs(architecture): 补提交 architecture-review-20261118 评审文档本体——README 索引已挂链接而文件未入库，docscheck 死链判红（AR 批次收尾）
- `6398e861` docs: architecture-review-20261118 挂入 README 索引（AR-1…31 评审首版）
- `b14c53e7` fix(retry): 默认抖动改为 FullJitter，修正文档承诺与默认行为的分裂
- `22c91c3c` fix(docscheck): 包集合判据补上 cli/internal/fsatomic（上游 79b899a5 遗留）
- `d2a47530` chore(deps): 清理根 module 惰性 replace——log/charm、log/sentry 目录不存在，ratelimit 指向机器特定绝对路径；三者均无 require 对应，pkg 自带相对 replace 不受影响
- `4662bed0` chore(dev): 架构分析 5 轮收尾账本（REPORT/smell/run.json 判据全闭合）
- `1ccd5c03` dev(round 1): broker/transport 崩溃级并发缺陷修复：kafka 解锁裸读 writer、批量订阅 NewTicker(0) panic、rabbitmq waitConnection 双重 close 与无锁字段写、transport Stop 无锁改订阅映射（真实 crash 复现后修复） [ns_per_op=NA]

### bconf v0.29.0

- `8fb78569` feat(ar-16): server.proto Http 段扩展 read_header_timeout/idle_timeout/max_body_bytes 契约字段 + transport/http 接线（未配置走构造期默认 10s/120s/不设上限）——buf 本地插件重派生，契约与实现单一来源；client.proto timeout 注释同步 AR-15 默认语义
- `0c26e3e1` fix(bconf): buf.sha256 表补齐 v1.72.0 资产哈希——a41c961e 升级 pin 漏改本表
- `5416f5bd` test: 时长契约两面钉全——bootstrap 对齐拒绝面 + bconf 穷举补盲
- `f13309eb` feat(middleware): 接线 timeout.max_buffer_bytes 契约并钉住防漂移
- `a41c961e` chore(bconf): buf pin 1.57.2 → 1.72.0（生成物字节零漂移）
- `6b6952b8` fix(bconf): 契约装载 fail-closed 收口三连——裸数字时长拒绝（J5，此前 stop_timeout:30 静默落 30ns）、tlsconf file+config 同设报错（此前按 switch 顺序静默取 file）、repeated Duration 列表元素与单数同款 coercion（此前整列透传复活 singular 已修 bug）；复现测试红转绿
- `f3090fd1` dev(round 5): bconf 7 份复制 flag setter 收敛为单一泛型 scalarSetter（J2）：行为逐字节不变（Type/String/Set 全走 pflag Value 接口回归），alloc guard 基线不退化，cov:excl 整块豁免语义经 coverage-merge 实测成立 [ns_per_op=NA]

### bconfig v0.2.5

- `0b36b04d` fix(windows): 跨平台路径语义收口——domainDir 恒定 slash、ReadDir/Stat 前置判型（Windows 静默空不再吞错）、no-panic/logging 豁免前缀 ToSlash（Windows 假阳性）、插件 exec 用 go 替代 /bin/echo、CWD 删除类测试按平台能力跳过
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### bootstrap v0.13.9

- `588a796e` review(ar-batch4): blocking 落地——AR-3 的 pin 改条件式（仅当正式装载按自身规则发现不到文件时才复用预装载路径），Name-Env 多环境文件布局的发现路由恢复原状（无条件 pin 会把 prod 覆盖静默关掉）；LocalFile/Settings 文档块拆分；发现轴序说明；AR-12 负载不变量与遗留冻结（effect/component 预算）注记；compileDecl 两遍口径注记
- `78f397ee` fix(appkit): 配置两遍装载同源 + 身份字段解冻（AR-3/AR-12）——discoverLocalFile 补注释承诺的 Name.yaml 回退（此前 Env 非空时只找 Name-Env，预装载按 Name 找到的文件正式装载找不到，运行期 Settings() 为空且不受 watch）；Store.LocalFile() 暴露发现路径，预装载透传给正式装载（两遍同源）；身份 id/version/stop_timeout 在 BeforeStart 首次同步后从最终契约刷新（预装载无 env/flag/remote 层，注册中心实例 version 与停机预算此前冻结在旧值，J9）。发现规则与刷新语义测试钉住
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `5416f5bd` test: 时长契约两面钉全——bootstrap 对齐拒绝面 + bconf 穷举补盲
- `0b36b04d` fix(windows): 跨平台路径语义收口——domainDir 恒定 slash、ReadDir/Stat 前置判型（Windows 静默空不再吞错）、no-panic/logging 豁免前缀 ToSlash（Windows 假阳性）、插件 exec 用 go 替代 /bin/echo、CWD 删除类测试按平台能力跳过
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### broker v0.4.2

- `a24cd888` test(ar-batch5): audit-stream BufferFullFallsBack 改钉 AR-31 后语义——Close 后 Record 全走 fallback（不丢事件），两事件按序保留
- `870a8e71` fix(broker): AR-30 缺陷群——SubscriberSyncMap.RemoveOnly 按 topic+身份双校验（旧订阅者迟到 Unsubscribe 不删新条目，broker+rabbitmq+kafka 三调用方同改）；kafka 退避 Sleep 随 ctx 取消（两处发布路径）、Subscribe 克隆 Dialer 再改 Timeout（不再互相覆盖共享实例）；rabbitmq 重连退避随 close 中断（Close 后不再无限重拨）；etcd watcher reWatch 加 mu 防置换竞争

### broker/kafka v0.3.2

- `870a8e71` fix(broker): AR-30 缺陷群——SubscriberSyncMap.RemoveOnly 按 topic+身份双校验（旧订阅者迟到 Unsubscribe 不删新条目，broker+rabbitmq+kafka 三调用方同改）；kafka 退避 Sleep 随 ctx 取消（两处发布路径）、Subscribe 克隆 Dialer 再改 Timeout（不再互相覆盖共享实例）；rabbitmq 重连退避随 close 中断（Close 后不再无限重拨）；etcd watcher reWatch 加 mu 防置换竞争
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `1ccd5c03` dev(round 1): broker/transport 崩溃级并发缺陷修复：kafka 解锁裸读 writer、批量订阅 NewTicker(0) panic、rabbitmq waitConnection 双重 close 与无锁字段写、transport Stop 无锁改订阅映射（真实 crash 复现后修复） [ns_per_op=NA]

### broker/rabbitmq v0.2.4

- `870a8e71` fix(broker): AR-30 缺陷群——SubscriberSyncMap.RemoveOnly 按 topic+身份双校验（旧订阅者迟到 Unsubscribe 不删新条目，broker+rabbitmq+kafka 三调用方同改）；kafka 退避 Sleep 随 ctx 取消（两处发布路径）、Subscribe 克隆 Dialer 再改 Timeout（不再互相覆盖共享实例）；rabbitmq 重连退避随 close 中断（Close 后不再无限重拨）；etcd watcher reWatch 加 mu 防置换竞争
- `7cf1428a` fix(batch7): AR-19/20/21/26/27/28/29/31——hedge 节流期 1/8 探针防永久失效；rabbitmq 解码失败不调 handler + nack（AR-21 毒消息对齐 kafka 口径，测试改钉）；gin Recovery panic 落契约日志（AR-26）；gateway stopped 标志防 Stop 先于 Start 泄漏（AR-27）；resiliency 超时注释对齐总预算语义（AR-28）；loki flush 失败有界回填重试（AR-29）；audit-gorm recover 补 fallback + audit-stream Close 后 Record 走 fallback（AR-31）。redis cluster GetMulti 按 hash tag 分组并发 MGET（AR-20，J8 文档承诺对齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `862ae2ab` fix(rabbitmq): amqps:// 未配 TLSClientConfig 时不再默认 InsecureSkipVerify（AR-9）——SNI 取 URL host 走标准证书校验，跳过校验待契约 tls 段显式声明（后续批次）；钉住不安全默认值的测试翻转 + 新增 amqps 子测试
- `85dc03d1` fix(broker/rabbitmq): 半连接态 Publish/Consume 改为 fail-fast，消除 panic 假门禁
- `105ebec9` test(broker/rabbitmq): 补生命周期/重连/并发路径测试，覆盖率 21%→75%
- `1ccd5c03` dev(round 1): broker/transport 崩溃级并发缺陷修复：kafka 解锁裸读 writer、批量订阅 NewTicker(0) panic、rabbitmq waitConnection 双重 close 与无锁字段写、transport Stop 无锁改订阅映射（真实 crash 复现后修复） [ns_per_op=NA]

### cache/redis v0.4.3

- `7cf1428a` fix(batch7): AR-19/20/21/26/27/28/29/31——hedge 节流期 1/8 探针防永久失效；rabbitmq 解码失败不调 handler + nack（AR-21 毒消息对齐 kafka 口径，测试改钉）；gin Recovery panic 落契约日志（AR-26）；gateway stopped 标志防 Stop 先于 Start 泄漏（AR-27）；resiliency 超时注释对齐总预算语义（AR-28）；loki flush 失败有界回填重试（AR-29）；audit-gorm recover 补 fallback + audit-stream Close 后 Record 走 fallback（AR-31）。redis cluster GetMulti 按 hash tag 分组并发 MGET（AR-20，J8 文档承诺对齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### circuitbreaker v0.2.2

- `55bc445f` review(ar-batch3): blocking 双条落地——AR-18 线上形态补齐（balancer DoneInfo.Err 是 gRPC *status.Error，berrors 分类器解不了会全兜 Unknown；berrors 码值与 codes.Code 一一对应，按 status code 直传契约判定）+ AR-7 权威示例与设计文档同步（balancer.go 文档示例、节点熔断设计.md 改装饰器内就地构造）。advisory：cache 拉取 goroutine recover（AR-4 同型）、selector berrors replace 补齐、AR-17 测试口径、failure.go 节点层 ResourceExhausted 后果注记。e2e 失败源改服务侧 deadline 错（Unimplemented 属客户端侧，AR-18 后不再计数）
- `879890c7` fix(batch3): 服务发现与熔断正确性四连（AR-6/7/17/18）——cache 节点剪空视为服务级失效回源（默认 TTL 组合下 30-60s 空/满抖动）、限流窗口内剪空退回全量快照；等待 singleflight 受调用方 ctx 约束（deadline 100ms 实测 3s 返回）；失败口径归一 cb 契约 IsFailureError（节点熔断不再把 4xx/Canceled 记失败，统一链与节点装饰共用单一来源）；示例熔断 Registry 每装饰实例一份（跨服务共享时 Prune 互相清除致熔断永不跳闸）+ Registry 归属契约文档

### cli v0.15.0

- `10a4b90d` fix(cli): release 版本解析剥 dir 前缀 + major≥2 路径校验（AR-10）；fsatomic 覆盖写保留原 mode（AR-22，Windows skip 由 Unix CI 验证）。测试红转绿
- `5d8f5f3f` fix(release): 子目录 module 版本解析剥 dir 前缀（AR-10）——pkg/v1.2.3 此前被解析成 (0,2,3)，feat 提交算出 pkg/v0.3.0 的降级版本（go get 永远选不到）；并新增打 tag 前 major≥2 模块路径 /vN 后缀校验（root 升 major 打出的 v2.0.0 会被代理判非法，J7 fail-fast）。测试红转绿
- `c5d1fe95` fix(codegen): meta.name/roles[].name/domains[].name 形状白名单 ^[a-z][a-z0-9-]*$（AR-11）——只判非空时 ../../escaped 会写出 --out 且 manifest 永不回收（任意目录写入面，J7 fail-fast）；三位置拒绝测试红转绿
- `d7edaafc` test(codegen): writeGuarded 写穿断言改平台无关不变量——IsNotExist 在 Linux 必红
- `dcb39e6b` perf(convention): 全部 14 个 checker 收敛到单次 walk+parse（架构诊断未解决项 5）
- `cb6e0222` style: fsatomic import 按字母序归位（gofmt）
- `79b899a5` feat(cli): 全部 13 处文件写入改原子写（temp+rename）——写盘中断不再留下半截的 appspec.json / IDE mcp.json / CHANGELOG；fsatomic 保留 os.WriteFile 的符号链接穿透语义、权限过 umask（审阅抓出 Chmod 绝对置位会放宽 umask 077 用户的 0600 文件），悬空链接与 Windows 共享冲突按 fail-closed 记录
- `3514799d` style: 修正 domainDir 排版（分号前多余空格）
- `0b36b04d` fix(windows): 跨平台路径语义收口——domainDir 恒定 slash、ReadDir/Stat 前置判型（Windows 静默空不再吞错）、no-panic/logging 豁免前缀 ToSlash（Windows 假阳性）、插件 exec 用 go 替代 /bin/echo、CWD 删除类测试按平台能力跳过
- `6adfa388` dev(round 2): 静默失败三连修复：asynq Start 前置 Redis 探活+Run 错误上抛（假启动）、sse eventTTL 零值时间戳不再清空整个流、cli seedGoMod 复用 goMinorVersion 修复 go go1.NN.Patch 无效指令（三处复现测试红转绿） [ns_per_op=NA]
- `b1475399` chore(deps): cli 归位——bconf v0.28.1 / log v0.6.1（发版后归位）

### cobramcp v0.4.1

- `9c458a4f` fix(batch-final): AR-15/16——出站 HTTP/S3 客户端默认 30s 超时（契约未配置时，J3；显式配 0 仍尊重）；全部 6 处入站 http.Server 构造期默认 ReadHeaderTimeout 10s / IdleTimeout 120s（slowloris 与空闲 keep-alive 不再无限占 fd；契约字段扩展与 max_body_bytes 随 buf 可用环境重派生补齐）
- `0b36b04d` fix(windows): 跨平台路径语义收口——domainDir 恒定 slash、ReadDir/Stat 前置判型（Windows 静默空不再吞错）、no-panic/logging 豁免前缀 ToSlash（Windows 假阳性）、插件 exec 用 go 替代 /bin/echo、CWD 删除类测试按平台能力跳过
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### contrib/audit-gorm v0.2.5

- `7cf1428a` fix(batch7): AR-19/20/21/26/27/28/29/31——hedge 节流期 1/8 探针防永久失效；rabbitmq 解码失败不调 handler + nack（AR-21 毒消息对齐 kafka 口径，测试改钉）；gin Recovery panic 落契约日志（AR-26）；gateway stopped 标志防 Stop 先于 Start 泄漏（AR-27）；resiliency 超时注释对齐总预算语义（AR-28）；loki flush 失败有界回填重试（AR-29）；audit-gorm recover 补 fallback + audit-stream Close 后 Record 走 fallback（AR-31）。redis cluster GetMulti 按 hash tag 分组并发 MGET（AR-20，J8 文档承诺对齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### contrib/audit-stream v0.4.4

- `a24cd888` test(ar-batch5): audit-stream BufferFullFallsBack 改钉 AR-31 后语义——Close 后 Record 全走 fallback（不丢事件），两事件按序保留
- `7cf1428a` fix(batch7): AR-19/20/21/26/27/28/29/31——hedge 节流期 1/8 探针防永久失效；rabbitmq 解码失败不调 handler + nack（AR-21 毒消息对齐 kafka 口径，测试改钉）；gin Recovery panic 落契约日志（AR-26）；gateway stopped 标志防 Stop 先于 Start 泄漏（AR-27）；resiliency 超时注释对齐总预算语义（AR-28）；loki flush 失败有界回填重试（AR-29）；audit-gorm recover 补 fallback + audit-stream Close 后 Record 走 fallback（AR-31）。redis cluster GetMulti 按 hash tag 分组并发 MGET（AR-20，J8 文档承诺对齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### contrib/authn-jwt v0.3.3

- `033ea372` fix(batch5): AR-8/13/14/23——etcd 心跳耗尽不再静默退出（记日志 + 退避无限重注册，实例摘除后重建；测试改钉无限重注册契约）；gin Timeout 的 handler ctx 带超时 deadline（安全半版：感知 ctx 的 handler 超时点收口，早返回半版需 goroutine 安全的 Context 克隆留 AR-13 遗留）；CORS 多源按请求 Origin 回显单值 + Vary: Origin + Validate 拒绝 * 混入具体源（拼接式多源被浏览器整体拒绝）；authn-jwt 构造期校验签名算法非 nil 且在白名单、parser 要求 exp、WithAudience 验签 + 签发补 aud。全部红→绿取证
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### contrib/config-nacos v0.1.3

- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### contrib/observability-otlp v0.4.4

- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### contrib/store-gorm v0.4.3

- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### log/loki v0.3.1

- `7cf1428a` fix(batch7): AR-19/20/21/26/27/28/29/31——hedge 节流期 1/8 探针防永久失效；rabbitmq 解码失败不调 handler + nack（AR-21 毒消息对齐 kafka 口径，测试改钉）；gin Recovery panic 落契约日志（AR-26）；gateway stopped 标志防 Stop 先于 Start 泄漏（AR-27）；resiliency 超时注释对齐总预算语义（AR-28）；loki flush 失败有界回填重试（AR-29）；audit-gorm recover 补 fallback + audit-stream Close 后 Record 走 fallback（AR-31）。redis cluster GetMulti 按 hash tag 分组并发 MGET（AR-20，J8 文档承诺对齐）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `3ad3b627` test(coverage): 批6 log/loki 72.1%→99.3%（flush 失败分支/全类型 toString/批量阈值）、contract 94.7% 登记结构零
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）

### metrics/otel v0.2.3

- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等
- `e5a0a70c` chore(deps): 撤回发布叠加层——dropreplace 临时 bootstrap/bconfig/transport 目录 replace

### metrics/prometheus v0.2.3

- `7a48f62a` chore(deps): metrics/prometheus go.mod/go.sum tidy——bootstrap replace 后 published 条目移除（AR-3 sibling replace 收尾）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等
- `e5a0a70c` chore(deps): 撤回发布叠加层——dropreplace 临时 bootstrap/bconfig/transport 目录 replace

### oss/s3 v0.3.5

- `9c458a4f` fix(batch-final): AR-15/16——出站 HTTP/S3 客户端默认 30s 超时（契约未配置时，J3；显式配 0 仍尊重）；全部 6 处入站 http.Server 构造期默认 ReadHeaderTimeout 10s / IdleTimeout 120s（slowloris 与空闲 keep-alive 不再无限占 fd；契约字段扩展与 max_body_bytes 随 buf 可用环境重派生补齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）

### pkg v0.17.0

- `da90f78c` docs(ar): dup-clone 目标 130→290（用户决策，与分层边界数学冲突的结构下限）+ AR-13 早返回半版正式关闭登记（gin Copy 架构约束）
- `9c458a4f` fix(batch-final): AR-15/16——出站 HTTP/S3 客户端默认 30s 超时（契约未配置时，J3；显式配 0 仍尊重）；全部 6 处入站 http.Server 构造期默认 ReadHeaderTimeout 10s / IdleTimeout 120s（slowloris 与空闲 keep-alive 不再无限占 fd；契约字段扩展与 max_body_bytes 随 buf 可用环境重派生补齐）
- `7cf1428a` fix(batch7): AR-19/20/21/26/27/28/29/31——hedge 节流期 1/8 探针防永久失效；rabbitmq 解码失败不调 handler + nack（AR-21 毒消息对齐 kafka 口径，测试改钉）；gin Recovery panic 落契约日志（AR-26）；gateway stopped 标志防 Stop 先于 Start 泄漏（AR-27）；resiliency 超时注释对齐总预算语义（AR-28）；loki flush 失败有界回填重试（AR-29）；audit-gorm recover 补 fallback + audit-stream Close 后 Record 走 fallback（AR-31）。redis cluster GetMulti 按 hash tag 分组并发 MGET（AR-20，J8 文档承诺对齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `c55422a3` test(ar-batch5): 两处契约测试改钉 AR-8 后语义——etcd 映射测试断言重注册尝试持续增长（耗尽即退出的旧契约已废）+ 每周期节奏与 max_retry 落地；bundle CORS 测试改钉多源回显语义（按请求 Origin 单值 + 白名单外不回写）
- `033ea372` fix(batch5): AR-8/13/14/23——etcd 心跳耗尽不再静默退出（记日志 + 退避无限重注册，实例摘除后重建；测试改钉无限重注册契约）；gin Timeout 的 handler ctx 带超时 deadline（安全半版：感知 ctx 的 handler 超时点收口，早返回半版需 goroutine 安全的 Context 克隆留 AR-13 遗留）；CORS 多源按请求 Origin 回显单值 + Vary: Origin + Validate 拒绝 * 混入具体源（拼接式多源被浏览器整体拒绝）；authn-jwt 构造期校验签名算法非 nil 且在白名单、parser 要求 exp、WithAudience 验签 + 签发补 aud。全部红→绿取证
- `588a796e` review(ar-batch4): blocking 落地——AR-3 的 pin 改条件式（仅当正式装载按自身规则发现不到文件时才复用预装载路径），Name-Env 多环境文件布局的发现路由恢复原状（无条件 pin 会把 prod 覆盖静默关掉）；LocalFile/Settings 文档块拆分；发现轴序说明；AR-12 负载不变量与遗留冻结（effect/component 预算）注记；compileDecl 两遍口径注记
- `78f397ee` fix(appkit): 配置两遍装载同源 + 身份字段解冻（AR-3/AR-12）——discoverLocalFile 补注释承诺的 Name.yaml 回退（此前 Env 非空时只找 Name-Env，预装载按 Name 找到的文件正式装载找不到，运行期 Settings() 为空且不受 watch）；Store.LocalFile() 暴露发现路径，预装载透传给正式装载（两遍同源）；身份 id/version/stop_timeout 在 BeforeStart 首次同步后从最终契约刷新（预装载无 env/flag/remote 层，注册中心实例 version 与停机预算此前冻结在旧值，J9）。发现规则与刷新语义测试钉住
- `879890c7` fix(batch3): 服务发现与熔断正确性四连（AR-6/7/17/18）——cache 节点剪空视为服务级失效回源（默认 TTL 组合下 30-60s 空/满抖动）、限流窗口内剪空退回全量快照；等待 singleflight 受调用方 ctx 约束（deadline 100ms 实测 3s 返回）；失败口径归一 cb 契约 IsFailureError（节点熔断不再把 4xx/Canceled 记失败，统一链与节点装饰共用单一来源）；示例熔断 Registry 每装饰实例一份（跨服务共享时 Prune 互相清除致熔断永不跳闸）+ Registry 归属契约文档
- `962f76e4` review(ar-batch2): 审阅七条 advisory 落地——AR-25 测试改钩子入口态捕获（原断言自我满足，删真修复仍绿）；UndoEffects 回归单次全量快照（跨层保持账本序，分区仅限 stopAll）；closeStore 上收 stopAll 入口覆盖全部 5 个调用点；store 不再置 nil（快照读停机窗口仍可用）；server 段 Provider cleanup 改登记 deferred 层；阶段 5 注释按 TeardownAfter 约束序收口
- `c529cf0f` fix(appkit): 停机序分层与 watcher 生命周期（AR-1/AR-25）——效应账本按 Deferred 标记分区：provider 资源回收 + logger 恢复移到阶段 5（Dispose 之后），阶段 0 只回放全局写入类，排空与钩子期间组件依赖的资源不再被提前关闭；closeStore 幂等并在停机前显式关店，停机窗口的热更不再于 logger 恢复后重建 logger。停机序断言测试红转绿（cleanup 先于钩子 → 晚于 AfterStop）
- `55aa2613` chore(pkg): go.mod re-tidy——transport kernel 新增 testify 依赖经 MVS 抬版 v1.11.1→v1.12.1（项 1 片1 下游波及，审阅 BLOCKING-1 收尾）
- `15b3045a` fix(middleware): 崩溃隔离两洞——gin Timeout goroutine 内 recover 并把 panic 带回主 goroutine 重抛给外层 Recovery（AR-4）；gRPC stream 链头无条件挂统一 Recovery 基线，与 unary 面对齐（AR-5）。子进程/链执行测试红转绿，三处链形测试改钉新口径（含 gofmt 归位）
- `f13309eb` feat(middleware): 接线 timeout.max_buffer_bytes 契约并钉住防漂移
- `7c1bad28` feat(middleware): Timeout 缓冲上限 64KiB + Flush 透传 + buffer 池化
- `633748af` fix(store): 分页计数与 offset 转换补整数溢出守卫
- `b517b277` fix(appkit): 畸形 flag 值改为 fail-fast，保留未知 flag 容忍
- `1751cdbe` fix(appkit): keywatch 回调移出锁外分发——回调触碰订阅面（armKeyWatchers）此前 Unlock 自死锁挂起整条变更分发链；状态提交锁内+per-fire 复核，重入回归测试红转绿
- `0b36b04d` fix(windows): 跨平台路径语义收口——domainDir 恒定 slash、ReadDir/Stat 前置判型（Windows 静默空不再吞错）、no-panic/logging 豁免前缀 ToSlash（Windows 假阳性）、插件 exec 用 go 替代 /bin/echo、CWD 删除类测试按平台能力跳过

### registry v0.5.2

- `55bc445f` review(ar-batch3): blocking 双条落地——AR-18 线上形态补齐（balancer DoneInfo.Err 是 gRPC *status.Error，berrors 分类器解不了会全兜 Unknown；berrors 码值与 codes.Code 一一对应，按 status code 直传契约判定）+ AR-7 权威示例与设计文档同步（balancer.go 文档示例、节点熔断设计.md 改装饰器内就地构造）。advisory：cache 拉取 goroutine recover（AR-4 同型）、selector berrors replace 补齐、AR-17 测试口径、failure.go 节点层 ResourceExhausted 后果注记。e2e 失败源改服务侧 deadline 错（Unimplemented 属客户端侧，AR-18 后不再计数）
- `879890c7` fix(batch3): 服务发现与熔断正确性四连（AR-6/7/17/18）——cache 节点剪空视为服务级失效回源（默认 TTL 组合下 30-60s 空/满抖动）、限流窗口内剪空退回全量快照；等待 singleflight 受调用方 ctx 约束（deadline 100ms 实测 3s 返回）；失败口径归一 cb 契约 IsFailureError（节点熔断不再把 4xx/Canceled 记失败，统一链与节点装饰共用单一来源）；示例熔断 Registry 每装饰实例一份（跨服务共享时 Prune 互相清除致熔断永不跳闸）+ Registry 归属契约文档

### registry/etcd v0.4.3

- `870a8e71` fix(broker): AR-30 缺陷群——SubscriberSyncMap.RemoveOnly 按 topic+身份双校验（旧订阅者迟到 Unsubscribe 不删新条目，broker+rabbitmq+kafka 三调用方同改）；kafka 退避 Sleep 随 ctx 取消（两处发布路径）、Subscribe 克隆 Dialer 再改 Timeout（不再互相覆盖共享实例）；rabbitmq 重连退避随 close 中断（Close 后不再无限重拨）；etcd watcher reWatch 加 mu 防置换竞争
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `c55422a3` test(ar-batch5): 两处契约测试改钉 AR-8 后语义——etcd 映射测试断言重注册尝试持续增长（耗尽即退出的旧契约已废）+ 每周期节奏与 max_retry 落地；bundle CORS 测试改钉多源回显语义（按请求 Origin 单值 + 白名单外不回写）
- `033ea372` fix(batch5): AR-8/13/14/23——etcd 心跳耗尽不再静默退出（记日志 + 退避无限重注册，实例摘除后重建；测试改钉无限重注册契约）；gin Timeout 的 handler ctx 带超时 deadline（安全半版：感知 ctx 的 handler 超时点收口，早返回半版需 goroutine 安全的 Context 克隆留 AR-13 遗留）；CORS 多源按请求 Origin 回显单值 + Vary: Origin + Validate 拒绝 * 混入具体源（拼接式多源被浏览器整体拒绝）；authn-jwt 构造期校验签名算法非 nil 且在白名单、parser 要求 exp、WithAudience 验签 + 签发补 aud。全部红→绿取证
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### registry/nacos v0.3.5

- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### retry v0.3.2

- `7cf1428a` fix(batch7): AR-19/20/21/26/27/28/29/31——hedge 节流期 1/8 探针防永久失效；rabbitmq 解码失败不调 handler + nack（AR-21 毒消息对齐 kafka 口径，测试改钉）；gin Recovery panic 落契约日志（AR-26）；gateway stopped 标志防 Stop 先于 Start 泄漏（AR-27）；resiliency 超时注释对齐总预算语义（AR-28）；loki flush 失败有界回填重试（AR-29）；audit-gorm recover 补 fallback + audit-stream Close 后 Record 走 fallback（AR-31）。redis cluster GetMulti 按 hash tag 分组并发 MGET（AR-20，J8 文档承诺对齐）
- `b14c53e7` fix(retry): 默认抖动改为 FullJitter，修正文档承诺与默认行为的分裂

### selector v0.1.2

- `0a88b836` dev(round 3): selector 每-pick 写锁收敛为读锁快检+双检写锁：p2c/circuitbreaker 稳态 Select 从 1103→473 ns/op（-57%），代价是 churn 真实清理路径 +14%（罕见场景，可接受并如实记录） [ns_per_op=473.3]
- `9d044171` test(coverage): 批6 selector 64.0%→100%、p2c 88.6%→99.0%（注册面/负载交换/prune/EWMA 钳制）
- `6e893053` test(coverage): 批1 零覆盖小包补齐至 100%

### selector/balancer v0.2.2

- `55bc445f` review(ar-batch3): blocking 双条落地——AR-18 线上形态补齐（balancer DoneInfo.Err 是 gRPC *status.Error，berrors 分类器解不了会全兜 Unknown；berrors 码值与 codes.Code 一一对应，按 status code 直传契约判定）+ AR-7 权威示例与设计文档同步（balancer.go 文档示例、节点熔断设计.md 改装饰器内就地构造）。advisory：cache 拉取 goroutine recover（AR-4 同型）、selector berrors replace 补齐、AR-17 测试口径、failure.go 节点层 ResourceExhausted 后果注记。e2e 失败源改服务侧 deadline 错（Unimplemented 属客户端侧，AR-18 后不再计数）

### selector/circuitbreaker v0.1.2

- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `55bc445f` review(ar-batch3): blocking 双条落地——AR-18 线上形态补齐（balancer DoneInfo.Err 是 gRPC *status.Error，berrors 分类器解不了会全兜 Unknown；berrors 码值与 codes.Code 一一对应，按 status code 直传契约判定）+ AR-7 权威示例与设计文档同步（balancer.go 文档示例、节点熔断设计.md 改装饰器内就地构造）。advisory：cache 拉取 goroutine recover（AR-4 同型）、selector berrors replace 补齐、AR-17 测试口径、failure.go 节点层 ResourceExhausted 后果注记。e2e 失败源改服务侧 deadline 错（Unimplemented 属客户端侧，AR-18 后不再计数）
- `879890c7` fix(batch3): 服务发现与熔断正确性四连（AR-6/7/17/18）——cache 节点剪空视为服务级失效回源（默认 TTL 组合下 30-60s 空/满抖动）、限流窗口内剪空退回全量快照；等待 singleflight 受调用方 ctx 约束（deadline 100ms 实测 3s 返回）；失败口径归一 cb 契约 IsFailureError（节点熔断不再把 4xx/Canceled 记失败，统一链与节点装饰共用单一来源）；示例熔断 Registry 每装饰实例一份（跨服务共享时 Prune 互相清除致熔断永不跳闸）+ Registry 归属契约文档
- `0a88b836` dev(round 3): selector 每-pick 写锁收敛为读锁快检+双检写锁：p2c/circuitbreaker 稳态 Select 从 1103→473 ns/op（-57%），代价是 churn 真实清理路径 +14%（罕见场景，可接受并如实记录） [ns_per_op=473.3]

### transport v0.5.2

- `1f0f5ac1` fix(片 3 收尾): rabbitmq RegisterSubscriber 签名恢复 routingKey 维度 5 参原状（片 3 重写时误套 kafka 的 6 参形状，破坏家族 API）——泛型糖走 kernel 的 rabbit 专版（opts 原样透传）；dup-clone 维持 294
- `f2715b06` refactor(transport): 片 3——contract 双份五件套上收 kernel 泛型 Contract（Option/WithServerOptions/WithAfterBuild/Provider 委派骨架），RegisterSubscriber 泛型糖上收 brokertype（补 disableAutoAck 分支），家族壳保留一行委托；dup-clone 311→294（-17）。130 目标与分层边界冲突：provider.go(67) 是 appkit.Provider 壳（刻意留家族包）、options.go(55) 是家族类型面——数学下限 ~290，130 需放宽分层才可达
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `2b7c3620` fix(transport): 片2 审阅收尾——addrs 文案第三动词 Key→Kind 恢复原文 + brokercontract 直测表 + 惰性 replace 删除
- `a0efd836` refactor(transport): 契约装配序列上收 brokercontract kernel——server.<家族> 段的校验/构造/afterBuild 单份化（项 1 片2）
- `00058ba7` refactor(transport): broker 型传输家族统一——生命周期/订阅簿/计量/日志上收共享 kernel（架构诊断未解决项 1 片1）

### transport/asynq v0.6.5

- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `6adfa388` dev(round 2): 静默失败三连修复：asynq Start 前置 Redis 探活+Run 错误上抛（假启动）、sse eventTTL 零值时间戳不再清空整个流、cli seedGoMod 复用 goMinorVersion 修复 go go1.NN.Patch 无效指令（三处复现测试红转绿） [ns_per_op=NA]
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### transport/client v0.2.2

- `9c458a4f` fix(batch-final): AR-15/16——出站 HTTP/S3 客户端默认 30s 超时（契约未配置时，J3；显式配 0 仍尊重）；全部 6 处入站 http.Server 构造期默认 ReadHeaderTimeout 10s / IdleTimeout 120s（slowloris 与空闲 keep-alive 不再无限占 fd；契约字段扩展与 max_body_bytes 随 buf 可用环境重派生补齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### transport/client/resiliency v0.1.2

- `7cf1428a` fix(batch7): AR-19/20/21/26/27/28/29/31——hedge 节流期 1/8 探针防永久失效；rabbitmq 解码失败不调 handler + nack（AR-21 毒消息对齐 kafka 口径，测试改钉）；gin Recovery panic 落契约日志（AR-26）；gateway stopped 标志防 Stop 先于 Start 泄漏（AR-27）；resiliency 超时注释对齐总预算语义（AR-28）；loki flush 失败有界回填重试（AR-29）；audit-gorm recover 补 fallback + audit-stream Close 后 Record 走 fallback（AR-31）。redis cluster GetMulti 按 hash tag 分组并发 MGET（AR-20，J8 文档承诺对齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口

### transport/cron v0.6.5

- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### transport/gateway v0.5.4

- `7cf1428a` fix(batch7): AR-19/20/21/26/27/28/29/31——hedge 节流期 1/8 探针防永久失效；rabbitmq 解码失败不调 handler + nack（AR-21 毒消息对齐 kafka 口径，测试改钉）；gin Recovery panic 落契约日志（AR-26）；gateway stopped 标志防 Stop 先于 Start 泄漏（AR-27）；resiliency 超时注释对齐总预算语义（AR-28）；loki flush 失败有界回填重试（AR-29）；audit-gorm recover 补 fallback + audit-stream Close 后 Record 走 fallback（AR-31）。redis cluster GetMulti 按 hash tag 分组并发 MGET（AR-20，J8 文档承诺对齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### transport/http v0.3.0

- `7aea76b5` test(ar-16): max_body 测试轮询改持锁读 ln——race gate 下的正确观察姿势（CI race job 红的根因之一，本地 -race 复现同址）
- `1131d280` test(ar-16): max_body_bytes 契约字段接线测试——超限 413（handler 读 body 报错形态，对齐真实业务 bind 层）+ 未配置不设上限对照
- `8fb78569` feat(ar-16): server.proto Http 段扩展 read_header_timeout/idle_timeout/max_body_bytes 契约字段 + transport/http 接线（未配置走构造期默认 10s/120s/不设上限）——buf 本地插件重派生，契约与实现单一来源；client.proto timeout 注释同步 AR-15 默认语义
- `9c458a4f` fix(batch-final): AR-15/16——出站 HTTP/S3 客户端默认 30s 超时（契约未配置时，J3；显式配 0 仍尊重）；全部 6 处入站 http.Server 构造期默认 ReadHeaderTimeout 10s / IdleTimeout 120s（slowloris 与空闲 keep-alive 不再无限占 fd；契约字段扩展与 max_body_bytes 随 buf 可用环境重派生补齐）
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等
- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）

### transport/kafka v0.3.4

- `f2715b06` refactor(transport): 片 3——contract 双份五件套上收 kernel 泛型 Contract（Option/WithServerOptions/WithAfterBuild/Provider 委派骨架），RegisterSubscriber 泛型糖上收 brokertype（补 disableAutoAck 分支），家族壳保留一行委托；dup-clone 311→294（-17）。130 目标与分层边界冲突：provider.go(67) 是 appkit.Provider 壳（刻意留家族包）、options.go(55) 是家族类型面——数学下限 ~290，130 需放宽分层才可达
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `2b7c3620` fix(transport): 片2 审阅收尾——addrs 文案第三动词 Key→Kind 恢复原文 + brokercontract 直测表 + 惰性 replace 删除
- `cd3e04ed` style: contract.go gofmt（片2 收尾）
- `a0efd836` refactor(transport): 契约装配序列上收 brokercontract kernel——server.<家族> 段的校验/构造/afterBuild 单份化（项 1 片2）
- `69f1ffb5` refactor(transport): 删除两 shell 的 logger.go——cherry-pick 基于 logger 已删的父提交，未携带删除；89794545 在 main 恢复的两份 logger 是零调用的第二实现（唯一调用面已上收 kernel 实例级日志），J2 重复税本体
- `00058ba7` refactor(transport): broker 型传输家族统一——生命周期/订阅簿/计量/日志上收共享 kernel（架构诊断未解决项 1 片1）
- `89794545` revert(transport): 恢复 logger.go——cherry-pick 批次 1 时卷入了并发会话 项1 kernel 的中间态删除（dev/transport-broker-kernel 分支上有完整配套），main 上单删会破坏 transport/kafka、transport/rabbitmq 构建
- `15b3045a` fix(middleware): 崩溃隔离两洞——gin Timeout goroutine 内 recover 并把 panic 带回主 goroutine 重抛给外层 Recovery（AR-4）；gRPC stream 链头无条件挂统一 Recovery 基线，与 unary 面对齐（AR-5）。子进程/链执行测试红转绿，三处链形测试改钉新口径（含 gofmt 归位）
- `1ccd5c03` dev(round 1): broker/transport 崩溃级并发缺陷修复：kafka 解锁裸读 writer、批量订阅 NewTicker(0) panic、rabbitmq waitConnection 双重 close 与无锁字段写、transport Stop 无锁改订阅映射（真实 crash 复现后修复） [ns_per_op=NA]
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### transport/mcp v0.6.1

- `9c458a4f` fix(batch-final): AR-15/16——出站 HTTP/S3 客户端默认 30s 超时（契约未配置时，J3；显式配 0 仍尊重）；全部 6 处入站 http.Server 构造期默认 ReadHeaderTimeout 10s / IdleTimeout 120s（slowloris 与空闲 keep-alive 不再无限占 fd；契约字段扩展与 max_body_bytes 随 buf 可用环境重派生补齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等
- `e5a0a70c` chore(deps): 撤回发布叠加层——dropreplace 临时 bootstrap/bconfig/transport 目录 replace

### transport/rabbitmq v0.4.2

- `1f0f5ac1` fix(片 3 收尾): rabbitmq RegisterSubscriber 签名恢复 routingKey 维度 5 参原状（片 3 重写时误套 kafka 的 6 参形状，破坏家族 API）——泛型糖走 kernel 的 rabbit 专版（opts 原样透传）；dup-clone 维持 294
- `f2715b06` refactor(transport): 片 3——contract 双份五件套上收 kernel 泛型 Contract（Option/WithServerOptions/WithAfterBuild/Provider 委派骨架），RegisterSubscriber 泛型糖上收 brokertype（补 disableAutoAck 分支），家族壳保留一行委托；dup-clone 311→294（-17）。130 目标与分层边界冲突：provider.go(67) 是 appkit.Provider 壳（刻意留家族包）、options.go(55) 是家族类型面——数学下限 ~290，130 需放宽分层才可达
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `2b7c3620` fix(transport): 片2 审阅收尾——addrs 文案第三动词 Key→Kind 恢复原文 + brokercontract 直测表 + 惰性 replace 删除
- `cd3e04ed` style: contract.go gofmt（片2 收尾）
- `a0efd836` refactor(transport): 契约装配序列上收 brokercontract kernel——server.<家族> 段的校验/构造/afterBuild 单份化（项 1 片2）
- `69f1ffb5` refactor(transport): 删除两 shell 的 logger.go——cherry-pick 基于 logger 已删的父提交，未携带删除；89794545 在 main 恢复的两份 logger 是零调用的第二实现（唯一调用面已上收 kernel 实例级日志），J2 重复税本体
- `00058ba7` refactor(transport): broker 型传输家族统一——生命周期/订阅簿/计量/日志上收共享 kernel（架构诊断未解决项 1 片1）
- `89794545` revert(transport): 恢复 logger.go——cherry-pick 批次 1 时卷入了并发会话 项1 kernel 的中间态删除（dev/transport-broker-kernel 分支上有完整配套），main 上单删会破坏 transport/kafka、transport/rabbitmq 构建
- `15b3045a` fix(middleware): 崩溃隔离两洞——gin Timeout goroutine 内 recover 并把 panic 带回主 goroutine 重抛给外层 Recovery（AR-4）；gRPC stream 链头无条件挂统一 Recovery 基线，与 unary 面对齐（AR-5）。子进程/链执行测试红转绿，三处链形测试改钉新口径（含 gofmt 归位）
- `1ccd5c03` dev(round 1): broker/transport 崩溃级并发缺陷修复：kafka 解锁裸读 writer、批量订阅 NewTicker(0) panic、rabbitmq waitConnection 双重 close 与无锁字段写、transport Stop 无锁改订阅映射（真实 crash 复现后修复） [ns_per_op=NA]
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### transport/sse v0.6.2

- `9c458a4f` fix(batch-final): AR-15/16——出站 HTTP/S3 客户端默认 30s 超时（契约未配置时，J3；显式配 0 仍尊重）；全部 6 处入站 http.Server 构造期默认 ReadHeaderTimeout 10s / IdleTimeout 120s（slowloris 与空闲 keep-alive 不再无限占 fd；契约字段扩展与 max_body_bytes 随 buf 可用环境重派生补齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `6adfa388` dev(round 2): 静默失败三连修复：asynq Start 前置 Redis 探活+Run 错误上抛（假启动）、sse eventTTL 零值时间戳不再清空整个流、cli seedGoMod 复用 goMinorVersion 修复 go go1.NN.Patch 无效指令（三处复现测试红转绿） [ns_per_op=NA]
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等

### transport/websocket v0.2.3

- `9c458a4f` fix(batch-final): AR-15/16——出站 HTTP/S3 客户端默认 30s 超时（契约未配置时，J3；显式配 0 仍尊重）；全部 6 处入站 http.Server 构造期默认 ReadHeaderTimeout 10s / IdleTimeout 120s（slowloris 与空闲 keep-alive 不再无限占 fd；契约字段扩展与 max_body_bytes 随 buf 可用环境重派生补齐）
- `cce4a735` fix(go.mod): 下游 module 补 sibling replace 修模块图断裂（批次 4 副作用）——pkg/appkit 对 bootstrap/config 新增导出（LocalFile/DiscoverLocalFile）后，require published v0.13.8 的 16 个下游构建图里新 API 缺失，GOWORK=off 的发布形态门禁（task lint/race/vuln 与 CI lint）必然判红。按仓库 372 条相对路径 replace 惯例补齐：require bootstrap 的 16 module + circuitbreaker 的 2 module（批次 3 cb.IsFailureError 同因），深度逐 module 校正（1/2/3 级目录）。发版后由 bald release 统一收口
- `65341f61` chore: 全仓 re-tidy 对齐 transport kernel 依赖图 + 删 rabbitmq 测试桩 unused 方法（CI #651 test/lint 闸门收尾）
- `05eaae5a` fix(websocket): 慢客户端发送超时踢除——SendMessage 缓冲满时进入 WithSendTimeout 窗口（默认 10s），超时关闭并注销该会话；此前 select{done,send} 无界阻塞会把 Broadcast 与调用方 goroutine 一起挂死（sse trySend 范式的 websocket 实现，健康客户端零开销直达）
- `2d27d0e9` fix(websocket): 入站路径接入 WithMessageUnmarshaler——此前 netPacketUnmarshaler 字段全仓零读取（marshal 侧走字段、unmarshal 侧直呼 default），自定义包格式静默失效；复现测试红转绿
- `a5de3fbb` dev(round 4): websocket 入站消息路径单次解析：去掉二次整包 unmarshal 与重复 handler 查找，215→106 ns/op（-51%）、704→364 B/op、7→4 allocs [ns_per_op=106.4]
- `45f58eb3` chore(release): 发布 19 个模块——bald v0.56.0 / cli v0.14.0 / bconf v0.28.1 / pkg v0.16.1 等
- `e5a0a70c` chore(deps): 撤回发布叠加层——dropreplace 临时 bootstrap/bconfig/transport 目录 replace

## 2026-11-16

### bald v0.56.0

- `f89b1383` docs: 修正 compose 服务清单漂移注释（consul/mongo → 实际 etcd/redis/nacos）+ cli go.mod pflag 收直
- `4d9a50c1` chore(dev): round 2 收尾账本（REPORT/run.json 判据全闭合）
- `8ba4aaed` dev(round 2): example 补 discovery 出站 + 按节点熔断真消费 [ns_per_op=NA]
- `71b135fc` dev(round 1): picker 缓存填充点套装饰器 + Factory 补地址参数，按节点熔断在 done 反馈管道上激活 [ns_per_op=NA]
- `4c105822` refactor(circuitbreaker): 退役自研 hystrix 后端，入口链熔断收敛到 sentinel
- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `7aa0112a` docs(guide): 同步对抗审查暴露的四处文档失真
- `37f7391a` fix(cli/convention): 修 9 类 checker 误报、2 类漏报与门禁的三个行为洞
- `8402ac88` docs(architecture): 存档 onexai 实战走查，并把 §7 六项缺口的落地与六个真 bug 写进复核
- `448cf898` feat(cli/compose): 本地集成依赖收敛为 compose 命令组（与 CI integration 作业同源）
- `2de3e815` feat(cli/convention): check 注册表 5 → 17 个 checker，输出覆盖率并支持 --min-coverage
- `a699b286` chore(release): 发布 3 个模块——transport/{kafka v0.3.3,rabbitmq v0.4.1,redis v0.3.3}

### bconf v0.28.1

- `4c105822` refactor(circuitbreaker): 退役自研 hystrix 后端，入口链熔断收敛到 sentinel
- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端

### broker v0.4.1

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `851a0c80` experiment: 假设4（receiveLoop 解析全分支 + Do 错误重连路径）：脚本化 pool/conn 直驱——正常消息驱动 typed handler、无 body 跳过、字段类型不符跳过、空 reply 轮、XREADGROUP Do 报错走 recv 重连路径；测试件自身三处跨 goroutine 竞态修正（scripted conn 加锁、boomErr atomic、s.conn 直读移除）。87.1%。     hyp: 剩余大头=receiveLoop 解析与 Do 错误分支，脚本化 pool 可直驱     next: 评估收段——95% 线未到（87.1%）；剩余=recv 退避重连成功编排（需真实断连编排，miniredis 不支持同端口重启）+ ensureGroup 非 BUSYGROUP 错误分支（离线不可构造）；判离线天花板已到，按 95%→87% 口径收段     rollback: 零产品改动（缺陷修复已在 #1），测试族独立成文件
- `3e914c42` experiment: 假设3（reconnect 双分支直驱、binder 解码错误分支、publication 访问器、Init 默认地址拒连）：活 pool 重连成功/死 pool 失败/pool nil 三态，binder Unmarshal 失败分支，pubsub publication 访问器族（Ack 恒 nil=无 pending 概念），stream 无地址 Init 落默认后拒连。81.3→84.8%。     hyp: reconnect/binder/访问器碎点全部可直驱，无需真实断连编排     next: 收段评估——95% 线未到（84.8%），剩余大头=receiveLoop 逐分支（Pong/Subscription.count==0/中间件nil）与 recv 退避重连成功路径；再一轮冲 90%+ 后按离线可达性收段     rollback: 零产品改动，纯测试增量
- `c03751e4` experiment: 假设2（中间件链、Marshal 错误分支、诊断面访问器、Ack 边界、Init 选项贯通、重连退避）：pubsub/stream 双侧 WithSubscriber/WithPublish 中间件链驱动、channel 类 Body Marshal 失败分支、publication Ack 幂等/pool-nil/Error 访问器、Init 的 CommonOptions Context 贯通、miniredis 关停驱 recv 退避循环有界退出。74.5→81.3%。     hyp: 剩余未覆盖=访问器/中间件/Marshal 错误分支，全部可离线直驱     next: 剩余大头=recv/receiveLoop 重连成功路径与 stream onMessage 错误计数——可用 miniredis 重启编排驱动；评估是否够 95%     rollback: 本轮零产品改动（纯测试），独立成文件
- `a051d6aa` experiment: 假设1（双驱动生命周期测试族 + 三个真缺陷修复）：pubsub/stream 全套 miniredis 测试落地（回环/typed binder/AutoAck 语义三态/拒连探针/地址归一化/未连接防护/退订停投递/流 option 透传/extractField）。修复：#5 Subscribe 裸字面量绕过 NewSubscribeOptions → AutoAck 落零值 false、消息永不 XACK、PEL 永久滞留（stream+pubsub 双实体）；#6 Disconnect 写 pool 与 recv goroutine 读 pool 的数据竞争（两驱动 pool 加 mu + getPool 读取口）；#7 Disconnect 后 recv 循环撞 nil pool panic（receiveLoop/ensureGroup 守卫 + 断连即终结订阅）。20.4→74.5%。     hyp: 双驱动全命令面 miniredis 可测（PUBLISH/XADD/XREADGROUP/XACK/XPENDING）；race 面随并发测试族暴露     next: 剩余未覆盖：recv 重连退避循环细节、publish 中间件链、stream MAXLEN 分支已测但 XAUTOCLAIM 未实现（能力层）、publication 错误面     rollback: 三个缺陷修复各一处独立可回滚（Subscribe options 构造 / pool mu+getPool / nil pool 守卫）；测试族独立成文件

### broker/kafka v0.3.1

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `285ea779` experiment: 假设2（balancer 六分支直驱 initPublishOption + 批量处理 + 诊断面 + logger + Scram Dialer 贯通回归）：六种 balancer 的 initPublishOption 分支与 default nil 分支、WithReaderConfig 裸配置下 Brokers 保留回归（缺陷 #8）、Publish 中间件链、handleBatchMessage 直驱（AutoAck 关——CommitMessages 对拒连地址 kafka-go 无限重试会挂死测试）、logError 直驱。66.5→71.7%。     hyp: options/balancer/批量面全部同包直驱，无需真集群     next: 剩余未覆盖=订阅 run 循环的退避细节与双 writer publish 碎分支；71.7% 接近离线可达上限（真集群投递路径归 integration），评估收段     rollback: 零新增产品改动（#8/#9 修复已在 #1），测试族独立成文件
- `5543fe30` experiment: 假设1（broker 原点 Scram 守卫 + options 全表面 + 订阅者消息链直驱）：WithScramMechanism 未知算法名 broker 原点 fail-fast（transport 守卫只挡 transport 路径，此处唯一收口）；二十项 Option 全执行；handleMessage 四分支直驱（binder nil/合法 json/非法 json/handler 出错）；publication 访问器族。途中揭出**第五个真缺陷**——Init 里 WithReaderConfig 整体替换 readerConfig 抹掉 Brokers（Subscribe 空 brokers panic）且填默认 Dialer 使 SASL mechanism 分支恒假静默裸奔；改为 Brokers 保留 + Dialer nil 才落默认并挂 SASL。48.4→66.5%。     hyp: 家族方法论（options 面+消息链直驱+守卫）可直接平移 broker 层     next: 剩余未覆盖=订阅 run 循环/双 writer publish 细节/Close；写侧已有既有族，评估补 Close 与 publish 错误分支后收段     rollback: Scram 守卫与 readerConfig 修复各一处独立可回滚；测试族独立成文件

### broker/rabbitmq v0.2.3

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端

### circuitbreaker v0.2.1

- `4c105822` refactor(circuitbreaker): 退役自研 hystrix 后端，入口链熔断收敛到 sentinel
- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `993a6b0d` fix(circuitbreaker/sres): 同一处滑窗错格，并把 State() 也接到旋转上
- `73dd8ff7` fix(circuitbreaker/hystrix): 滑窗清桶不再错格——同桶样本不再被抹掉
- `2f4e3405` test(circuitbreaker/sres): 冷窗口放行判据扩样本到 500，堵住 race 作业的 8.4e-5 尾巴
- `29d053e9` test(circuitbreaker/sres): 并发放行数不再是无界的断言（§7.4）
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### circuitbreaker/sentinel v0.1.1

- `4c105822` refactor(circuitbreaker): 退役自研 hystrix 后端，入口链熔断收敛到 sentinel
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁

### cli v0.14.0

- `f89b1383` docs: 修正 compose 服务清单漂移注释（consul/mongo → 实际 etcd/redis/nacos）+ cli go.mod pflag 收直
- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `37f7391a` fix(cli/convention): 修 9 类 checker 误报、2 类漏报与门禁的三个行为洞
- `524f4e53` fix(cli): 关闭对抗审查发现的安全承诺破口与三个主链路缺陷
- `448cf898` feat(cli/compose): 本地集成依赖收敛为 compose 命令组（与 CI integration 作业同源）
- `6f646245` feat(cli): MCP 工具面投放只读 gen verify，并用「遍历真实命令树」钉住边界
- `46ec8114` feat(cli/codegen): gen resource 加资源链路、gen verify 只读自证、交付面与三处契约派生修正
- `2de3e815` feat(cli/convention): check 注册表 5 → 17 个 checker，输出覆盖率并支持 --min-coverage
- `c495ac97` chore(deps): cli 归位到 bconf v0.28.0 / cobramcp v0.4.0 / transport/mcp v0.6.0

### encoding v0.2.1

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `04811a8f` test(coverage): 批6 encoding/gob+toml 补 Marshal 编码错误半边→100%
- `f6287b26` test(coverage): 批6 encoding/avro 56.2%→90.6%（null schema 回退/目标类型矩阵，两个不可达防御分支登记）

### log v0.6.1

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `08edd676` test(coverage): 批6 log 96.1%→100%、bslog 62.6%→100%（脱敏各级/多目标写入/flag 与校验全分支）
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发

### metrics v0.2.1

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `e5a0a70c` chore(deps): 撤回发布叠加层——dropreplace 临时 bootstrap/bconfig/transport 目录 replace
- `0425e3f2` chore(deps): metrics 三模块 go.sum 清掉 transport v0.4.0 陈旧条目（叠加层 III 补齐）
- `79ba6936` chore(deps): metrics 三模块补 transport 目录 replace（发布叠加层 III）
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `3694198f` chore(deps): 发版后归位——撤回六条发布窗口 replace，cli log 顶 v0.6.0
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `f20fade5` chore(deps): 发布窗口叠加层——六消费者补 log/retry 本地 replace（tag 后撤回）
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### oss/s3 v0.3.4

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端

### pkg v0.16.1

- `4c105822` refactor(circuitbreaker): 退役自研 hystrix 后端，入口链熔断收敛到 sentinel
- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端

### ratelimit v0.2.1

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `daedfa79` test(coverage): 批6 ratelimit/bbr 86.2%→100%（CPUThreshold/MinQPS 选项合法与非法、关闭后 Allow、Wait ctx 取消、部分桶旋转环形回绕、估算 minQPS 下限与 maxPass 封顶）
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### registry v0.5.1

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位

### selector/balancer v0.2.1

- `71b135fc` dev(round 1): picker 缓存填充点套装饰器 + Factory 补地址参数，按节点熔断在 done 反馈管道上激活 [ns_per_op=NA]
- `92cbdd92` test(coverage): 批6 selector/balancer 42.0%→100%（bufconn 真拨号 Build/Pick 全分支）

### selector/circuitbreaker v0.1.1

- `71b135fc` dev(round 1): picker 缓存填充点套装饰器 + Factory 补地址参数，按节点熔断在 done 反馈管道上激活 [ns_per_op=NA]
- `4c105822` refactor(circuitbreaker): 退役自研 hystrix 后端，入口链熔断收敛到 sentinel

### transport v0.5.1

- `dc22ec49` refactor: 精简后端实现面——按国内业界常用度收敛到每模块 1–3 个后端
- `f71c1a18` experiment: 假设3（覆盖路径真缺陷：同 topic 覆盖时旧订阅者从不 Unsubscribe——双份投递 + 订阅 goroutine 泄漏到连接关闭）修复 + 回归测试（一条消息只投一次）；WithTLSConfig 两分支、post-Start 重复登记（logWarnf 路径）补齐。91.5→96.6%。     hyp: 剩余碎点里藏着家族同构的第三个行为缺陷（覆盖即泄漏），修法对齐收敛语义     next: 剩 3.4%：Start 的 Init 失败分支（离线不可构造）、粘滞/幂等已覆盖——收段线 95% 已过，评估收段     rollback: 缺陷修复一处（doRegisterSubscriber 的 old.Unsubscribe），回归测试钉死行为
- `30120cf8` experiment: 假设2（options 全表面 + wrapHandler 计量 + 端点语义 + 重入幂等）：九个 ServerOption 全执行并断言落点；WithMetrics 注入驱动 wrapHandler 三路（received/duration histogram/error counter）；凭证端点脱敏（miniredis RequireAuth + userinfo URL）；url.Parse 失败回退原值；double Start/Stop 幂等与 Stop 清 deferred 的有意语义钉住；同 topic 重复登记覆盖路径。67.8→91.5%。     hyp: 剩余未覆盖集中在 options 闭包面与 wrapHandler 计量分支，全部可用 miniredis/桩离线驱动     next: 剩 8.5%：Start 的 err 粘滞早退分支、Endpoint 的 started 双分支细节、logger 常量面——多为 1-2 语句碎点，收益递减；下一步评估是否够到 95% 收段线     rollback: 测试独立成文件，零产品改动
- `6073fc43` experiment: 假设1（deferred 订阅丢失修复 + 首批生命周期测试族）：doRegisterSubscriberMap 部分失败改为「成功才摘条目」（旧实现无条件清空 deferred 队列——Start 失败后重试订阅静默丢失，家族同构缺陷）；新增 server_lifecycle_test.go 五族——桩验证收敛语义、miniredis 生命周期（Start/Stop/端点）、deferred 与 live 双路注册回环、粘滞错误。17.9→67.8%。     hyp: 服务器面 80% 语句从未被任何测试执行（-short 下），修复+生命周期族一步到位     next: 剩余未覆盖面：Stop 后再 Start 的重入语义、wrapHandler（metrics 注入）、WithServerOptions 追加序、Start 失败各分支（Init/Connect）、kind/logger 常量面     rollback: 修复收敛语义独立可回滚（doRegisterSubscriberMap 一处）；测试族独立成文件
- `e5a0a70c` chore(deps): 撤回发布叠加层——dropreplace 临时 bootstrap/bconfig/transport 目录 replace

### transport/client/resiliency v0.1.1

- `4c105822` refactor(circuitbreaker): 退役自研 hystrix 后端，入口链熔断收敛到 sentinel

## 2026-11-14

### transport/kafka v0.3.3

- `4fba4187` experiment: 假设4（冲收段线）：泛型 wrapper 两分支（桩捕获 wrapped handler 合成事件直驱——case *T 与 default/unsupported type）、double Start 幂等。96.3% 过 95% 收段线。     hyp: wrapper 体离线不可投递但可桩捕获直驱；剩余为 Publish 真投递（真集群才可测）     next: 收段——95% 线已过，剩余为真集群路径（integration 范围）     rollback: 测试独立成文件；桩捕获机制无产品改动
- `2722fdcd` experiment: 假设3（补齐碎片：Init 失败粘滞分支、泛型登记糖 deferred/live 双态 + disableAutoAck 分支、WithTLSConfig 非 nil、logError 直驱）；途中揭出第四个缺陷——WithScramMechanism 未知算法名（"sha256" 小写自然笔误）透传 xdg-go/scram 内部 nil-deref panic，transport 层构造期 fail-fast 点名非法值与合法值域。84.1→91.6%。     hyp: 剩余未覆盖集中在 Start Init 分支、泛型糖与 TLS 变体，全部离线可驱动     next: 剩 8.4% = Publish 真投递路径（真集群才可测）+ doAccept goroutine 细节——95% 线需评估离线可达性上限     rollback: Scram 守卫独立成行（transport options.go）；测试零产品行为改动
- `c768fffb` experiment: 假设1+2（段2 修复平移 + kafka 适配测试族）：两个家族缺陷逐字平移（deferred 收敛语义、覆盖先摘旧订阅）+ 生命周期/桩/粘滞/options 全表面/wrapHandler 单元驱动（kafka Connect 翻标志位，全部离线绿）；途中揭出第三个缺陷——WithScramMechanism 未知算法名透传给 xdg-go/scram 内部 nil-deref panic（"sha256" 小写自然笔误即触发），transport 层构造期 fail-fast 点名非法值。38.8→84.1%。     hyp: 段2 的测试族与修复可直接平移（家族逐字同构），kafka 离线语义使收益率更高     next: 剩 15.9%：wrapHandler 的 s.m==nil 直通分支已覆盖、Publish 路径（真集群才投递）、Endpoint 细节——收段线 95% 需再一轮补 Endpoint/options 碎点     rollback: 两个缺陷修复各一处（doRegisterSubscriberMap / doRegisterSubscriber），Scram 守卫在 transport 层独立成行
- `e5a0a70c` chore(deps): 撤回发布叠加层——dropreplace 临时 bootstrap/bconfig/transport 目录 replace

### transport/rabbitmq v0.4.1

- `5e68ca06` experiment: 假设2+3（Stop 生命周期面、options 全表面、泛型 wrapper 错误透传、baseCtx 兜底、Init 失败粘滞、TLS 非 nil）：成功 Start 后 Stop 三件套钉住（退订/清簿/摘 started + double Stop 幂等）、九项 ServerOption 全执行、typed handler 错误透传分支、baseCtx=nil 兜底补 Background。71.8→97.3%，过 95% 收段线。     hyp: 剩余未覆盖集中在 Stop started-true 面、options 闭包与 Init 失败分支，全部桩可驱     next: 收段——95% 线已过；剩余 2.7% = 真 AMQP 握手内部（broker 层集成范围）     rollback: 测试独立成文件；零产品行为改动（缺陷修复已在 #1）
- `c8855b0d` experiment: 假设1（两个家族缺陷平移 + 测试族落地）：deferred 收敛语义、覆盖先摘旧订阅逐字平移；桩驱生命周期族（部分失败保留/重试收敛、覆盖摘旧、拒连粘滞+端点空、nil ctx 守卫钉住、泛型 wrapper 两分支桩捕获直驱、wrapHandler 计量、double Stop 幂等）。19.4→71.8%。     hyp: server 面整桩可驱（真 AMQP 握手只在 broker 内部），段 2/3 的族直接落地     next: 剩余未覆盖：options 面（WithExchange/WithTLSConfig 等）、Stop 清 deferred 语义、粘滞二次 Start 分支、logger 面     rollback: 两个缺陷修复各一处（doRegisterSubscriberMap / doRegisterSubscriber），测试独立成文件
- `e5a0a70c` chore(deps): 撤回发布叠加层——dropreplace 临时 bootstrap/bconfig/transport 目录 replace

### transport/redis v0.3.3

- `f71c1a18` experiment: 假设3（覆盖路径真缺陷：同 topic 覆盖时旧订阅者从不 Unsubscribe——双份投递 + 订阅 goroutine 泄漏到连接关闭）修复 + 回归测试（一条消息只投一次）；WithTLSConfig 两分支、post-Start 重复登记（logWarnf 路径）补齐。91.5→96.6%。     hyp: 剩余碎点里藏着家族同构的第三个行为缺陷（覆盖即泄漏），修法对齐收敛语义     next: 剩 3.4%：Start 的 Init 失败分支（离线不可构造）、粘滞/幂等已覆盖——收段线 95% 已过，评估收段     rollback: 缺陷修复一处（doRegisterSubscriber 的 old.Unsubscribe），回归测试钉死行为
- `30120cf8` experiment: 假设2（options 全表面 + wrapHandler 计量 + 端点语义 + 重入幂等）：九个 ServerOption 全执行并断言落点；WithMetrics 注入驱动 wrapHandler 三路（received/duration histogram/error counter）；凭证端点脱敏（miniredis RequireAuth + userinfo URL）；url.Parse 失败回退原值；double Start/Stop 幂等与 Stop 清 deferred 的有意语义钉住；同 topic 重复登记覆盖路径。67.8→91.5%。     hyp: 剩余未覆盖集中在 options 闭包面与 wrapHandler 计量分支，全部可用 miniredis/桩离线驱动     next: 剩 8.5%：Start 的 err 粘滞早退分支、Endpoint 的 started 双分支细节、logger 常量面——多为 1-2 语句碎点，收益递减；下一步评估是否够到 95% 收段线     rollback: 测试独立成文件，零产品改动
- `6073fc43` experiment: 假设1（deferred 订阅丢失修复 + 首批生命周期测试族）：doRegisterSubscriberMap 部分失败改为「成功才摘条目」（旧实现无条件清空 deferred 队列——Start 失败后重试订阅静默丢失，家族同构缺陷）；新增 server_lifecycle_test.go 五族——桩验证收敛语义、miniredis 生命周期（Start/Stop/端点）、deferred 与 live 双路注册回环、粘滞错误。17.9→67.8%。     hyp: 服务器面 80% 语句从未被任何测试执行（-short 下），修复+生命周期族一步到位     next: 剩余未覆盖面：Stop 后再 Start 的重入语义、wrapHandler（metrics 注入）、WithServerOptions 追加序、Start 失败各分支（Init/Connect）、kind/logger 常量面     rollback: 修复收敛语义独立可回滚（doRegisterSubscriberMap 一处）；测试族独立成文件
- `e5a0a70c` chore(deps): 撤回发布叠加层——dropreplace 临时 bootstrap/bconfig/transport 目录 replace

## 2026-11-13

### bald v0.55.0

- `56e0c198` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `67b0e53d` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `32647dfe` chore(release): 清除 d33afa8 批次写入的 47 条未打 tag CHANGELOG 条目
- `af150349` fix(ci,transport): 修四类 CI 旧病——redis 注入、go.sum 漂移、TestMongo J4 合规、mcp serve 竞态
- `75929b57` refactor(broker)!: 删除 rocketmq 后端（broker + transport 双 module 与双契约段） **(breaking)**
- `4040cae8` test(bconf): 同步分配剖面守卫与性能基准数字（扫描提速批次收尾）
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `abe529da` chore(release): 清除 29 条未发布批次的孤儿 CHANGELOG 条目
- `39b1a8b7` refactor(ai)!: 删除 ai 模块及其全部接线 **(breaking)**
- `99550d88` chore: gitignore 增加 .zcode/ 本地会话目录
- `3d78c95c` chore(bconf): 移除误入版本库的实验产物并补 gitignore
- `bf9c5316` test(bconf): 同步分配剖面守卫与性能基准数字（实验批次收尾）
- `82e3f307` experiment: 假设8（同型零重装箱）：string/bool/float64 检查通过即返回源箱；整型家族重装箱被测试钉住的 protoreflect 规范型契约阻止，保持原样；75718→74551（-1.5%），allocs 751→694（-7.6%）
- `dfbfa732` experiment: 假设7（marshal 缓冲池化）：ns -0.2%（噪声级）但字节 -7.3%（36280→33632，确定性）——方向性 keep；guard 与性能基准文档已同步 -race 重测（40667B/784 allocs）
- `4b1d5159` experiment: 假设3（canonicalize 熔合规范化）：构建规范树替代「深拷贝+原地改写」，输入只读+折叠索引预检，ns -3.4%、字节 -21%、分配 -20%；折叠形状前提转为闸门测试；alloc_guard/性能基准文档同步
- `f104eeb9` ci: Go 工具链 pin 对齐到 1.27.4（与本地一致）
- `c3c7b3d7` fix(scripts): 清理失败不再终止验收，模块清单禁止静默截断
- `fd2c2760` fix(task): 消除门禁静默跳过与假红，补平台/语法防回归闸门
- `1272af96` docs(architecture): ADR-9 核查后判定达成（清单层已单源，表述双份为可读性取舍）
- `f2f20c11` docs(architecture): ADR-8 第二阶段回填（bootstrap 累计 -38%）
- `54d0d59e` docs(architecture): ADR-8 第一阶段回填（两域拆出）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `6c127b73` docs(architecture): ADR-7 落地 + race 挂死破案回填
- `81a0ae9e` refactor(scripts): coverage 合并器 awk → Go（ADR-7 批 2）
- `bae26bfe` docs(architecture): ADR 排期终态回填——16/18 落地，4 项保持立项
- `bf86814c` docs(devel/guide): 模块边界判据 + 记录纪律 + 命名口径成文（ADR-10/11/13/14 批 2/4）
- `ca4c9ba8` docs(architecture): ADR 批 1 实施回填——五项已修 + race 挂死归属注记
- `a30101f1` docs(architecture): 架构债修正排期（ADR-1…18）——评审发现全部结构化

### bconf v0.28.0

- `75929b57` refactor(broker)!: 删除 rocketmq 后端（broker + transport 双 module 与双契约段） **(breaking)**
- `4040cae8` test(bconf): 同步分配剖面守卫与性能基准数字（扫描提速批次收尾）
- `6d617353` fix(bconf): coerceInt 无符号源回绕拒绝与 float32 字符串化精度
- `a07a6f5e` experiment: 假设3（出线路径单分配）：joinPath 以 Builder+Grow 预留替换 "."+strings.Join，省 Join 中间串——出线键路径串双分配降单分配。3952→3876 ns（-1.9%），12→10 allocs，296→248B。累计 5931→3876（-34.6%），87→10 allocs（-88.5%），1549→248B（-84.0%）。
- `3494c54c` experiment: 假设2（路径串惰性拼接+预分配栈）：递归传组件栈（append 线程式延长，列表下标融合 "k[i]" 单组件），未知键出线时才 "."+Join——免每层递归一次 path+"."+k 分配。首版踩坑：父帧不复用 append 返回的新切片头，每个兄弟分支从自身小容量级联扩容（+36 allocs，B/op +61%）；修法 FindUnknownKeys 按常见深度预分配 cap-16，容量内延长零分配。4456→3952 ns（-11.3%），53→12 allocs，989→296B。累计 5931→3952（-33.4%），87→12 allocs（-86.2%），1549→296B（-80.9%）。
- `7dd3e586` experiment: 假设1（精确命中快路径）：byName 增加精确形条目（proto 原名/JSON name 原样入表），findUnknown 先精确查、miss 才 ToLower——规范形键（文件层 JSON name 形态）免每键一次 ToLower 的扫描与分配。5931→4456 ns（-24.9%），87→53 allocs，B/op 1549→989。并发擦除插曲：发布批次 git 操作曾擦掉首版编辑（allocs 87 未变暴露），重放后验证。
- `39b1a8b7` refactor(ai)!: 删除 ai 模块及其全部接线 **(breaking)**
- `3d78c95c` chore(bconf): 移除误入版本库的实验产物并补 gitignore
- `5c3ee672` experiment: 假设11（子树容器字段缓存）：clearPresentLists 递归只为清容器，纯标量子树确定性 no-op——subtreeHasContainer 描述符级缓存（环重入按 false 截断不漏判）整段跳过；73570→71343（-3.0%）
- `bf9c5316` test(bconf): 同步分配剖面守卫与性能基准数字（实验批次收尾）
- `4384c899` experiment: 假设10（hostname 记忆化重访，revisits_run:2）：discard#1 只否定了 ns 大头假设；alloc 剖面实锤每 op ~5 allocs（Sysctl/nametomib/ByteSliceFromString）。73877→73570（-0.4%），allocs 692→689
- `20fc557b` experiment: 假设9（message 元素列表整列透传）：元素本就透传，整列复用源切片免重建；74551→73877（-0.9%），allocs 694→692
- `82e3f307` experiment: 假设8（同型零重装箱）：string/bool/float64 检查通过即返回源箱；整型家族重装箱被测试钉住的 protoreflect 规范型契约阻止，保持原样；75718→74551（-1.5%），allocs 751→694（-7.6%）
- `dfbfa732` experiment: 假设7（marshal 缓冲池化）：ns -0.2%（噪声级）但字节 -7.3%（36280→33632，确定性）——方向性 keep；guard 与性能基准文档已同步 -race 重测（40667B/784 allocs）
- `31d2322a` experiment: 假设6（候选名折叠外提）：ReplaceAll(候选名) 提到键循环外（定长栈缓冲零分配）；78314→75898（-3.1%，vs 基线累计 -20.5%）
- `a17a089a` experiment: 假设5（branch2 折叠扫描单遍化）：源键外层、候选内层，ReplaceAll(key) 只算一次；单遍保证由不变量1（跨字段折叠键不重合）支撑；86738→78314（-9.7%，vs 基线累计 -18%）
- `936c878c` experiment: 假设4（clearPresentLists 加 dst.Has 守卫）：dst 缺子消息时清理必为 no-op，跳过 Mutable 创建与空递归；ClearMerge 段 15.3→6.1µs，总 92316→86738（-6.1%，vs 基线 -9.2%）
- `4b1d5159` experiment: 假设3（canonicalize 熔合规范化）：构建规范树替代「深拷贝+原地改写」，输入只读+折叠索引预检，ns -3.4%、字节 -21%、分配 -20%；折叠形状前提转为闸门测试；alloc_guard/性能基准文档同步
- `f0f0c0df` experiment: 假设2（coerceMessage 改收描述符，免建 dynamicpb）：分配 -132/op（938→806）、字节 -15%，ns 小幅向好（-0.8%，方向性）

### bconfig v0.2.4

- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `639d2add` test(coverage): 批6 bconfig/vault 82.3%→99.1%（注入模式/键覆盖/secret 缺失/轮询容错与去重/extractValue 边界；初始派发取消分支登记）
- `8562f8e0` test(coverage): 批6 bconfig/http 85.7%→99.3%（注入模式/键覆盖/传输与读体错误/URL 脱敏/无 ETag 轮询去重；初始派发取消分支登记）
- `ee5e2023` test(coverage): 批6 bconfig/nacos 73.3%→100%（建连接缝脚本化：地址解析/client 失败透传/Listen 失败/消费端消失丢弃分支）
- `f5054ce0` test(coverage): 批6 bconfig/kubernetes 20.7%→100%（伪 clientset 注入：init 三分支/Load 取值/Watch 过滤与终止全分支；client 收敛为 kubernetes.Interface）
- `06788841` test(coverage): 批6 bconfig/file 73.5%→96.6%（落定读取接缝脚本化：事件过滤/重读/取消窗/空确认全分支）

### bootstrap v0.13.8

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `d2980540` test(coverage): 批6 bootstrap/config 78.4%→99.2%（重连/错误路径/标量转换；Linux CI 补 233）
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）

### broker v0.4.0

- `75929b57` refactor(broker)!: 删除 rocketmq 后端（broker + transport 双 module 与双契约段） **(breaking)**
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `b05e3a9b` refactor(broker): 删除与链式方法同名的 MessageOption（ADR-2 批 1）
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `e8efcc48` test(broker): 修 SA1029——ctx key 换自定义类型（批6 覆盖率战役带入）
- `c04dd5f6` test(coverage): webrtc 45.6%→（+9 函数）与 broker 51.1%→69.2% 函数口径（-short 纯逻辑面）
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `2116c28f` test(coverage): 批2 broker option 补满 100%，contract/tlstest 覆盖可达分支
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `552c84a6` fix(rocketmq): 假线删掉一条永不判红的连接计数——CI lint 红灯的根因
- `bcd35db1` test(broker/rocketmq): 映射层八行的运行期闸门——进程内假线 + 五处停机/装配/日志修复（§7.24）
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `67acaac4` chore: 发布 bald v0.32.0 等 45 个模块
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### broker/kafka v0.3.0

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `75929b57` refactor(broker)!: 删除 rocketmq 后端（broker + transport 双 module 与双契约段） **(breaking)**
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `095195a1` test(coverage): 落地 //cov:excl 结构性豁免机制，ide/tlstest/kafka 收口 100%
- `2116c28f` test(coverage): 批2 broker option 补满 100%，contract/tlstest 覆盖可达分支
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）

### broker/rabbitmq v0.2.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `095195a1` test(coverage): 落地 //cov:excl 结构性豁免机制，ide/tlstest/kafka 收口 100%
- `2116c28f` test(coverage): 批2 broker option 补满 100%，contract/tlstest 覆盖可达分支
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `148511e9` test(broker/rabbitmq): 补最小可跑测试面（此前 11 个文件零测试）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `07904069` style: 清理全仓 gofmt 漂移

### broker/redis v0.5.0

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `75929b57` refactor(broker)!: 删除 rocketmq 后端（broker + transport 双 module 与双契约段） **(breaking)**
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `eeeb05bb` refactor(broker,release): RedisKey 标准键导出 + release 守卫命名统一（ADR-16/18 批 1）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `5cbefee7` test(coverage): 批4 broker/redis + ai/{openai,langchaingo} 根包 0%→100%
- `2116c28f` test(coverage): 批2 broker option 补满 100%，contract/tlstest 覆盖可达分支
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### cache/redis v0.4.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### cli v0.13.0

- `75929b57` refactor(broker)!: 删除 rocketmq 后端（broker + transport 双 module 与双契约段） **(breaking)**
- `39b1a8b7` refactor(ai)!: 删除 ai 模块及其全部接线 **(breaking)**
- `5f79978a` fix(cli): go.sum 补齐 transport/mcp 与 x/sync 校验和
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `eeeb05bb` refactor(broker,release): RedisKey 标准键导出 + release 守卫命名统一（ADR-16/18 批 1）
- `68668447` feat(codegen): Gate2 增加已实现面白名单（ADR-6 近期段）
- `638bf879` fix(cli): checker 效果验证修正——logging-stdlib 调用级检测 + no-panic AST 版（豁免矩阵）

### cobramcp v0.4.0

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `aaca280c` feat(cobramcp): 服务暴露切 Streamable HTTP（MCP 最新标准），弃用旧版 HTTP+SSE
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）

### contrib/audit-gorm v0.2.4

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### contrib/audit-stream v0.4.3

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### contrib/authn-jwt v0.3.2

- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `347535c5` fix(authn-jwt): 拒绝空/过短 HMAC 密钥与无密钥配置
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### contrib/authz-casbin v0.2.4

- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### contrib/config-nacos v0.1.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### contrib/database/gorm v0.2.1

- `af150349` fix(ci,transport): 修四类 CI 旧病——redis 注入、go.sum 漂移、TestMongo J4 合规、mcp serve 竞态
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志

### contrib/observability-otlp v0.4.3

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发

### contrib/store-gorm v0.4.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `0b7cd242` fix(store-gorm): errcheck 三处挂链调用补显式忽略
- `4d9e5d98` fix(store-gorm): 字段名强制走实体白名单，删除猜名兜底
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `1122ce72` chore(deps): store-gorm protobuf 提直接依赖 + http3 升 bconf v0.26.0
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `7b165dae` test(coverage): 批6 contrib/store-gorm 82.6%→99.7%（操作符/元数据/段驱动全分支）
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### contrib/store-mongo v0.2.3

- `af150349` fix(ci,transport): 修四类 CI 旧病——redis 注入、go.sum 漂移、TestMongo J4 合规、mcp serve 竞态
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）

### log/otelslog v0.1.1

- `af150349` fix(ci,transport): 修四类 CI 旧病——redis 注入、go.sum 漂移、TestMongo J4 合规、mcp serve 竞态
- `4630f414` chore(deps): otelslog go.sum 补全依赖图哈希（goproxy.cn 预热产物）
- `f222a4dc` test(coverage): 批6 log/otelslog 77.4%→99.7%（嵌套类型矩阵/Option/错误晋升；default 分支不可达登记）

### metrics/datadog v0.2.2

- `0425e3f2` chore(deps): metrics 三模块 go.sum 清掉 transport v0.4.0 陈旧条目（叠加层 III 补齐）
- `79ba6936` chore(deps): metrics 三模块补 transport 目录 replace（发布叠加层 III）
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `3694198f` chore(deps): 发版后归位——撤回六条发布窗口 replace，cli log 顶 v0.6.0
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `f20fade5` chore(deps): 发布窗口叠加层——六消费者补 log/retry 本地 replace（tag 后撤回）
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### metrics/otel v0.2.2

- `0425e3f2` chore(deps): metrics 三模块 go.sum 清掉 transport v0.4.0 陈旧条目（叠加层 III 补齐）
- `79ba6936` chore(deps): metrics 三模块补 transport 目录 replace（发布叠加层 III）
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `b0341043` test(coverage): 批6 metrics/otel 99.1%（resource 构造错误出口登记结构性零覆盖）
- `c7f32511` test(coverage): 批6 metrics/otel 71.6%→99.1%（选项映射/导出失败/周期导出真推 OTLP）
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `3694198f` chore(deps): 发版后归位——撤回六条发布窗口 replace，cli log 顶 v0.6.0
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `f20fade5` chore(deps): 发布窗口叠加层——六消费者补 log/retry 本地 replace（tag 后撤回）
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### metrics/prometheus v0.2.2

- `0425e3f2` chore(deps): metrics 三模块 go.sum 清掉 transport v0.4.0 陈旧条目（叠加层 III 补齐）
- `79ba6936` chore(deps): metrics 三模块补 transport 目录 replace（发布叠加层 III）
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `3694198f` chore(deps): 发版后归位——撤回六条发布窗口 replace，cli log 顶 v0.6.0
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `f20fade5` chore(deps): 发布窗口叠加层——六消费者补 log/retry 本地 replace（tag 后撤回）
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### oss/minio v0.3.3

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### oss/s3 v0.3.3

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### pkg v0.16.0

- `20cd88e1` test(appkit): reconcile 测试件对 nil 快照免疫——修 TestReconcile_PartialFailureThenConverges 间歇红
- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `39b1a8b7` refactor(ai)!: 删除 ai 模块及其全部接线 **(breaking)**
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `49ae6aa6` test(middleware): 租户断言落地，注释不再暗示 authn 强制租户
- `bf3a8139` fix(store): 多租户隔离读写两侧 fail-open 收口，身份缺租户改为报错
- `5be2751f` refactor(appkit): 传输面 Option 构造器域拆出（ADR-8 第二阶段）
- `d88002b7` refactor(appkit): 热更新与清理槽位两域拆出 bootstrap.go（ADR-8 第一阶段）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `780ad7f8` refactor(middleware): httpStatusErrors 改按命中惰性缓存（ADR-4 批 1）
- `aa06e3d2` refactor(appkit): providerHints 收敛为例外表 + 指路分句统一中文（ADR-3/5 批 1）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）

### registry/consul v0.1.7

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块

### registry/etcd v0.4.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块

### registry/kubernetes v0.1.7

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）

### registry/nacos v0.3.4

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `81726d05` fix(nacos): 同 service 多实例必须一次 BatchRegister 提交——修复「后者整体替换前者」
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `52549cbc` test(nacos): 映射层九行的运行期闸门——构造期登录桩 + v1 后端读回（§7.22）
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）

### transport v0.5.0

- `75929b57` refactor(broker)!: 删除 rocketmq 后端（broker + transport 双 module 与双契约段） **(breaking)**
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `428f4b24` test(coverage): 批6 transport 17.8%→100%（网卡枚举抽测试接缝，通配/动态端口全分支）
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」
- `6c761301` chore: 发布 27 个模块
- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `e7f0b6cc` feat(transport): broker 型服务器面的契约工厂（§7.28 方向②第三批，方向②收口到 0）
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计

### transport/asynq v0.6.4

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `7ceaf985` chore(release): 存量清偿批依赖归位
- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）

### transport/client v0.2.1

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0

### transport/cron v0.6.4

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `7ceaf985` chore(release): 存量清偿批依赖归位
- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### transport/gateway v0.5.3

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### transport/graphql v0.2.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `3694198f` chore(deps): 发版后归位——撤回六条发布窗口 replace，cli log 顶 v0.6.0
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `f20fade5` chore(deps): 发布窗口叠加层——六消费者补 log/retry 本地 replace（tag 后撤回）
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### transport/http3 v0.3.3

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `1122ce72` chore(deps): store-gorm protobuf 提直接依赖 + http3 升 bconf v0.26.0

### transport/kafka v0.3.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `3694198f` chore(deps): 发版后归位——撤回六条发布窗口 replace，cli log 顶 v0.6.0
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `f20fade5` chore(deps): 发布窗口叠加层——六消费者补 log/retry 本地 replace（tag 后撤回）
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### transport/mcp v0.6.0

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `75929b57` refactor(broker)!: 删除 rocketmq 后端（broker + transport 双 module 与双契约段） **(breaking)**
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）

### transport/rabbitmq v0.4.0

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `75929b57` refactor(broker)!: 删除 rocketmq 后端（broker + transport 双 module 与双契约段） **(breaking)**
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### transport/redis v0.3.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### transport/sse v0.6.1

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `7ceaf985` chore(release): 存量清偿批依赖归位
- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ce4c097c` test(coverage): 批6 transport/sse contract 92.5%→100%（Plan 节点声明/adaptCleanup 两分支）
- `fa40a2af` test(coverage): 批5i transport/sse 离线分支 76.9%→100%
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）

### transport/subscribe v0.1.1

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门

### transport/tcp v0.3.1

- `dba2a8d8` fix(tcp): 缓冲尺寸改实例快照与会话传参——修包级全局 Option 写与残留 session goroutine 读的数据竞争
- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `7ceaf985` chore(release): 存量清偿批依赖归位
- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `5df92326` fix(transport): 手工测试双门（BALD_MANUAL_TESTS）——挂死破案（ADR 批 2 附带）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `c7fa4764` test(coverage): 批6 transport/tcp 99.7%（bytes.Buffer 上 binary.Write 不可达错误出口登记）
- `79cb88c9` test(coverage): 批6 transport/tcp 75.6%→99.7%（客户端收发/服务端分发/Session 生命周期）+ contract 89.3%→100%
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### transport/web v0.2.2

- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `70d65b7e` chore(release): cli/v0.13.0 / bconf 链依赖归位 + CHANGELOG（30 模块 patch/minor）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `26610c1a` test(transport/web): 修 SA4006 死赋值（批6 覆盖率战役带入）
- `b5eb0236` test(coverage): 批5h transport/web 离线可达分支 51.2%→100%
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0

### transport/webrtc v0.3.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `7ceaf985` chore(release): 存量清偿批依赖归位
- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `c04dd5f6` test(coverage): webrtc 45.6%→（+9 函数）与 broker 51.1%→69.2% 函数口径（-short 纯逻辑面）
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### transport/websocket v0.2.2

- `accea5fc` chore(release): 发布 48 个模块——bconf v0.28.0 / broker v0.4.0 / pkg v0.16.0 / transport v0.5.0 / 根 v0.55.0
- `d33afa87` chore(release): 发布 47 个模块——bconf v0.28.0 / pkg v0.16.0 / cli v0.13.0 / 根 v0.55.0
- `7498ac44` chore(deps): 13 个 replace-pkg 模块补 bconfig 目录 replace（发布叠加层 II）
- `42c7ac3d` chore(deps): 13 个 replace-pkg 模块补 bootstrap 目录 replace（发布叠加层）
- `977aa92f` fix(deps): 清理 11 处幻影版本记录（引用了从未发布的 tag）
- `d71c2c94` fix(transport,contracts): 清理 ADR-1 残留半截函数（跨设备收口推送）
- `7ceaf985` chore(release): 存量清偿批依赖归位
- `0e8ce63e` fix(transport,bconfig,registry): logging-r01 存量清偿——框架库日志调用全部收敛 bald/log 契约层
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `76e4e2c4` test(coverage): 批5j transport/websocket 离线分支 72.6%→100%
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `3694198f` chore(deps): 发版后归位——撤回六条发布窗口 replace，cli log 顶 v0.6.0
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `f20fade5` chore(deps): 发布窗口叠加层——六消费者补 log/retry 本地 replace（tag 后撤回）
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

## 2026-11-12

### transport/mcp v0.5.2

- `5df92326` fix(transport): 手工测试双门（BALD_MANUAL_TESTS）——挂死破案（ADR 批 2 附带）
- `64da6e59` refactor(appkit): CleanupFrom 收拢 25 份 adaptCleanup 复制（ADR-1 批 1）
- `a6092206` chore(release): cli v0.10.0 / pkg v0.15.0 / v0.52.0 依赖归位 + 变更日志
- `007b077d` chore(release): pkg v0.14.0 / cli v0.9.0 / v0.51.0 依赖归位 + 变更日志
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志
- `20279ed7` chore(release): pkg v0.12.0 / v0.49.0 依赖归位 + 变更日志
- `1aaf8844` chore(release): pkg v0.11.1 / cli v0.8.0 / v0.48.0 依赖归位 + 变更日志
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `fbaa8397` test(coverage): 批6 transport/mcp 74.2%→100%（生命周期错误路径/注册面/utils 全分支）
- `ec2b025f` chore(release): 2 模块整批发布——pkg v0.11.0 / selector/balancer v0.2.0
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

## 2026-11-11

### bald v0.54.0

- `c95a1f94` feat(cli): onex harness 示例能力对齐收官——no-panic checker + gen app 后置步骤提示
- `b21b4628` docs(architecture): DX 体检标注实施进度——11 项快赢落地、6 项未做
- `4939ca16` docs(guide): quickstart 安装节密度分层（DX-21 快赢 #10）
- `a508b338` docs(guide/architecture): 术语速查表 + architecture 分流表（DX-22/20 快赢 #11/12）
- `22db0f55` docs(guide): 统一中间件契约使用指南 + 旧链篇 deprecated 横幅（DX-23 快赢 #8）

### cli v0.12.0

- `c95a1f94` feat(cli): onex harness 示例能力对齐收官——no-panic checker + gen app 后置步骤提示
- `9901da93` fix(convention): gen-app-drift finding 补 owned 清单与还原指引（DX-8）
- `51973069` feat(cli): bald_gen_app 进 MCP 工具面（只读形态，DX-16 快赢 #4）

### bald v0.53.0

- `fad40af0` feat(cli): onex harness 全量课对照补齐——方法论卡两张 + 源码级 checker + prd translate + 斜杠命令

### cli v0.11.0

- `fad40af0` feat(cli): onex harness 全量课对照补齐——方法论卡两张 + 源码级 checker + prd translate + 斜杠命令

### bald v0.52.0

- `6ec20899` feat(cli): convention 落 PRD 方法论卡（第 23 张）+ 两个确定性 checker（Phase 3）

### cli v0.10.0

- `6ec20899` feat(cli): convention 落 PRD 方法论卡（第 23 张）+ 两个确定性 checker（Phase 3）
- `d091b673` feat(release): sync 增加孤儿归位守卫（DX-14 快赢 #6）
- `56ab22d8` feat(cli): gen app 自动发现 cwd 的 appspec.json（DX-7 快赢 #2）
- `bf594166` feat(cli): gen app 落树时补 go.mod 骨架（DX-1 快赢 #1）

### pkg v0.15.0

- `b914666a` feat(appkit): L3 段覆盖报错附 contract 包建议（DX-13 快赢 #3）

### bald v0.51.0

- `60478bd4` refactor(pkg/middleware)!: 门面 Option 面裁撤——Normalized no-op 删除 + 熔断唯一实现化 + Verify 补统一段判定 **(breaking)**
- `a231624c` docs(architecture): DX 体检增补——文档体系结构性/可读性/实用性/过时剔除（DX-18…28）
- `b2505961` docs(architecture): 开发者体验体检——用户视角摩擦点清单（DX-1…17）留待优化

### cli v0.9.0

- `60478bd4` refactor(pkg/middleware)!: 门面 Option 面裁撤——Normalized no-op 删除 + 熔断唯一实现化 + Verify 补统一段判定 **(breaking)**
- `f4b57d94` chore(release): bconf v0.27.0 / pkg v0.13.0 / v0.50.0 依赖归位 + 变更日志

### pkg v0.14.0

- `60478bd4` refactor(pkg/middleware)!: 门面 Option 面裁撤——Normalized no-op 删除 + 熔断唯一实现化 + Verify 补统一段判定 **(breaking)**
- `b2505961` docs(architecture): 开发者体验体检——用户视角摩擦点清单（DX-1…17）留待优化

## 2026-11-10

### bald v0.50.0

- `d63d5ddd` feat(bconf,pkg)!: 方案 S 收官——统一段补 authn/authz/audit/circuit_breaker 四策略 + 统一熔断件 **(breaking)**

### bconf v0.27.0

- `73228977` fix(bconf): log.pb.go 恢复 pin 工具链口味（go1.27 编译插件产出与入库一致）
- `d63d5ddd` feat(bconf,pkg)!: 方案 S 收官——统一段补 authn/authz/audit/circuit_breaker 四策略 + 统一熔断件 **(breaking)**

### pkg v0.13.0

- `d63d5ddd` feat(bconf,pkg)!: 方案 S 收官——统一段补 authn/authz/audit/circuit_breaker 四策略 + 统一熔断件 **(breaking)**

### bald v0.49.0

- `1109d360` refactor(pkg/middleware)!: 方案 S 批次 4 物理移除——九件协议耦合实现删除、门面面段换血统一件 **(breaking)**

### pkg v0.12.0

- `1109d360` refactor(pkg/middleware)!: 方案 S 批次 4 物理移除——九件协议耦合实现删除、门面面段换血统一件 **(breaking)**

### bald v0.48.0

- `7da39e33` refactor(pkg/middleware): 方案 S 批次 4 标记期收口——shared 壳删除 + 三门面 Deprecated 齐
- `656bf678` feat(cli): gen app --preset 新增 clitool（P1-5 收口：七预设齐）
- `11302856` feat(cli): 生成器按 broker.redis 段派生 contract provider 接线 + mqserver 预设（P1-5 收口）
- `e21c96e6` docs(devel): 能力地图补统一中间件契约面（§9.3）——旧链标 deprecated
- `35d77554` docs(architecture): 文档梳理——过时设计与遗留任务噪音清理

### cli v0.8.0

- `f65009d6` feat(cli): ide init 补 workbuddy 全局 MCP 合并（~/.workbuddy/mcp.json）
- `656bf678` feat(cli): gen app --preset 新增 clitool（P1-5 收口：七预设齐）
- `11302856` feat(cli): 生成器按 broker.redis 段派生 contract provider 接线 + mqserver 预设（P1-5 收口）
- `02d50947` feat(cli): gen app --preset 新增 mcpserver（api 角色 + server.mcp 段）
- `318eb9b8` chore(release): 4 模块整批发布——根 v0.47.0 / cobramcp v0.3.5 / contrib/database/gorm v0.2.0 / transport/http3 v0.3.2

### pkg v0.11.1

- `7da39e33` refactor(pkg/middleware): 方案 S 批次 4 标记期收口——shared 壳删除 + 三门面 Deprecated 齐
- `d3133b4f` chore(release): 2 模块整批发布——bconf v0.26.0 / cli v0.7.0
- `56399414` test(coverage): 批6 pkg/stringcase 92.9%→100%（全分隔符空串/连续下划线/noSplit 谓词/split 守卫/ContainsFn；isLettersOnly/isDigitsOnly 空串守卫、start==-1、Fields 空 token 四处结构性登记，start==-1 经 3016 输入实测 0 命中）
- `b0393a9d` test(coverage): 批6 pkg/id 93.8%→100%（fail-first 随机源令 NewV7 失败，真测 v7→v4 回退两种 hyphen 形态）
- `b94b1336` test(coverage): 批6 pkg/crudbridge 90.7%→100%（Permissions/ShouldAudit 访问器、InjectViewerFromIdentity、ViewerFromContext nil、unit 自定义字段、scopeBranch ALL/未知类型直测）
- `2e42098a` test(coverage): 批6 pkg/validation 86.7%→100%（Register 入参数/首参错误、Validate nil、RequestTypeName nil/值类型、toInt/toInt64/toFloat64 全类型分支；TypeOf 恒非 nil 防御分支登记）
- `7a23b26c` test(coverage): 批6 pkg/testkit 85.7%→100%（FreeAddr 加 listen 接缝，注入失败用 fake-T goroutine 真测 Fatalf 资源耗尽分支）
- `585f9a53` test(coverage): 批6 pkg/metricshttp 76.9%→100%（空 addr/path 缺省回退；占端口触发异步监听失败日志，capturing logger 确定性同步）
- `b690e20f` test(coverage): 批6 pkg/store/inmemory 75.3%→100%（操作符/反射/排序全分支）
- `30612850` test(coverage): 批6 pkg/grpcdiscovery 41.6%→100%（Build/publish/run/Close 全分支）
- `b1919d56` test(coverage): 批6 grpc 中间件 75.4%→99.3%（认证失败/审计旁路/恢复/请求ID）
- `e0c00bd9` test(coverage): 批6 gin 中间件 72.5%→99.8%（认证/CORS/限流/超时/审计旁路）
- `98cda885` test(coverage): 批6 os.Exit 分支改判 re-exec 子进程真测
- `dd9a2da6` test(coverage): 批5k pkg/metrics gRPC RecordActive no-op 分支 94.7%→100%
- `e04d655f` test(coverage): 批5d pkg/middleware 根包 86.7%→100%
- `b3b0e7f0` test(coverage): 批5b appkit 0% 函数 90.1%→92.0%
- `47fec1dc` test(coverage): 批5a appcli 88.7%→100%
- `6e893053` test(coverage): 批1 零覆盖小包补齐至 100%

## 2026-11-09

### cli v0.6.0

- `d06b96cd` feat(cli,example): cron/asynq 升为一等角色传输面并接线 worker 示例
- `59d8dca4` chore(deps): 发版后归位——cli bconf v0.24.0 → v0.24.1

### bconf v0.25.0

- `fbebca18` feat(bconf): appspec ServerSpec 新增 cron/asynq 角色面开关

## 2026-11-08

### pkg v0.11.0

- `6292841d` feat(selector/balancer,pkg): 接线 bald_selector 出站 gRPC 链路
- `880405c5` chore(release): 6 模块整批发布——根 v0.46.0 / bconf v0.24.1 / cli v0.5.0 / selector/circuitbreaker v0.1.0 / transport/client v0.2.0 / transport/client/resiliency v0.1.0
- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发

### selector/balancer v0.2.0

- `6292841d` feat(selector/balancer,pkg): 接线 bald_selector 出站 gRPC 链路
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化

### bald v0.46.0

- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `9e745713` feat(transport/client): 出站韧性显式组合层 resiliency——retry+熔断接成拦截器/RoundTripper（§3.2-6a）
- `36659e2d` feat(selector): 节点熔断桥接件——WithCircuitBreaker 按节点硬排除（onexmesh 吸收 §3.2-5）

### bconf v0.24.1

- `39e2dbe7` fix(bconf): buf.sha256 归位 v1.57.2——pin 漂移致 CI 装 buf 摘要不符
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热

### cli v0.5.0

- `9e745713` feat(transport/client): 出站韧性显式组合层 resiliency——retry+熔断接成拦截器/RoundTripper（§3.2-6a）
- `36659e2d` feat(selector): 节点熔断桥接件——WithCircuitBreaker 按节点硬排除（onexmesh 吸收 §3.2-5）
- `3694198f` chore(deps): 发版后归位——撤回六条发布窗口 replace，cli log 顶 v0.6.0
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位

### selector/circuitbreaker v0.1.0

- `36659e2d` feat(selector): 节点熔断桥接件——WithCircuitBreaker 按节点硬排除（onexmesh 吸收 §3.2-5）

### transport/client v0.2.0

- `53f337d9` chore(release): 回退 610dfe4 发布提交
- `610dfe4b` chore(release): 6 模块整批发布——selector/circuitbreaker 与出站 resiliency 首发
- `9e745713` feat(transport/client): 出站韧性显式组合层 resiliency——retry+熔断接成拦截器/RoundTripper（§3.2-6a）
- `1bc52b57` chore(release): 8 模块整批发布——方案 S 收口与 otelslog 自有化
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### transport/client/resiliency v0.1.0

- `da5de379` fix(transport/client/resiliency): x/net 顶到 v0.60.0——清除可调用 HTTP/2 漏洞
- `9e745713` feat(transport/client): 出站韧性显式组合层 resiliency——retry+熔断接成拦截器/RoundTripper（§3.2-6a）

### bald v0.45.0

- `fdfeab05` refactor(pkg/middleware): observability 统一 + shared 退场（方案 S 批次 2 收口）
- `d4f8b9f2` feat(log/otelslog): OTel 日志桥自有化——上游 v0.21.0 改编 + 本地级别闸门
- `098f5eef` refactor(pkg): 请求观测词表收拢 pkg/semconv——span 面与指标面同一实现（observability-r09）
- `b6fe5064` docs(architecture): 会话交接文档——onexmesh 吸收与方案 S 的成果、阻塞与排期
- `3ceb5db8` feat(pkg/middleware/bundle): 统一段装配 + gin 桥 Abort 修复（方案 S 批次 3 装配面）
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `03961ad5` docs(architecture): module-list 登记 selector 与 selector/balancer
- `c7148e55` docs(architecture): 移植评估完成度回填——第一批+第二批四 tag 发布
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `a86e75ee` docs(architecture): 传输统一抽象重构评估
- `73a15a15` docs(architecture): onexmesh 移植评估——决策表与入会费
- `2b692001` docs(architecture): onexmesh 设计盘点与 bald 路线对照

### contrib/observability-otlp v0.4.2

- `098f5eef` refactor(pkg): 请求观测词表收拢 pkg/semconv——span 面与指标面同一实现（observability-r09）
- `a9b2afc6` chore(deps): 依赖树归位——x/sync v0.24.0 级联与示例 go.sum 预热
- `56acd87a` chore(release): CHANGELOG 登记 bconf v0.24.0 / pkg v0.10.0 与依赖归位
- `3883406f` chore(release): CHANGELOG 登记 pkg v0.9.0（统一策略面六件）
- `236b9be0` chore(release): CHANGELOG 登记 pkg v0.8.0
- `6f1d405a` chore(release): CHANGELOG 登记 pkg v0.7.0 与依赖归位
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位
- `c5be85bb` chore: 发布 3 个模块（bconf v0.23.0 / pkg v0.6.0 / 根 v0.42.0）
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### log v0.6.0

- `d4f8b9f2` feat(log/otelslog): OTel 日志桥自有化——上游 v0.21.0 改编 + 本地级别闸门

### log/otelslog v0.1.0

- `d4f8b9f2` feat(log/otelslog): OTel 日志桥自有化——上游 v0.21.0 改编 + 本地级别闸门

### pkg v0.10.1

- `2d54431f` fix(pkg/middleware): 统一内置件 req 透传——gRPC unary 面不再 nil 化请求消息
- `fdfeab05` refactor(pkg/middleware): observability 统一 + shared 退场（方案 S 批次 2 收口）
- `098f5eef` refactor(pkg): 请求观测词表收拢 pkg/semconv——span 面与指标面同一实现（observability-r09）
- `8bdd45c6` refactor(pkg/middleware): 错误渲染收拢 response 叶子包，pkg↔web 模块环打破（方案 S 收尾）

### retry v0.3.1

- `4c985076` fix(retry,selector): 两处 flaky 测试根修——断言与被测语义对齐

### selector v0.1.1

- `4c985076` fix(retry,selector): 两处 flaky 测试根修——断言与被测语义对齐

### transport/web v0.2.1

- `8bdd45c6` refactor(pkg/middleware): 错误渲染收拢 response 叶子包，pkg↔web 模块环打破（方案 S 收尾）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计

### pkg v0.9.0

- `21e48576` feat(pkg/middleware): 统一策略面六件 + 桥收口——Authn/Authz/Audit/RateLimit/Validator/Defaulter（方案 S 批次 2 完成）

### pkg v0.8.0

- `c3bdea85` feat(pkg/middleware): 统一内置件三件改写——Recovery/RequestID/Timeout（方案 S 批次 2 开篇）

### pkg v0.7.0

- `9136c89d` feat(pkg/middleware): 统一中间件契约 + 三桥 + matcher（方案 S 批次 1）
- `e7e9c14d` chore(release): CHANGELOG 登记 registry v0.5.0 / retry v0.3.0 / selector v0.1.0 / balancer v0.1.0 与依赖归位

### registry v0.5.0

- `1756ddbc` feat(selector,registry/cache): 发现缓存层与负载均衡策略移植

### retry v0.3.0

- `082b2f9c` feat(retry): Bulkhead 出站调用隔离（舱壁）
- `49eb343f` feat(retry): Hedger 对冲请求（降低尾延迟）

### selector v0.1.0

- `1756ddbc` feat(selector,registry/cache): 发现缓存层与负载均衡策略移植

### selector/balancer v0.1.0

- `1756ddbc` feat(selector,registry/cache): 发现缓存层与负载均衡策略移植

## 2026-11-07

### bald v0.44.0

- `d4769e9f` feat(cli): 规范卡收尾六张，卡库 22 张对齐评审目录

### cli v0.4.0

- `f8e1cf60` feat(cli): gen app --preset 预置声明模板集
- `d4769e9f` feat(cli): 规范卡收尾六张，卡库 22 张对齐评审目录

### bald v0.43.0

- `5d572c06` test(docscheck): 卡类别枚举补 contract（与 cli 侧解析同步）
- `1cee2c45` docs(architecture): 评审文档回填 Phase 2 增量记录
- `fe5a4f2d` chore(ci): test 作业接蒸馏卡闸门
- `11e8b83a` feat(cli): ide init 多工具适配与项目级自定义卡
- `efe1c44e` chore(release): CHANGELOG 登记 cli v0.2.0
- `45e664aa` docs(architecture): 登记风险登记册 §7.43 的发版落地现值
- `315843d0` docs(architecture): onexai 差距评审与 Phase 1 验收记录
- `f250d8fb` docs(agents): 仓库根 AGENTS.md 与 llms.txt
- `ea9a97fa` chore(taskfile): convention target 接入规范卡闸门
- `1c83d7cd` test(docscheck): 蒸馏卡完整性闸门与 cli 包集登记

### cli v0.3.0

- `11e8b83a` feat(cli): ide init 多工具适配与项目级自定义卡

### cli v0.2.0

- `578b8a08` feat(cli): ide init 生成 AI 会话引导物
- `75f6e7c4` feat(cli): 规范蒸馏卡 convention 查询与确定性检查
- `9eab57b8` chore(cli): bconf require 归位到已发布的 v0.23.0
- `5b68d929` chore(cli): bconf 归位到 v0.22.0——tag 落地后的下一轮 require
- `32f088fa` chore(cli): bconf 归位到 v0.21.0——tag 落地后的下一轮 require
- `e819b5f9` chore(cli): bconf 归位到 v0.20.0

### bald v0.42.0

- `34eb7aa1` docs: §7.43 补发版现值与远端绿证（run 42358494632 九作业全 success）
- `0a114b82` docs: 登记 §7.43 env 键折叠的兄弟字段盲区，收口 §7.34 ③′
- `fc0118f9` feat(bconf,pkg/appkit): 探针路径与就绪轮询间隔进契约 app 段
- `cf57a708` docs(architecture): §7.34 决策补远端绿证（bald-admin 546c293 / bald ba9b72b 两 run success）
- `ba9b72b7` docs(architecture): §7.34 收口 owner 排期决策——139 值型选项都不搬，只迁 SSE 两 bool
- `5e3cadf2` docs: §7.42 记下已落地的三个 tag 与外部探针结果

### bconf v0.23.0

- `fc0118f9` feat(bconf,pkg/appkit): 探针路径与就绪轮询间隔进契约 app 段

### pkg v0.6.0

- `fc0118f9` feat(bconf,pkg/appkit): 探针路径与就绪轮询间隔进契约 app 段
- `39f986eb` chore: 发布 3 个模块（bconf v0.22.0 / transport/sse v0.6.0 / 根 v0.41.0）

### bald v0.41.0

- `9f0b018f` docs: 登记 §7.42 与六项 owner 口径，Provider 接入补非服务器工厂一节
- `e5f75745` feat(bconf,transport/sse): sse 段补 auto_stream/auto_replay，按 presence 映射

### bconf v0.22.0

- `e5f75745` feat(bconf,transport/sse): sse 段补 auto_stream/auto_replay，按 presence 映射

### transport/sse v0.6.0

- `e5f75745` feat(bconf,transport/sse): sse 段补 auto_stream/auto_replay，按 presence 映射
- `73b105f2` chore: 发布 18 个模块（bconf v0.21.0 / pkg v0.5.0 / transport/client v0.1.0 等）
- `6c761301` chore: 发布 27 个模块
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

## 2026-11-06

### bald v0.40.0

- `18de91af` feat(example,docs): client 段取用腿进 example 作业，登记册收口 §7.28 方向③与 §7.41
- `054e01ea` fix(docscheck,acceptance): 判据表插入注释会截断续行链，表尾的腿静默不跑
- `76eb47d4` feat(transport/client): 新增 client 段适配器模块
- `bd082755` docs(release): cli 归位命令不再硬钉 goproxy.cn
- `e648f061` docs(§7.40): 记下发布窗口内的临时替换例外（已撤回）
- `ce82033c` docs(release): 把本轮索引实测改成可诊断的形状（list 有、产物 404）
- `61eb0620` docs(release): 补「go.sum 也被顶掉」的叠加层形状与本轮代理索引实测

### bconf v0.21.0

- `ad2fa9d7` feat(bconf): 新增 client 出站段与 server.tcp.byte_order 契约

### metrics/datadog v0.2.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### metrics/otel v0.2.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### metrics/prometheus v0.2.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### pkg v0.5.0

- `18de91af` feat(example,docs): client 段取用腿进 example 作业，登记册收口 §7.28 方向③与 §7.41
- `acd60b1c` refactor(pkg,gateway): Discovery 取用口上提到 ApplyScope，resolver 搬进 pkg/grpcdiscovery
- `0b6e20a4` fix(appkit): L3 子段闸门扩到全族，同族未接管子段不再静默

### transport/client v0.1.0

- `13a579c3` test(transport/client): 半装配失败与清理路径补两条可观测腿
- `76eb47d4` feat(transport/client): 新增 client 段适配器模块

### transport/gateway v0.5.2

- `acd60b1c` refactor(pkg,gateway): Discovery 取用口上提到 ApplyScope，resolver 搬进 pkg/grpcdiscovery
- `6c761301` chore: 发布 27 个模块

### transport/graphql v0.2.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### transport/http3 v0.3.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### transport/kafka v0.3.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### transport/mcp v0.5.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### transport/rabbitmq v0.3.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### transport/redis v0.3.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### transport/rocketmq v0.3.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### transport/tcp v0.3.0

- `c4fce214` fix(tcp): 客户端连接字段跨 goroutine 加锁（修 race 作业判红）
- `6daf919f` feat(tcp): 报文头字节序改为按实例配置，全局设置降级为回退默认
- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### transport/webrtc v0.3.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### transport/websocket v0.2.1

- `75d100d3` revert(release): 撤回发布窗口叠加层，改回「本地 pkg + 已发布 bootstrap」

### bald v0.39.0

- `cd246e78` docs(architecture): 补两轮远端绿证——搬迁 42209301699 与循环改形 42216040684/42216040416
- `7a601558` ci(ci.yml): test/race/lint 三条主循环改成 continue-and-summarize，收口 §7.40 的循环截断半边
- `f7cbdba2` docs(architecture): §7.40 发版归属改成 ef8611a 重跑的现值（27 module）并说清 bootstrap 那条是分类器按提交类型算的
- `ef8611a8` fix(pkg,bootstrap): 修 §7.40——§7.39 的 CLI 覆盖链落点从 bootstrap 搬到 pkg/appkit，不新增跨 module 导出符号
- `d0978a9a` docs(§7.39): 撤掉「--plan 看到覆盖后终值」这句假边界，改成实测的 --plan 语义
- `0c128616` docs(architecture): §7.39 状态翻到已修——主表、动作项 53、口径面 ⑥ 与六处 `--log.*` 文档同步
- `665e2c42` test(bootstrap): 派生闸门化 flag 层的契约外取值路由，登记 §7.39
- `f85f0cde` docs(architecture): §7.38 口径回指《设计判据》J9
- `2a848c3a` docs(判据): 新增 J9「配置取值只有契约一条通道」，并修掉 J7 落点里的死符号
- `325b0380` docs(architecture): 登记 §7.38 配置输入路由面，主表形状与状态直方同步到 55 行
- `9e1f4121` test(docscheck): §7.38 链外 env 路由闸门——读侧 AST 派生，符号集合含 Environ
- `3649d835` docs(architecture): §7.37 远端绿证 + 三处口径纠偏（pkg 定级按现值是 minor，不是 patch）
- `e5d52ce9` docs(architecture): 登记 §7.37（repeated 字段 panic 已修）并把 §7.36 的三族证据与 57 的算式写实
- `b9d8531f` test(appkit): §7.36 同族子段静默遮蔽从代码阅读升级为端到端钉子测试
- `4b23fadb` docs(architecture): §7.35 主表列形状做成闸门（转义感知切分），§7.36 登记非服务器面量化
- `8dbdfaf8` docs(architecture): §7.34 判据改 go/ast 派生＋双档值型口径，§7.33 补分母口径独立复跑
- `3dc7e7b4` docs(architecture): §7.34 补框架自身装配面——appkit 16 个 Option 里 2 个纯值 knob 连代码外落点都没有
- `f3548c57` docs(architecture): 登记 §7.34 选项面量化，并把自己第一版不可复跑的数字改成派生口径
- `cb6c61b9` docs(architecture): 登记 §7.33 叶子级读者清点——462 个标量字段 59 个零读者，唯一真缺口 broker.kafka.group_id
- `2ec9ac73` test(docscheck): 收口 §7.31 残余①②——全局位写入方改成派生判据，不再靠手写表被想起来
- `12f66280` ci(workflow-lint): 收口 §7.30 未闭合①——shellcheck 版本 pin 落进仓内，本机与 CI 判同一规则集
- `138f4aed` docs(architecture): §7.28 方向① C-补闸门 blast radius 实测落定——两仓现实工程都碰不到
- `cc6ce801` docs(architecture): 补 §7.32 远端绿证，并纠 §7.28 方向①/J7 的子段静默口径
- `46f5efbc` docs(architecture): 登记 §7.32 过期计划闸门 + 回填 §7.30/§7.31 远端绿证
- `3d5c5826` fix(cli/release): sync/changelog 拒绝过期计划——「已是最新」那句不能是没检查的伪装（§7.32）
- `089ee283` docs(architecture): §7.27 表行的「SetMeterProvider 仍未闭合」改指 §7.31
- `1dfd7674` docs(architecture): 登记 §7.31 与台账 44，并回填 §7.29 远端绿证、标明 §7.30 绿证待下一轮
- `f8e49e66` fix(appkit): 全局 OTel MeterProvider 计划期单选——metrics 与 instrumentation.otlp 不得同时触发（§7.31）
- `e8d37c25` docs(architecture): 登记 §7.30（ci-workflow-lint 的 shellcheck 腿静默缺席）+ 台账 43
- `02c07a36` ci(workflow-lint): 本机缺 shellcheck 时不再静默降级；vuln 计数去掉词分割（§7.30）
- `01bc892f` docs(architecture): 登记 §7.29（vuln 闸门半盲）+ §7.19 补条远端绿证 + 台账 42
- `fa213b68` ci(vuln): 去掉 fail-fast，改为逐模块记账 + 清单吐空即失败（§7.29）
- `eef9dd01` docs(architecture): 登记 §7.19 补条与台账 41，并修掉两处旧口径
- `b389eee9` ci(publish-bconf): §7.9 第七轮——发布作业的 buf pin 从未生效，改装 pin 的脚本并加版本判据
- `47f36974` test(transport): §7.27 取用腿跑成真进程——instrumentation 段 → WithMetrics → 抓取端点有数
- `716decf9` docs(architecture): §7.28 收口三处——方向②远端绿证回填、清点复跑数字、方向①/③ owner 口径
- `e7f0b6cc` feat(transport): broker 型服务器面的契约工厂（§7.28 方向②第三批，方向②收口到 0）
- `b4061549` docs(architecture): 补 §7.28 第二批远端九作业绿证与 acceptance 表回填数字
- `d9fa8d10` feat(transport): graphql/webrtc/mcp 的契约服务器工厂（§7.28 方向②第二批）
- `258ef88e` feat(transport): tcp/websocket/http3 的契约服务器工厂（§7.28 方向②第一批）
- `d5dacc3a` docs(architecture): 登记 §7.26 收口——tencent 四行进离线闸门，§7.14 同族九格清完
- `d09775d0` test(log/tencent): 映射层四行的运行期闸门——进程内假 CLS 线（§7.26）
- `22d9f754` docs(architecture): 登记 §7.28 覆盖面清点，并纠正 §7.27 里那句「契约不产传输服务器」
- `0bbb0e98` docs(architecture): §7.27 补远端绿证与本地 race/lint 证据
- `3c0de299` feat(instrumentation): 新顶层段接通三个埋点后端，判据全离线（§7.27）
- `da9f0f73` docs(architecture): 登记 §7.25 收口与 §7.26 开项——并补上 §7.24 的远端绿证
- `9113e630` test(log/aliyun): 映射层六行的运行期闸门——进程内假 SLS 线（§7.25）
- `90cd6373` docs(architecture): 登记 §7.24 收口——五处缺陷、22 条变异与 race 归因的自我纠正
- `bcd35db1` test(broker/rocketmq): 映射层八行的运行期闸门——进程内假线 + 五处停机/装配/日志修复（§7.24）
- `fff80a4a` docs(architecture): §7.23 补远端绿证——九作业全绿，五条后端腿逐名断言且带秒级窗口
- `0574f02f` docs(architecture): 登记 §7.23——mongodb 八行收口，附 17 条变异与 timeout 的上游掩蔽
- `303b710b` test(mongodb): 映射层八行的运行期闸门——进程内假线 + mongo:7 读回（§7.23）
- `696b75d5` docs(architecture): §7.22 补远端绿证——九作业全绿，六条后端腿逐名断言
- `3f7b328d` docs(architecture): 登记 §7.22——nacos 映射层九行收口，附 12 条变异与 prefix 死字段
- `52549cbc` test(nacos): 映射层九行的运行期闸门——构造期登录桩 + v1 后端读回（§7.22）
- `f6047266` docs(architecture): §7.20 补远端绿证（head 7e60c78，run 41968610411 九作业全绿）
- `cbedbb07` docs(architecture): 登记 §7.21——task 的 pin 被 PATH 旧副本顶掉，改版本判据并配两条变异
- `ab15639f` fix(tools): task 的 pin 工具链改为按版本判定并走 GOBIN 绝对路径
- `7e60c788` docs(architecture): 登记 §7.20——gorm 映射层九行收口，附 26 条变异与两条假绿自纠
- `53cde4ff` test(gorm): 映射层九行的运行期闸门——进程内 go_sqlite + 文件 DSN（§7.20）
- `09ff3021` docs(architecture): 登记 §7.19——asynq 映射层十条腿的运行期闸门与 NewPeriodicTask 的 nil panic
- `e7c824f1` test(asynq): 映射层十行的运行期闸门——进程内 miniredis + 心跳 ServerInfo 直读（§7.19）
- `400cbec3` docs(architecture): 登记 consul v0.1.6 / etcd v0.4.1 发布已执行——tag 落点、代理索引与零 replace 装载取证
- `b7a81bff` chore: 发布 2 个模块（registry/consul v0.1.6、registry/etcd v0.4.1）
- `5995be79` docs(architecture): 补 §7.18 远端绿证，并记下 asynq 那格的前提已被探针推翻
- `97763f40` docs(architecture): 登记 §7.18——consul 映射层十行零判据 + timeout 落点错位
- `c6bae5f2` test(consul): 映射层十行的运行期闸门——进程内假 agent 读回契约值（§7.18）
- `0ef07244` docs(architecture): 补 §7.14/§7.17 的远端绿证
- `0662bc56` docs(architecture): 登记 §7.14/§7.17——映射层的运行期闸门与 heartBeat 的退避缺陷
- `273947ed` test(etcd): 契约段的七行映射各自接上运行期判据
- `944e6ecf` docs(architecture): 补 §7.15/§7.16 的远端绿证与发布面
- `c57f4410` chore: 发布 6 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/gateway v0.5.1、transport/asynq v0.6.2、transport/kafka v0.2.1）
- `fff498af` docs(architecture): 登记 §7.16——gateway 解析器把同内容快照重复推给 gRPC
- `64b72d2c` docs(architecture): 登记 §7.15——asynq 停机闸门复位放行二次 close
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `c72c7f17` docs(retry): 契约退避曲线的口径同步，并登记 §7.14 装配行缺口
- `ae8eb2bf` ci(acceptance): 三条退避判据腿进表，etcd 的 -short 用例由三条扩到七条
- `2367d9c6` docs(retry): 接线后的口径同步——移出未接线清单、锚点重测、退避参数对齐表
- `cb0b948e` docs: 登记 v0.38.0 批次的外部装载收口，并把发布叠加层的两条判据写成人话

### bconf v0.20.0

- `f8e49e66` fix(appkit): 全局 OTel MeterProvider 计划期单选——metrics 与 instrumentation.otlp 不得同时触发（§7.31）
- `d09775d0` test(log/tencent): 映射层四行的运行期闸门——进程内假 CLS 线（§7.26）
- `3c0de299` feat(instrumentation): 新顶层段接通三个埋点后端，判据全离线（§7.27）
- `9113e630` test(log/aliyun): 映射层六行的运行期闸门——进程内假 SLS 线（§7.25）

### bootstrap v0.13.7

- `ef8611a8` fix(pkg,bootstrap): 修 §7.40——§7.39 的 CLI 覆盖链落点从 bootstrap 搬到 pkg/appkit，不新增跨 module 导出符号
- `d0978a9a` docs(§7.39): 撤掉「--plan 看到覆盖后终值」这句假边界，改成实测的 --plan 语义
- `7fc24f45` fix(bootstrap,pkg): 修 §7.39——`--log.*` 摘出合并树，改在校验后写进契约 logger 段
- `665e2c42` test(bootstrap): 派生闸门化 flag 层的契约外取值路由，登记 §7.39
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `c74530ab` docs(architecture): §8 另一半收口——用 AST 符号表实测「文档描述已删 API」，改掉 20 个文件里的假引用

### broker/kafka v0.2.5

- `cb6c61b9` docs(architecture): 登记 §7.33 叶子级读者清点——462 个标量字段 59 个零读者，唯一真缺口 broker.kafka.group_id
- `83cafae9` fix(deps): 7 个模块把 compress/brotli 提到修复版下限（§7.29）

### broker/rocketmq v0.2.2

- `552c84a6` fix(rocketmq): 假线删掉一条永不判红的连接计数——CI lint 红灯的根因
- `bcd35db1` test(broker/rocketmq): 映射层八行的运行期闸门——进程内假线 + 五处停机/装配/日志修复（§7.24）
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### cli v0.1.2

- `3d5c5826` fix(cli/release): sync/changelog 拒绝过期计划——「已是最新」那句不能是没检查的伪装（§7.32）
- `3e19ef9d` chore(cli): 归位 bconf v0.19.0——tag 落地后的下一轮 require
- `3b967189` chore(cli): 归位 bconf require 到 v0.18.0
- `ca1b19d0` test(cli): 夹具的 buf.yaml 改成 v2——真 buf build 那条腿自 691929c 起结构性判红

### contrib/database/gorm v0.1.2

- `83cafae9` fix(deps): 7 个模块把 compress/brotli 提到修复版下限（§7.29）
- `53cde4ff` test(gorm): 映射层九行的运行期闸门——进程内 go_sqlite + 文件 DSN（§7.20）
- `66e50c02` fix(gorm): 驱动枚举闸门挡住 SDK 的静默 sqlite 兜底，migrate:true 不再构造期 panic
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### contrib/database/mongodb v0.1.2

- `83cafae9` fix(deps): 7 个模块把 compress/brotli 提到修复版下限（§7.29）
- `303b710b` test(mongodb): 映射层八行的运行期闸门——进程内假线 + mongo:7 读回（§7.23）
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### contrib/store-mongo v0.2.2

- `83cafae9` fix(deps): 7 个模块把 compress/brotli 提到修复版下限（§7.29）
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### log/aliyun v0.3.1

- `83cafae9` fix(deps): 7 个模块把 compress/brotli 提到修复版下限（§7.29）
- `9113e630` test(log/aliyun): 映射层六行的运行期闸门——进程内假 SLS 线（§7.25）
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）

### log/tencent v0.3.1

- `83cafae9` fix(deps): 7 个模块把 compress/brotli 提到修复版下限（§7.29）
- `d09775d0` test(log/tencent): 映射层四行的运行期闸门——进程内假 CLS 线（§7.26）
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）

### metrics v0.2.0

- `f8e49e66` fix(appkit): 全局 OTel MeterProvider 计划期单选——metrics 与 instrumentation.otlp 不得同时触发（§7.31）
- `3c0de299` feat(instrumentation): 新顶层段接通三个埋点后端，判据全离线（§7.27）

### metrics/datadog v0.2.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `3c0de299` feat(instrumentation): 新顶层段接通三个埋点后端，判据全离线（§7.27）

### metrics/otel v0.2.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `f8e49e66` fix(appkit): 全局 OTel MeterProvider 计划期单选——metrics 与 instrumentation.otlp 不得同时触发（§7.31）
- `3c0de299` feat(instrumentation): 新顶层段接通三个埋点后端，判据全离线（§7.27）
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁

### metrics/prometheus v0.2.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `3c0de299` feat(instrumentation): 新顶层段接通三个埋点后端，判据全离线（§7.27）

### pkg v0.4.0

- `ef8611a8` fix(pkg,bootstrap): 修 §7.40——§7.39 的 CLI 覆盖链落点从 bootstrap 搬到 pkg/appkit，不新增跨 module 导出符号
- `7fc24f45` fix(bootstrap,pkg): 修 §7.39——`--log.*` 摘出合并树，改在校验后写进契约 logger 段
- `db0aeaab` test(appkit): §7.36 同族遮蔽反证从 broker 一族扩成 broker/cache/database 三族
- `d7fbb775` fix(appkit): 段路径反射不把 repeated 消息字段当段（§7.37）
- `b9d8531f` test(appkit): §7.36 同族子段静默遮蔽从代码阅读升级为端到端钉子测试
- `2ec9ac73` test(docscheck): 收口 §7.31 残余①②——全局位写入方改成派生判据，不再靠手写表被想起来
- `f8e49e66` fix(appkit): 全局 OTel MeterProvider 计划期单选——metrics 与 instrumentation.otlp 不得同时触发（§7.31）
- `3c0de299` feat(instrumentation): 新顶层段接通三个埋点后端，判据全离线（§7.27）
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）

### transport/asynq v0.6.3

- `a4de0685` test(transport/asynq): 停机两条腿改判终态——快照判据在 runner 上判红
- `e7c824f1` test(asynq): 映射层十行的运行期闸门——进程内 miniredis + 心跳 ServerInfo 直读（§7.19）
- `3deea4ca` fix(asynq): scheduler_enabled=false 时 NewPeriodicTask 返回明确错误，不再 panic

### transport/graphql v0.2.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `d9fa8d10` feat(transport): graphql/webrtc/mcp 的契约服务器工厂（§7.28 方向②第二批）

### transport/http3 v0.3.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `258ef88e` feat(transport): tcp/websocket/http3 的契约服务器工厂（§7.28 方向②第一批）
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁

### transport/kafka v0.3.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `83cafae9` fix(deps): 7 个模块把 compress/brotli 提到修复版下限（§7.29）
- `e7f0b6cc` feat(transport): broker 型服务器面的契约工厂（§7.28 方向②第三批，方向②收口到 0）

### transport/mcp v0.5.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `d9fa8d10` feat(transport): graphql/webrtc/mcp 的契约服务器工厂（§7.28 方向②第二批）
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁

### transport/rabbitmq v0.3.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `e7f0b6cc` feat(transport): broker 型服务器面的契约工厂（§7.28 方向②第三批，方向②收口到 0）
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁

### transport/redis v0.3.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `e7f0b6cc` feat(transport): broker 型服务器面的契约工厂（§7.28 方向②第三批，方向②收口到 0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）

### transport/rocketmq v0.3.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `e7f0b6cc` feat(transport): broker 型服务器面的契约工厂（§7.28 方向②第三批，方向②收口到 0）
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### transport/tcp v0.2.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `47f36974` test(transport): §7.27 取用腿跑成真进程——instrumentation 段 → WithMetrics → 抓取端点有数
- `258ef88e` feat(transport): tcp/websocket/http3 的契约服务器工厂（§7.28 方向②第一批）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### transport/webrtc v0.3.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `d9fa8d10` feat(transport): graphql/webrtc/mcp 的契约服务器工厂（§7.28 方向②第二批）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### transport/websocket v0.2.0

- `6959e657` chore(release): 13 个适配器 module 的发布窗口叠加层（临时）
- `258ef88e` feat(transport): tcp/websocket/http3 的契约服务器工厂（§7.28 方向②第一批）

## 2026-11-05

### registry/consul v0.1.6

- `c6bae5f2` test(consul): 映射层十行的运行期闸门——进程内假 agent 读回契约值（§7.18）
- `97903e9c` fix(consul): 契约 health_check_timeout 落到检查体，不再误接发现截止期
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `4c07bac2` test(registry/consul): 真机集成腿进 integration 作业，补 consul 独有语义
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### registry/etcd v0.4.1

- `273947ed` test(etcd): 契约段的七行映射各自接上运行期判据
- `59273672` fix(etcd): 断链重注册的三支失败路径都按退避等待，不再只等其中一支

## 2026-11-04

### bconf v0.19.0

- `de17a88b` feat(bconf): 契约新增 bootstrap.v1.Backoff，挂上 registry.etcd.backoff=7

### broker/kafka v0.2.4

- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `3ca50afb` refactor(kafka): 订阅退避改用 retry 的指数曲线 + EqualJitter
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### registry/etcd v0.4.0

- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8f5a6d44` feat(registry/etcd): 契约退避段桥成 retry 曲线，WithRetreat 覆盖两半
- `68c74bbc` refactor(etcd): 重注册退避改用 retry 原语，并给曲线封顶
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### transport/asynq v0.6.2

- `b99e8cc0` fix(asynq): 停机闸门不再复位——并发 Stop 会二次 close 同一通道
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### transport/gateway v0.5.1

- `cedd00a2` fix(gateway): 解析器不再把内容相同的快照推给 gRPC
- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `8d277c47` chore: 发布 20 个模块（含根 v0.38.0）
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### transport/kafka v0.2.1

- `a2c6e431` chore: 发布 4 个模块（bconf v0.19.0、registry/etcd v0.4.0、broker/kafka v0.2.4、transport/kafka v0.2.1）
- `bfe1467b` fix(deps): 补上 retry 进 etcd/kafka 后的 require/go.sum 涟漪
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁

### bald v0.38.0

- `1b2eee2b` docs: 熔断接线的口径同步（十处）+ §7.9 第六轮的远端绿证
- `a84a8d23` test(_example): 四条熔断端到端——起真进程从 YAML/env 断到 503 与 CIRCUIT_OPEN
- `62b5035a` docs(architecture): §7.9 第六轮收口——两轴进仓、撤掉那条「不成比例」的旧理由
- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `d9d09c4e` docs(architecture): §8 三处状态口径同步为已收口，并补两条实测边界（行号锚点 102/0/0、repowiki 生成物 3 处滞后）
- `c74530ab` docs(architecture): §8 另一半收口——用 AST 符号表实测「文档描述已删 API」，改掉 20 个文件里的假引用
- `f70050b0` docs(architecture): §7.13 收口并归因改判——红在 nacos SDK 的进程内令牌桶，不在服务端
- `0d3ce802` docs(architecture): example 作业的 main 绿证（run 41834825763 九作业全 success）
- `6d7eda7a` docs(architecture): 登记 example 作业的远端绿证，并撤掉四处「装配那条没有远端证据」
- `b57dd1e8` ci(example): 示例 module 进 CI——独立 example 作业，三态构建 24 条判据逐条断真 PASS
- `55609dff` docs(contract): 配置契约设计补 proto-contract 作业的取证边界——远端只有正向，三条变异在容器里验活
- `13780ce6` docs(architecture): §7.9 第五轮补远端绿证——proto-contract 在真实 runner 上真 PASS
- `f1c71884` docs(architecture): 登记 §7.9 第五轮——远端证据的来源、边界与三条旧口径的改判
- `cc332023` ci(bconf): §7.9 未闭合①——契约字节判据腿接进 CI（专职作业 proto-contract）
- `b8b0a9a2` docs(architecture): §7.9/7.10/7.11/7.12 补远端绿证——run 41813828397 七作业全 success
- `bd1cb404` docs(architecture): §7.2 补——把「先有基线再谈阈值」那条债的基线实测出来，阈值仍缓做但理由换成实测
- `019dac2e` fix(bconf): §7.9 第四轮——字节门的驱动变量是编译 protoc-gen-go 的 Go，不是 buf 版本
- `ca1b19d0` test(cli): 夹具的 buf.yaml 改成 v2——真 buf build 那条腿自 691929c 起结构性判红
- `2f4e3405` test(circuitbreaker/sres): 冷窗口放行判据扩样本到 500，堵住 race 作业的 8.4e-5 尾巴
- `d70c3a41` test(registry/nacos): 两条摘除机制判据搬进 CI，判据不再挂在示例 module 的 proto 产物上
- `24dd8b78` test(bconf): 字节判据的判红文案不再把工具来源钉死成契约漂移，并登记 §7.9 第三轮
- `2219637a` fix(example/bald): 拆掉无条件钉住的内存 Registrar，让 -tags nacos 的注册接管真生效
- `b8906b76` docs(architecture): 登记 §7.1 示例迁移的收口，新登 §7.10 注册接管缺口
- `691929c8` fix(bconfig/nacos): 默认命名空间写 "public" 会静默空读，改折成空 tenant
- `8fb4afdc` docs(architecture): §7.1 kubernetes 腿补远端绿证（run 41787082957 七作业全绿）
- `ea7ffe33` fix(registry/kubernetes): 注销改为自己发删键 patch，并补 kind 真机腿
- `4c07bac2` test(registry/consul): 真机集成腿进 integration 作业，补 consul 独有语义
- `93ef9237` fix(bconf): 契约产出路径改走本机模板，并把工具版本 pin 变成机器判据
- `6b800a17` docs(architecture): 补本轮远端绿证，并撤掉 §7.1 里已被 §7.2 取代的「未加闸门」条
- `559ac3d6` docs(architecture): 登记 §7.2/§7.9 收口与热更写入方口径（§7.6）——附实测数字与变异证据
- `974c3a70` ci(acceptance): 验收清单脚本化并接进 CI——堵掉「-run 命中 0 个测试也返回 0」的静默绿
- `6393d6a7` test(docscheck): 两条结构闸门——有逻辑的 module 必须有测试、作业文件的 Go 版本必须一致

### ai/eino v0.2.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### ai/langchaingo v0.2.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `07904069` style: 清理全仓 gofmt 漂移

### ai/openai v0.2.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### bconf v0.18.0

- `3baba002` feat(bconf): 两面契约各补 circuit_breaker 段——熔断进入口配置面
- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `cc332023` ci(bconf): §7.9 未闭合①——契约字节判据腿接进 CI（专职作业 proto-contract）
- `019dac2e` fix(bconf): §7.9 第四轮——字节门的驱动变量是编译 protoc-gen-go 的 Go，不是 buf 版本
- `24dd8b78` test(bconf): 字节判据的判红文案不再把工具来源钉死成契约漂移，并登记 §7.9 第三轮
- `93ef9237` fix(bconf): 契约产出路径改走本机模板，并把工具版本 pin 变成机器判据
- `fe7d2b23` test(bconf): 契约产物判红文案带上本机 buf 版本

### bconfig v0.2.3

- `4b2c21f7` fix(bconfig/nacos): Load 带上界重试——SDK 的进程内令牌桶会把同键第 6 次查询不发一帧就判限
- `691929c8` fix(bconfig/nacos): 默认命名空间写 "public" 会静默空读，改折成空 tenant
- `b5748896` test(bconfig/file): §7.8 收口——逐值断言换成三条时序无关的不变量

### cache/local v0.2.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### circuitbreaker/hystrix v0.1.1

- `73dd8ff7` fix(circuitbreaker/hystrix): 滑窗清桶不再错格——同桶样本不再被抹掉
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事

### circuitbreaker/sres v0.1.4

- `993a6b0d` fix(circuitbreaker/sres): 同一处滑窗错格，并把 State() 也接到旋转上
- `2f4e3405` test(circuitbreaker/sres): 冷窗口放行判据扩样本到 500，堵住 race 作业的 8.4e-5 尾巴
- `29d053e9` test(circuitbreaker/sres): 并发放行数不再是无界的断言（§7.4）

### log/aliyun v0.3.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### log/charm v0.3.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### log/loki v0.3.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### log/sentry v0.3.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `07904069` style: 清理全仓 gofmt 漂移

### log/tencent v0.3.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### pkg v0.3.0

- `99194448` feat(pkg/middleware): 熔断接进两面入口链——契约段到拦截器/中间件的通路闭合
- `c74530ab` docs(architecture): §8 另一半收口——用 AST 符号表实测「文档描述已删 API」，改掉 20 个文件里的假引用

### registry/kubernetes v0.1.6

- `ea7ffe33` fix(registry/kubernetes): 注销改为自己发删键 patch，并补 kind 真机腿
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### registry/nacos v0.3.3

- `d70c3a41` test(registry/nacos): 两条摘除机制判据搬进 CI，判据不再挂在示例 module 的 proto 产物上
- `2219637a` fix(example/bald): 拆掉无条件钉住的内存 Registrar，让 -tags nacos 的注册接管真生效
- `6f9a3104` chore: 发布 3 个模块（bald v0.37.2、cli v0.1.1、pkg v0.2.2）
- `d4396185` chore: 发布 3 个模块（bald v0.37.1、cli v0.1.0、pkg v0.2.1）
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）

### transport/grpc v0.2.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）

### transport/http v0.2.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）

### workflow/argo v0.3.0

- `1a31bc27` feat(bconf): 契约字节门的插件两轴落进仓内——判据自编译 protoc-gen-go
- `63f2cecf` chore: 发布 5 个模块（bconf v0.17.0、berrors v0.1.2、bootstrap v0.13.6、pkg v0.2.0、根 v0.37.0）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### bald v0.37.2

- `1ada0f91` fix(appkit): 启动窗口取消判据统一为一条，覆盖 errgroup 之前的两处窗口
- `b845e8cd` docs(architecture): §4.4 补远端绿证，并写清分级还没进任何已发布 pkg tag
- `0561cc91` fix(appkit): 启动窗口内「取消」与「server 崩溃」分级——登记册新增 §4.4
- `326fdd6e` fix(ci): 真实示例的域面闸门换成清单字节比对——gen domain --check 在干净检出跑不动
- `db9e09f8` docs(cli): §3.4 闭环——安装姿势升格为默认按 tag；顺带修掉 Taskfile 的 per-command dir 假绿

### cli v0.1.1

- `326fdd6e` fix(ci): 真实示例的域面闸门换成清单字节比对——gen domain --check 在干净检出跑不动
- `db9e09f8` docs(cli): §3.4 闭环——安装姿势升格为默认按 tag；顺带修掉 Taskfile 的 per-command dir 假绿

### pkg v0.2.2

- `1ada0f91` fix(appkit): 启动窗口取消判据统一为一条，覆盖 errgroup 之前的两处窗口
- `0561cc91` fix(appkit): 启动窗口内「取消」与「server 崩溃」分级——登记册新增 §4.4

行为可见的两条（无 API 变化）：启动序列任一窗口内收到调用方取消（SIGTERM 打在
仍在启动的进程上），且那一步的错误就是这条取消本身时，`Run`/`Serve` 现在返回
`nil`（正常停机）而不是装配错误——进程退出码由 1 变 0；同一窗口里某个 server 的
`Start` 真失败（如端口冲突）时，返回的是那个真实错误，不再是
`appkit: wait for endpoints canceled: context canceled`。

## 2026-11-03

### bald v0.37.1

- `7c345a9d` refactor(cli): 拆出 cli 独立 module（go.mod 零 replace）——§3.4 的 B-iii 落地
- `0d414b0b` docs(architecture): §3.4 记 e4a61bb 的远端绿证与新闸门所在的 test 作业
- `e4a61bbc` docs(architecture): §3.4 标题写清「缺陷未修、文档与闸门已落地」，验活证据去掉个人绝对路径
- `34ac4201` docs: 登记 §3.4 并把 CLI 安装姿势改成真的跑得通的源码检出
- `d1765b5b` test(docscheck): 安装路径闸门——文档围栏里的 go install 不得指向含 replace 的本仓 module

### cli v0.1.0

- `7c345a9d` refactor(cli): 拆出 cli 独立 module（go.mod 零 replace）——§3.4 的 B-iii 落地

### pkg v0.2.1

- `7c345a9d` refactor(cli): 拆出 cli 独立 module（go.mod 零 replace）——§3.4 的 B-iii 落地

### bald v0.37.0

- `57f3b099` docs(architecture): §10 项 9 更新发版批次现值（5 个模块，bootstrap 入批）
- `8b83ccd7` docs: §7.7 收口——env 多词契约键从「走不通」改成可复制即跑的写法
- `b5748896` test(bconfig/file): §7.8 收口——逐值断言换成三条时序无关的不变量
- `63235718` docs(architecture): 更正 §3.1 发版状态与本轮破面的归属
- `0a0d8622` docs(architecture): §10 项 9 登记发版前置的 release plan 现值
- `7a0767be` docs(architecture): 登记 §7.8 假红灯与 §7.7 补全，行号引用换成符号名
- `fc64f3c2` docs(middleware,appkit): §6.2③ 收口——「框架不读 middleware 段」的旧口径全线作废
- `2d094ca8` feat(codegen): 两面脚手架改吃契约段 + _example 端到端实证限流
- `99462a70` feat(middleware,bconf): gRPC 契约段补 rate_limit/timeout（§6.2 未修项①）
- `f2a8652b` feat(middleware): gRPC stream 面补限流与超时（§6.2 未修项②）
- `51aa0048` docs(architecture): §3.3 补发版后的外部装载校验实测

> **破坏性变更**（本区间的提交都没带 `!` 或 `BREAKING CHANGE:` 页脚，所以工具不会给这些条目挂 (breaking) 徽标，破面只能在正文里显式写）：seeded 的 `internal/apiserver.NewRouter` 签名从 `func() *gin.Engine` 变成 `func(mw *bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error)`，gRPC 面新增 seeded 的 `newGRPCChain(mw)`。存量生成工程**重跑 `bald gen app` 后编译失败**——有意如此，让「配置写了不生效」必须经过一次显式改写而不是静默降级。迁移三步见《代码生成工具设计》§8；改完后 `server.{http,grpc}.middleware` 两段由框架读取，继续用 `WithHTTP`/`WithGRPCOptions` 自建链的工程仍在 API 面上，但那两个段对其不生效。

### bconf v0.17.0

- `ca4fb343` fix(bconf,bootstrap): env 多词契约键在合树前折回规范名（§7.7）
- `99462a70` feat(middleware,bconf): gRPC 契约段补 rate_limit/timeout（§6.2 未修项①）

### berrors v0.1.2

- `ca6d1c2d` fix(berrors): grpcerr.ToStatus 不再把 ctx 截止期兜成 Unknown
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `843d3d2a` chore: 清理注释中的批次/排期/迁移痕迹——只留代码逻辑注释

### bootstrap v0.13.6

- `ca4fb343` fix(bconf,bootstrap): env 多词契约键在合树前折回规范名（§7.7）

### pkg v0.2.0

- `fc64f3c2` docs(middleware,appkit): §6.2③ 收口——「框架不读 middleware 段」的旧口径全线作废
- `b149fbf7` feat(appkit): 契约钩子求值两面装配，server.*.middleware 段有了消费者（§6.2 未修项③）
- `99462a70` feat(middleware,bconf): gRPC 契约段补 rate_limit/timeout（§6.2 未修项①）
- `f2a8652b` feat(middleware): gRPC stream 面补限流与超时（§6.2 未修项②）
- `9cf17db1` chore: 发布 30 个模块（含根 v0.35.0）

### bald v0.36.0

- `e0894924` docs(architecture): §3.3 的补救版本号对齐计划实算的 v0.36.0
- `11adba17` docs: 登记 §3.3 根 v0.35.0 装载缺陷，发布流程补两条实测前置
- `ed0927e9` feat(release): tag 前校验模块文件路径能否进 zip
- `b8d609d0` fix(modules): 知识中心导出不进版本库，根模块 zip 恢复可建

### bald v0.35.0

- `73e52dc5` docs(release): tag 前必须确认 HEAD 那轮 CI completed/success
- `c44c3059` docs(architecture): §3.1 记入 pkg/v0.1.0 单发的装载校验与 ambiguous 边界收窄
- `83148878` chore: 发布 pkg/v0.1.0
- `1cdc8ac2` docs(architecture): §7.6 补上 GitHub 五作业实测与推送前本地闸门
- `95db197e` fix(bconfig): 文件源不再把撕裂写的空快照当变更派发（§7.6）
- `7f6db20f` docs(architecture): 清掉两处已失效的拓扑描述，行号快照改为不带行号
- `d515fa04` docs(architecture): §3.1 补齐闸门实测、下游 replace 证据与未证明面
- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `44f13690` docs(repowiki): 入库知识中心生成产物（Wiki 314 页 + 知识卡导出）
- `2f62f661` docs(architecture): §7.5 三段从未执行的 Windows step 补上 dispatch 实测
- `474a939e` build(ci): 检出恒用 LF，并把 Windows 上三处平台适配缺陷修掉
- `5585a21c` docs(architecture): §7.4 记下 GitHub 实测，并写清还差哪一层证据
- `80edb7b8` docs(repowiki): 知识生成前置配置，钉住三条主题与两条禁用模式
- `29d053e9` test(circuitbreaker/sres): 并发放行数不再是无界的断言（§7.4）
- `cab08e31` build(ci): integration 作业改 services.env，另开闸门守作业文件自身
- `cb085551` docs(architecture): §2/§1.3/§7.1 三处收口，行号引用换符号名
- `4c251c0d` build(ci): 开 integration 作业注入真 etcd/redis/mongo（§7.1）
- `983639b0` build(verify): 本地清单与 CI 同源，文档补模块清单闸门
- `89fbb20f` feat(middleware): gRPC 链补限流与超时两层（§6.2）
- `c54b4639` docs(architecture): §1.3 收口，按 broker/kafka 新行号重核引用与渲染快照
- `5c630f74` docs(architecture): 记录 §1.1 收口与 race 扩范围抓到的竞争
- `291e4a1b` ci: race 清单改为 find 派生，两处手写清单收成一份排除表
- `cf0a11ba` docs(architecture): 按 5f771e0 重核制品，补全 module-deps 的根扇入
- `e5c17d6a` docs(architecture): 记录 §3.1 断环并重核引用与渲染快照
- `b96f5f39` docs: 转码面口径改为 server.http 段 Provider
- `dd2123f4` refactor: 转码面收归 gateway 段 Provider，断开根模块与适配器的模块环

### bconf v0.16.0

- `10741ca8` feat(gateway): 把服务发现接到装配上，并在真注册中心上验活

### bconfig v0.2.2

- `95db197e` fix(bconfig): 文件源不再把撕裂写的空快照当变更派发（§7.6）

### bootstrap v0.13.5

- `dd2123f4` refactor: 转码面收归 gateway 段 Provider，断开根模块与适配器的模块环
- `24e27077` test(bootstrap/config): 本地 watch 断言等「含新值」的回调，不等「任意回调」

### broker/kafka v0.2.3

- `79c0c51a` test(broker/kafka): 钉住致命退出后「谁负责摘订阅者」的口径
- `f8b40b7a` test(broker/kafka): 给 writer 重建与订阅退避补上第一份测试
- `7545f8cb` fix(broker/kafka): 补齐发布与订阅生命周期上的四处缺陷
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### broker/redis v0.4.2

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### cache/redis v0.4.1

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### contrib/audit-gorm v0.2.3

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### contrib/audit-stream v0.4.2

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### contrib/authn-jwt v0.3.1

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁

### contrib/authz-casbin v0.2.3

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `ffa15ffc` test(bconf): 分配剖面守卫按实测重定基线，并写明 -race 档
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `c2e57346` docs: 删除历史路线文档，增加文档路径一致性检查
- `843d3d2a` chore: 清理注释中的批次/排期/迁移痕迹——只留代码逻辑注释

### contrib/config-nacos v0.1.1

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### contrib/observability-otlp v0.4.1

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### contrib/store-gorm v0.4.1

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### contrib/store-mongo v0.2.1

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `4c251c0d` build(ci): 开 integration 作业注入真 etcd/redis/mongo（§7.1）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### oss/minio v0.3.2

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### oss/s3 v0.3.2

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### ratelimit/tokenbucket v0.2.0

- `89fbb20f` feat(middleware): gRPC 链补限流与超时两层（§6.2）

### registry v0.4.0

- `77565623` feat(registry): inmemory 补齐发现侧，注册/发现不再半环

### registry/consul v0.1.5

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### registry/etcd v0.3.3

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `4c251c0d` build(ci): 开 integration 作业注入真 etcd/redis/mongo（§7.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### registry/kubernetes v0.1.5

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### registry/nacos v0.3.2

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### transport/asynq v0.6.1

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### transport/cron v0.6.3

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### transport/gateway v0.5.0

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `10741ca8` feat(gateway): 把服务发现接到装配上，并在真注册中心上验活
- `4c1e6e45` feat(gateway): 后端地址可走服务发现（discovery:///服务名）
- `7d477287` feat(gateway): HTTPProvider 以段 Provider 接管 server.http 转码面

### transport/graphql v0.1.1

- `a7463908` fix(transport/graphql): 生命周期字段加锁，端点等待与停机不再竞争

### transport/sse v0.5.1

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `5f771e03` chore(deps): 归位 16 个模块的 transport/gateway 间接 require
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### transport/tcp v0.1.3

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### transport/webrtc v0.2.2

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `dd75622e` chore: 发布 bald v0.34.1 等 6 个模块

### pkg v0.1.0

- `96582bfb` refactor(modules): pkg/ 独立成 module，require 聚合根的适配器 22→0（§3.1）
- `10741ca8` feat(gateway): 把服务发现接到装配上，并在真注册中心上验活
- `89fbb20f` feat(middleware): gRPC 链补限流与超时两层（§6.2）
- `dd2123f4` refactor: 转码面收归 gateway 段 Provider，断开根模块与适配器的模块环
- `cddac6fd` test(appkit): 热更漂移断言改为等落账，不再抢读一次
- `ffa15ffc` test(bconf): 分配剖面守卫按实测重定基线，并写明 -race 档
- `92de7dc6` fix(bundle,codegen): 认证姿态未决定不再静默开放
- `8afe0f3e` fix(appkit): 停机各阶段预算派生自唯一起停入口，反注册失败不再被吞
- `2e9b2d2c` fix(bconf,tls): 契约驱动 TLS 覆盖 gRPC，收敛 gRPC 选项注入路径
- `682739d8` fix(appkit): 测试等启动完成再取消，避免慢机器误报
- `0940278a` test(appkit): 构建约束用例不再依赖宿主平台
- `77caa1f5` fix(store)!: Update 注入租户/数据范围隔离谓词 **(breaking)**
- `fe9fdeac` fix(appkit): 路由冲突检查识别段内通配
- `07904069` style: 清理全仓 gofmt 漂移
- `3ad6cdd0` fix(appkit): 启动失败在日志后端就绪前兜底写 stderr
- `bf1f8674` feat: P1 消费侧复用能力落地
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `c2e57346` docs: 删除历史路线文档，增加文档路径一致性检查
- `15d09e9f` refactor(appkit,codegen): 按关注点拆分三个大文件
- `b12a8ac9` test(fieldmaskutil): 补 nested_mask 关键路径覆盖
- `43ed27e2` test(ci): 增加 -race 门禁并修复并发缺陷
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `f69775d5` refactor(appkit)!: 移除 AdaptLegacy，Provider 只保留 v2 语义 **(breaking)**
- `9a8b1866` feat(codegen): V3——变体双产物生成与示例迁移
- `321a26a7` feat(appkit): Q7 V2——变体声明化为装配增量，命中即普通计划实体
- `271b3247` feat(appspec): Q7 V1——变体生效条件改用 go/build/constraint 表达式
- `3da2cfd4` feat(appkit): Q7 计划缓存对账纳入构建变体，命中态变化不再隐身
- `ae39366b` feat(appspec): Q5 D1——gen domain 默认生成 REST 绑定，前置缺失即编排 proto 阶段
- `79416489` refactor(appkit): 命中变体并入 ambient 身份空间——与 WithAmbient 同套重名裁决
- `dc3f140b` feat(appkit): 变体声明恒进计划——不带 tag 也能审计，命中另产 ambient（Q7 深化）
- `7ea0c5a9` feat(appspec): AppSpec.variants 进声明——生成物按实际 build tags 投影 ambient（Q7 首片）
- `a7e1f936` feat(appkit): doctor 基线对比纳入路由清单
- `f13eec7d` feat(appkit): 路由形态校验前置到计划期
- `562f300d` feat(appkit): 路由冲突检测对齐 gin 注册语义
- `fa1980fa` test(appkit): 验收门可执行化——参考工程计划断言 + 手工排序表守卫 + task acceptance
- `57120789` feat(codegen): --rest-bind 同批产出 typed 路由清单——注解派生路由进计划（Q5 可见性）
- `636dd8cb` feat(appkit): Domain.RouteTable——REST 路由清单进计划，跨域冲突计划期报错
- `8bb020f7` fix(appkit): WithAmbient 重名裁决——同 Detail 合并、异 Detail 计划期报错
- `b0163183` feat(appkit): imperative 段补身份端口与审计 sink
- `bbde6578` feat(appkit): --plan 显式服务器能力面（serverCapability）
- `685927fa` refactor(appkit): std logger/audit 改契约派生——逃逸舱只剩 server
- `52e81b5f` feat(appkit): 计划缓存对比单列诊断增删
- `39bb5de2` fix(appkit): doctor 的「计划未变」限定到装配声明范围
- `b1b6a9b0` feat(appkit): 计划 imperative 段补上服务器工厂与热更回调
- `f98b5903` feat(appkit): 生命周期钩子进入计划 imperative 段
- `4662daf4` feat(appkit): 计划差异逐条列出命令式槽位增删
- `424a06d7` fix(appkit): plan cache 对比不把槽位变化谎报成 plan unchanged
- `3cfb9a6e` fix(appkit): 计划中消失的可协调节点报重启，不静默忘记
- `2b4a2403` fix(appkit): config/server 段 Provider 声明 reconcile 计划期报错
- `aaa70890` test(appkit): 钉住 kitOpts 重建的其余声明面透传
- `4b6aad06` feat(appkit): biz.<path> 进段汇总——Q8 节点的读取在 segments 视图可见
- `3d9636ca` feat(appkit): 命令式槽位进计划——effect/keyWatch/reconcile 不再隐身
- `9fbd6988` fix(appkit): Serve 路径合流显式 ConfigLayers——契约源层居首
- `1c8b9535` fix(appkit): 装配路径补齐 AfterStop/机制超时/Identity/Auditor 透传
- `ee8862dc` fix(appkit): 装配路径恢复用户 OnConfigChange 回调
- `c43638e3` feat(appkit): biz.<path> 段进入可协调节点期望态——L4 补上域自有配置收敛（Q8）
- `3f86b000` feat(appkit): WithAmbient——build tag 分叉进计划 ambient 警告（Q7 短期形态）
- `35dc13c7` fix(appkit): ApplyNode 域能从 App 拿到 WithHTTP 声明的 handler
- `cdd5b392` feat(appkit): Domain.ApplyNode——声明节点按计划序可执行，迁移域逃逸舱归零
- `becd49e7` feat(appkit): doctor 报告域迁移进度（§4.6 量化口径）+ 逃逸舱预算落地
- `39a16d80` fix(appkit): 声明域节点的段路径须是契约真实字段
- `d342d0c6` feat(appkit): Domain.Reconcile——声明域可协调节点接上热更收敛
- `b806a15c` feat(appkit): 计划缓存——启动记基线 + doctor 只读对比 + WithRole 角色入计划
- `dd17f87a` fix(appcli): doctor 子命令放行框架 flag——--config 由 appkit 自扫描
- `aa6c734e` feat(appkit): Domain v2 Declare——域拓扑进计划，示例 Opaque 5→3 达标
- `14762bed` feat(appkit): 装配诊断 doctor——逃逸舱集中报告 + 声明式等级口径
- `a8fb2f49` feat(appkit): M5 公开 API 收敛——删 App.Resource(string)、白名单校真、Opaque 预算纳管
- `d8070609` feat(appkit): --plan 文本视图显示非默认重载策略（reload=reconcile/restart）
- `d2e519cd` feat(appkit): M3 节点级重载策略与 Drift——配置变更重算计划 + 可协调节点重建 + 热更零值修复
- `f76678ce` feat(appkit): M2 类型化资源句柄——Key[T] + Provider 导出 Key + I9/I10 守卫
- `609cc9fd` feat(appkit): M1 计划驱动装配——Provider v2 双阶段 + 停机序数据化 + 三张手工排序表删除
- `5d1cb747` refactor: W2 日志壳集群清理——删 76 个零调用导出 Log* + 39 个包内壳非导出化 + 死代码与兼容别名（owner 批准破「不删导出名」纪律）
- `9e379a80` feat(appcli): CLI 机制层单轨——生成物 command.go 三行委托（缺口 #16）
- `843d3d2a` chore: 清理注释中的批次/排期/迁移痕迹——只留代码逻辑注释
- `6a658e12` ci: 基准冒烟入循环 + 分配剖面守卫测试 + 判据④计时独立 step + windows 周跑（批 6 收尾）
- `e4cf3e52` test(bench): 性能基准套件 15 项 + v0.24.0 对照实测 + 性能基准.md（批 5 W3）
- `bcd0f9b4` feat(codegen): 判据 ④ 端到端计时脚本 + 注释级陈旧引用清零（批 3 W4）
- `eedd2279` feat(appkit): 业务域一等概念 Domain（批 3 W2，判据 ① 框架侧）
- `4d91ec2c` refactor!(appkit,config): 职责边界落点——B6 两遍配置合并 + B7 能力面下沉（批 3 W1） **(breaking)**
- `97b7fa37` refactor!(appkit,codegen): AppKit 更名 App；codegen 模板重写为批 2 目标形态（批 2 W4） **(breaking)**
- `407a31a8` refactor!(appkit): 装配面收敛——双拼合并 + Resource(segment) + mech 下沉（批 2 W3） **(breaking)**
- `76d9da9f` refactor!(appkit): 段驱动 Provider 装配引擎替换 12 段手工流（批 2 W2b） **(breaking)**
- `3ae9a057` refactor!(appkit): 单一装配入口 Serve/MustServe/NewApp（批 2 W2a） **(breaking)**
- `786def85` refactor!(appkit): Option 接口化 + Decl 统一装配期声明（批 2 W1） **(breaking)**
- `9a083c6e` refactor(appkit,audit): 审计组装内化 pkg/audit.Compose；L3 段覆盖告警
- `b026ab37` refactor(appkit): 建立机制层子包 pkg/appkit/mech
- `8d55519d` refactor(bootstrap,appkit): 13 份装配期注册表收敛为泛型薄壳
- `bda91e75` feat(appkit): 暴露严格契约校验开关（WithStrictContract / StrictContract）
- `71a51c15` refactor(bootstrap)!: 配置源注册表改名 Registry→ConfigRegistry **(breaking)**
- `56cc116d` docs: 清理跨仓编号残留——Wave/T/M/P/D 系列共 540+ 处
- `1678235e` docs(metrics): 两个 metrics 包互相说明——消除「同名不同义」歧义
- `abb3461e` feat(appkit)!: 配置命名空间与 app.name 解耦——消除 env 前缀自指循环 **(breaking)**
- `3ebf85e8` fix: CORS 通配来源 + 凭证的组合在装配期 fail-fast（浏览器禁止的静默失效形态）
- `74f53b13` fix: 接通 server.http.middleware.* 五段（cors/recovery/request_id/logging/tracing/timeout）
- `cd2928e8` feat: 补 D7 —— authz 可选策略重载能力（ReloadableAuthorizer）
- `f04d90c1` fix: 接通 D5 —— server.http.rate_limit 契约段落地为限流中间件
- `19690cbb` feat(appkit,bootstrap): 补 server 协议域注入口 WithServerRegistry
- `9e2f4bbb` docs(appkit): 澄清四组可组合性原语与生命周期钩子的职责边界
- `f0d15afe` fix(appkit,cron,store): done 双关防护 + cron 秒级契约落地 + 数据范围语义钉住
- `ea1283dc` fix(store,codegen): 补齐数据范围策略的可逆原语与 T1 接线
- `ebddcf22` refactor(appkit): AuditProvider 接收资源容器，审计装配后于数据客户端
- `5e65fd4f` feat(appkit): 新增 WithExtraServerFunc，支持运行期构造附加服务器
- `2357d087` feat(appkit): 新增 WithGRPCOptions / WithGRPCUnaryFunc，支持运行期求值 gRPC 选项
- `7137488d` feat(appkit): FromBootstrap 补业务配置 flag 绑定通道（W2 前置）
- `3badb2d7` refactor(appkit)!: server 构造延后到 Run 期——消除装配时序倒置（W1） **(breaking)**
- `18723b24` fix(crudbridge)!: SimpleViewer 增显式 Platform 字段 + 中间件透传 claims.Platform **(breaking)**
- `2da3bd84` test(store): 补门面层与数据范围直测——覆盖率 79.8% → 87.5%
- `6490aeb5` feat(store)!: 统一租户隔离闸门 + 平台级身份豁免（修 ListWithPaging 暗雷） **(breaking)**
- `15bda01f` refactor(contrib)!: audit-store 更名为 audit-gorm，消除与 pkg/store 的语义歧义 **(breaking)**
- `15d83aaa` fix(store)!: 去 tenant_id 有损转换 + 平台级表隔离豁免（D20/D21） **(breaking)**
- `d546b19d` refactor(store): 收敛边界 9——translate 统一走 detectStrategy，消除 NoPaging 重复
- `b04dc788` fix(store)!: 收敛安全边界 1——Get/List/Count/Delete 自动注入隔离 **(breaking)**
- `b51218c6` fix(store): 收敛已知边界 2/6——Where.T 保留 Expr + 填充 CurrentSize
- `8921475a` docs(store): 修复设计文档遗留偏差——锚点刷新 + 注释对齐 + 边界补录
- `9171a96c` docs(store): Update 注释标注 rows 跨后端语义差异（审查 HIGH 修复）
- `d8c2753d` refactor(store)!: Update 幂等化——签名改 (int64, error)，0 行返回 (0, nil) **(breaking)**
- `9ca39551` refactor(store)!: Delete 幂等化——签名改 (int64, error)，0 行返回 (0, nil) **(breaking)**
- `2243cea1` fix: 修 D6（JWT jti）/ D13.2（broker 假成功）/ D12 文档对齐
- `dd1fe34d` fix(appkit): 修复 D16——不可注册的 endpoint 致注册中心启动失败
- `dbcd6a65` refactor(transport): 删死代码、修幽灵契约引用、补 SessionManager 并发安全
- `cab3b42e` refactor(health)!: 健康检查与就绪归位——协议实现不含探针，能力落 health + 装配层 **(breaking)**
- `e1163a71` refactor(bootstrap)!: 服务注册 RegistrarRegistry 自 appkit 迁入 bootstrap——六域变七域；注册中心域文档整合 **(breaking)**
- `30f2bc5f` refactor(registry)!: 服务注册下放顶层独立 module——契约 pkg/registry→bald/registry、后端 contrib/registry/*→registry/<backend> **(breaking)**
- `75ed9558` feat(audit)!: 契约多后端——bconf audit 段 type 单选改 backends 列表（bconf 将升 v0.7.0，GetType 消失 breaking）+ AuditRegistry.Build 按列表序组装 MultiAuditor（重复/空列表/未注册 fail-fast、部分失败逆序回滚、cleanup 聚合逆序回放）+ store/stream 后端 Time 零值兜底修复 + 审计文档统一入口《Bald 审计设计.md》 **(breaking)**
- `abcb995d` feat(audit): 审计步骤4落地——MultiAuditor/LoggerAuditor 上移核心 + contrib/audit-{store,stream} 桥接 + bconf audit 契约段 + FromBootstrap 装配
- `a950ec5b` feat(metrics): Recorder 切 semconv v1.43.0——协议/审计指标正交拆分 + active_requests + RecordActive（破坏性：bald_requests_total / bald_request_duration_seconds 退役）
- `f3470009` fix(log): bslog 文件/轮转句柄经 cleanup 释放——修 Windows 句柄泄漏
- `5b6ba299` chore(berrors): 注释清理——pkg/berrors 残留路径与设计文档引用对齐
- `fef02c80` feat(bootstrap)!: 六域客户端 Registry 自 pkg/appkit 迁入 bootstrap 子模块 **(breaking)**
- `b545307c` refactor(appkit)!: 删除预置插件注册表与 RegisterStoreProvider（零消费，显式装配清账） **(breaking)**
- `1c4a361f` docs: 配置设计文档三篇重整——源层设计独立成篇 + 全景篇代码一致性修正
- `af50551d` refactor(log)!: 契约唯一化瘦身——provider 恒见单后端项，文档代码一致性修正 **(breaking)**
- `9454bec9` refactor(log)!: 收缩日志装配为两级分发，删除零消费入口（v0.5.0 破坏性收缩） **(breaking)**
- `37941566` feat(appkit): 内置路径统一脱敏接线——filter_keys 全后端可达
- `6b509f65` feat(appkit): 内置日志路径四分派——backends 多后端广播接入
- `c52f369c` fix(appkit): 热更新换后端时兑现旧 cleanup——loki 尾批不因热切换丢失
- `41553b16` feat(appkit): 默认日志路径走内置全量注册表——修 logger.type 静默忽略缺陷
- `35b45494` refactor(log): slog 适配器更名 bslog——目录=包名，NewSlogLogger→New
- `906d53ef` fix(appkit): hotReload 落盘改 Reset+Merge——修 vet copylocks
- `e1819d59` refactor(log): 日志调用全量统一包级函数——GetLogger().Xxx 链式写法清零
- `ea8fe483` feat(appkit): FromBootstrap 补业务透传 Option（U1 前置，批 J-1）
- `916a9e1f` refactor(middleware): R1 gin/gRPC 可观测性传输无关核心收敛 shared
- `110abbe5` fix(review): v0.3.0 前置终判——R4 真存疑 5 项全部核实翻案保留
- `501cdb1f` fix(middleware): Observability 注入 trace_id 进 contextx——审计-链路关联根治
- `8a7c81cf` test: R4 复审能力固化批——零调用框架能力补契约测试
- `08c19c5c` fix: 第三轮评审批 B——E11 错误串收敛 + TR4 哑引用 + CR4 argo 超时/状态码 + CR5 反射防御
- `7325c5ea` fix(observability): inbound span 补 SpanKindServer——gin×1 + grpc unary/stream×2
- `3991c013` feat(appkit): 可观测性自动装配——TracerRegistry/MetricsRegistry + otlp contract Provider
- `1eb0cf57` refactor(module): contrib 短名归一为嵌套路径 + 子模块发布准备
- `def57271` chore: 清理 examples——go-bald-admin 已独立为 bald-admin 仓库
- `b537495e` refactor(berrors): 包名 errors→berrors，全仓 import 别名清零
- `b37ce86b` feat(web): 决策⑧落地——统一错误响应体为 google.rpc.Status JSON
- `88c94d0e` feat(pkg): 吸收 bald-utils 的 id/uuid、stringcase、fieldmaskutil
- `2a0925a1` test(middleware): 修 grpc audit 指标测试在 Windows 时钟粒度下的 flaky
- `969f6edc` fix(middleware): no-op tracer 下日志 trace_id/span_id 兜底随机 ID
- `299aab2f` feat(examples): go-bald-admin 移植 T5-T8——文件 MinIO、审计查询、Nacos 注册发现、端到端收尾
- `9ffe811e` feat(appkit,workflow,broker): FromBootstrap 装配扩展——五注册表与 8 段停机链；workflow/argo 与 broker 四后端移植
- `6ce594a8` feat(appkit,database): 数据库客户端契约装配——DatabaseRegistry 多段并存（移植 go-wind-bootstrap/database）
- `5cfed56e` feat(appkit,log,registry): FromBootstrap 约定装配——服务器契约装配/注册中心/日志后端
- `344baa86` feat(store,bconf): 分页契约归一——Where 树化/DataScope 行级/viewer 认证注入
- `e54e72eb` refactor: 顶层模块格局定型——契约/实现分离（berrors/log/transport 独立 module，契约收编 bconf，pkg/conf+config 退役）
- `c40a5e3f` refactor(config): 提升配置契约与源为顶层兄弟模块 bconf/bconfig
- `9bfc7e02` feat: 配置系统抽象
- `bd19d096` refactor(appkit): 拆分超时常量到 types.go + 结构体字段分组与 TODO 注解
- `f5378812` style: gofmt 全量格式化历史未格式化文件（20 文件）
- `148e6d19` fix(pkg): 落地设计评审 D1-D10 修复与 E1-E4/E6 精简
- `76716331` feat(server): 娓呭伩鏈嶅姟绔妧鏈€猴紙鎺㈤拡璺緞/杞闂撮殧鍙厤 + Ready 鑱氬悎锛? 鍓╀綑浜嬮」钀戒綅璁板綍
- `d36f93cc` feat(appkit,codegen): 瀹炰緥 ID 鍞竴鍖?+ P12 鍙嶅悜鐢熸垚楠岃瘉 + codegen 璁捐鏂囨。
- `01825df0` fix(codegen): 淇 P12 gen app --spec 鐢熸垚鐗╄閰?P0 骞惰ˉ杩愯鏃舵祴璇? - 妯℃澘閲嶅啓锛歴ervers/缁勪欢涓€寰嬬粡 appkit.Servers/Components Option 浼犲叆 New   锛堝師鍦?New 鍚?append 姘镐笉鐢熸晥銆丷un 鍓?MountComponent 瑙﹀彂 ErrNotRunning锛?- reconcileAudit 浠庣┖澹冲崌鏍间负鐪熷疄鍙繍琛岋紙log 鍚庣寮€绠卞嵆鐢紝store/stream 鐣?TODO锛?- bundle 鐪熷疄鎺ョ嚎锛圚TTP b.Gin() / gRPC b.GRPCChain()锛夛紱鎺ョ嚎 http_addr/grpc_addr/audit_backends - appkit 鏂板 NewHarness 娴嬭瘯瑁呯疆锛岀Щ闄?SetRunningForTest 娴嬭瘯鍚庨棬 - applyAuditors 鎸夊悗绔悕鎺掑簭娑堥櫎 map 杩唬椤哄簭涓嶇‘瀹?- appspec.proto go_package 淇涓哄疄闄呯敓鎴愯矾寰勫苟閲嶆柊鐢熸垚 - 娴嬭瘯琛ュ己锛氳閰嶉『搴忛槻鍥炲綊鏂█ + 杩愯鏃跺啋鐑燂紙鐢熸垚鐗╃湡瀹炶繍琛?3s 瀛樻椿锛?- 鐢熸垚鐗╃紪璇戠幆澧冩敼涓?_example/bald 娑堣垂鑰呮ā鍧楋紱琛?go.sum锛坢ousetrap 绛?180 鏉★級 - 鏂囨。鍚屾锛氬簲鐢ㄦ鏋惰璁¤惤鍦版竻鍗曘€佹灦鏋勪紭鍖栬矾绾?P12 鐘舵€佷笌瀹℃煡淇銆佹鏋跺绾︽€昏琛?NewHarness/NewReconcileCtx
- `f50d9b02` feat(P12): AppSpec proto 方言驱动 gen app --spec 装配生成
- `d062f8d1` refactor(appkit): R1-2 升级为逐组件 Mount/Unmount 粒度 diff-apply + 测试helper
- `119999f4` feat(appkit): R1-2 期望态 diff-apply 协调 + go-bald-admin 审计后端热切范例
- `8f6d24bd` docs(log): 修正 slog 迁移文档过度声明——轮转能力边界与分级分流语义
- `303553c1` feat(log): align rotate config with proto contract and track generated code
- `d4ff9fa4` feat(core): T1/S1/C1/R1/A1 可组合性原语 + P13 卫生项
- `e387b5f3` feat(core): P10 横切关注点 bundle 门面（双传输链序固化）
- `f95be2bb` feat(core): M8 可观测性指标——与审计同源埋点
- `b8823fe2` feat(core): M7 审计日志——传输中立 + 旁路不阻断
- `5157512a` feat(core): M4 写路径多租户自动注入
- `52e495de` feat(core): P9 授权归一化 AuthzOption 模式上移核心层
- `7dc1a0ff` refactor: 桥接子模块搬入 contrib 并修复 P7/P8/P9 审查问题
- `5e81917b` feat: 实现认证/授权(P7)、多租户(P8)、数据权限(P9)核心抽象与拦截器
- `edd57ac5` feat: 架构演进 P0-P4 落地（分阶段停机/注册表/存储增强/横切对齐/脚手架）并修复分页与过滤语义
- `33c4bdd5` refactor(web): 重构为强绑 gin 的 pkg/web，并新增 grpc-gateway transcoding 示例
- `dcf4aa35` refactor(web): 鐢?gin 閲嶅啓 pkg/web锛屼腑闂翠欢缁熶竴杩佺Щ鑷?pkg/middleware
- `51c395cd` fix(web): JSON 绑定非法即拒绝，并完善示例与文档
- `89e8221b` feat(pkg): 新增 errors/web 包并修复 CR 发现的问题
- `15e6a302` fix(server): 娉ㄥ唽鍦板潃鍙揪鎬т慨澶?閫氶厤绗?host 鏇挎崲涓烘湰鏈?IP)
- `b98cb677` refactor(appkit): 閰嶇疆瀛楁鏀舵暃涓?appConfig 瀵硅薄
- `3ed62bac` refactor(appkit): 鍓ョ鏃ュ織鎸佹湁锛屽洖褰掔函缂栨帓灞傦紙鏂规 A锛? - 绉婚櫎 appkit.Logger Option 涓?AppKit.logger 瀛楁锛孉ppKit 涓嶅啀娉ㄥ叆/鎸佹湁鏃ュ織 - 鍒犻櫎 Run 鍐?log.SetLogger/defer 杩樺師鐨勫叏灞€鍓綔鐢紝鏃ュ織鏀圭粡 log.GetLogger() 娑堣垂 - 鏃ュ織鍚庣閫夋嫨褰掑睘杩涚▼鍏ュ彛 bootstrap 缁熶竴鍒濆鍖栵紝AppKit 鍙秷璐规í鍒囧叏灞€鍙ユ焺 - 鍚屾鏂囨。锛氭棩蹇楄璁?md 绗?鑺傛敼涓鸿繘绋嬪叆鍙ｉ泦鎴愭ā寮忓苟璇存槑鍓ョ缂樼敱锛?  搴旂敤妗嗘灦璁捐.md 鍕炬帀宸插疄鐜扮殑浼橀泤鍋滄満鏃ュ織 TODO
- `16c22858` feat(log): 鏂板 pkg/log 鏃ュ織濂戠害骞舵帴鍏?appkit
- `44fe6ab3` refactor(options): 瀵归綈 onexstack 璁捐锛屾媶鍒嗘枃浠跺苟淇鍦板潃鏍￠獙
- `2ee70b8b` feat(server): symmetric health/readiness probes (HTTP /healthz /readyz + gRPC health); add server-design.md
- `da65c68a` test(appkit/server/registry): P0 unit tests + fix dynamic :0 port registration (BUG-4)
- `f951ef39` feat(config): viper default priority flag>env>local>remote for K8s; fix local watch dropping remote baseline; CR fixes
- `76818b81` chore(bald): 鍗囩骇 kratos 鑷?v3 骞朵慨澶嶉厤缃儹鏇存柊骞跺彂/娈嬬暀鍚堝苟闂

## 2026-11-01

### bald v0.34.1

- `a2552696` docs(architecture): 风险登记册记下 6.5/6.1/4.1/4.2 的消解证据
- `ffa15ffc` test(bconf): 分配剖面守卫按实测重定基线，并写明 -race 档
- `92de7dc6` fix(bundle,codegen): 认证姿态未决定不再静默开放
- `8afe0f3e` fix(appkit): 停机各阶段预算派生自唯一起停入口，反注册失败不再被吞
- `2e9b2d2c` fix(bconf,tls): 契约驱动 TLS 覆盖 gRPC，收敛 gRPC 选项注入路径
- `ad54cdc2` docs(architecture): 入库 5 张渲染快照 SVG
- `70f3f55a` docs(architecture): 装齐工具真实渲染/解析校验，修正图源缺陷
- `344a4c7c` docs(architecture): 新增现状架构、主流程与风险评审制品
- `ca981b14` fix(release): tag 分批推送，避免触发流水线漏跑

### bconf v0.15.3

- `ffa15ffc` test(bconf): 分配剖面守卫按实测重定基线，并写明 -race 档
- `2e9b2d2c` fix(bconf,tls): 契约驱动 TLS 覆盖 gRPC，收敛 gRPC 选项注入路径

### bootstrap v0.13.4

- `2e9b2d2c` fix(bconf,tls): 契约驱动 TLS 覆盖 gRPC，收敛 gRPC 选项注入路径

### transport/gateway v0.4.2

- `2e9b2d2c` fix(bconf,tls): 契约驱动 TLS 覆盖 gRPC，收敛 gRPC 选项注入路径
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require

### transport/grpc v0.1.3

- `2e9b2d2c` fix(bconf,tls): 契约驱动 TLS 覆盖 gRPC，收敛 gRPC 选项注入路径
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁

### transport/http v0.1.4

- `2e9b2d2c` fix(bconf,tls): 契约驱动 TLS 覆盖 gRPC，收敛 gRPC 选项注入路径
- `875755c3` chore: 发布 bald v0.34.0 等 13 个模块

### bald v0.34.0

- `89a6a94f` fix(release): 未发版模块也跟随归位内部依赖
- `682739d8` fix(appkit): 测试等启动完成再取消，避免慢机器误报
- `0940278a` test(appkit): 构建约束用例不再依赖宿主平台
- `a3ae07e5` fix(store-gorm): 支持复合主键定位更新
- `50bffe78` docs(store): 补 GORM 桥接的列名与主键解析规则
- `77caa1f5` fix(store)!: Update 注入租户/数据范围隔离谓词 **(breaking)**
- `bba2d0b6` chore(docs): 移除文档头部的 Last updated 元数据
- `fe9fdeac` fix(appkit): 路由冲突检查识别段内通配
- `07904069` style: 清理全仓 gofmt 漂移
- `651e23ed` fix(release): changelog 同日版本合并到同一日期节

### bconf v0.15.2

- `e34875ce` fix(bconf,config): 反序列化不改入参，热更新回调串行化
- `bba2d0b6` chore(docs): 移除文档头部的 Last updated 元数据

### bootstrap v0.13.3

- `ec4223fd` chore(deps): 归位 bconf v0.15.1 的消费者 require
- `e34875ce` fix(bconf,config): 反序列化不改入参，热更新回调串行化
- `07904069` style: 清理全仓 gofmt 漂移

### broker/kafka v0.2.2

- `5ef63d05` fix(kafka): 默认同步发送，避免异步模式静默丢消息
- `07904069` style: 清理全仓 gofmt 漂移

### cache/local v0.1.3

- `a7ddd5f7` fix(cache/local): SetNX 原子化，亚秒 TTL 不再退化为永不过期

### contrib/store-gorm v0.4.0

- `a3ae07e5` fix(store-gorm): 支持复合主键定位更新
- `befb5fb1` fix(store-gorm): 尊重 gorm column tag 与实体真实主键
- `18df9544` test(store-gorm): 补 Update 数据范围隔离回归
- `77caa1f5` fix(store)!: Update 注入租户/数据范围隔离谓词 **(breaking)**
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁

### contrib/store-mongo v0.2.0

- `77caa1f5` fix(store)!: Update 注入租户/数据范围隔离谓词 **(breaking)**

### registry/consul v0.1.4

- `c293c67d` fix(registry): 注销只停实例心跳；修 etcd 心跳重试阻塞

### registry/etcd v0.3.2

- `c293c67d` fix(registry): 注销只停实例心跳；修 etcd 心跳重试阻塞

### transport/asynq v0.6.0

- `1ad24b56` feat(asynq): 等待任务结果支持 ctx 取消
- `23981a1f` test(asynq): 修正集成测试时序与延迟队列等待
- `efa9d142` test(asynq): 集成测试改为可配置 Redis 并自动跳过
- `bb790612` fix(cron,asynq): 修正停机标记的一次性语义
- `5b43967e` fix(asynq,cron): 停机不再忽略 ctx 截止时间
- `f1a966ff` chore(deps): 对齐 asynq/cron 的 bconf 本地 replace 版本

### transport/cron v0.6.2

- `bb790612` fix(cron,asynq): 修正停机标记的一次性语义
- `5b43967e` fix(asynq,cron): 停机不再忽略 ctx 截止时间
- `f1a966ff` chore(deps): 对齐 asynq/cron 的 bconf 本地 replace 版本

### transport/sse v0.5.0

- `be8ac071` test(sse): 慢订阅者用例逐条消费，消除调度抖动
- `9086bae4` feat(sse): 补慢订阅者与回放截断的可观测性
- `06260f3f` fix(sse): 慢订阅者不再阻塞整流，回放日志改为有界

### transport/webrtc v0.2.1

- `4af0003f` fix(webrtc): 删除未使用的 logDebug
- `9b2aec2a` fix(webrtc): 按 session_id 应用 ICE candidate
- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计

### bald v0.33.1

- `e7b50ef6` fix(release): 变更日志插入不再累积空行
- `7de0202f` fix(release): sync 归位消费者模块的内部依赖
- `3ad6cdd0` fix(appkit): 启动失败在日志后端就绪前兜底写 stderr

### bconf v0.15.1

- `27f43ba9` fix(bconf): 清理契约注释中的日期与批次叙事

### bald v0.33.0

- `bf1f8674` feat: P1 消费侧复用能力落地

### bconf v0.15.0

- `bf1f8674` feat: P1 消费侧复用能力落地

### cache/redis v0.4.0

- `bf1f8674` feat: P1 消费侧复用能力落地

### contrib/config-nacos v0.1.0

- `bf1f8674` feat: P1 消费侧复用能力落地

### contrib/observability-otlp v0.4.0

- `bf1f8674` feat: P1 消费侧复用能力落地

## 2026-10-31

### bald v0.32.0

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `c2e57346` docs: 删除历史路线文档，增加文档路径一致性检查
- `15d09e9f` refactor(appkit,codegen): 按关注点拆分三个大文件
- `b12a8ac9` test(fieldmaskutil): 补 nested_mask 关键路径覆盖
- `b0bef5cd` feat(release): 增加多模块发布计划、依赖归位与变更日志工具
- `4bbf28be` feat(example): 示例域改用默认 REST 绑定并补 e2e
- `43ed27e2` test(ci): 增加 -race 门禁并修复并发缺陷
- `33f19e2e` chore(example): 删除废弃的 bald-gin 示例 module 与外层 go.mod
- `6a64c2f9` refactor(codegen)!: 删除 apiserver 侧挂载镜像生成物，去掉无消费者的 domains.model **(breaking)**
- `cea4e63f` docs: README 30 秒路径补最小 AppSpec 样例，路径可复制即跑
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `ac6a36d5` docs: README 去掉三方设计来源清单
- `599b2127` docs: 架构优化路线 §3.7 去除模板生成器描述
- `e0bf54a8` refactor(codegen)!: 删除 gen app 单文件模板模式，只保留 AppSpec 路径 **(breaking)**
- `fe5f0ec7` chore: 删除仓库根目录的 agent 编排临时文件
- `5fba3495` docs: 面向接手者重构文档，删除考古材料
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### ai/eino v0.1.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### ai/langchaingo v0.1.1

- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### ai/openai v0.1.1

- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### bconf v0.14.0

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `6a64c2f9` refactor(codegen)!: 删除 apiserver 侧挂载镜像生成物，去掉无消费者的 domains.model **(breaking)**
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### bconfig v0.2.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### bootstrap v0.13.2

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `c2e57346` docs: 删除历史路线文档，增加文档路径一致性检查
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门
- `843d3d2a` chore: 清理注释中的批次/排期/迁移痕迹——只留代码逻辑注释

### broker/kafka v0.2.1

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### broker/rabbitmq v0.2.1

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### broker/redis v0.4.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### broker/rocketmq v0.2.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### cache/local v0.1.2

- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### cache/redis v0.3.1

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### circuitbreaker/sres v0.1.3

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### cobramcp v0.3.4

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### contrib/audit-gorm v0.2.2

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门

### contrib/audit-stream v0.4.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门

### contrib/database/gorm v0.1.1

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门

### contrib/database/mongodb v0.1.1

- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门

### contrib/observability-otlp v0.3.2

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `c2e57346` docs: 删除历史路线文档，增加文档路径一致性检查
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门
- `843d3d2a` chore: 清理注释中的批次/排期/迁移痕迹——只留代码逻辑注释

### contrib/store-mongo v0.1.2

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门

### log v0.5.4

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `843d3d2a` chore: 清理注释中的批次/排期/迁移痕迹——只留代码逻辑注释

### log/aliyun v0.2.2

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### log/charm v0.2.2

- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### log/loki v0.2.2

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### log/sentry v0.2.2

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### log/tencent v0.2.2

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### metrics v0.1.2

- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### oss/minio v0.3.1

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### oss/s3 v0.3.1

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### ratelimit/bbr v0.1.1

- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### registry v0.3.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### registry/consul v0.1.3

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门

### registry/etcd v0.3.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### registry/kubernetes v0.1.4

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门

### registry/nacos v0.3.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### transport/asynq v0.5.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### transport/cron v0.6.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### transport/gateway v0.4.1

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### transport/http v0.1.3

- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### transport/redis v0.2.1

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### transport/sse v0.4.1

- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `43ed27e2` test(ci): 增加 -race 门禁并修复并发缺陷
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### transport/tcp v0.1.2

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `ed2e4440` docs: 全仓去除来源引用，只留取舍理由与功能设计
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
- `90eb0dde` chore: W1 卫生波——非导出死代码清零 + internal/ 免费改名 + 依赖面 tidy 修复 + CI tidy 闸门

### transport/websocket v0.1.1

- `43ed27e2` test(ci): 增加 -race 门禁并修复并发缺陷
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态

### workflow/argo v0.2.1

- `b910c0f6` docs(comments): 清理 Go 注释与测试名中的缺陷编号和历史叙事
- `fd1a864c` chore(ci): 引入 golangci-lint 与 govulncheck 全模块门禁
- `76dddabc` refactor: 清理死代码与冗余适配层，Provider 收敛到 v2 单一形态
