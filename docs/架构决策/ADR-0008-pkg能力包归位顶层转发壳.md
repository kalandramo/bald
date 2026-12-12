# ADR-0008：pkg/ 能力包归位——顶层转发壳，让「业务能力」也有一个入口

> 状态：**已发布**（v0.76.0，2026-12-11；实现提交 `73ff0d3c`）
> 日期：2026-12-11
> 相关：[ADR-16 / ADR-PKG](../../docs/architecture/open-items.md)（`pkg/` 改名永久挂账）、`app`/`assembly` 门面、`docs/参考/公开门面.md`、`tools/facadegen`
> **后续**：本 ADR 的转发壳阶段已由 ADR-0009 结束——`pkg/` 已物理迁移到顶层，
> `tools/facadegen`、`internal/facade` 与两条壳判据均已退役。本文保留为决策记录。
> 关系：**让 ADR-PKG 那条挂账永远不必发生**——不迁目录、不改 import，用转发壳把对外路径正过来。

## 背景

`app` 门面把**装配**收敛到了一个入口。但实测真实消费者（bald-admin，63 个不同的 bald 包）与官方脚手架（20+ 个）后，缺口很具体：

| 类别 | 现状 | 是否该收 |
|---|---|---|
| 装配（起服务、声明装配） | `app` 已覆盖 | 已收 |
| **业务能力**（认证/授权/存储/上下文/审计/错误/日志/中间件） | 8 个 `pkg/` 子包，**一个门面都没有** | **该收** |
| 显式第二跳（`contrib/*`、`cache/redis`、`oss/s3`、`transport/*`、`registry/*`） | 选哪个后端才 import | 不该收 |
| 用户自己的 proto 类型（`bconf/gen/go/...`） | 是 schema 不是框架入口 | 不该收 |

关键观察：**仓里早就有「顶层契约包 + 子目录实现」这套命名体系**——

```
cache/      + cache/redis、cache/local
broker/     + broker/kafka、broker/rabbitmq
registry/   + registry/etcd、registry/nacos
oss/        + oss/s3
log/        + log/loki、log/aliyun
metrics/    + metrics/otel、metrics/prometheus
```

`audit`、`authn`、`store` 这些**恰恰是唯一没归位的那一类**：它们是对外契约（接口），却住在被自己判定为「名不副实」的 `pkg/` 里。

## 决定

**给 `pkg/` 下 17 个能力包各加一个顶层转发壳（`bald/<name>`），`pkg/<name>` 保持真身不动。**

转发壳只有三类声明：类型别名、常量、函数转发。与 `app`/`assembly` 完全同一套路，删除面为 0。

### 归位的 17 个

| 顶层新路径 | 真身 | 导出面 | bald-admin 用量 |
|---|---|---|---:|
| `bald/authn` | `authn` | 4 func / 3 type | 59 |
| `bald/authz` | `authz` | 15 | 40 |
| `bald/store` | `store` | 30 func（含泛型）/ 14 type | 47 |
| `bald/audit` | `audit` | 4 func / 7 type / 15 const | 22 |
| `bald/contextx` | `contextx` | 12 func | 23 |
| `bald/middleware` | `middleware` | 44 func / 15 type | 12 |
| `bald/storeerr` | `storeerr` | 1 | 2 |
| `bald/crudbridge` | `crudbridge` | 9 | — |
| `bald/fieldmaskutil` | `fieldmaskutil` | 14 | — |
| `bald/grpcdiscovery` | `grpcdiscovery` | 3 | — |
| `bald/id` | `id`（已退役，见 ADR-0009） | 2 | — |
| `bald/metricshttp` | `metricshttp` | 2 | — |
| `bald/semconv` | `semconv` | 6 | — |
| `bald/stringcase` | `stringcase` | 7 | — |
| `bald/testkit` | `testkit` | 1 | 1 |
| `bald/validation` | `validation` | 6 | — |
| `bald/segment` | `segment` | 9 | — |

### 刻意**不**归位的（两类，各有理由）

**① `internal/appkit*`（含 `api`/`segment`/`mech`/`std`/`backends`/`appcli`）——装配引擎**

`app` / `assembly` 是它的门面。把引擎本身摆到顶层（`bald/appkit`）等于给「一门面」开第二个总入口，与目标相反。
唯一例外是 `segment`：它是**适配器作者**写 `segment.New` 的入口，语义上属 `assembly` 那一侧，所以归位为 `bald/segment`。

**② `requestmetrics`——同名不同义，撞车**

顶层 `bald/metrics` **已经存在**，且 `metrics/doc.go` 自己写着「与 requestmetrics 的区别（同名不同义，易混）」：

- `bald/metrics` = **传输级**指标（Counter/Histogram/Gauge，TCP/MQ 路径）
- `requestmetrics` = **请求级**指标（`Recorder`，与 trace/log 并列）

把后者转发到 `bald/metrics` 会让两个语义叠在同一路径上。**保持 `requestmetrics` 原样**，不造壳。

> 这一条是「逐个设计而非机械搬运」的直接证据：18 个候选里 1 个必须拒绝，理由藏在既有代码的注释里。

## 生成器而非手写

200+ 个声明手写必漏，而「漏一个」的后果是门面看起来完整、实际少一条——正是 ADR-0007 说的「没有文字边界就没有破坏判断」。

`tools/facadegen`（**已退役**，见 ADR-0009）：用 `go/ast` + `go/printer`（与 `TestFacadeAPISnapshot` 同一套技术）解析 `pkg/<name>` 的导出声明，生成 `bald/<name>/facade.go`。泛型（`Option[T]`、`NewCopierMapper[DTO, Entity]`）由 AST 的 `TypeParams` 原样搬运。

判据 `TestFacadeWrappersMatchPackage` 双向对账「磁盘壳 == 真身导出面」：少一个（漏转发）、多一个（壳里有真身没有的东西）、签名漂移（改了参数/返回类型没重生成）都判红。

## 实现记录

| 日期 | 内容 | 证据 |
|---|---|---|
| 2026-12-11 | 17 个壳生成（`73ff0d3c`），`internal/facade` 渲染逻辑 + `tools/facadegen` CLI（两者均已退役）；判据 `TestFacadeWrappersMatchPackage`（逐字节对账）与 `TestPkgPackagesHaveFacade`（反向覆盖） | 变异三条全红：删一条转发 / 手改签名 / 新增 pkg 子包不建壳 |
| 2026-12-11 | 发布 **v0.76.0**（minor，工具自动识别 **235 个新增导出声明**——全部是转发，非新实现） | `task consumer-verify v0.76.0` 绿；`task consumer-runtime-verify` 六条全过 |
| 2026-12-11 | 分层归位：17 个壳入 `compose` 层（与 `app` 同类） | **archgate 在归层前是红的**（`TestPackagesFullyLayered` 报「新包不属于任何层」）——门禁工作正常，不是事后补 |

**外部实证**（全新模块 `go get bald@v0.76.0` 后编译运行）：

```
authn 双向赋值: true          # var a authn.Authenticator = pkgauthn.Authenticator(nil) 且反向
store[T] 双向赋值: true true   # 泛型类型同样等价
泛型转发 WithPageSize: true    # store.WithPageSize[int](5)
```

**一个意外收获（并解释了为什么新路径比旧路径更该用）**：

全新模块直接 `go mod tidy` 会撞**历史模块劫持**——Go 代理上仍留着扁平化前的独立模块
`github.com/kalandramo/bald/pkg@v0.18.0`，它提供的 `bald/middleware` 与根模块同名，
`tidy` 以 ambiguous import 失败（这正是 P0-9 记录过、生成树靠 `defaultLibVersion` 显式
require 根模块绕开的那条路）。

但**新增的 17 个顶层包完全不受影响**——它们不在 `bald/pkg` 前缀下，旧模块摸不到。
也就是说：`bald/authn` 这类新路径在外部消费者里是**开箱可用**的，而 `authn` 需要
消费者显式 require 根模块才能解析。这条为「新代码走顶层」提供了除美观之外的第二个理由。

## 备选（已否决）

**A. 物理迁移 `authn` → `bald/authn`**

最干净的终态，但：`pkg/` 内部有 7 条依赖边（`middleware → audit、authn、authz、contextx、crudbridge、metrics、semconv`；`store → authn、contextx`；`crudbridge → authn、contextx、store`；`fieldmaskutil → stringcase`；`metrics → semconv`；`storeerr → store`），**必须整体迁**，即全仓 import 地震。ADR-16 已经算过这笔账（"代价 >> 收益"）。转发壳把收益拿全、代价几乎为零。

**B. 手写转发壳**

200+ 声明、无对账、必漏。且改真身签名时无人发现壳过期。

**C. 只做 `app` 补几个转发（原方案 A）**

只解决"起服务"，不解决"写业务"。bald-admin 的 8 个能力包 import 规模（59/47/40/23/22/12）说明这才是主体。

## 迁移

**对使用者是纯加法**：

```go
// 之前
import "github.com/kalandramo/bald/authn"
// 之后（等价，推荐）
import "github.com/kalandramo/bald/authn"
```

`authn` 继续可用，删除面 0。**没有强制迁移窗口**——这与 ADR-PKG 的"永久挂账"不冲突：挂账说的是"不迁目录"，本 ADR 说的是"给对外路径造一个正名"，两件事。

## 关闭判据

1. 17 个顶层壳生成完毕，`go build ./...` 通过；
2. `TestFacadeWrappersMatchPackage` 双向对账全绿（含泛型），变异验活：删一条转发 / 加一条真身没有的符号 / 改签名不重生成，各自判红；
3. `TestPkgPackagesHaveFacade`：`pkg/` 下每个**能力包**必须有顶层壳，白名单仅 `appkit*` 与 `metrics`（后者附理由）；新增 pkg 子包不建壳即红；
4. `go doc github.com/kalandramo/bald/authn` 与 `authn` 的导出面逐条一致；
5. 稳定性分级新增条目（Experimental，随下个发布窗口观察后再定档）；
6. `docs/参考/公开门面.md` 新增「能力包入口」一节，且由判据与代码对账；
7. `task consumer-verify`（bald-admin 不迁移路径也须绿）+ `task consumer-runtime-verify`（真跑六条）；
8. 门禁：docscheck、lint、api-diff、acceptance 全绿。

## 回滚

删掉 17 个顶层目录即可——`pkg/` 真身从未改动，无内部依赖需要复原。这也是选转发壳而非物理迁移的第三个理由。