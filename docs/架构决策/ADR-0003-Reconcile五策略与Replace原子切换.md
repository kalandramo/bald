# ADR-0003：配置变更的五策略与 `Replace` 原子切换

> 状态：**已发布**（v0.68.0，2026-12-08）
> 日期：2026-12-07
> 相关：[审查报告 §3.6](../../tasks/Bald-Go.md)、`pkg/appkit/api/plan.go`、`pkg/appkit/reconcile.go`、`pkg/appkit/drift.go`、`pkg/appkit/hotreload.go`、[稳定性分级](../参考/稳定性分级.md)（`mech.Reconcile` 已标 Experimental，理由栏预留本草案）
> 估算：8–12 人日；Q2 候补里最大的一块——唯一会碰运行时正确性的改动，ADR 先行

## 背景

现状的配置变更语义有三档（`pkg/appkit/api/plan.go:63-67`）：

```go
ReloadPolicy uint8
ReloadStatic    ReloadPolicy = iota // 重启生效（默认；诚实缺省）
ReloadReconcile                     // 引擎可按 want/have 协调
ReloadRestart                       // 明确需要进程重启
```

三条腿各就各位：

- **ReloadStatic** 默认静默，依赖集合变化才提示重启；Drift 记录（`drift.go`：Missing / Stale / Unexpected）。
- **ReloadReconcile** 走状态驱动 diff-apply（`reconcile.go`）：业务只声明期望态，引擎按 want/have 差集逐组件 `Mount`/`Unmount`，「失败不回滚、下次协调自然补齐」——Kubernetes controller 同型。声明该策略的域必须提供 `Domain.Reconcile`（装配期 fail-fast）。
- **ReloadRestart** 明确告知需要进程重启，不假装生效。

协调循环本身是串行的（`runReconcilers`：一轮取一次快照、顺序执行、单点失败仅记日志），启动期有 `hotReloadGate` 折叠早到快照（开门后按最新快照串行补跑——「合并中间态」已有先例）。

**缺的是替换语义**。当前 `Mount` 的实现（`reconcile.go:206`）是「先挂载成功才记归属」：

```go
// 先挂载（Start + 审计），成功后才记入归属——保证归属表与实际挂载一致。
if err := a.MountComponent(ctx, c); err != nil {
```

它回答的是「新增一个组件」，回答不了「**换掉**一个在役组件」：

1. **换芯没有安全通道**。审计后端热切换（`reconcile.go` 头注释的典型用法）只能表达成「Unmount 旧的 + Mount 新的」两步，中间态对新请求可见——先卸后建是断流窗口，先建后卸又没有「旧实例仍服务、引用已切换」的挂载原语。
2. **失败半态**。新实例构建成功但旧实例已停（或反之）时，归属表、组件注册表与真实在役集合三者可能互相矛盾；当前「失败不回滚、下次补齐」对**可重入的 diff-apply** 成立，对「换芯」不成立——旧实例已经停了，重试不是补齐而是重建。
3. **审查报告 §3.6 的五策略契约**（`Ignore / InPlace / Replace / RestartApp / Reject`）中，Replace 是唯一会碰运行时正确性的一档，其固定五步（候选构建 → 健康检查 → 原子切引用 → 停旧 → 更新基线）与并发约束（同节点单协调、与 Stop 互斥、连续变更的合并语义、基线更新时机）都需要先裁决再实现。
4. **稳定性分级已挂空档**：`mech.Reconcile` 标 Experimental 的理由栏写着「五策略与 Replace 原子切换还没定型（Q2 草案见 `docs/架构决策/`）」——本 ADR 就是那份草案。

## 决定

**五策略按现有三档对齐落位，Replace 作为 ReloadReconcile 节点的显式子策略新增；不推翻枚举重来。**

| 报告五策略 | 落位 | 现状与动作 |
|---|---|---|
| `Ignore` | = `ReloadStatic` | 已有；仅文档口径对齐（报告原文「记录 Drift 不自动处理」即现行为） |
| `InPlace` | = `ReloadReconcile`（现 diff-apply） | 已有；节点级 `NodeReconciler` 契约不变 |
| `Replace` | `ReloadReconcile` + `Node.Strategy = Replace` | **新增**：候选构建→健康检查→原子切引用→停旧→更新基线五步 |
| `RestartApp` | = `ReloadRestart` | 已有；仅命名对齐 |
| `Reject` | 新档位 `ReloadReject` | **新增**：配置变更到达时拒绝该节点重算，保持旧期望态并留诊断（J5：拒绝是显式声明，不是推断失败） |

**Replace 的五步固定为引擎实现，不是业务约定**：

```text
1. 构建候选实例（新期望态下的 Build/Start，不摘旧引用）
2. 候选健康检查（组件自证：Probes 健康检查或显式 Validate 钩子）
3. 原子替换产品引用（单点换引用，读侧要么全旧要么全新，无中间态）
4. 停止旧实例（Dispose 走既有五阶段停机预算）
5. 更新计划基线（planState.applied 摘要落账）
```

关键不变式：**第 1–3 步任何一步失败，旧实例继续服务**——配置变更失败不能造成「配置已更新、资源半更新」的状态（报告 §3.6 原文）。第 4 步失败按既有停机语义记账，不回滚切换（引用已换，回滚会造成第二次切换）；基线更新只在第 5 步，此前失败 Drift 如实报 Stale，下次变更重试。

**并发约束**（报告 §3.6 五问，逐条裁决）：

| 约束 | 裁决 | 依据 |
|---|---|---|
| 同一节点最多一个 Reconcile | 维持现状（`nodeReconcilers map[ResourceKey]NodeReconciler` 键即保证） | 已成立 |
| 不同节点是否并行 | **否**：维持整轮串行 | 快照一致性免费拿（一轮一快照）；并行收益在单进程协调器上不成立，成本是并发正确性 |
| Reconcile 与 Stop | **互斥**：停机持有编排权，协调入口在停机开始后直接返回 | 复用 `Run` 的 CAS 重入保护同型判据；停机五阶段中插入协调会让「停旧」与停机序打架 |
| 连续变更排队/合并/丢弃 | **合并**（折叠到最新快照）：沿用 `hotReloadGate` 语义 | 中间态配置没有观察者，协调的意义在终态；丢弃会漏终态，排队会放大抖动 |
| Drift 基线何时更新 | 仅第 5 步成功后更新；失败不更新（现状契约不变） | `NodeReconciler` 幂等约定 + Stale 重试已成立 |

`Reject` 档的语义边界：拒绝的是**该节点的重算**，不是整个配置变更——同轮其他节点照常协调；拒绝留 `Drift` 诊断（`policy=reject` 的显式行），不冒充成功。

## 实现记录（2026-12-08）

| 项 | 落地 |
|---|---|
| `ReloadReject` + `Strategy` 闭集 | `api/plan.go`：枚举、String/Marshal/Unmarshal、`Node.Strategy` 字段 |
| 计划期混轴 fail-fast | `provider.go` `normalizeNode` + `domain.go` 域节点校验：Strategy 仅在 `reload=reconcile` 合法 |
| `HealthChecker` 可选接口 | `api/vocab.go`：未实现即「Start 成功即健康」，引擎不替组件猜判据 |
| `Reconciler.Replace` + 五步 | `reconcile.go` `reconReplace`：候选 Start → 健康检查 → 归属表单点换引用 → `unmountComponentInstance` 停旧 → 基线由调用方落账 |
| 停旧按实例 | `mount.go` `unmountComponentInstance`（按实例指针 `==` 定位）：名字在停机序列里可能对应多个实例，LIFO 与「取最早」都能停错别人的在役组件；实例身份没有歧义 |
| Reject 引擎行为 | `drift.go`：`DriftRejected` 新 Kind + `applyPlanChange` 的 reject 分支（保持旧期望态，留日志/审计） |
| `--plan` 可读 | `plan_explain.go` 打印 `strategy=replace`（缺省 inPlace 不打印） |
| 判据测试 | `recon_replace_test.go` 8 条：成功换芯 / 候选构建失败 / 健康检查失败 / 候选 panic / 停旧失败 / 停机互斥 / Reject Drift 行 / Strategy 混轴 |
| 稳定性分级 | `mech.Reconcile` 理由栏改「已定型，观察一季度」；`Node.Strategy`/`ReloadReject` 入 Experimental |

**补充记录（2026-12-08，本批收口四条未做项）**：

| 项 | 落地 |
|---|---|
| 健康检查超时原语 | `api.HealthCheckTimeouter` 可选接口 + `defaultHealthCheckTimeout`（5s）引擎兜底；`reconReplace` 用 `context.WithTimeout` 独立预算调健康检查（不拖慢整轮协调）；判据 `TestReconReplace_HealthCheckTimeout`（声明预算 20ms 生效）+ `TestReconReplace_HealthCheckDefaultTimeout` |
| 并发读者压测 | `reconcile.mu` 升级 `sync.RWMutex`，读点（`reconGet`/`reconMounted`/`runReconcilersWith`/drift 快照）改 `RLock`；判据 `TestReconReplace_ConcurrentReaders` 在 `-race` 下断言读者读到的要么旧要么新、永不为 nil |
| 连续变更折叠 + Reject 折叠 | `TestHotReloadGate_FoldsToLatestSnapshot`（闸门未开推三朵只留最后一朵，开门补跑最新一份）；`TestApplyPlanChange_RejectDoesNotBlockSiblings`（Reject 每轮重新拒绝、同轮其他节点照常协调、不产重启诉求） |
| 错误码围栏 | 新增 `BALD-E205`（策略混轴）；`provider.go` `normalizeNode` 与 `domain.go` 域节点校验两处混轴报错挂上该码；`docs/参考/错误码.md` 围栏表同步（`TestErrorCodes` 逐行对账绿） |

**并发收口（2026-12-08，把「一个季度后再看」升级成判据）**：

外部评审指出两条并发缺口，复核后**一条成立且比评审描述的更广、一条只需把既有语义钉住**：

| 缺口 | 复核结论 | 落地 |
|---|---|---|
| 协调轮次无互斥 | **成立且更广**：配置变更路径经 `hotReload.mu` 整链持锁，但 `wrapKeyWatch` 末尾还有一次**锁外** `runReconcilers`（每次配置变更实际跑两轮协调），导出的 `ReconcileNow` 也不持锁——三条入口都落到同一协调器 fn，可重入 | `reconcileState.serialMu`：`runReconcilersWith` 入口持锁至整轮结束（锁序单向 `hotReload.mu → serialMu`）；判据 `TestReconcileRoundsAreSerialized`（在途峰值必须为 1，变异：摘锁后峰值 4） |
| Replace 与停机交叠 | **已有一半防护、缺一半**：`MountComponent` 已防「销毁后挂载」（回滚 Dispose + 返错），`disposeComponents` 已原子出队快照（不会重复 Dispose）。缺口是「候选已 Start、切引用前一刻停机进来」→ 归属表指向已被停机快照 Dispose 的候选，且停旧报「not mounted」把正常停机记成故障 | 切引用加 `components.disposed` 屏障（拒绝并保留旧引用）；`disposeComponents` 同批 `clear(reconcile.items)`（不留悬挂）；判据三条：`TestReconReplace_RefusesWhileDisposing`、`TestReconReplace_SwitchBarrierInsideWindow`（睡眠制造窗口）、`TestReconReplace_DuringShutdownNoDoubleDispose`（交叠压测：Dispose ≤ Start，`-race` 绿） |

**为什么不按评审的字面实现**：评审建议「要么 Replace 持锁覆盖停旧、要么 stopAll 等待在役 Replace 完成」。前者的代价是 Replace 全程持有组件锁（健康检查最长 5s，期间任何 `MountComponent`/`ListComponents` 都被阻塞），后者的代价是停机多等一轮协调。实际选的是**更窄的屏障**：只在「改归属」这一次写操作上与销毁互斥——既消除了「归属指向死实例」，又不把长耗时的健康检查放进临界区。停机窗口内 Replace 被拒绝是**正确结果**（进程正在退出，候选本就该被回滚）。

## 备选

### A. 推翻三值枚举，直接落地五策略枚举

`ReloadPolicy` 重定义为 `Ignore/InPlace/Replace/RestartApp/Reject` 五值。

**没选**：`InPlace` 与 `Replace` 都是「协调」的两档实现细节，塞进同一枚举后 `ReloadStatic/ReloadRestart` 与它们不同轴（前两个是「不协调」，后三个是「怎么协调」），枚举混轴会让 `PlanScope` 判据写满特例。子策略轴保持正交：`Reload` 管协调与否，`Strategy` 管协调怎么做。仓内判据（`plan.go:89` 的闭集遍历、`plan_explain.go:35`）也只动最小面。

### B. Replace 做成通用组件原语（`Component.Swap`）

让组件自己实现 `Swap(new Component) error`，引擎不参与五步。

**没选**：把「候选构建、健康检查、原子切换」的正确性责任压给每个业务组件——这套不变式正是框架该结构保证的东西（同 effect 账本把「恢复旧值」从约定变结构的先例）。且 `Mount`/`Unmount` 的归属记账在引擎侧，组件自治换芯会绕过归属表，Drift 从此看不到真实在役集合。

### C. 先做 Reject，Replace 延后

**没选**：Reject 是五策略里唯一纯负向的档位，没有它时用户只能 `ReloadRestart` 兜底；但它的实现量约为 Replace 的十分之一。单独先做会打散本 ADR 的判据链（五策略一次对账，见关闭判据），且延后 Replace 意味着热切换继续走两步断流——这是本 ADR 要终结的形态，不是可接受的中间态。

### D. 按节点类型内建策略（server 节点恒 Replace、client 节点恒 InPlace）

**没选**：类型推断策略违反 J5（显式声明，不基于空值推断）；同一节点在不同业务里的正确策略不同（无状态 HTTP server 可以 Replace，持有连接池的 client 往往该 InPlace 逐个换），框架替业务选就是替业务猜。

## 迁移

### 影响面

| 位置 | 影响 |
|---|---|
| `pkg/appkit/api/plan.go` | `Node` 增 `Strategy` 字段（仅 `ReloadReconcile` 合法，其他档位计划期报错）；`ReloadPolicy` 增 `ReloadReject` 值 |
| `pkg/appkit/reconcile.go` | `Mount` 保持不变；新增引擎侧 Replace 五步实现与归属表条目的换芯记账 |
| `pkg/appkit/drift.go` | `planState` 基线更新挂第 5 步；Drift 增 `policy=reject` 显式行 |
| `pkg/appkit/api/domain.go` | `Domain.Reconcile` 契约注释补「Strategy=Replace 时的候选/健康检查钩子」 |
| `mech.Reconcile` 导出面 | 稳定性维持 Experimental，理由栏改为「已定型（ADR-0003），观察一个季度后升级 Stable」 |
| 仓内消费者 | 现有 `ReloadReconcile` 声明零改动（Strategy 缺省 = InPlace，现状语义） |
| `--plan` / doctor JSON | `nodes[].strategy` 新字段——**新增字段向后兼容**，既有消费方不破；契约围栏补闭集 |

### 迁移动作（Q2 实施顺序）

1. `api` 层先落声明形状（`Strategy` 字段 + `ReloadReject` + 计划期校验），引擎行为不动——先红后绿的判据面一次展开。
2. Replace 五步引擎实现（第 1–3 步原子性是核心，引用切换单点完成）。
3. Reject 档引擎行为（拒绝重算 + Drift 显式行）。
4. 8 条故障测试（见关闭判据第 6 条），全数挂 `task race`。
5. `--plan`/doctor JSON 围栏补 `strategy` 闭集与 `reject` 行。
6. `docs/devel/zh-CN/应用框架设计.md` 协调一章与 `docs/概念/装配模型.md` 同步五策略口径。

## 需要先改哪些门禁

| 门禁 | 改什么 | 为什么在前 |
|---|---|---|
| `api-diff` 快照 | 先补 `api.Node.Strategy`、`ReloadReject` 声明面快照 | 导出面新增先合法化，否则第一个 PR 被自己的门禁拦死 |
| `task race` 纳入判据 | Replace 五步与停机互斥的测试必须带 `-race` 腿 | 并发正确性不是 `go test` 默认腿能验的 |
| `internal/docscheck` | 错误码围栏（`docs/参考/错误码.md`）补新 fail-fast 点的 code（候选构建失败、健康检查失败、Reject 生效、Strategy 与 Reload 不匹配） | P1-5 之后新错误面必须带码，J4：码缺失即门禁红 |
| 稳定性分级 | `mech.Reconcile` 理由栏更新；新面（`Node.Strategy`、`ReloadReject`）标 Experimental 入表 | 新公开面不得无档位上线 |

## 关闭判据

1. `Strategy = Replace` 的节点在配置变更时走五步，`--plan`/日志可观测每步（步名固定，CI 可 grep）；
2. **候选构建失败**：旧实例继续服务，请求零中断，Drift 报 Stale，基线未动；
3. **健康检查失败**：同上，且候选实例被完整 Dispose（无残骸）；
4. **原子性**：第 3 步前后各取一次引用，要么全旧要么全新（并发读者测试，`-race` 绿）；
5. **停旧失败**：切换不回滚，审计 + 日志记账，基线已更新；
6. **8 条故障测试**全绿且各自只被自己的变异打红（候选构建 panic / 健康检查超时 / 切引用失败 / 停旧失败 / Reject 生效 / Reject 与并发变更折叠 / 连续变更合并到最新快照 / 未运行时拒绝）；
7. **Replace 与组件销毁互斥（显式不变量，不是「一个季度后再看」）**：组件系统进入销毁（`components.disposed`）后，替换的切引用必须被拒绝且归属表不被改写；停机同批清空归属表（不留悬挂引用）。判据 `TestReconReplace_RefusesWhileDisposing`、`TestReconReplace_SwitchBarrierInsideWindow`（覆盖「候选已 Start、切引用前一刻停机进来」的窗口）、`TestReconReplace_DuringShutdownNoDoubleDispose`（交叠压测：Dispose 次数 ≤ Start 次数，`-race` 绿）；
8. **协调轮次串行（三条入口统一）**：配置变更 / keywatch / 导出的 `ReconcileNow` 全部经 `reconcileState.serialMu`，判据 `TestReconcileRoundsAreSerialized` 观测「在途峰值必须为 1」——同一节点被两次协调重入会造出两个在役候选；
9. 现有 `ReloadReconcile` 消费方（`_example`、仓内测试）零改动通过——Strategy 缺省即现状语义；
10. `task lint`、`task race`、`task acceptance`、`task example-bald-vet` 全绿；
11. 稳定性分级表与错误码围栏同批更新，`check-cites --strict` 绿。

## 回滚

**触发条件**：Replace 五步在真实负载下暴露无法在合理时间内收敛的并发缺陷（引用切换点之外的中间态被读者观察到），或健康检查语义与组件多样性冲突（无法给出对多数组件成立的「候选健康」判据）。

**动作**：

1. `Strategy = Replace` 计划期报错「暂未开放」，声明面保留（已迁移的声明改回缺省 InPlace，机械可逆）；
2. `ReloadReject` 与五策略对账部分**保留**（负向档位无并发风险，与 Replace 故障无关）；
3. CHANGELOG 记回滚原因与受影响版本区间；
4. 本文标「已被 ADR-XXXX 取代」，不删正文。

与 ADR-0001 同款原则：回滚不是删 API，是把未兑现的承诺显式关闸——声明面留着，行为面收窄，让「开着但没实现」永远不可见。

内容由AI生成

---
AIGC:
  Label: "1"
  ContentProducer: 001191340100MA8QP9WJ5400000
  ProduceID: 4fc9e130-96dd-4d93-866d-264d7f7ede9a:0ea6f96c-877e-42d9-bf12-9f2396c15deb
  ReservedCode1: ""
  ContentPropagator: 001191340100MA8QP9WJ5400000
  PropagateID: 4fc9e130-96dd-4d93-866d-264d7f7ede9a:0ea6f96c-877e-42d9-bf12-9f2396c15deb
  ReservedCode2: ""
---
