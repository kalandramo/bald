# ADR-0004：App-scoped Runtime——框架运行时依赖进应用容器，Effect 账本降级为第三方兜底

> 状态：**一期完成、二期落地**（两期均已完成，见「实现记录」；二期经核实范围比原文更窄，收口说明见该节）
> 日期：2026-12-07
> 相关：[审查报告 §3.7](../../tasks/Bald-Go.md)、[J1 判据](../../docs/devel/zh-CN/设计判据.md)、`pkg/appkit/api/provider.go`（`Runtime` 接口）、`pkg/appkit/effect.go`、`log/global.go`、`encoding/encoding.go`、`pkg/appkit/mount.go`（`resolveAuditor`）
> 估算：10–20 人日；Q2 候补最大一块，**强制分期**（一期：容器 + 日志/编码注入；二期：Effect 账本降级）

## 背景

框架内部当前有四类「进程级全局」运行时依赖，成熟度各不相同：

| 依赖 | 现状 | 全局点 |
|---|---|---|
| 日志 | 契约层三层架构：接口 + **全局表** + nop 默认（`log/doc.go`）；logger 段 Provider 的 Build 产物调 `log.SetLogger`，停机由 `App.closeLogger` + `undoGlobalEffects` 还原 | `log.SetLogger` / `GetLogger`（`log/global.go:12,24`） |
| 编解码 | 全局注册表：`encoding.MustRegister` 装配期显式注册，`GetCodec` 查表，未注册 fail-fast（broker/websocket/sse 的报错文案已统一） | `encoding.MustRegister` / `GetCodec`（全局 `sync` 表） |
| 审计 | **已是 App-scoped**：`resolveAuditor` 固定解析序「显式注入 → 契约 audit 段产物 → Nop，永不返回 nil」（`mount.go:137`） | 无全局点 |
| 指标 | 进程级单例：OTel `otel.SetMeterProvider` 后建者顶掉先建者，靠 `globalMeterSegments` 单选裁决 + `TestGlobalMeterWritersAreInGateTable` AST 派生对账兜住（`provider.go:215`） | otel 全局（第三方） |

全局写入的不可逆性由 **T1 效应账本**（`effect.go`）结构保证：任何全局写入配套登记逆操作，停机（或启动失败回滚）逆序回放，分层 AR-1（全局写入撤销在 stopAll 阶段 0，资源回收在阶段 5）。

这套机制的已知代价（报告 §3.7，本仓实测全部成立）：

1. **并行测试相互影响**：全局表是进程唯一的，同进程两个 App（`harness.go` 的测试用途、集成测试）互写日志与编码表，只能靠 Effect 账本「用完还原」来串行化。
2. **一进程多 App 困难**：全局单例决定了这是架构性限制，不是 bug。
3. **热更新期间新旧实例交叉**：logger 换芯（`rebuildLogger`）走「重建 + 恢复」协议，正因为依赖挂在全局表上，换芯才需要专门的停机分层（AR-1）保护。
4. **初始化顺序依赖**：谁先 `MustRegister` 谁定义编解码表，冲突靠 fail-fast 兜底，正确性靠装配顺序约定。

同时，**注入的形状已经存在**：`api.Runtime` 接口（`provider.go:77`）是声明侧闭包（`Domain` 钩子、`ApplyScope.App`）看到的运行态视图，引擎 `*appkit.App` 是唯一实现——「从应用拿依赖而不是读包级变量」的通道已通，缺的只是日志/编码/审计/指标四件进容器。

## 决定

**框架运行时依赖（Logger / Codecs / Auditor / Metrics）收进 App 作用域的容器；Provider 从 `Build` 作用域读容器，不读写包级变量。全局表降级为兼容默认，Effect 账本保留但只兜第三方全局状态（J1）。**

```go
// 形态（命名待实现期定稿——见「备选 A」的命名冲突）
type RuntimeDeps struct {
    Logger  log.Logger          // 契约层接口（spi 层）
    Codecs  *encoding.Registry  // 编码注册表的实例化（spi 层）
    Auditor audit.Auditor       // kit 层契约，解析序沿用 resolveAuditor
    Metrics metrics.Recorder    // kit 层契约
}
```

**分两期，中间态必须可用**：

**一期（容器 + 日志/编码注入，约 6–8 人日）**

1. `encoding` 增实例化注册表（`NewRegistry()` + 实例方法），包级 `MustRegister/GetCodec` 改为「写入默认注册表」的兼容壳——查表优先走作用域容器，容器未配置时回退默认表（显式配置胜过全局默认，方向单一）。
2. logger 段产物的 `log.SetLogger` 全局写入保留（唯一需要全局表的场景：第三方库经 `log.GetLogger` 取日志），但框架内部代码一律从容器取 `Logger`，不再读全局表——先消灭框架自身的读侧。
3. `api.Runtime` 接口扩四件取值方法（`Logger() / Codecs() / Auditor() / Metrics()`），`Domain` 钩子与 `BuildScope` 同批可用。
4. 审计零改动（已 App-scoped，容器只是挂它的第二个读取口）。

**二期（Effect 账本降级，约 4–12 人日，与一期之间隔一个发布窗口）**

> **收口（2026-12-08）**：二期已在既有改动中落地，且范围比本段原文更窄——详见「实现记录」的二期两行。要点：logger 的全局写入迁移由 AR-1 分层那次完成（`effectDecls` 显式跳过 logger 位置、还原交给 `App.closeLogger`），本次补的是**所有权**（未 install 的 App 不得还原，否则抹掉另一个 App 的日志后端）；audit 的 `appkit:audit-restore` 经核实是 Provider 的 cleanup（stream flush），不是框架内部全局写入，**不在迁移范围**。

5. 框架自有全局写入（logger 段、audit 段的 restore Effect）迁为容器生命周期（App 持有，Dispose 时还原）——Effect 账本从「框架内部默认注入方式」降级为「第三方全局状态的兜底通道」（otel `SetMeterProvider` 这类改不了的进程级单例继续走账本）。
6. 一期不做的部分：容器与 Effect 账本的**双轨期不设截止日**——降级跟着消费者走，每季度按稳定性分级复盘（J1 的边界：账本保留是能力面决策，不是删除决策）。

## 实现记录

| 日期 | 切片 | 落地 | 判据 |
|---|---|---|---|
| 2026-12-08 | 一期第 1 步**前半**：注册表实例化 | `encoding/registry.go`：`Registry` 实例 + `NewRegistry()` + `DefaultRegistry()`；包级 `MustRegister/GetCodec/Names` 改为对默认表的**纯转发**（签名与语义不变，删除面 0） | `TestRegistryInstanceIsolation`（实例表相隔离、且不写全局）、`TestRegistryParityWithPackageFuncs`（大小写折叠与三类 panic 文案与包级同源）；`encoding/...` 既有测试零改动全绿 |

| 2026-12-08 | 一期第 3 步：容器 + 读取口 | `api.RuntimeDeps`（Logger/Codecs/Auditor/Metrics 四个契约类型）；`Runtime` 扩四个取值方法；`WithCodecs` 指定实例表；`loggerSlot` 增 `current`（RWMutex，非 atomic.Value——接口值混存会 panic）；`App.Metrics` 构造期 `metrics.New("bald/<name>")` | `TestRuntimeDeps_Defaults`（未配置=旧口径，四项恒非 nil）、`_CodecsOverride`（显式配置不污染默认表）、`_LoggerFollowsSlot`（读槽不读全局表）、`_TwoAppsIsolated`（两 App 互不可见，并发读换 `-race`）；`api.TestRuntimeSurfacePinned`（方法集只能显式改） |

| 2026-12-08 | 一期覆盖补全：transport 族（websocket / sse / asynq） | 单点语义下沉到 `encoding.Resolve(name, r)`（`broker.CodecFromRegistry` 改为转发，消除第二份实现）；三包各加 `WithCodecInstance(c)`；三族 contract 各加 `WithCodecs(r)` 并把 factory 推迟到 Build 期构造（`scopeOptions` 从 `s.App.Codecs()` 注入）；asynq 的 codec 决策收成一处（段名 > 解析器 > 默认 json） | `TestWithCodecInstance_SetsCodec`（三包）；`TestBuildOpts_CarriesScopeCodec`（websocket/sse）；`TestScopeOptions_InjectsAppCodecs` / `_BusinessWinsOverScope` / `_NilAppKeepsOpts`（三族，变异验活：不注入即红、顺序写反即红）；`TestWithCodecs_RecordsRegistry`（asynq） |

| 2026-12-08 | 一期收口：查表优先作用域、回退默认表 | `broker.CodecFromRegistry(r, name)`（单点语义：r 非 nil 只看 r，nil 才看包级表，**不回落到另一张表**）；`broker.WithCodecResolved(r)`；`brokerprovider.Spec.BuildWithRegistry`（工厂形，Build 闭包从 `s.App.Codecs()` 取表）；`kafka`/`rabbitmq` 各加 `ProviderWithRegistry(r)`，`AppProvider()` 接上 | `broker.TestWithCodecResolved_RegistryFirst`（用表里的 codec 且不污染默认表）、`_NilFallsBack`（不配=旧口径）、`TestCodecFromRegistry_Direction`（缺名不跨表回退）；`brokerprovider.TestBuildBroker_PassesAppCodecs`（变异验活：摘掉 `s.App.Codecs()` 即红）、`_NilAppPassesNilTable`、`_RegistryWinsOverBuild` |

| 2026-12-08 | 一期第 2 步：框架内部读侧 | `log.WithLoggerSource/FromContext`（ctx 上挂**来源**而非实例，热更换芯后旧 ctx 自动读新后端）；包级 `Debug/Info/Warn/Error` 解析序改为 ctx 来源 → 全局表，**框架调用点零改动**；`App` 实现 `log.LoggerSource`；`Run` 在生命周期 ctx 挂来源、停机阶段新增 `lifecycleCtx()`（`context.Background()` 不带来源，多 App 时停机日志会记到别人家） | `log.TestFromContext_Precedence/_FollowsSwap/_PackageHelpersUseContext`；`appkit.TestLifecycleCtx_CarriesSource`（变异验活：换回 `Background()` 即红）；`appkit.TestRun_FrameworkLogsFollowAppLogger`（启动+停机日志落本 App 后端） |

| 2026-12-08 | 二期第 5 条（logger 一半）：**所有权修复** | `loggerSlot` 加 `installed` 标志，`restore` 用 `CompareAndSwap` 短路：只有本槽真的 install 过才写全局表。修的是一个可达窗口——`closeLogger` 的 defer 在 `loadConfig` 成功后注册、而 `install` 在阶段 B，中间的 `Resolve` 失败会让从未 install 的 App 走到 restore，把**另一个在跑 App** 的全局 Logger 抹成 nop（单 App 无害故长期未显形，一进程两 App 必现） | 三条判据 + 变异验活：`TestLoggerSlot_NeverInstalledRestoreIsNoop`（未装过不动全局）、`TestLoggerSlot_InstallThenRestore`（恢复原值 + cleanup 恰好一次 + 重复还原不二次释放）、`TestLoggerSlot_TwoAppsNeverCrossRestore`（B 未装退出不得影响 A）；摘掉所有权短路即红两条 |
| 2026-12-08 | 二期第 5 条（audit 一半）：**经核实不在范围** | `appkit:audit-restore` 是 std audit Provider 节点声明的 effect 名，回放的是它自己的 Build cleanup（stream 后端 flush 尾批审计事件）——那是**Provider 资源回收**（deferred 资源类），不是「框架内部写全局再还原」。ADR 原文把它当成待迁移项是口径偏差，按事实缩小范围 | 代码证据：`standard.go` 的 `EffectName: "appkit:audit-restore"` 挂在 `stdAuditProvider.Plan` 节点上，`cleanup_slots.go` 的 `effectDecls` 只跳过 logger 位置（其余槽位都是 Provider cleanup） |
| 2026-12-08 | 一期**语义收紧**（不是纯新增） | `api.WithCodecs` 从「配了不生效」变为真正生效：`r` 非 nil 时只看 `r`，缺名返回 nil、不跨表回退。此前配了表却未注册所需 codec 的工程会静默回退全局表而能跑；此后启动期 fail-fast | 该变更**没有**可被工具识别的破面标记（提交未带 `!`/`BREAKING CHANGE`），故不靠 CHANGELOG 徽标：① 在 `CHANGELOG` v0.68.0 的「迁移」小节手写显式说明与两条迁移路径；② 在 `docs/参考/稳定性分级.md` 新增「已发生的语义收紧」累积表（按「面」登记，`git bisect` 到启动失败时从符号名可查） |
| 2026-12-08 | 一期新增公开面的档位归属 | `docs/参考/稳定性分级.md` 的 Experimental 档补三条：`encoding.Registry`（`NewRegistry`/`DefaultRegistry`/`Resolve`）、`api.WithCodecs`、transport 三族的 `WithCodecInstance` | `docscheck.TestStabilityTierSymbolsExist`（新增：表里「包.符号」条目必须真的导出，变异验活＝符号名写错即红）；`TestStabilityTiers` 的 Experimental 样本锚点补 `encoding.Registry`（删条目即红） |

> **一期三步全部落地**（2026-12-08）：① 注册表实例化；② 框架内部 logger 读侧走 ctx 来源；③ 容器 + `api.Runtime` 四件取值方法 + 查表优先作用域。`WithCodecs` 现在真的对 broker 族生效，不再只是读取口上的摆设。
>
> **一期覆盖范围（如实列出，避免误读成「全框架生效」）**：作用域表接入的适配器是 **broker 族**（kafka / rabbitmq）与 **transport 族**（websocket / sse / asynq）的段驱动 Provider。其余走直接函数式接线（业务自己 `NewServer(...WithCodec(name))`）的路径仍读包级默认表——那不是 App 的接线面。这条范围同时写在 `api.WithCodecs` 的文档与 `encoding/registry.go` 的包注释里。
>
> metrics 槽：一期实现第 3 步时已补（`App.metricsRec` 构造期 `metrics.New("bald/<name>")`），比初版计划更完整——原先「`App` 没有 metrics 槽」的核实结论已被该切片取代。

## 备选

### A. 扩展现有 `api.Runtime` 接口（决定采用）vs. 新建独立容器类型

报告原文的形态是 `type Runtime struct{...}`，但 `api.Runtime` 已是**接口**名（运行态视图），同名会撞。备选有三：

1. **扩展 `api.Runtime` 接口**（采用）：四件运行时依赖本质是「声明侧闭包看到的运行态」的一部分，`Runtime` 视图扩四个方法语义连续，调用方零新增概念。
2. 新建 `api.RuntimeDeps` 结构体挂到 `ApplyScope`——**没选**：`ApplyScope` 已有 `App Runtime` 字段，再挂一个容器字段形成两个「运行态入口」，服务定位器面从一处变两处。
3. `Runtime` 接口改名腾名字——**没选**：`api-diff` 快照与全部实现方连带改，为命名洁癖付出兼容代价。

采用第 1 条；`RuntimeDeps` 这个名字只在本文档出现，落地名以实现 PR 为准（`api-diff` 快照先补再合）。

### B. 一步到位：框架全局写入全部删除，不留兼容壳

**没选**：`log.GetLogger` 的读侧有一类合法消费者**不在框架代码里**——第三方库（经全局取日志的 SDK）、`bslog` 的 handler 装饰链。全局表删除会把「第三方库拿不到日志」变成静默故障（nop 默认吞掉），违反 J4 的精神：依赖缺失应当 fail-fast 或显式降级，不能静默。

### C. 容器做成包级单例（`runtime.Default()`）

**没选**：等于把全局表换了个名字，四个代价一个都没解。App-scoped 的全部收益来自「作用域跟着 App 走」，单例容器是伪解法。

### D. 连 otel 也收进容器

**没选**：`otel.SetMeterProvider` 是第三方包的进程级单例，bald 写不进它的作用域模型——这正是 J1 划的边界：Effect 账本保留就是为这类「改不了的全局」兜底。`globalMeterSegments` 单选裁决 + AST 对账闸门继续有效。

## 迁移

### 影响面

| 位置 | 影响 |
|---|---|
| `encoding`（`NewRegistry` 实例化 + 包级兼容壳） | 公开 API 新增 + 包级函数语义改为「写默认表」；`broker`/`websocket`/`sse` 的 `GetCodec` 调用点迁移到容器查表 |
| `log`（框架内部读侧迁移） | 接口面零变化；`GetLogger` 保留（第三方场景），框架内部调用点清零 |
| `pkg/appkit/api/provider.go` | `Runtime` 接口扩四方法——`api-diff` 必红，先补快照 |
| `pkg/appkit`（引擎实现） | `App` 持容器；`closeLogger`/`undoGlobalEffects` 一期不动，二期迁容器生命周期 |
| Provider 实现方（读日志/编码的族包） | 逐个从全局改容器注入；机械迁移，一期先迁 `appkit` 自身与 `std`/`backends` |
| 一进程多 App 的测试 | 一期即可并行（日志读侧与编码表按作用域隔离）；这也是一期的验收场景 |
| 仓外消费者 | 零破坏：全局注册函数保留、行为不变（写默认表），容器是纯增量 |

### 迁移动作（实施顺序）

1. 一期第 1 条先行：`encoding.NewRegistry` + 兼容壳（独立 PR，先立基础设施）。
2. `api.Runtime` 扩面 + 引擎容器实现（第二个 PR；`api-diff` 快照同批补）。
3. 框架内部读侧迁移（`appkit` → `std` → `backends` → 族包，按层序分批，每批独立可回滚）。
4. 一进程多 App 并行测试落地为 `docscheck`/`race` 判据（验收场景固化）。
5. 二期：logger/audit 段 restore Effect 迁容器生命周期；Effect 账本文档降级口径（`docs/devel/zh-CN/应用框架设计.md` T1 章 + `docs/概念/`）。
6. 稳定性分级表：容器读面随 `app`/`assembly` 承诺（Stable），实例化注册表与二期迁移面标 Experimental。

## 需要先改哪些门禁

| 门禁 | 改什么 | 为什么在前 |
|---|---|---|
| `api-diff` 快照 | 先补 `api.Runtime` 扩面后的声明快照 | 接口扩面先合法化；不补快照一期第二个 PR 即红 |
| `internal/archgate` | `api` 层新 import 边：`pkg/audit`、`pkg/metrics`（kit 层，allow 矩阵已放行 `kernel/kit/spi/leaf`——**无需改矩阵**，但 `TestAllForbidRulesFireOnMutation` 要验活新边落位） | 层图是新依赖边的执法面，先验活避免「先写码后撞墙」 |
| `task race` | 一进程多 App 并行场景挂 race 腿 | 容器的并发正确性（注册表实例互斥）是本 ADR 的核心不变式 |
| `internal/docscheck` | `TestStabilityTiers` 同步新档位；错误码围栏补「容器未配置且默认表查空」的 code（`GetCodec` fail-fast 文案既有，补码即可） | 新公开面不得无档位；新 fail-fast 点必须带码（J4 / P1-5 口径） |
| 依赖预算（`scripts/dep-budget.sh`） | 一期不动 go.mod；二期若 `log` 全局表清理引出依赖变化，基线快照同批更新 | P0-10 判据：直接依赖增删必红并指向 `dependency-budget.md` |

## 关闭判据

一期收口（6–8 人日）：

1. 同进程两个 App 并行 `Run`，各自日志/编码/审计互不串写（race 腿 + 断言双侧产物）——这是本 ADR 存在的理由，必须可复跑；
2. `encoding.NewRegistry` 实例查表优先、默认表回退；显式配置胜过全局默认，无第二回退方向；
3. 框架内部 `log.GetLogger` 读侧调用点清零（`grep` 判据，豁免清单显式列出第三方场景）；
4. 全局注册函数（`log.SetLogger`、`encoding.MustRegister`）行为与签名不变，既有消费者零改动；
5. `api.Runtime` 四方法在 `Domain` 钩子与 `BuildScope` 可用，`api-diff` 快照与实现同步；
6. `task lint`、`task race`、`task acceptance`、`task example-bald-vet` 全绿。

二期收口（4–12 人日）：

7. logger/audit 段的 restore Effect 从账本迁容器生命周期，停机行为逐字节等价（既有停机序列测试原样绿）；
8. Effect 账本仅剩第三方全局写入（`globalMeterSegments` 各段 + 用户显式 `mech.Effect`），文档口径同步；
9. `open-items.md` 回填二期收尾状态。

## 回滚

**触发条件**：容器注入在族包迁移中暴露系统性复杂度（Provider 签名被迫为容器改形，破坏面超出「机械迁移」预期），或双轨期出现回退方向歧义引发的正确性缺陷（同一查表两个答案）。

**动作**：

1. 二期整体搁置，Effect 账本保持现状（它没有回滚成本——降级是文档口径，不是删除）；
2. 一期回滚拆两半：`api.Runtime` 扩面**保留**（接口方法向后兼容，消费方零破坏）；`encoding` 兼容壳**保留**（行为与迁移前逐字节等价），仅撤「框架内部读侧迁移」——它是纯内部改动，回滚即还原调用点；
3. 一进程多 App 并行判据降级为 advisory（不再判红，能力保留）；
4. 本文标「已被 ADR-XXXX 取代」，不删正文。

回滚设计遵循与 ADR-0003 同款原则：每条腿独立可撤，兼容壳永远不拆——它是仓外消费者的零破坏保证，也是本 ADR 与「一步到位删全局表」那条备选的分界线。

内容由AI生成

---
AIGC:
  Label: "1"
  ContentProducer: 001191340100MA8QP9WJ5400000
  ProduceID: 4fc9e130-96dd-4d93-866d-264d7f7ede9a:e42d6a8a-1d6b-48e2-a151-476918e6b219
  ReservedCode1: ""
  ContentPropagator: 001191340100MA8QP9WJ5400000
  PropagateID: 4fc9e130-96dd-4d93-866d-264d7f7ede9a:e42d6a8a-1d6b-48e2-a151-476918e6b219
  ReservedCode2: ""
---
