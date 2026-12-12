# ADR-0009：`pkg/` 物理迁移——让那 30 个包不再住在一个名不副实的目录里

> 状态：**已实现，待发布**（2026-12-12；5 批提交 `daa43e41` / `8aeadeb1` / `6a1d6e3c` / `3a886a4e` / `7a3c527f`，随 v0.79.0 对外发布）
> 日期：2026-12-12
> 相关：[ADR-0008](ADR-0008-pkg能力包归位顶层转发壳.md)（转发壳，本 ADR 的**前置**）、ADR-PKG（`open-items.md` 原挂账，本 ADR 取代它）、`.arch.json`、`docs/参考/公开门面.md`、`docs/参考/稳定性分级.md`
> 关系：**取代** ADR-PKG「永久挂账不修」的裁决。
>
> **现状注记**：本文描述的是**迁移完成后的目标布局**。文中出现的 `bald/api`、
> `bald/requestmetrics`、`internal/appkit` 等路径在本文写成时**尚不存在**——它们由
> 「迁移」一节的步骤产生。阅读时请把它们当作「规划中的路径」，不要当作现役能力；
> 现役布局以 `docs/architecture/current-architecture.md` 为准。

## 背景

### ADR-PKG 原本为什么挂账

`pkg` 曾是一个独立发版的 module（`module github.com/kalandramo/bald/pkg`）。2026-11-29 的 dx-flatten 收口（95+ 模块折叠为 4 发布单元，见 CHANGELOG 该日节）删掉它的 `go.mod` 后，它变成根 module 内的一个普通包组——名字暗示的「对外发布的公开包集合」这层身份不存在了。ADR-16 把它记为「模块无名之实」，裁决**永久挂账不修**，理由是：

> 改名是全仓 import 地震，**代价 >> 收益**。

当时的收益判断是「纯命名收益」。这个判断在今天**不再成立**，理由是本 ADR 的起点。

### 三条重开触发线，第 ① 条已经达成

ADR-PKG 留了三条重开判据（均与版本号无关）：

| # | 触发条件 | 现状 |
|---|---|---|
| ① | 决定给业务能力造门面——若承认 `pkg/` 为对外面，改名应在**承诺之前**做 | **已发生**：ADR-0008 建了 17 个顶层转发壳，等于承认了这 17 个能力包的对外身份 |
| ② | `pkg/` 重新成为独立发布单元 | 未发生 |
| ③ | `pkg/` 下继续新增包（冻结失效） | 未发生（`judgments-r10` 守住了） |

① 达成的后果很具体：**对外路径已经正确了，但真身还住在错误的目录里**。这带来一个 ADR-0008 无法解决的问题——`pkg/` 目录本身仍然是「对外接口的家」，而它不在 Stable 档、名字也不准确。

### 这次迁移多了一条 ADR-16 当时没有的收益

ADR-16 算账时只有「命名」一项。现在多了一项**架构约束**：

```
internal/appkit（引擎）当前被 33 个包 import，其中非测试只有 2 个（app、_example/providers）
```

也就是说，**引擎已经事实上只被门面使用**。把它移进 `internal/` 之后，「谁再直接 import 引擎」会在**编译期**报错，而不是靠评审发现。这是从「命名收益」升级为「结构收益」，ADR-16 的代价论证在此不再适用。

### 量化（2026-12-12 实测）

| 量 | 值 |
|---|---:|
| `pkg/` 包数 | **30**（18 个一级目录） |
| 全仓 import `pkg/` | **226**（非测试）/ **477**（含测试） |
| 其中 `api` | **217**（47%） |
| 消费者 bald-admin 用 `pkg/` | **284 处**（142 文件） |
| 消费者用顶层壳（ADR-0008 之后） | **0 处** |

## 决定

### 目标布局

```
bald/
├── app/                 业务门面（已有，25 导出）
├── assembly/            适配器门面（已有，18 导出）
├── api/                 ← api：装配词汇层（105 导出）
├── appcli/              ← appcli：CLI 宿主（生成物 import）
├── segment/             ← segment：壳转真身
├── mech/                ← mech：高级机制面（app 包注释的「第二跳」）
├── audit/ authn/ authz/ contextx/ crudbridge/ fieldmaskutil/
├── grpcdiscovery/ id/ metricshttp/ middleware/ semconv/
├── store/ storeerr/ stringcase/ testkit/ validation/
├── requestmetrics/      ← requestmetrics：请求级指标（与顶层 metrics 区分）
├── metrics/             传输级指标（**不动**）
├── internal/appkit/     ← internal/appkit：引擎（误用编译期显形）
│   └── {std,backends}   ← internal/appkit/{std,backends}
└── ...
```

### 两个必须改名的包

**① `api` → `bald/api`**

包名仍是 `api`，**代码零改动，只改 import 行**。命名理由：

```
bald/app        业务物面   ─┐
bald/assembly   适配器门面  ├──→ 都转发 api 的词汇
bald/api        两者共用的词汇层（底层）
```

三个名字读起来就是「业务入口 / 适配器入口 / 共用词汇」。包注释第一句显式声明「业务入口是 app，适配器入口是 assembly」，消掉「泛」的歧义。

**② `requestmetrics` → `bald/requestmetrics`**

`bald/metrics`（传输级：Counter/Histogram/Gauge，面向 TCP/MQ 等无请求概念的路径）与 `requestmetrics`（请求级：`Recorder`/`Event`/`RequestInfo`，与 trace/log 并列）**同名不同义**，`metrics/doc.go` 里已经写过这个坑。物理迁移必须让它们可分。选 `requestmetrics` 而不是 `reqmetrics`：规范优先，路径只出现在 import 行，长度不影响可读性。

**注意这条**：包名从 `metrics` 变成 `requestmetrics`，代码里 `metrics.Recorder` 也要改。这是 13 处 import + 限定符，比其他包多一步。

### 其余只搬不改名

| 现在 | 目标 | 可见变化 |
|---|---|---|
| `pkg/{authn,authz,store,…}` | `{authn,authz,store,…}` | 壳转真身；包名不变，代码零改动 |
| `internal/appkit` 引擎 | `internal/appkit` | 消费者不能再 import（`app.App` 已覆盖） |
| `internal/appkit/{std,backends}` | `internal/appkit/{std,backends}` | 引擎内部件 |

### 迁移顺序（依赖边强制的前后关系）

```
批 1  叶子：authz  contextx  stringcase  validation  id  testkit  semconv
批 2  中层：audit  authn  fieldmaskutil  metricshttp  grpcdiscovery
         + requestmetrics → requestmetrics
批 3  store 族：store  storeerr  crudbridge（含 store/inmemory）
批 4  middleware 族：middleware  middleware/{bundle,gin,grpc,matcher,response}
批 5  appkit 家族：api→api/  segment/mech/appcli 顶层  引擎与 {std,backends}→internal/appkit
```

依赖边（实测）：

```
authz  contextx  stringcase  validation  id  testkit      ← 无 pkg 内部依赖
  ↑
semconv → metrics(请求级)   audit → log   authn → contextx   fieldmaskutil → stringcase
  ↑
store → authn,contextx    storeerr → store
  ↑
crudbridge → authn,contextx,store    store/inmemory → store
  ↑
middleware → audit,authn,authz,contextx,crudbridge,metrics,semconv,...
  ↑
middleware/bundle → middleware,gin,grpc,matcher
```

`internal/appkit` 与上述**双向交织**（`appkit → audit,metrics`；`appkit/api` 被 32 个包 import），必须最后动。

### archgate 重配

`.arch.json` 的层匹配是**最长前缀**（`layerOf`，`internal/archgate/archgate_test.go:96`），所以：

| 包 | 归层 | 做法 |
|---|---|---|
| `api` | `api`（原 `api` 所在层） | 改条目路径 |
| `appcli`、`segment`、`mech` | `compose` | 改条目路径（原 `internal/appkit/*` 是 compose） |
| `audit` … `validation`（17 个） | `kit` | 壳条目从 `compose` 移到 `kit`，路径去 `pkg/` |
| `internal/appkit` | `engine` | 新增条目（比 `internal` 长，胜 tooling） |
| `internal/appkit/std`、`internal/appkit/backends` | **`compose`** | 必须显式登记更长前缀——engine 层不允许 `families`，而 std/backends 要 import contract 包；不显式登记会被 `internal/appkit` 吸进 engine，N-1 直接红 |
| `pkg/*` 全部 | —— | 条目删除 |

### 壳的退役

ADR-0008 的转发壳与生成器在迁移完成后**整体退役**：`tools/facadegen`、`internal/facade`、`facades.txt`、`TestFacadeWrappersMatchPackage`、`TestPkgPackagesHaveFacade` 全部删除。理由：壳的存在前提是「真身还在 `pkg/`」；真身搬走后它们既无对象也无意义，留着会变成一个「迁移未完成」的假信号。

## 备选（已否决）

**A. 保形平移**（`internal/appkit` → `appkit/`）

只改名不搬引擎。否决理由：放弃唯一的架构收益（引擎编译期封闭），且顶层出现 `appkit/` 与 `internal/appkit` 同名不同命，读者更容易混。

**B. 留反向兼容壳**（`authn` 转发到 `authn`）

删除面 0，消费者可慢迁。否决理由：`pkg/` 目录永远存在——这次迁移的目的就是让它消失；留壳等于「搬家但拆不掉旧房子」。实测外部消费者为 0，284 处全在本仓可跨目录 sed，一次性切更干净。

**C. 维持现状（ADR-PKG 原裁决）**

否决理由：① 触发线已达成，原裁决的前提（纯命名收益）已不成立；引擎入 internal 是 ADR-16 当时看不到的收益。

## 迁移

### 每批的统一步骤

1. `git mv` 真身目录 → 目标目录；删除对应 `facade.go`；从 `facades.txt` 删该行
2. 全仓 sed：`"github.com/kalandramo/bald/pkg/<x>"` → 新路径（只改 import 行；包名不变者代码零改动）。
   **范围必须含 `.tmpl`**——`cli/internal/codegen/testdata/*.tmpl` 是生成树的用户槽位模板，
   漏掉它们会让 e2e（`TestTree_AuthzClosedLoop` 等）在 `go mod tidy` 阶段失败。干跑时踩过这条。
3. `go build ./...` + `go test -short ./...`
4. `.arch.json` 层条目同步
5. `go test ./internal/archgate/ ./internal/docscheck/`
6. `bald gen app --adopt` 重派生 `_example`（批 5 才需要，因为模板 import 的是 appkit）
7. 提交（一个批一个提交，可独立 revert）

### 干跑（先证明流程可靠）

挑 `id`：它被 1 个包 import（就是自己的壳），2 个导出。完整走一遍「移动 → 删壳 → 改 import → 门禁 → 变异验活（把 import 改回 `id` 必须红）→ 回滚演练（`git revert` 干净还原）」。干跑通过再继续批 1。

### 消费者的同步迁移

`bald-admin/backend` 284 处 `pkg/` import 全改新路径（包名不变者只改 import），15 处 `appkit.*` 改 `app.*`。**与新版本发布同一个窗口**，不留过渡期。

## 关闭判据

1. `pkg/` 目录不存在（`TestPkgDirIsGone`）；
2. 全仓无 `"github.com/kalandramo/bald/pkg/` import（`TestNoPkgImports`，含 `_example` 与 `cli`）；
3. 无 `*/facade.go` 壳文件（`TestNoFacadeWrappers`）；
4. `TestPackagesFullyLayered` 绿——所有新路径都已归层，`internal/appkit` 与 `{std,backends}` 分层正确；
5. `go build ./...`、`go test -short ./...`、`task lint`、`task api-diff`（快照重生成）、`task acceptance`（33 腿/236 判据）、`task example-bald-vet`、`gen app --check` 全绿；
6. `task consumer-verify`（v0.79.0）+ `task consumer-runtime-verify` 六条全过；
7. CHANGELOG 的「迁移」段逐条给出旧路径 → 新路径的对照（含 `metrics` → `requestmetrics` 的包名变更提醒）；
8. 稳定性分级：`api` / `requestmetrics` 等新路径入档（`api` 沿原 `api` 的档位；`requestmetrics` 沿原 `requestmetrics` 的 Experimental）。

## 回滚

每批一个独立提交，`git revert <该批>` 即可回到上一状态（批内是纯路径移动，无逻辑改动，revert 不产生语义冲突）。

整批回滚：`git revert` 批 5…批 1。因为每批都可独立编译，revert 任意后缀集合都是有效状态。

已发布后的回滚代价：`v0.79.0` 之后消费者必须同步回退；因此**发布前**必须跑满关闭判据 1–7，且消费者迁移在同一个 PR 内完成，不跨窗口。