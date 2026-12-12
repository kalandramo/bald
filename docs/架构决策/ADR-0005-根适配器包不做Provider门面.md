# ADR-0005：根适配器包不做 `Provider()` 门面

> 状态：**已裁决——不做**（2026-12-08；候选 4 关闭，从排期候补表移除）
> 日期：2026-12-08
> 相关：[排期 §6 候补 4](../../tasks/Bald-Go-排期.md)、`docs/architecture/open-items.md`（`ADAPTER-ROOT-FACADE`）、`.arch.json`（`allow.spi`）、`broker/kafka/contract/provider.go`、`docs/参考/公开门面.md`
> 关系：**否掉一个看起来更简单的方案**——按 ADR 准入规则，这类否决必须成文，否则会被反复提起。

## 背景

审查报告提的重构方向是「适配器发现性」：让人从 `kafka`、`nacos` 这样的根包直接拿到段驱动 Provider，而不是记 `broker/kafka/contract.AppProvider()` 这条三层路径。排期把它列为候补 4（3–6 人日）。

立项时的设想很朴素：**根包只做转发**，`contract` 子包保留原实现：

```go
// broker/kafka/kafka.go —— 设想
func Provider() api.Provider { return contract.AppProvider() }
```

2026-12-08 的探针文件当场否掉了它：

```text
package github.com/kalandramo/bald/broker/kafka
	imports github.com/kalandramo/bald/broker/kafka/contract from zz_probe.go
	imports github.com/kalandramo/bald/broker/kafka from contract.go: import cycle not allowed
```

根因不是笔误：`contract` 的 legacy `Provider(ctx, *bootstrapv1.Broker)` 构造 broker 用的是**根包自己的类型与构造器**（`kafka.NewBroker`、`kafka.WithScramMechanism`、`kafka.ScramAlgorithmSHA512`）。`contract → 根包` 是这条实现的固有方向，根包一旦反向转发就必然成环。

于是「转发」不可行，只剩「根包自己实现，contract 反向转发」这条路。本 ADR 要回答的是：**这条路的代价，值不值得换「少打三个字」**。

## 决定

**不做。根适配器包不提供 `Provider()` 门面；段驱动装配的入口维持 `<族>/contract.AppProvider()`。**

原始诉求（发现性）改由**零代价的两件事**承担：

1. **生成器已经把清单写在用户眼前**：`bald new` / `gen app` 产出的 `internal/bootstrap/assemble.gen.go` 逐条 import 各 contract（实测 `_example/bald` 中 6 条：`broker/kafka`、`transport/{asynq,cron,mcp,sse,websocket}`）。新人读生成树第一屏就看见「该 import 哪里」，不需要额外门面。
2. **公开门面文档补「可用适配器清单」**：`docs/参考/公开门面.md` 增一张表，列清每个族的段路径、入口符号与产物键——查得到，不靠猜。

## 备选

### A. 根包转发 `contract`（立项设想）

**否掉，硬阻断**：import cycle，已由探针实测（见上）。这不是可绕开的工程细节——`contract` 用根包的类型构造 broker，方向不可逆。

让 `contract` 改用「不依赖根包」的实现（把构造逻辑下沉到 `broker/internal`）也不通：那等于把 `kafka.NewBroker` 这类**公开构造器**搬走，破坏根包既有的对外形状（Stable 档 `app.Standard` 依赖它），代价远超本题收益。

### B. 根包自己实现，`contract` 反向转发

技术上可行（`contract → 根包` 单向合法），但代价实测如下：

| 观测 | 现值 | 路线 B |
|---|---|---|
| `broker/kafka` 外部模块数 | **7** | **24**（`contract` 的依赖面搬进来） |
| 根包是否依赖 `bconf` | 否 | 是（Build 闭包要读 `s.Config.GetBroker()`） |
| 根包是否依赖 `internal/appkit/{api,segment}` | 否 | 是（`segment.New` + `api.Provider`） |
| `.arch.json` 层归属 | `spi`（`allow.spi = ["leaf"]`） | 必须挪层或放宽 `allow.spi` |
| spi 层「零 bconf 依赖」不变量（实测 15 个包全空） | 成立 | **被打破** |

也就是说：为了少打一次 `/contract`，要把 **spi 层「只依赖叶子包」这条已守住的分层不变量松掉**，并让四族根包（kafka/rabbitmq/redis/nacos）的依赖面各涨三倍量级。这与审查报告 §3.8「控制根模块依赖面」的方向相反。

### C. 不做，发现性由生成物 + 文档承担

**采纳**。零依赖面代价、零门禁改动、零迁移。唯一让步是「入口名比设想的长」——但那条路径已经在生成树第一屏逐条列出，且它是既有 Stable 面，改名的收益不足。

## 迁移

**无代码迁移**。既有 `<族>/contract.AppProvider()` 调用点零改动。

需要动的是三处账目：

1. `docs/architecture/open-items.md` 移除 `ADAPTER-ROOT-FACADE` 行（关闭纪律：关闭项从表移除，不留在表里改状态）。
2. `tasks/Bald-Go-排期.md` §6 候补 4 行标「已裁决：不做」并指向本 ADR。
3. `docs/参考/公开门面.md` 新增「可用适配器清单」表（本 ADR 决定第 1 条的真解）。

## 关闭判据

| 判据 | 验收方式 |
|---|---|
| 候补 4 在排期表里不再是「未动」状态 | 人工核对 §6 该行 |
| `open-items.md` 不再含 `ADAPTER-ROOT-FACADE` | `TestOpenItemsClosedVocabulary` 与人工共核 |
| 公开门面文档有适配器清单，且表里每个入口符号在仓库中真实导出 | `docscheck` 的 `TestStabilityTierSymbolsExist` 覆盖「包.符号」形条目；清单内条目按同形书写即可被核 |
| 结论可被复现 | 本文的三条实测命令写死在「备选」里，任何人可重跑 |

## 回滚

本决定只否决一个**未实施**的方案，没有代码可回滚。若将来要重新考虑：

- 触发条件：出现「同一进程必须按 App 作用域选适配器族」的真实需求（届时入口形状与作用域语义一起变，不是单纯加门面）。
- 或在根模块拆分发布单元之后（`dependency-budget.md` §5 的三条触发线之一被越过）——那时根包挪层的代价会随模块边界重新分摊，需按新预算重算。

撤回要动的地方：重写本 ADR（新写一份并在此标「已被 ADR-XXXX 取代」）、恢复排期候补行、复测依赖面。