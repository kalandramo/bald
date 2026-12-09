# ADR-0007：冻结 `Plan` / `Build` / `Cleanup` 的三条语义

> 状态：**已发布**（v0.68.1，2026-12-08；随该版进入 Stable 承诺）
> 日期：2026-12-08
> 相关：`pkg/appkit/api/provider.go`、`pkg/appkit/api/products.go`、`pkg/appkit/cleanup_slots.go`、`docs/参考/稳定性分级.md`
> 关系：补上审查报告 §十 第 61–90 天第 1 条「冻结 Build/Cleanup 语义」——这条此前**结构上已经稳定、但没有成文承诺**。

## 背景

`Provider` 的三个方法是整个装配模型的承重墙，25+ 个 `contract` 包按它写，框架自身也按它编排：

```go
Plan(ctx, PlanScope) ([]Node, error)              // 纯函数
Build(ctx, ApplyScope, Node) (Products, Cleanup, error)  // 唯一允许副作用的入口
```

它们的**行为**多年未变，判据也都在（`TestPlan_NoSideEffects`、`TestCleanupFrom`、
`TestEffect_Idempotent`、`TestStopAll_ProviderCleanupRunsAfterHooks`）。缺的是**话**：
没有一个地方写着「这三条算承诺，本大版本内不改」。后果有两个：

1. 写 Provider 的人无法判断「我依赖 Cleanup 一定被调用、且只调用一次」是不是安全的——
   他只能去读引擎实现猜；
2. 想改这三条的人也不知道自己在破坏什么——没有文字边界，就没有「破坏」这个判断。

审查报告把这条列为 90 天路线最后一段的第一项，正是因为它是**收敛公开 API 的收尾**：
结构对了、判据有了、还差一句「这就是口径」。

## 决定

**冻结三条不变量，并在稳定性分级里把它列为 Stable。**

### 1. `Plan` 是纯函数

`Plan` 只能读 `PlanScope`（契约、声明、角色、设置快照），**不得产生任何副作用**：不建连接、
不读文件、不写全局、不起 goroutine。同一份输入必须算出同一份计划（`Plan.Hash()` 可比较）。

判据：`TestPlan_NoSideEffects`（在 Plan 期间注入的全局 logger 与构建计数器都不许被触碰）。

### 2. `Build` 是唯一的副作用入口

产生资源的动作只能写在 `Build` 里。它拿到 `ApplyScope`（含前序节点产物与运行态视图），
构造本节点的资源，返回 `(Products, Cleanup, error)`。`Products` 是**类型化**的（`api.Put(api.NewKey[T](...), v)`），
不是 `map[string]any`——写侧没有「字符串键拼错、静默落错资源」的形状。

判据：`Products.List()` 的条目在引擎入库时逐项断言类型（不符即构建失败），以及 `api.NewKey[T]`
的类型约束本身。

### 3. `Cleanup` 与 `Build` 一一对应，且只兑现一次

**三条细则**：

- **对应**：`Build` 返回的 `Cleanup` 只负责撤销**本次 Build** 建立的东西（不越界清理别人的资源）。
  返回 `nil` 表示无资源（合法），经 `api.CleanupFrom(nil)` 保持 `nil` 透传。
- **顺序**：停机时按**构建序逆序**回放；日志恢复等「关掉之后什么都记不下」的资源排在最后
  （`effectDecls` 显式跳过 logger 位置，交给 `App.closeLogger`）。
- **一次**：同一 `Cleanup` 不会被调用两次，重复回放幂等（账本回放后清空）；`Cleanup` 返回的
  错误只记账、不阻断后续阶段的回放。

判据：`TestCleanupFrom`（nil 透传 / 真调用 / 错误上抛）、`TestEffect_Idempotent`（回放后清空）、
`TestStopAll_ProviderCleanupRunsAfterHooks`（顺序：钩子之后、效应回放阶段）。

## 备选

### A. 不冻结，按需演进

**否掉**：这三条已经在 25+ 个适配器上生效。不写成文字，等于让每个新接入者重新猜一遍，
而每次引擎侧改动都可能是无声破坏。冻结的成本是零（不改代码），收益是让后续讨论有基线。

### B. 把 `Build` 的返回形状改成接口（`type Binder interface { Build(...) }`）

**否掉**：函数形状是刻意的——Provider 是一个**值**（`Option`），可以直接传给 `MustServe` 变参；
改成接口会让「写一个 Provider」从「实现三个方法」变成「实现一个接口 + 构造一个值」，而收益
只是「形状更 OO」。J8：契约只为已实现的东西承诺形状，当前形状已被 25+ 实现验证过。

### C. 冻结到「语义」但不锁「签名」

这**就是本决定本身**——冻结的是三条行为不变量，不是禁止将来新增字段（`Products` 加新构造器、
`Cleanup` 加超时包装都不破坏这三条）。所以不需要单独的备选。

## 迁移

零迁移：不动任何代码，只加文档与一条稳定性分级条目。

- 对使用者：这是一次**明确**——原本「应该可靠」的行为现在是「承诺可靠」，不需要改代码。
- 对维护者：将来想改这三条，走 ADR 取代本文件，并在 CHANGELOG 写迁移段（与其它 Stable 面同规）。

## 关闭判据

1. 本文进 `docs/架构决策/README.md` 的现存表；实现提交 `bd8b0dfa`（ADR 本体）与
   `379f9662`（Stable 档落账），随 v0.68.1 发布（2026-12-08）；
2. `docs/参考/稳定性分级.md` 的 **Stable** 档新增一行：模块装配契约（`Provider.Plan` / `Provider.Build` /
   `api.Cleanup` / `api.Products`），说明见本文；判据 `TestStabilityTiers` 的 Stable 样本表补该项
   （删条目即红）；
3. 四条既有判据全绿：`TestPlan_NoSideEffects`、`TestCleanupFrom`、`TestEffect_Idempotent`、
   `TestStopAll_ProviderCleanupRunsAfterHooks`；
4. `CHANGELOG` 的下一个 minor 在「新增导出声明」之外点明这一条是**语义明确**（无代码改动、
   无迁移动作）——让外部读者知道「这三条现在算承诺了」。

## 回滚

若三条不变量中的任意一条被证明需要放宽（例如未来支持「增量 Build」）：新写一份 ADR 取代本文，
在 Stability 表里把对应条目降回 Experimental 并说明理由。**不允许**只改代码不改文字——
那正是本 ADR 要消灭的状态。