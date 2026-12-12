# docs/架构决策 — ADR

放**架构决策记录（ADR）**：一个决定、为什么这样定、备选是什么、怎么迁、怎么回滚。一份 ADR 只回答一个决定，写完不再改写正文；决定被推翻时新写一份并在旧的那份顶部标「已被 ADR-XXXX 取代」。

## 准入规则

一份 ADR 必须六段齐全，缺一段不算完成：

```text
背景      当下的事实与痛点，要能指向具体代码或账目
决定      一句话说清做了什么选择
备选      认真考虑过但没选的，以及否掉的理由
迁移      既有调用点怎么改；不改会怎样
关闭判据  什么状态算这个决定已经落地（可机器验证的优先）
回滚      什么条件下撤回，撤回要动哪些地方
```

## 什么时候要写

满足任一条就写：

- 改变**默认行为**（别人的代码不改就跑不通了）
- 改**公开 API** 的形状或语义
- 定下**长期口径**（以后同类问题都按这个判）
- 否掉一个看起来更简单的方案（不记录就会被反复提起）

只改实现、不动契约与默认值的重构，不需要 ADR。

## 现存

| ADR | 决定 | 状态 |
|---|---|---|
| [ADR-0001：重复段默认报错](ADR-0001-重复段默认报错.md) | 同一契约段被两个 Provider 声明时启动报错，唯一覆盖通道是显式 `OverrideSegment` | 已发布（v0.64.0） |
| [ADR-0002：段路径类型化](ADR-0002-段路径类型化.md) | 框架段常量由 bconf 描述符生成、业务段走 `BizSegment` 构造器，消费侧收紧为类型；序列化边界保持字符串 | 已发布（v0.68.0） |
| [ADR-0003：Reconcile 五策略与 Replace 原子切换](ADR-0003-Reconcile五策略与Replace原子切换.md) | 五策略按现有三档对齐落位，Replace 作为 ReloadReconcile 的显式子策略；五步固定为引擎实现 | 已发布（v0.68.0） |
| [ADR-0004：App-scoped Runtime](ADR-0004-App-scoped-Runtime.md) | 框架运行时依赖进应用容器，全局表降级为兼容默认，Effect 账本只兑第三方全局状态（J1）；强制分期 | 一期完成、二期落地 |
| [ADR-0007：冻结 Plan/Build/Cleanup 语义](ADR-0007-冻结Plan-Build-Cleanup语义.md) | 三条不变量成为 Stable 承诺：Plan 纯函数、Build 唯一副作用入口、Cleanup 与 Build 一一对应且只兑现一次 | 已发布（v0.68.1） |
| [ADR-0008：pkg/ 能力包归位](ADR-0008-pkg能力包归位顶层转发壳.md) | `pkg/` 下 17 个能力包各加顶层转发壳（`bald/audit` …），真身不动、删除面 0；`appkit` 家族与 `requestmetrics` 刻意不归位 | 已发布（v0.76.0） |
| [ADR-0006：Nacos 快照静默的边界](ADR-0006-Nacos快照静默的边界.md) | 保留离线快照能力、把「读到旧快照」显式化到文档与报错；否掉「开 DisableUseSnapShot」与「接管 SDK 全局 logger」两条捷径 | 已裁决 |
| [ADR-0005：根适配器包不做 Provider 门面](ADR-0005-根适配器包不做Provider门面.md) | 适配器入口维持 `<族>/contract.AppProvider()`；发现性由生成树与公开门面的适配器清单承担 | 已裁决——不做（候补 4 关闭） |

## 和 `docs/devel/zh-CN/设计判据.md` 的分界

`设计判据` 是**跨决策的裁决原则**（J1–J9），回答「这类问题该按什么标准判」。ADR 是**单个决定的过程与结论**，回答「这个具体问题当时怎么判的」。ADR 引用判据，判据不引用 ADR。

内容由AI生成

---
AIGC:
  Label: "1"
  ContentProducer: 001191340100MA8QP9WJ5400000
  ProduceID: 4fc9e130-96dd-4d93-866d-264d7f7ede9a:46e15ba6-284b-4672-883c-d8362c661b56
  ReservedCode1: ""
  ContentPropagator: 001191340100MA8QP9WJ5400000
  PropagateID: 4fc9e130-96dd-4d93-866d-264d7f7ede9a:46e15ba6-284b-4672-883c-d8362c661b56
  ReservedCode2: ""
---
