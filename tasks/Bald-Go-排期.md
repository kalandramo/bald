# Bald Go 架构优化排期（2026-12-07 起，Q1 12 周）

> 排期对象：`tasks/Bald-Go.md`（架构与开发者体验审查报告，`main` @ `f4fb4f2a`，2026-12-06）
> 排期方式：按报告的 §九 优先级表与 §十 90 天路线重排，落到「周 × 工作包 × 关闭判据 × 闸门」，并先与仓内既有账目去重。
> 产能基线：**1 名维护者 × 3 人日/周**（其余时间留给 issue、发布线与既有架构债）。总计 **28.5 人日 / 12 周**。
> 产能可换：见 §7，加减人只改并行度，不改顺序。

---

## 0. 一句话结论

报告 §九 的 14 条建议里，**2 条已完成**（DX-6 报错锚点、DX-1 生成树 `go.mod`）、**6 条已有账目或既有工具**可复用（DX-17 JSON 输出、`risk-review` §3 依赖论证、`check-cites`、`archgate` 变异手法、九层执法面、ADR-6/ADR-PKG 挂账）。真正要动的是 **三件事 + 一条主线**：

1. **采用门槛**（LICENSE、治理文件、README 第一屏）——0.5 人日就能解掉最大的法律与理解障碍，必须先做。
2. **文档单一事实源**（现状/历史分层 + 派生断言门禁）——报告说「文档失真」的根因，不是错字，是同一句话有三个副本。
3. **默认行为收紧**（重复段报错 + 显式 Override）——唯一会碰运行语义、且会破坏既有消费者的改动，要单独 ADR，并定下「一步到位、无逃生阀」（2026-12-06 决策）。
4. 主线：**公开门面收敛**（`assembly` → `app`），但它必须排在 2、3 之后，否则新门面会继承旧文档的混乱口径。

**明确不排**：继续加协议、加后端、加能力面（报告 §12 的判断，本排期照办——能力面这一季的配额是 0）。

---

## 1. 基线核对（排期前的实测，先把报告的数字改对）

| 项 | 报告口径 | 今日实测 | 处理 |
|---|---|---|---|
| 拉取结果 | — | `f0017d6f..f4fb4f2a`，新增 tag `v0.63.0`、`cli/v0.21.2` | 基线提交 = `f4fb4f2a` |
| 根模块包数 | 约 145 个包 | `go list ./...` = **157** | 引用报告时用 157 |
| `contract` 目录 | 37 | 37 ✓ | 一致 |
| 根 `go.mod` 依赖面 | 「大量直接依赖」 | 直接 **63** / 间接 **248**（共 311） | 基线数字用 63，不用形容词 |
| LICENSE | 未检测到 | 仓内确实无 `LICENSE*` | P0-1 立即可做 |
| `bald new` | 报告建议增加 | CLI 命令面为 `gen / compose / convention / ide / prd / release / mcp`，**无 new，也无顶层 check/plan/doctor** | README 第一屏 v1 只能写已存在路径 |
| 文档过期表述 | 「快速入门仍有」 | 仍在：`docs/guide/zh-CN/quickstart/README.md:74`、`用 bald CLI 起步新服务.md:253` | P0-6 逐条改 |
| 用户文档内部代号 | 「应移除」 | README 有 `S3 / L1 / L4 / L5` 共 5 处；introduction 有 `L1 / L3 / L5` 共 4 处 | 清扫量小，0.5 人日够 |
| 隐式 last-wins | 「当前允许」 | 已确证：`pkg/appkit/api/provider.go:143`、`api/decl.go:126`「按精确段路径末者胜—后声明覆盖先声明」 | P0-11 的改动面是真的 |
| 发布节奏 | — | v0.62.0（11-30）→ v0.63.0（12-05），近 30 天 581 次提交 | 采用**每周五发布窗口**（沿用现有习惯） |
| GitHub About「光头佬」 | 报告 §7.3 | 本地不可核验 | 列入手工确认项，不占人日 |

> 结论：报告的事实面**基本准确**，只有包数口径漂了（145 → 157）。排期不需要先做一轮「验真冲刺」。

---

## 2. 排期假设

- **A1 单维护者**：3 人日/周可排，其余时间不可调度（issue、发布、既有债）。若实际不足 3 人日/周，按 §7 等比后移，不压缩判据。
- **A2 语义改动一步到位**（2026-12-06 决策，替代原「两版 + 逃生阀」）：`v0.64.0` 直接让重复段报错，`app.Override` 是唯一覆盖通道，**不提供 `AllowLastWins()` 类逃生符号**。破坏面靠三件事承接：① CHANGELOG 单列迁移段 ② 报错文本给出可直接粘的 `Override` 片段 ③ 先全仓 codemod 把现有同段双 Provider 显式化，再改默认。
- **A3 文档改动不碰代码**：P0-4…P0-7 单独成 PR，报告 §十 也这么要求；好处是 `task check-cites` 红了能一次定位是拆分造成的。
- **A4 每周五一个发布窗口**：发版本身 0.5 人日，已计入 W6。
- **A5 春节**：2027-02-06 春节，**W10（02/08–02/14）整周不排**，作为缓冲吸收前 9 周溢出；W9 降为 1.5 人日，只留文档型任务。

---

## 3. 里程碑总览

| 里程碑 | 周 | 交什么 | 判据（全绿才过） |
|---|---|---|---|
| **M1 采用门槛清除** | W1–W2（12/07–12/20） | LICENSE（Apache-2.0，© kalandramo）、治理 4 件、README 第一屏 v1 | pkg.go.dev 显示 Apache-2.0；首次访问者 5 分钟能说出「Bald 是什么、怎么跑」 |
| **M2 文档单一事实源** | W3–W4（12/21–01/03） | 概念/参考/历史/决策 分层、派生清单扩两条断言（CLI 命令面 + 直接依赖）、内部代号清零 | 篡改 CLI 子命令或直接依赖任一处必红；不新建第二套发布单元/包清单；用户文档零批次号 |
| **M3 默认行为收紧 + 真实消费者验证** | W5–W6（01/04–01/17） | 重复段报错（一步到位，无逃生阀）、`app.Override`、仓外消费者 CI、`v0.64.0` | 双 Provider 同段必报错且列出两个 ID；仓内无 `AllowLastWins` 类符号；空目录 gen→build→run→SIGTERM 全绿 |
| **M4 公开门面 v1** | W7–W8（01/18–01/31） | `assembly` + `app` 两个稳定门面、quickstart 改走 `app.MustRun`、角色枚举 | quickstart 示例只 import `app`；旧 `pkg/appkit/api` 路径仍可用（类型别名，删除面 0） |
| **M5 诊断与兼容基线** | W9–W12（02/01–02/28） | 错误码 + `--json`、API diff 门禁、稳定性分级、依赖预算基线 | 每类启动失败有唯一码且文档可达；预算基线入仓并可逐版对比 |

时间轴（人日）：

```text
W1  ███ 3.0   开源合规 + README v1
W2  ███ 2.5   文档骨架 + current 拆分
W3  ██▌ 2.5   代号清扫 + 派生断言 + ADR
W4  ███ 3.0   仓外消费者 CI + 依赖基线
W5  ███ 2.0   重复段报错（实现，无逃生阀）
W6  ██▌ 2.5   报错收口 + README v2 + 发布 v0.64.0
W7  ███ 3.0   assembly 门面 + app 门面起步
W8  ███ 3.0   app 门面收口 + 生成器改线
W9  █▌  1.5   角色枚举 + 错误码起步（节前）
W10 ·   0     春节缓冲
W11 ███ 3.0   错误码收口 + API diff 门禁
W12 ██▌ 2.5   稳定性分级 + Q2 立项 + 复盘
```

---

## 4. 工作包（WBS）

> 「闸门」列是该工作包关闭时必须跑过的仓内命令（取自 `AGENTS.md` 硬门禁）；「判据」列是可机器验证或可复跑的关闭条件，不接受「改完了」这种陈述。

### 4.1 P0-1…P0-3：采用门槛（W1，3.0 人日）

| ID | 项 | 人日 | 交付物 | 闸门 | 关闭判据 |
|---|---|---:|---|---|---|
| **P0-1** | 补 LICENSE | 0.5 | `LICENSE`（Apache-2.0 全文）、README 徽章加 License | — | pkg.go.dev 检测到 Apache-2.0；`go.mod` 不动 |
| **P0-2** | 治理文件 4 件 | 1.5 | `CONTRIBUTING.md`、`SECURITY.md`、`CODE_OF_CONDUCT.md`、`SUPPORT.md`、`.github/ISSUE_TEMPLATE/`（bug/feature）、`.github/PULL_REQUEST_TEMPLATE.md` | `task ci-workflow-lint`（若动 workflows） | CONTRIBUTING 只写「本地环境 / 最小测试命令 / 改动面→检查映射 / 架构边界 / 怎么加 Provider / 怎么重派生」，**不搬架构史**；PR 模板含「新增直接依赖必须说明原因」一行（接 P0-10） |
| **P0-3** | README 第一屏 v1 | 1.0 | README 开头重写：定位一句、适用/不适用、5 分钟路径（用**已存在**的命令）、与 Gin/Kratos 的差别 | — | 首屏零 `L1–L5 / SEG9 / ReloadPolicy / Drift / biz.<path>`；`bald gen app` 路径照旧可跑；不做 `bald new` 承诺（留给 W6） |

定位语采用报告 §5.1 文案，只改一处：把「用一份 AppSpec 声明」改成与仓内实际名词一致的表述，避免 README 与 `docs/guide` 两套叫法。

### 4.2 P0-4…P0-8：文档单一事实源（W2–W3，5.0 人日）

| ID | 项 | 人日 | 交付物 | 闸门 | 关闭判据 |
|---|---|---:|---|---|---|
| **P0-4** | 目录骨架 | 1.0 | `docs/概念/`、`docs/参考/`、`docs/历史/{评审,迁移}/`、`docs/架构决策/`；迁移清单（每个现文件去向） | `go test ./internal/docscheck/` | 清单里每个现有文件都有「留 / 移 / 改 / 合并」四态之一；无孤儿链接 |
| **P0-5** | `current-architecture.md` 拆分 | 1.5 | 现状版重写（文件名不变，避免 8 处 `docscheck` 硬编码路径连带改）+ 分层前全文留档 `docs/历史/迁移/当前架构-分层前全文快照.md` + 索引修订记录迁 `docs/历史/迁移/架构索引修订记录.md` | `task check-cites`、`go test ./internal/docscheck/ -run TestCurrentArchitectureHasNoHistoryNarrative` | 改写后的正文不出「曾经 / 迁移前 / 上一轮 / SEG9-A1 / N-1 / R-8」；`check-cites --strict` 绿（历史账目走既有豁免清单） |
| **P0-6** | 代号与过时表述清扫 | 0.5 | 用户文档（README + `docs/guide/`）清掉 S/Q/I/N/R/AR/SEG/ADR 类内部编号，两处「各按自己的 tag 解析」改四发布单元口径；保留 L1–L5 与 Gate1/2/3（前者是对外等级、后者是真实报错前缀） | `go test ./internal/docscheck/ -run TestUserDocsHaveNoBatchIds` | 用户文档（README + `docs/guide/`）零内部批次号；两处「各按自己的 tag 解析」改成四发布单元口径 |
| **P0-7** | 派生断言扩面（不新建事实文件） | 1.0 | 复用 `scripts/list-modules.sh` + 文档 ` ```module-list ` 块 + 既有 `TestModuleListMatchesDerivation`；新增 `internal/docscheck` 两条断言：CLI 命令面清单（`gen/compose/convention/ide/prd/release/mcp`）、根模块直接依赖快照（63 条，接 P0-10） | `go test ./internal/docscheck/` | 删/加一个 CLI 子命令必红；直接依赖增删必红并指向 `dependency-budget.md`；**不出现第二份发布单元或包清单**（J2）；篡改一处必红的自证参照 `archgate` 的 `TestForbidMutationGuardIsNotVacuous` |
| **P0-8** | ADR 模板 + 首份 ADR | 1.0 | `docs/架构决策/ADR-0001-重复段默认报错.md`（含 last-wins 现状、破坏面、受影响调用点清单、一步到位的理由与回滚方式） | `go test ./internal/docscheck/` | ADR 含「背景 / 决定 / 备选 / 迁移 / 关闭判据 / 回滚」六段；明确写「不设逃生阀」及其代价；被 P0-11 的实现引用 |

### 4.3 P0-9…P0-13：真实消费者验证与默认收紧（W4–W6，7.5 人日）

| ID | 项 | 人日 | 交付物 | 闸门 | 关闭判据 |
|---|---|---:|---|---|---|
| **P0-9** | 仓外消费者 CI | 2.0 | workflow：临时目录 `go mod init` → `bald gen app` → `go mod tidy` → `go build` → `go run` → `curl /healthz` → `SIGTERM` 验优雅停机 | `task ci-workflow-lint` | 全程无 `go.work`、无 `replace`、不引用仓内相对路径；用**已发布 tag** 而非本地源码；日志留 curl 响应与停机退出码 |
| **P0-10** | 依赖体积基线 | 1.0 | `scripts/dep-budget.sh` + `docs/architecture/dependency-budget.md`：`go mod graph` 节点数、`go.sum` 行数、冷构建时间、最小二进制大小、govulncheck 可达漏洞数 | `task vuln` | 脚本可重复跑且输出稳定（同提交两次结果一致）；首份基线入仓并标注采集提交 |
| **P0-11** | 重复段默认报错 + 显式 Override（一步到位） | 3.5 | `api` 层冲突检测 + `app.Override`/`assembly.Replaces` + 诊断文案（两个 ProviderID + 可直接粘的 `Override` 片段）+ 全仓 codemod 清单；**无逃生阀** | `task lint`、`task race`、`task vuln`、`task example-bald-vet`、`task acceptance` | ① 同段双 Provider 启动必报错且文本含两个 ID 与修复片段；② `Override` 后启动成功；③ `_example/bald` 全部 `--check` 零差异；④ 仓内 grep 不到 `AllowLastWins`/`LastWins` 类符号；⑤ ADR-0001 回填实现提交号与受影响调用点清单 |
| **P0-12** | README v2 + 五天路径 | 0.5 | 第一屏换成仓外 CI 已证实的 5 分钟路径 | `go test ./internal/docscheck/` | 路径与 CI 脚本**逐字对应**；「30 秒」字样移除（接 J8 契约不超承诺） |
| **P0-13** | 发布 `v0.64.0` | 0.5 | CHANGELOG（含破坏面与迁移段）、tag | 全门禁 + `bald gen verify` | 破坏性条目单列「迁移」小节；消费者示例 require 归位 |

### 4.4 P1-1…P1-4：公开门面（W7–W9，6.5 人日）

| ID | 项 | 人日 | 交付物 | 闸门 | 关闭判据 |
|---|---|---:|---|---|---|
| **P1-1** | `assembly` 门面 | 2.0 | 新包 `assembly`：`Provider / Plan / Node / Products / Segment / ReloadPolicy / Cleanup` 类型别名转发 | `task lint`、`.arch.json` 层图 + `go test ./internal/archgate/` | 别名零实现搬家；层图新增条目后 `TestAllForbidRulesFireOnMutation` 仍逐条报红；无反向依赖 |
| **P1-2** | `app` 门面 | 3.0 | 新包 `app`：`Run / MustRun / Option / Domain / ConfigFile / HTTP / GRPC / Health / Standard` | 同上 + `task example-bald-vet` | 普通 quickstart 只 import `app`；`pkg/appkit/api` 旧路径**仍可用**（删除面 0）；`app` 内不出现 `mech`/`backends` 名词 |
| **P1-3** | 生成器改线与 quickstart 迁移 | 1.0 | `cli/internal/codegen` 模板发射 `app` 词汇；`_example/bald` 重派生；quickstart 改线 | `task example-bald-vet`、`task acceptance` | 生成树 `--check` 零差异；quickstart 命令与 README 一致 |
| **P1-4** | 生成角色枚举 | 0.5 | `type Role string` + 常量 + CLI 参数校验 | `task lint` | 未知角色在 CLI 层报 `unknown role "workre"; available roles: api, worker`，不再退化成空装配失败 |

### 4.5 P1-5…P1-9：诊断、兼容与收口（W9–W12，6.5 人日）

| ID | 项 | 人日 | 交付物 | 闸门 | 关闭判据 |
|---|---|---:|---|---|---|
| **P1-5** | 统一错误码 + `--json` | 2.5 | `BALD-Exxx` 注册表（码 → 消息模板 → 文档链接 → 修复建议）、启动错误同源、`doctor/check/plan --json` 的 JSON Schema | `task lint`、`go test ./internal/docscheck/` | 每类启动失败唯一码；码表每条链接可达（`check-cites` 覆盖）；JSON 输出过 Schema 校验。**接既有 DX-17，不新开第二条错误通道** |
| **P1-6** | API diff 门禁草案 | 1.5 | `scripts/api-diff.sh` + 首份 `api`/`assembly` 符号快照 | `task lint` | 删符号/改签名/改接口方法三类必报；快照入仓可逐版对比；先只对 `app`/`assembly` 生效，`transport` 等稳定包下一季扩 |
| **P1-7** | 稳定性分级 | 1.0 | Stable / Experimental / Internal 三档清单 + 弃用与配置字段删除流程 | `go test ./internal/docscheck/` | `Reconcile`、MCP、动态挂载明确标 Experimental；`archgate` 规则与批次代号标 Internal；清单进 `docs/参考/` |
| **P1-8** | Q2 立项文档 | 1.0 | 三份 ADR 草案：段路径类型化、Reconcile 五策略与 Replace 原子切换、App-scoped Runtime | — | 每份含「影响面 / 关闭判据 / 需要先改哪些门禁」；不做实现 |
| **P1-9** | 季度复盘 + 账目回填 | 0.5 | `open-items.md` 新增本轮开放项（含状态与关闭判据）、本文件回填提交号 | `go test ./internal/docscheck/`（`TestOpenItemsClosedVocabulary`） | 状态只用闭集四值；关闭项从表**移除**而非改「已修」 |

---

## 5. 与既有账目去重（别把做过的事再排一遍）

| 报告建议 | 仓内现状 | 本排期处理 |
|---|---|---|
| §5.4 `--json` 诊断 | `developer-experience-review.md` 已登记 **DX-17**（P2，未做） | 合并进 P1-5，同时把 DX-17 标为「并入」 |
| §5.4 报错挂文档锚点 | **DX-6 已完成**（2026-11-27 快赢批） | 不排；P1-5 只补「码 → 锚点」一对一 |
| §7.2 生成树缺 `go.mod` | **DX-1 已完成** | 不排；P0-9 顺带验证这条在仓外仍成立 |
| §3.8 依赖面治理 | `risk-review.md` §3 已有多轮论证；ADR-6/ADR-PKG 已挂账 | 只做 **测量**（P0-10），不承诺拆分；ADR-6/`pkg/` 改名**不动** |
| §6.5 行号引用易漂移 | `check-cites --strict` 已存在，历史账目显式豁免 | P0-5 沿用该工具，不重造 |
| §3.6 Reconcile 五策略 | `risk-review.md` §4 有并发/生命周期结论，无事务语义 | Q2 实现；Q1 只出 ADR（P1-8） |
| §3.2 内部九层 vs 公开四层 | `.arch.json` 九层是 SEG9-A1 刚定的执法面 | 只动**文档口径**；层图仅因新包扩条目，不改层级划分 |
| §8 变异测试 / 门禁 | `archgate` 已有 `TestForbidMutationGuardIsNotVacuous` | P0-7、P1-1 直接复用这套手法 |

**判据映射**（动手前对照 `docs/devel/zh-CN/设计判据.md`）：

- P0-11 站 **J5（显式声明不推断）**：last-wins 是隐式推断，报错才对；但仍要给「显式覆盖」出口，不能只破不立。
- P0-7 站 **J2（重复税抽单一闸门）**：不新建 `facts.yml`——发布单元与包清单的唯一派生源已是 `scripts/list-modules.sh` + 文档 ` ```module-list ` 块，再建一份就是重复税；只把「CLI 命令面」与「直接依赖」两条缺口挂到同一派生出口。
- P0-12 站 **J8（契约不超承诺）**：「30 秒」是超承诺，「5 分钟」是可验证承诺。
- P1-5 站 **J4（身份不完整 fail-closed）**：错误码缺失即门禁红。
- P2 候选里 **App-scoped Runtime** 站 **J1（零调用不是删除依据）**：Effect 账本保留，只降级为第三方兜底。

---

## 6. Q2 候补（03/01 起，**不承诺**，按 Q1 结果排序）

| 序 | 项 | 人日 | 前置 | 说明 |
|---:|---|---:|---|---|
| 1 | 段路径类型化（`assembly.SegmentServerHTTP`、`BizSegment("greet")`） | 3–6 | P1-1 | 由 bconf 描述符生成常量；字符串仍用于序列化与 doctor 展示 |
| 2 | 任务型命令面：`bald new` / `add domain` / `check` / `plan` / `doctor` | 5–8 | P0-9、P1-5 | `bald new` 优先（README 5 分钟路径的真正降本点） |
| 3 | Reconcile 五策略 + `Replace` 原子切换 + 8 条故障测试 | 8–12 | P1-8 ADR | 最大一块；候选构建→健康检查→原子切引用→停旧→更新基线 |
| 4 | 适配器根包门面（`kafka.Provider()`、`nacos.Provider()`） | 3–6 | P1-1 | **已裁决：不做**（[ADR-0005](../docs/架构决策/ADR-0005-根适配器包不做Provider门面.md)，2026-12-08）：根包转发必成 import cycle（`contract` 用根包构造器，方向不可逆）；根包自实现需把 `spi` 层依赖面从「只依赖叶子包」放宽、四族根包依赖面 7→24 模块，代价远超收益。发现性改由生成树 `assemble.gen.go` 逐条 import + `docs/参考/公开门面.md` 的「可用适配器清单」承担（双向判据：`docscheck.TestAdapterCatalog*`） |
| 5 | App-scoped Runtime（`Logger/Codecs/Auditor/Metrics`） | 10–20 | P1-1、P2-2 | 建议分期：先容器 + 日志/编码注入，再动 Effect 账本 |
| 6 | 根模块是否拆 6–10 发布单元 | 决策项 | P0-10 基线 | **已裁决：不拆**（`docs/architecture/dependency-budget.md` §5，2026-12-08 实测）：编译面只有 otel 一家真拉入（属 `app.Standard()` 自带）、nacos 独占 45 模块但最小消费者里完全不出现、sarama/aws-sdk 仅 `/go.mod` 哈希；三条触发线（go.sum>400 / 直接依赖>80 / 重型被真编译）越过才复核 |
| 7 | `transport/broker/cache/registry` API diff 扩面 | 2–3 | P1-6 | 门禁扩到稳定包，先补快照再开判红 |

顺序理由：1→2 是「用户看不见但每天都踩」的成本；3 是唯一会碰运行时正确性的，必须有 ADR 铺路；5 最大、且最容易在中途被 issue 打断，所以放最后并允许跨季。

---

## 7. 产能换算与并行方案

| 配置 | 周产能 | Q1 覆盖 | 排法 |
|---|---:|---|---|
| 1 人（本排期） | 3 人日 | P0 全 + P1 全，Q2 全候补 | 严格串行；W10 春节缓冲 |
| 2 人（+1 全时） | 6 人日 | 上述 + Q2 候补 1/2/4 | **A 线**文档与门禁（P0-4…P0-10），**B 线**语义与门面（P0-11、P1-1/2）；`docscheck` 与 `.arch.json` 归 A 线，避免同文件冲突 |
| 3 人 | 9 人日 | 上述 + Q2 候补 3 起步 | 增设 C 线专做仓外 CI 与错误码；发布窗口改为双周，减少 tag 噪声 |

并行硬约束（无论几人）：

- `.arch.json` 与 `internal/archgate` **单写者**，同一时刻只有一条线改。
- `_example/bald` 生成树**单写者**，改生成器的人负责重派生，别人不改。
- `docs/architecture/current.md` 与 `internal/docscheck` 的派生断言 **单写者**（P0-7 之后它们是唯一校验源）。
- 每个工作包一个 PR，PR 描述必须贴出「闸门输出」而非「已通过」。

---

## 8. 风险与对策

| ID | 风险 | 触发信号 | 对策 | 影响排期 |
|---|---|---|---|---|
| R1 | 重复段报错打破既有消费者（已定一步到位，无逃生阀） | `_example` 或仓外 CI 出现 >10 处调用点需改 | ① 先全仓 codemod 逐条显式化，再改默认 ② 报错文本给可直接粘的 `Override` 片段 ③ CHANGELOG 迁移段 + 「受影响调用点」清单 ④ 发布前冻结新增 Provider 合并窗口一天 | 不延期；若溢出从 Q2 候补扣等量人日 |
| R2 | 文档拆分让 `check-cites` 大面积红 | `--strict` 红点 >20 | 按目录分批搬（先 历史，再 概念）；豁免清单显式打印，不用通配掩盖 | W2 +0.5 |
| R3 | facts 门禁与既有 `TestReadmeHasNoProseCitesSnapshot` 规则打架 | 两条测试对同一段给出相反要求 | 先读现有断言再设计 facts 字段；冲突时改 facts 粒度，不改既有判据 | W3 +1 |
| R4 | 春节前后产能塌方 | W9 未完成 P1-4 + P1-5 起步 | W10 已空；溢出顺延到 W11，发布窗口让位 | 吸收 |
| R5 | 新包触碰九层门禁 | `archgate` 报反向依赖 | `app`/`assembly` 落 compose 层；先改 `.arch.json` 再写代码，`mutation` 自证 | W7 +0.5 |
| R6 | 仓外 CI 绑死发布节奏 | 每次 tag 才跑，反馈太慢 | 用 `@latest` + 每夜跑；发布前手动触发一次 | — |
| R7 | 单人 bus factor | 判据只在脑子里 | 每包必写 ADR 或判据段；CHANGELOG 显式写破坏面 | 常态成本已计入 |
| R8 | 依赖基线显示「无法达标」 | 冷构建退化 >15% | 只测量不承诺；拆模块是 Q2 决策项，不在 Q1 被动摇 | — |

**排期变更触发条件**（满足即改本文件，不口头调）：

1. P0-9 仓外 CI 首跑失败且根因在生成器 → 暂停 P1，W6 发布顺延，先修消费者路径。
2. P0-11 破坏面 >10 处 → 仍一步到位，但拆成「codemod 显式化」与「改默认」两个 PR，后一个必须等前一个合并。
3. 任一工作包实际耗时 > 估算 1.5 倍 → 从 Q2 候补移出等量项，不压缩关闭判据。

---

## 9. 本周（W1）就能开工的三件事

1. **今天**：`LICENSE` 放 Apache-2.0 全文，版权主体 `kalandramo`（0.5 人日里最大收益的一步，报告 §7.1 判定为最高优先级）。
2. **周三前**：README 第一屏草稿（只写 `gen app` 现路径），把 `L1–L5 / SEG9 / biz.<path>` 全赶出首屏。
3. **周五前**：`CONTRIBUTING.md` 骨架 + PR 模板（先把「新增直接依赖必须说明」写进去，P0-10 会用到）。

---

## 10. 这份排期怎么算「做对了」

- 90 天后：外部用户从空目录到 `/healthz` 200 不需要读 `docs/devel/`；README 首屏没有一个维护者代号。
- 文档只有一个事实源：改发布单元数量要改 1 处，改文档叙述不用改 5 处。
- 语义只有一条路：同段双 Provider 不可能静默生效，覆盖必须显式。
- 架构债不再靠读 6 份 3552 行文档回答——`open-items.md` 一行一条，状态是闭集。

总预算 **28.5 人日**（P0 15.5 + P1 13.0），其中 **8.0 人日**（P0-1…P0-8）用于「让别人敢用」，这是本轮性价比最高的部分。

> 变更记录：2026-12-06 按业主决策改四处——LICENSE 定为 Apache-2.0（© kalandramo）；P0-7 由「新建 facts.yml」改为「扩既有派生断言」（−0.5 人日）；P0-11 取消逃生阀、一步到位（−0.5 人日）；新目录一律中文（`概念/参考/历史/架构决策`），`docs/architecture/` 保持英文并单列理由（见 `docs/文档迁移清单.md` §一）。总计 29.5 → 28.5。
>
> 执行记录：2026-12-06 分支 `dev/arch-q1`。P0-1（LICENSE）、P0-2（治理 6 件）、P0-3（README 首屏 v1）、P0-4（中文骨架 + 6 份历史账目迁移 + 迁移清单）、P0-5（现状视图重写 + 分层前全文留档 + 索引修订记录迁出 + 机器判据）、P0-6（用户文档编号清扫 + 四单元口径 + 机器判据）、P0-7（CLI 命令面 + 直接依赖两份清单与派生断言）、P0-8（ADR 模板 + ADR-0001 + 六段判据）已完成并过门禁；W2 收口，M2 达成。附带登记既有失败 `BUF-CRUD-BUILD`（基线即红，与本轮无关）。P0-9（仓外消费者端到端：`scripts/consumer-smoke.sh` + CI 双作业）已完成——**该工作包当场暴露并修掉一个发布阻断缺陷**：扁平化前的独立模块（`bald/pkg`、`bald/health`…）仍在 Go 代理上提供 `pkg/...` 前缀，生成树 go.mod 若不显式锚定根模块，`go mod tidy` 就在 `pkg/audit` 上撞 ambiguous import；README 的 5 分钟路径实测是断的。修法三件：seedGoMod 写 require 锚点、新增 anchorGoMod 覆盖「`go mod init` 先行」的 README 顺序、defaultLibVersion 与 CHANGELOG 对账。P0-10（依赖面基线：`scripts/dep-budget.sh` 稳定段 + `docs/architecture/dependency-budget.md` + `TestDependencyBudgetMatchesSnapshot`）已完成——二进物体积一项按「只在真实消费者上才有意义」移到 `consumer-smoke.sh` 输出 `svc-binary-bytes`，避免同一件事量两遍；冷构建耗时列为 advisory，不进快照也不判红。P0-11（重复段默认报错 + `api.OverrideSegment`，一步到位、无逃生阀）已完成——**仓内实测命中 2 处刻意的接管**（`_example` 的 `logger` 与 `-tags grpcgw` 的 `server.http`），两者在旧语义下与「手误写两遍」日志同形，正是本改动要终结的形态。验收 33 腿 / 232 条判据全绿，`_example` 生成树 `--check` 零差异，仓内零 `AllowLastWins` 残留。P0-12（README 第一屏与 `consumer-smoke.sh` 逐字对应 + `TestReadmeFirstRunMatchesConsumerSmoke`）已完成；顺带修掉 README 里 `go get bald@v0.57.0` 这条过时版本与「一条 require 即可」的含糊说法。P0-13 已完成并发布：`dev/arch-q1` 快进合入 `main`（16 个提交），发布 **`bald v0.64.0`**（tag → `adb69609`，minor）与 **`cli v0.22.0`**（tag → `a7acaa33`）；CHANGELOG 已由生成器写入，破坏性变更带「迁移」小节。发布窗口里 `TestDefaultLibVersionMatchesChangelog` 按设计判红（生成树锚点还停在 v0.63.0），跟进后再放行——这正是它存在的场景。发布后实测两条消费者链路（仓内源码 CLI 与 `go install @v0.22.0`）都从空目录跑到 `/healthz` 200。
>
> **M1–M3 全部收口**（P0-1…P0-13）。P0-9 当场揭出的发布阻断缺陷（生成树 go.mod 未锚根模块 → 外部消费者 `go mod tidy` 必失败）已随 v0.64.0/v0.22.0 修复并对外验证。
>
> 收口后追加两笔（非排期内，由门禁自己揪出来）：
>
> - `SHUTDOWN-STOPPED-LOG`：收尾的 `appkit stopped` 落在恢复后的 nop logger 上，配置后端看不到。logger 恢复从停机阶段 5 改到 Run 退出的最后一刻执行（`App.closeLogger`），并补 `TestShutdown_StoppedLogReachesConfiguredBackend`（变异验活：把恢复放回账本即红）。
> - `BUF-CRUD-BUILD`：buf 缓存目录在本机不可解析时退回 cwd，被模块根 `.` 吞成「同一 proto 被编译两次」，protoc 报 `field number used more than once`。判据改为把 `BUF_CACHE_DIR` 钉到模块目录之外。
>
> 两项均已从 `open-items.md` 关闭（按维护纪律移除行，不留在表里改状态）。剩余为 P1 批（W7–W12：公开门面 `app`/`assembly`、诊断 JSON、API diff 门禁等）。
>
> **P1 执行记录（2026-12-06）**
>
> - P1-1 / P1-2（公开门面）✅ `ad381c89`：`assembly`（api 层，纯别名 + 一行转发）与 `app`（compose 层）；
>   导出面以 `docs/参考/公开门面.md` 的围栏表为单一真相，靠反射别名判据 + 表面判据守；旧路径删除面 0。
>   随 `v0.65.0` 发布（导出面 +30）。
> - P1-3（生成器改线）✅ `08630e69`：生成树 `[]app.Option` + `app.Standard/ConfigFile/…`，主入口 `app.MustRun`；
>   `_example` 重派生零差异；`TestGenAppUsesFacadeVocabulary` 守词汇归属。随 `v0.66.0`（root，文档面）与
>   `cli v0.23.0` 发布。
> - P1-4（角色枚举）✅ `8b9ced74`：多角色树生成 `roles.gen.go`（`type Role` + 常量 + `ParseRole`，
>   未知角色报可用清单）；`_example` 的 `TestParseRole_ListsAvailableRoles` 在真实生成物上验运行时行为。
>   随 `cli v0.23.0` 发布。
> - P1-7（稳定性分级）✅：`docs/参考/稳定性分级.md` 三档 + 弃用流程，`TestStabilityTiers` 核对条目
>   真实存在与档位样本（变异验活：写一个不存在的 `transport/mcpp` 即红）。
> - P1-9（账目回填）✅：`open-items.md` 新增 P1-5 / P1-6 两条（待修 + 关闭判据），本节回填提交号。
> - P1-6（API diff 门禁）✅：`scripts/api-diff.sh`（`task api-diff`）+ `docs/参考/门面 API 快照.txt`。
>   快照由 `go/ast` + `go/printer` 渲染签名（不用 `go doc -all`：它要加载整模块，本机实测 300s 未返回）。
>   三类破坏都显形：删符号、改签名、改接口方法/别名目标（验活：给 `WithRole` 加一个参数，两侧各点名一行）。
> - 外部评审后修正（2026-12-06）：README 从 181 行压到 138 行（后半段 94 → 40 行），
>   细节按主题拆到 `docs/architecture/testing-and-ci.md`、`docs/guide/zh-CN/{熔断与中间件,服务发现,排错}.md`、
>   `docs/历史/迁移/后端精简清单.md`；新增 `docs/概念/装配模型.md` 让概念层闭环；
>   quickstart 拆出生成物树 / 配置契约 / CLI 运行时三篇；`assembly` 补 `SegmentPath`/`ProviderID`
>   语义别名与四个段常量（不破坏 `OverrideSegment` 签名）。GitHub About 的描述需在仓库设置里改
>   （无 API 凭据），文案见提交说明。
> - P1-5（错误码 + `--json`）✅ 主体：`errcode` 注册表（`BALD-E<域><nn>`，E1xx 启动 / E2xx 契约配置 / E3xx 生成工具），
>   挂在 8 处 fail-fast（配置装载、未知键、L3、同段多声明、覆盖用法、Provider 构建、装配兜底、空装配）；
>   最终文案带 `see:` 与 `fix:`（`failureText` 可判）。`gen app --check --json` 输出
>   `{clean,findings[{code,kind,path}]}`，stdout 纯 JSON（顺带修掉 `using appspec.json…` 污染 stdout），
>   Schema 用严格解码 + kind 闭集自校验（不引 JSON Schema 依赖）。
> - `doctor --json` 未做，登记为 `DX-17-DOCTOR-JSON`（DX-17 的下半条）——不在本批假称完成。
 - P1-5 收口：`doctor --json` ✅ `7928e545`（`DX-17-DOCTOR-JSON` 已从 `open-items.md` 移除）——输出契约落在
   `docs/参考/错误码.md` 的 `doctor-json` 围栏：段四态 / 诊断 level 与 code / 缓存四态四个闭集，
   `TestDoctorJSONSchema` 严格解码 + 常量 AST 双向对账 + 诊断 code 按生产点字面量扫描（不自证）；
   文本与 JSON 形态共用同一份计划与段分组（`classifySegments` 单一数据源），缓存四态
   （`unchanged` / `changed` 等）给 CI 直接可判的 `jq` 判据（guide §3.2/§5 同步）。
 - P1-8（Q2 立项三份 ADR 草案）✅ `d6ca0a5e`（2026-12-07）：`docs/架构决策/ADR-0002`（段路径类型化：bconf 描述符生成常量 +
   `BizSegment` 构造器，消费侧收紧、序列化边界保持 string）、`ADR-0003`（五策略按现有三档对齐落位，
   Replace 作为 ReloadReconcile 显式子策略，五步固定为引擎实现，并发约束逐条裁决）、`ADR-0004`
   （App-scoped Runtime：容器 + 日志/编码注入一期、Effect 账本降级二期，兼容壳不拆）。每份含
   影响面 / 关闭判据 / 需要先改哪些门禁（api-diff 快照先补、archgate 验活、错误码围栏、稳定性分级）；
   均不做实现。`docs/架构决策/README.md` 现存表同步。Q1 排期至此全部收口（P0-1…P0-13 + P1-1…P1-9）。

> **季度复盘（W12，2026-12-07 @ `55210803` 后 HEAD 实测）**
>
> §10 四条判据逐条验收，全部成立：
>
> 1. **空目录到 `/healthz` 200 不需要读 `docs/devel/`**：`scripts/consumer-smoke.sh` 本机实跑全通过
>    （生成树锚 `v0.65.0`；`svc-binary-bytes` 43,710,930；`/healthz` 200；SIGTERM 后 rc=0 且停机会话
>    判据通过）。CI `consumer` 作业常态守卫 README 逐字路径（`TestReadmeFirstRunMatchesConsumerSmoke`）。
>    README 首屏零维护者代号；L1–L5 为 P0-6 明确保留的**对外等级**，内部批次号由
>    `TestUserDocsHaveNoBatchIds` 判红——本日 docscheck 绿。
> 2. **文档只有一个事实源**：`TestModuleListMatchesDerivation`、CLI 命令面与直接依赖两条派生断言、
>    `TestCurrentArchitectureHasNoHistoryNarrative` 全绿（docscheck @ HEAD 实跑）；篡改任一处必红的
>    性质由派生断言与 `archgate` 变异验活承担，不新增第二套清单（J2）。
> 3. **语义只有一条路**：同段双声明报错判据（`TestSegmentConflict*` / `TestAssemble_HTTPFaceProviderTakeover`）
>    本日实跑绿；仓内 `grep AllowLastWins` 为空；覆盖唯一通道 `OverrideSegment` + Reason（ADR-0001）。
> 4. **架构债闭集账目**：`open-items.md` 仅 4 条（ADR-6 / ADR-PKG / NACOS-SNAPSHOT 挂账、
>    CHECK-ARCH-SYNC 待同步），状态闭集由 `TestOpenItemsClosedVocabulary` 守；关闭项按纪律**移除**
>    而非改「已修」——本季 `P1-5` / `P1-6` / `DX-17-DOCTOR-JSON` 三条均按此收口。
>
> 发布线账目：`v0.64.0`（默认收紧）→ `v0.65.0`（公开门面）→ `v0.66.0`（生成器改线）→ `v0.67.0`
> （错误码注册表），`cli v0.22.0 → v0.24.0`；四个 minor 均带 CHANGELOG 迁移段，破坏面实测可迁。
> 执行过程中被门禁自己揪出的非排期缺陷（`SHUTDOWN-STOPPED-LOG`、`BUF-CRUD-BUILD`、生成树
> go.mod 未锚根模块）均已当场修复并验证——门禁存在的意义即在此。
>
> Q2 入口：三份 ADR 草案已立（ADR-0002/0003/0004，含影响面 / 关闭判据 / 门禁前置）；候补顺序
> 不变（§6：1→2 每天都踩的成本，3 语义正确性、必须 ADR 铺路，5 最大且允许跨季）；实现启动前
> 先按各 ADR「需要先改哪些门禁」补快照与验活。
>
> **Q2 提前开工记录（候补 1：段路径类型化，2026-12-07）**
>
> ADR-0002 已实现（`6726dc7e`）：`api.SegmentPath` 新命名类型 + 生成常量
> `zsegment.gen.go`（proto 描述符对账测试，删字段即红）+ `assembly.BizSegment`（自动补前缀）；
> 签名换型与引擎 map 键换型全量落地，序列化边界保持 string。门禁：lint 0 issues、
> acceptance 33 腿/235 判据全绿、`_example` `--check` 零差异、race 净、api-diff 快照已重生成、
> docscheck 绿。仓外影响面：string 变量传 `OverrideSegment`/`Segments()` 的代码升级后编译
> 失败（报错即迁移指引）；CHANGELOG 迁移段随下个 minor tag 发布。
>
> **候补 2 首刀（`bald new`，2026-12-07，`74f8f33e`）**：一步起项目落地——module 位置参数、
> 目录派生 + 空目录守卫、预设声明替换（7 预设）、整树生成同 gen app 流水线、下一步从生成物
> 派生运行入口。门禁：CLI 命令面围栏 +new、MCP 边界 mustBeExcluded +new、README/指南各加
> 一句加速入口；判据 TestScaffoldNewApp 闭环 + 四拒绝面；端到端实跑 new → tidy → build →
> `/healthz` 200。候补 2 剩余面（顶层 `check`/`plan`/`doctor`）未动，待业主排期。
>
> **候补 2 第二刀（`bald add domain`，2026-12-07，`1eee399d`）**：一步加域落地——
> 声明追加（roles 并集同步补位）→ proto 服务骨架（同 gen proto 模板）→ gen domain
> --adopt 重派生 → gen app --adopt 刷 app 侧清单（它记录 spec 文件哈希，不刷新则
> gen app --check 永远 dirty）→ 双 --check 收尾自验。守卫：连字符域名拒收（gen
> domain 的 convert 产物以域名作 Go 标识符产非法 Go——既有形状问题，待修项）、
> 漂移树拒绝（指路 gen app --adopt）、多角色 --role 必答；--no-bind 透传是既有
> gen domain 逃生口，不另造口径。门禁：命令面围栏 +add/add domain、MCP 边界、
> TestAddDomain 闭环 + 拒绝面；端到端实跑 new → add domain → tidy → build →
> `/healthz` 200（--no-bind；本机 buf.build 不可达，完整绑定路径由 gen domain
> 既有报错给修法，CI/用户机可用）。待办：连字符域名的标识符派生修复随候补 2
> 后续刀处理。
>
> **候补 2 第三刀（顶层 `check` / `plan` / `doctor`，2026-12-07，`fd8e6494`）**：
> `check` 是 `gen verify` 的顶层入口别名（零逻辑复制：直接复用 verifyOptions，
> flag 集合与只读注解同源）；`plan` / `doctor` 转发到树自己的二进制（计划与诊断
> 要读 Go 声明值、走 appkit 装配，静态分析给不出来，CLI 不另造算法）。多角色树
> 不猜目标——列候选要求 `--cmd` 指名（猜错角色 = 整份诊断信息量归零）。
> `runShellCommand` 拆出可注入的 `shellRunner`，判据用假 runner 观察真实命令行，
> 不依赖网络与编译。不进 MCP：前两条编译并运行用户代码，check 与已暴露的
> gen verify 同物。门禁：命令面围栏 +3、MCP 边界表态 +3、指南 §2/§4.3/§5.1、
> AGENTS 自证行、`bald new` 的 next 指引；端到端实跑 `check`（clean/漂移两态）、
> `plan`、`doctor` 三命令。**候补 2 主体到此完成。**
>
> **连字符域名的标识符派生（2026-12-08，`186e8f41`）**：`goName` 升级真驼峰
> （my-thing → MyThing）、`goPkgSeg` 下划线化（my-thing → my_thing），
> add domain 去掉拒收、测试改正向闭环。待修项关闭。
>
> **候补 3 首刀（Reconcile 五策略与 `Replace` 原子切换，2026-12-08，`a7283bf1`）**：
> `ReloadReject` 新档位 + `Strategy` 闭集（inPlace/replace）+ `Node.Strategy`；
> `HealthChecker` 可选接口；`ReconcileCtx.Replace` 五步（候选 Start → 健康检查 →
> 归属表单点换引用 → `unmountComponentHead` 停旧 → 基线落账），1–3 步失败旧实例
> 继续服务；Reject 走 `DriftRejected` 显式行不冒充 missing。判据 8 条（成功换芯 /
> 构建失败 / 健康失败 / 候选 panic / 停旧失败 / 停机互斥 / Reject 行 / 混轴）。
> 门禁：pkg/appkit 全量+race、lint、docscheck、acceptance 33 腿 236 判据、
> example --check 零差异；稳定性分级新面入 Experimental。未做如实登记在 ADR：
> 健康检查超时原语、切引用并发读者压测、连续变更合并/Reject 折叠专项（属
> `hotReloadGate` 既有语义）、错误码围栏（沿既有 `normalizeNode` 报错同形）。
>
> **候补 3 收口（本批补完四条未做项，2026-12-08，`2c8b2282`）**：
> ① 健康检查超时原语——`HealthCheckTimeouter` 可选接口 + `defaultHealthCheckTimeout`
> 5s 兜底，`reconReplace` 用独立预算调健康检查，判据两条（声明预算生效 / 缺省走引擎常量）；
> ② 并发读者压测——`reconcile.mu` 升 `RWMutex`、读点改 `RLock`，`-race` 下读者永不见
> nil/半更新态；③ 连续变更折叠 + Reject 折叠——闸门未开推多朵只留最新、开门补跑一次；
> Reject 每轮重新拒绝且不阻塞同轮其他节点、不产重启诉求；④ 错误码围栏——新码
> `BALD-E205`（策略混轴），两处混轴报错挂码，错误码文档围栏表同步对账绿。
> 门禁：pkg/appkit 全量+race、lint 0 issues、docscheck、acceptance 33 腿 236 判据、
> example --check 全绿。

> **候补 6 / 7 收口 + 候补 4 挂账（2026-12-08，`c37ff557`）**：
>
> - **候补 7（API diff 扩面）✅**：快照扩到 `transport`（稳定档）。扩面口径写死在
>   判据里——`TestSnapshotScopeIsStableTier` 要求快照包必在 Stable 档，变异验活
>   （塞 `metrics` 即红）。实测 transport 只贡献 2 行，快照 39→43 行。
> - **候补 6（发布单元拆分）✅ 裁决：不拆**：数据见 `dependency-budget.md` §5
>   （基线 13 模块 / nacos 独占 45 但消费者侧零出现 / sarama+aws 仅 `/go.mod` 哈希 /
>   真编译只有 otel）。三条可机器化触发线（go.sum>400、require-direct>80、
>   重型包真进 zip 哈希）越过才复核。
> - **候补 4（适配器根包门面）挂账**：探针实测「根包转发回 `contract`」是 import
>   cycle（`contract` 的 legacy `Provider` 消费根包类型，`import cycle not allowed`）。
>   入 `open-items.md` 的 `ADAPTER-ROOT-FACADE`，关闭前需先裁决「根适配器包能否
>   依赖 appkit/bconf」——那是依赖预算级的决定，不由实现顺手定。
>
> **候补 5 一期第 1 步前半（`encoding` 注册表实例化，e333a588）**：`Registry` 实例 + 
> `NewRegistry` / `DefaultRegistry`；包级三函数改为默认表的纯转发（删除面 0）。
> 判据：实例表相隔离且不写全局 / 大小写折叠与 panic 文案与包级同源；`-race` 绿。
> 核实：`App` 暂无 metrics 槽，`api.Runtime.Metrics()` 需先有 App 作用域记录器——
> 一期里唯一会引入新状态的一件，已写进 ADR-0004 实现记录。

> **候补 5 一期第 3 步（容器 + Runtime 四件读取口，d7cb07a5）**：`api.RuntimeDeps` + `Runtime`
> 扩 `Logger`/`Codecs`/`Auditor`/`Metrics`；`WithCodecs` 指定实例表；`loggerSlot.current`
> 用 RWMutex（接口值混存 atomic.Value 会 panic，实测）；`App.Metrics` 构造期创建。
> 判据四条 + `TestRuntimeSurfacePinned`（方法集只能显式改）；`-race` 两 App 并发读换干净。
> api 导入白名单扩 `log`/`encoding`/`pkg/metrics`（容器必须有地方写这三个类型）。
> 稳定性分级新增面入 Experimental。一期剩余：框架内部读侧迁移（步 2）、查表优先作用域。

> **候补 5 一期第 2 步（框架日志读侧跟随 App，a8e33a75）**：`log.WithLoggerSource/FromContext`
> 在 ctx 挂**来源**（不是实例，换芯后旧 ctx 自动读新后端）；包级四函数解析序改为
> ctx 来源 → 全局表，**框架调用点零改动**；`Run` 生命周期 ctx 挂来源，停机新增
> `lifecycleCtx()`（`Background()` 不带来源——多 App 时停机日志会记到别人家）。
> 判据 5 条，其中 `TestLifecycleCtx_CarriesSource` 做过变异验活（换回 Background 即红）；
> Run 级判据断言「不漏进被改写的全局表」。一期剩余：查表优先作用域（codecs 读取侧）。

> **候补 5 一期收口（`88562573`，2026-12-08）**：`broker.CodecFromRegistry` 落「优先作用域、
> 回退默认表」单点语义（r 非 nil 只看 r，缺名不跨表回退）；`WithCodecResolved` +
> `brokerprovider.Spec.BuildWithRegistry`（工厂形，闭包从 `s.App.Codecs()` 取表）+
> kafka/rabbitmq `ProviderWithRegistry`，**`WithCodecs` 对 broker 族真正生效**。
> 判据 5 条（含变异验活：摘掉 `s.App.Codecs()` 即红）。覆盖范围如实写进 `WithCodecs`
> 文档、`encoding/registry.go` 包注释与 ADR-0004：transport 各族（websocket/sse/asynq）
> 仍读包级表，未接入。ADR-0004 一期三步全部落地；架构决策 README 状态列按事实更正
> （ADR-0002/0003 → 已实现待发布，ADR-0004 → 一期完成）。门禁：broker 全量 -race、
> pkg/appkit、lint 0、docscheck、api-diff、acceptance 33 腿 236 判据、example --check。

> **一期覆盖补全：transport 族接入（`700ec32b`，2026-12-08）**：单点语义下沉到
> `encoding.Resolve(name, r)`（`broker.CodecFromRegistry` 改转发，全仓一份实现）；
> websocket/sse/asynq 各加 `WithCodecInstance`，三族 contract 加 `WithCodecs(r)` 并把
> factory 推迟到 Build 期从 `s.App.Codecs()` 注入（`scopeOptions`：作用域表作兜底、
> 业务显式配置覆盖）；asynq codec 决策收成一处（段名 > 解析器 > 默认 json）。
> 判据 9 条 + 两条变异验活（不注入即红、顺序写反即红）。ADR-0004 一期覆盖范围至此
> 完整：broker 族 + transport 族段驱动 Provider 均生效；直连函数式接线不属 App 接线面
> （文档已明说）。门禁：transport 三族+broker+encoding 全量/race、lint 0、docscheck、
> api-diff、acceptance 33 腿 236 判据、example vet + --check。

> **文档纪律收口：一期新增面的档位归属 + 符号存在性判据（`379f9662`，2026-12-08）**：
> ADR-0004 一期新增的 `encoding.Registry` 家族、`api.WithCodecs`、transport 三族
> `WithCodecInstance` 此前没有稳定性档位归属（表漂移），补入 Experimental；
> `docscheck` 新增 `TestStabilityTierSymbolsExist` 补掉「只核路径、不核符号」的
> J8 盲区（变异验活＝符号名写错即红），并清掉 `pathExistsInRepo` 一处已不可达的分支。
> 二期（Effect 账本降级）**未启动**——ADR-0004 自己写明「与一期隔一个发布窗口」，
> 同日硬做违反其分期约束；候补 4 仍挂账（等根适配器包依赖面的裁决）。

> **候补 4 关闭：根适配器包不做 Provider 门面（ADR-0005，`b2778897`）**：立项设想「根包转发 contract」
> 实测成环（`contract` 用根包构造器，方向不可逆）；「根包自实现」代价实测为 `broker/kafka` 外部模块
> 7→24 + 须放宽 `allow.spi`（现仅 `leaf`）+ 打破「spi 层零 bconf 依赖」不变量（15 包全空）。
> 裁决不做；发现性改由生成树 `assemble.gen.go` 逐条 import（实测 6 条）+ 公开门面新增「可用适配器清单」
> 承担。清单由 `TestAdapterCatalog{MatchesCode,CoversAllProviders}` 双向钉住——反向那条当场抓到手工
> 列表漏掉的 `contrib/config-nacos` 与 `contrib/store-gorm`；变异验活两条（段路径/入口符号写错即红）。
> `open-items.md` 已按关闭纪律移除 `ADAPTER-ROOT-FACADE`。

> **发布：bald v0.68.0 + cli v0.25.0（2026-12-08，`6d5187a8` / `7a8f3d84`）**
>
> 本季三笔对外变更随本批发布：段路径类型化（ADR-0002，breaking）、Reconcile 五策略与
> `Replace`（ADR-0003）、App 作用域运行时一期（ADR-0004，含 broker 与 transport 三族的
> 作用域 codec 接入）。CHANGELOG 由 `release changelog` 生成，含新增导出清单与迁移小节。
>
> **工具抓不到、手写补齐的两条**：① `api.WithCodecs` 从「配了不生效」变为真正生效
> （`r` 非 nil 只看 `r`、缺名不跨表回退），给表却未注册所需 codec 的工程从静默回退变为
> 启动期 fail-fast——区间提交未带 `!`/`BREAKING CHANGE` 页脚，徽标不会自动挂，故正文显式写；
> ② cli 节迁移条目里「随下个 minor 发布」的指针落到 `bald v0.68.0` 小节。
>
> **发布链的四步实测**：`release plan`（bald minor 39 提交；cli 因宿主自锁延期）→
> `release sync --write`（`_example/bald`、`cobramcp` 归位 v0.68.0）→ `release changelog --write`
> → `release tag --apply --push`。`v0.68.0` 推送后重跑 plan，cli 自然进批（v0.25.0，6 提交），
> 同批把生成树库锚点从 v0.65.0 跟到 v0.68.0（`TestDefaultLibVersionIsReleasedAndNotAhead` 复核）。
>
> **发布后外部实证（不靠仓内 replace）**：空目录 `go get bald@v0.68.0` 成功；用发布版
> `cli@v0.25.0` 跑 `bald new` → 生成树 require `v0.68.0` → `go mod tidy` → `go build` →
> 启动 `/healthz` **200**。新 API 面在外部逐一可用（`assembly.SegmentServerHTTP`、
> `BizSegment("greet")` → `biz.greet`、`Strategy.replace` / `ReloadReject`、`encoding.NewRegistry`）。
>
> **ADR-0004 二期窗口**：ADR 约定「与一期之间隔一个发布窗口」，本批发布即为该窗口——
> 下次可开二期（Effect 账本降级）。
>
> 门禁：docscheck 全量（含 CHANGELOG 去重判据）、lint 0 issues、verify-modules（四 module
> 全测）全绿。

> **外部评审收口（2026-12-08，`c7a06a04` / `88cfda7d`）**
>
> 评审确认 v0.64→v0.68 的把 P0/P1 与 90 天路线整条跑完，并肯定两处「没照做」是对的
> （ADR-0005 不做根适配器门面、依赖预算实测后不拆模块）。三条新风险的处理：
>
> 1. **Reconcile 与停机并发边界（唯一碰运行时正确性）✅ 已升级为带判据的压测腿**：
>    复核发现比评审描述更广——`wrapKeyWatch` 末尾还有一次**锁外** `runReconcilers`
>    （每次配置变更实际跑两轮），加 `ReconcileNow` 也无声，三条入口可重入同一节点。修法
>    两条：`reconcileState.serialMu` 串行整轮（在途峰值判据，摘锁即红）；切引用加
>    `components.disposed` 屏障 + 停机 `clear(reconcile.items)`。ADR-0003 关闭判据补两条
>    显式不变量，不再靠「一个季度后默认安全」。
> 2. **Experimental 面偏大 ⚠️ 已采纳为先收口再加**：两个月（ADR-0004 一期）未收口前不再
>    新增 Experimental 条目；二期启动前先把容器形状定下来。已记在稳定性分级的档位说明里。
> 3. **WithCodecs 语义收紧藏 minor ✅ 已补留痕**：稳定性分级新增「已发生的语义收紧」累积表
>    （按「面」登记，不只靠 CHANGELOG 版本正文），ADR-0004 补留痕链路。
>
> 评审另两条经复核不采纳：`Options(role)` 的 `default: return nil` 是有意设计（写错角色名
> 须是清晰的启动期错误，panic 更糟）；`bald new --preset` 的 help 本来就列全（
> `strings.Join(PresetNames())`），只是 README 写了「等」字——改成指向 `--help`。
>
> 待办（评审提出的、本轮未做）：概念页照「装配模型」的模子再补一篇「生命周期」
> （计划→构建→启动→协调→停机）；ADR-0004 二期（Effect 账本降级）待本批发布窗口后续做。

> **概念层闭环（`6680c242`，2026-12-08）**：补 `docs/概念/生命周期.md`——计划 / 构建 / 启动 /
> 协调 / 停机五个动词的顺序与约束，概念层由此闭环（名词「装配模型」+ 动词「生命周期」）。
> 协调段的三条时序约束与上一轮锁定的并发不变量一一对应（启动后才开始 / 轮次串行 / 停机后
> 拒绝替换），等于把代码里的判据翻译成使用者能读的语义。判据两条：概念页无演进叙述、目录
> 页与文件双向一致（三条变异验活）。写文档本身验出一处语义偏差——初稿写「启动失败不走完整
> 停机」，与实现不符（早于组件启动的失败只回滚全局写入；组件/服务器失败等价于一次停机），
> 已改正。
>
> **下一轮起点：ADR-0004 二期**（Effect 账本降级）。按稳定性分级的 Experimental 准入约束，
> 二期收口前不再新增实验面，所以它已在队首。规模 4–12 人日，碰停机语义（最敏感处），需先
> 侦察 logger / audit 两处 Effect 登记点的实际迁移面再动。

> **ADR-0004 二期收口（`e41249df` / `22964079`，2026-12-08）**：侦察后结论是**二期已在既有
> 改动中落地**，范围比 ADR 原文更窄——用代码事实而非原文口径修正：
>
> - **logger 一半已落地**（AR-1 分层那次）：`cleanupSlots.effectDecls` 显式跳过 logger
>   位置，还原交给 `App.closeLogger`（`loggerSlot` 由 App 持有）——正是「框架自有全局写入
>   迁为容器生命周期」的形态。
> - **本次补的是所有权**（真 bug）：`closeLogger` 的 defer 在 `loadConfig` 成功后注册，而
>   `install` 在阶段 B，中间的 `Resolve` 失败会让**从未 install 过**的 App 走到 restore，
>   把另一个在跑 App 的全局 Logger 抹成 nop。单 App 无害故长期未显形，一进程两 App 必现。
>   修法 `installed` 标志 + `CompareAndSwap` 短路；三条判据 + 变异验活。
> - **audit 一半经核实不在范围**：`appkit:audit-restore` 是 std audit Provider 的 effect 名，
>   回放的是它自己的 Build cleanup（stream flush），属 Provider 资源回收，不是框架内部全局
>   写入。原文把它列为待迁移项是口径偏差。
> - 第 6 条是政策（双轨不设截止日），无需实现。
>
> 由此：稳定性分级的 Experimental 准入冻结解除（保留「先进 ADR、成批入档」的节奏）。
> **Q2 候补 1–7 全部有结论**（1/2/3/5/6/7 完成，4 裁决不做），ADR-0002/0003/0004/0005 全部
> 收口。下一轮候选：Q2 表里已无未决项，需要新立项——候选方向见 `tasks/Bald-Go.md` 的 P2
> 清单与 `open-items.md` 的三条挂账（ADR-6 proto 裁剪、ADR-PKG 改名、NACOS-SNAPSHOT）。

> **ADR-6 裁剪清单可机器校验（`9cf658aa`，2026-12-08）**：把历史层的冻结规格抬成现状层清单
> `docs/architecture/adr6-proto-trim-plan.md`（三表带字段号 + 7 步清单 + 影响面/回滚），并接三条
> 判据：三表与 `bootstrapv1.Server` 描述符逐项对账（完备/无重复/无遗漏/号一致）、30 仍在
> reserved、已实现表与 CLI `implementedServerFaces` 双向相等（跨 module 用 AST）。三条变异验活。
> 现状核对：proto 与 2026-11-27 冻结快照**完全一致**（32 = 21 待裁 + 10 已实现 + 1 特判 +
> reserved 30），规格没漂。
>
> 顺带消除裁剪时的必改项（原规格第 5 步）：`checkImplementedFaces` 拆出纯函数
> `checkFacesImplemented`（入参面名列表），`TestGate2RejectsUnimplementedFaces` 改用伪造面名、
> 端到端腿动态挑面——**预演已验**（临时把 21 面全加进白名单，测试自动退化并仍 PASS），裁剪时
> 不需要回来改测试。
>
> 状态仍「挂账」：等大版本窗口。下一个大版本第一动作照该文执行 7 步即可，无待决问题。

> **ADR-0006 裁决 Nacos 快照静默的边界（`f79e7768`，2026-12-08）**：读 SDK v2.3.5 源码把「静默」
> 拆成两层——① 内存 failover 命中会打 `is using failover content!`；② 服务端失败读盘快照成功则
> **一行日志都没有**（问题本体）。裁决：保留离线快照能力、把不可观测性显式化；否掉「开
> DisableUseSnapShot」（删断网启动能力）与「接管 SDK 全局 logger」（包级一次性、且只覆盖第①层）；
> 自持快照登记为候选（要覆盖 Load+Watch 两条路径 + 新增快照目录状态面）。
>
> 落地：`clientConfig` 守门注释 + `TestNacosSnapshotCapabilityStaysEnabled`（改 true 即红）+
> guide §7.2「怎么判断读到旧快照」+ `TestNacosSnapshotDocsExplainSilence`（三处关键信息缺一即红）。
> `NACOS-SNAPSHOT` 从 `open-items.md` 移除（已裁决项不入开放清单）。
>
> **open-items 现值三条**：ADR-6（清单已可机器校验，等大版本窗口）、ADR-PKG（永久挂账）、
> CHECK-ARCH-SYNC（仓外脚本，需在用户技能目录侧同步）。三者都不再有「助手可独立推进」的空间。

> **审查报告销账 + ADR-0007（`bd8b0dfa`，2026-12-08）**：`tasks/Bald-Go.md` 新增第十一节「执行销账」，
> 把 §九（14 条）与 §十（22 条）共 36 条建议逐条对照现状：**33 ✅ / 2 ⚖️ 有据不做 / 1 ⚠️ 部分完成**，
> 没有一条处于「未开始」。三处不算「完成」的都写明了理由与证据（根包门面 ADR-0005、拆发布单元
> 数据裁决、构建时间墙钟不可比）。
>
> 其中「冻结 Build/Cleanup 语义」是本轮补上的最后一条 ✅：结构多年未变、四条判据齐全，但**没有
> 成文承诺**——写 Provider 的人只能猜「Cleanup 一定被调用且只调一次」是否安全。ADR-0007 把三条
> 不变量写成 Stable 承诺（Plan 纯函数 / Build 唯一副作用入口 / Cleanup 与 Build 一一对应且只兑现
> 一次），并否掉两条备选（不冻结、改接口形状）。稳定性分级 Stable 档新增一行 + `TestStabilityTiers`
> 样本表补 `api.Cleanup`（删条目即红，变异已验）。
>
> 至此：**Q2 候补 1–7 全部有结论、ADR-0002…0007 全部收口、审查报告 36 条建议全部销账、open-items
> 只剩三条各自卡在「版本节奏 / 永久挂账 / 仓外同步」**。本季（v0.64→v0.68 之后）的架构侧工作可以
> 告一段落，下一轮若继续需要有新输入：新需求、外部消费者接入，或版本窗口。

> **真实消费者验证 + v0.68.2（`cac5004e` / `1801378a`，2026-12-09）**：用 bald-admin（上游真实消费者，
> 声明 v0.60.0）做升级验证，结论三条：
>
> - **发布物可用性 ✅**：v0.68.1/v0.68.2 能被真实工程拉取、解析、参与构建；构建错误全部来自
>   消费者用了 v0.63.0 已声明移除的词汇（`pkg/appkit.Domain/Node/Option…`），CHANGELOG 有
>   breaking 记录且给出 `pkg/appkit/api.*` 迁移目标——不是发布物缺陷。
> - **发现并修复一个仓内真缺陷（v0.68.2）**：`pkg/appkit.Route` 与 `api.Route` 是两份字段相同的
>   独立类型（词汇下沉漏了等号）——生成物 routes 清单 `[]appkit.Route` 与 `Domain.RouteTable`
>   的 `[]api.Route` 不兼容，任何用生成器产出的域升级后编译失败。修法 `type Route = api.Route`；
>   判据 `TestRouteIsAliasOfAPI` 反射钉类型同一性（变异验活）。仓内测试覆盖不到（生成物与
>   Domain 只在消费者工程相遇）。
> - **迁移面量化**：81 文件机械迁移（`appkit.X → api.X`/`mech.X`）+ domains 层签名适配
>   （`ApplyNode/Reconcile` 的 `*appkit.App → api.Runtime`）已完成验证；bootstrap 层剩余 3 文件
>   （`segment.BuildFunc` 的 `any → api.Products`、`appRef` 的 App 绑定改 Runtime）属业务绑定层
>   重构，超出验证范围，已存 patch（`/tmp/bald-admin-v0.68.2-migration.patch`）作下次迁移起点；
>   bald-admin 已恢复原状（未提交任何改动）。
>
> **P0-9 的空白由此被真实证据填上一角**：此前「仓外消费者」只有冒烟级（空目录跑通），
> 这次是**存量真实工程**的升级验证，并当场抓到一个仓内测试盲区的缺陷。

> **真实消费者已迁移到 v0.68.2（bald-admin `e0db2b5`，2026-12-09）**：上一轮验证的迁移已完成并推送——
> 81 文件词汇下沉迁移（`appkit.X → api.X`/`mech.X`）、域钩子收窄到 `api.Runtime`（`appBindingProvider`
> 保留 `*appkit.App` 并显式类型断言）、ADR-0001 的 audit/logger 显式 `OverrideSegment`、生成树按
> CLI v0.25 模板重派生（43 个 owned 产物，`--check` 零差异）。版本配套 bald v0.68.2 / bconf v0.34.0 /
> cli v0.25.0。门禁（CI 等价）：build/vet/两条 gen --check/convention/golangci-lint/`-short` 全量/
> `-race`（排除 e2e）全绿。**真实消费者验证闭环**：从「声明 v0.60 且代码漂移」到「按发布版可编译
> 可测试」——期间还抓出并修复了本仓的 `Route` 双类型缺陷（v0.68.2）。

> **存量消费者验证常态化（2026-12-09）**：`scripts/consumer-verify.sh` + `task consumer-verify`——
> 以 bald-admin 为靶子（缺省 `../bald-admin`，`BALD_ADMIN_DIR`/`BALD_ADMIN_REF` 可覆盖），在
> git worktree（不污染主工作区）里「升版本 → tidy → build → vet」。判据取舍写死在文件头：
> build/vet 是硬判据（API 兼容性，v0.68.1 的 `Route` 双类型缺陷正是 build 阶段暴露的），
> `gen --check` 刻意不做（生成树重派生是迁移动作，不是兼容性判据，硬算红会在每次 CLI 模板
> 变动时误报）。**验活**：`BALD_ADMIN_REF=be590c6`（迁移前）+ v0.68.2 → build 红（
> `undefined: appkit.Node` 等）；`HEAD=e0db2b5`（已迁移）+ v0.68.2 → 全绿。AGENTS 闸门表补
> 一行（改了公开面/发版后跑）。P0-9 至此两条腿齐全：空目录冒烟（consumer-smoke）+ 存量升级
> （consumer-verify）。

> **ADR-6 执行 + bald v0.69.0 / bconf v0.35.0（`7cf5de03` 裁剪 / `ab00c2e5` 发布，2026-12-09）**：
> open-items 的最后一个「只等时间」项关闭。
>
> - **裁剪**：`server.proto` 删 21 个「声明有、实现无」的面及嵌套 message，字段号与名字一并
>   `reserved`（bconf-r02）。Server 现剩 11 面 = 10 已实现 + 1 特判。生成物 `server.pb.go` 重出，
>   `TestGeneratedMatchesProto` 字节一致。
> - **判据演进**：`TestADR6TrimPlanMatchesProto` 增加「空待裁表 = 裁剪到位」分支（kept/special
>   仍必须非空；proto 全部字段仍须落在两表里）——判据不挡合法终态，但也不允许静默漏删。
> - **文档同步**：current-architecture 的 transport 段清单、Provider 接入 guide 的「退役面」
>   口径由「声明期被 Gate2 拒」改为「**装载期未知键**」（这正是本次 breaking 的用户可见形态）。
> - **发布**：0.x 语义下 breaking 由 minor 承载（`cli/internal/release/apidiff.go`「breaking 由
>   minor 承载，1.x+ 才是 major」），故 v0.68.2 → **v0.69.0**、bconf v0.34.0 → v0.35.0。CHANGELOG
>   自动生成 breaking 徽标 + 迁移段 + 219 项移除导出清单（21 面 × 每面约 10 个派生符号，附
>   「怎么读这串清单」说明）。cli 宿主 require 于 tag 落地后归位（v0.69.0/v0.35.0，`16f94d86`）。
> - **外部验证**：空目录 `go get bald@v0.69.0` / `bconf@v0.35.0` 成功；`go doc ...v1.Server` 只剩
>   `GetGrpc/GetHttp/GetSse` 等，**无 GetMqtt/GetTcp/GetHttp3**；**真实消费者 bald-admin 在
>   v0.69.0 上 `task consumer-verify` 全绿**（未引用任何被删面）。
> - open-items 现值只剩 ADR-PKG（永久挂账）与 CHECK-ARCH-SYNC（卡在仓外脚本）。

> **CI flaky 修复 + v0.69.1（2026-12-09，`1f4cc2b9` / `5e30f1f3`）**：v0.69.0 的 CI 在
> `verify-published`（`go test -short ./...` 包级并行）偶发红：
> `TestGRPCChain_TimeoutNonPositiveIsOmitted` — “gin 侧非正超时按既有语义立即 503，got 200”。
>
> **根因是竞态，不是环境特例**：`DefaultTimeoutMs<=0` 时 `timeout=0`，`time.NewTimer(0)` 的
> 通道与 handler 完成的 `done` 可能在同一 `select` 里同时就绪，Go 随机选 —— 同一请求有时
> 503、有时 200。本地快机器 timer 几乎总先赢（40 次全绿），CI 调度拥挤才抽到 done 先就绪
> （变异体实测约 1/1300 次请求命中）。
>
> **归属**：该测试自 2026-11-02（`89fbb20f`）起存在，v0.67.0…v0.69.0 每个 tag 都含它 ——
> 潜伏 flaky，非本轮引入（本轮只是恰好被抽中）。
>
> **修法**（不改语义，只把「立即超时」从概率变确定）：抽出 `onTimeout` 闭包；`timeout <= 0`
> 时直接走它并返回，不进 `select`/timer；正预算路径行为不变（两分支复用同一闭包）。
> 预算为 0 的语义是「不允许任何耗时」，handler 再快也算超时 —— 这是 `TimeoutConfig` 注释
> （必须 > 0）之下唯一自洽的读法，也是测试原本记录的行为。
>
> **判据**：`TestTimeout_NonPositiveIsDeterministic`（immediate 10000 次 + sleeping 50 次，
> 必须全 503；路由只建一次，约 0.3s）+ `TestTimeout_PositiveStillPassesThrough`（正预算
> 瞬时 handler 仍 200，防修坏正常路径）。变异验活：去掉确定性分支后 3/3 红（GOMAXPROCS=16）。
>
> **发布**：`v0.69.1`（patch）。发布后实证：本地复跑 CI 同款 `scripts/verify-published.sh`
> （四个 module 全通过）、`consumer-verify` 到 v0.69.1（bald-admin build+vet 通过）。
> 门禁：pkg/middleware 全绿、`go test -short ./...` 全绿、-race 绿、lint 0 issues。

> **第二条 CI flaky + v0.69.2（2026-12-09，`ac40c8ac` / `97f686f1`）**：v0.69.1 之后 CI 又红，
> 换成 `TestTimeout_HandlerCtxCanceledAtDeadline`（status=200, want 503）。
>
> **同一根因家族的第二个面**：handler 在 deadline 时刻经 `ctx.Done()` 收口、一字未写，
> 此时 `done` 与 `timer.C` 几乎同时就绪，`select` 随机选——选 done 就按「正常完成」snapshot，
> code=0 ⇒ 200；选 timer ⇒ 503。**实现无法区分「预算内完成」与「因预算到期收口」**，是真缺陷。
>
> **修法（判定与调度解耦）**：goroutine 在 defer 里记 `finishedAt`（close 之前写，通道关闭
> 建立 happens-before）；done 分支判 `finishedAt.After(budgetDeadline) && !IsStreaming()` ⇒ 写 503。
> 引入 `budgetDeadline`（本中间件自己的预算终点），同时用于 ctx deadline 与判定基准；**不用**
> `timeoutCtx.Deadline()`——父 ctx 带更早 deadline 时 WithDeadline 取更早者，那属于「被取消」
> 不是「超预算」。timer 改 `time.Until(budgetDeadline)` 与 ctx 严格同刻。
>
> **判据**：新增 `TestTimeout_ParentCancelIsNotTimeout`（确定性：父 ctx 带 20ms deadline、预算
> 5s、handler 只等 ctx ⇒ 不得 503；变异「改用 ctx deadline 当基准」立刻红）。既有那条修复后
> 稳定 503。
>
> **验活的诚实记录**：后一条在本地无法稳定验红（本地 timer 几乎总先就绪，变异态 count=40 仍
> 全绿）；旧缺陷只在「同刻竞态」显形，CI 两轮失败即其实证。故该判据的绿色来自结构论证
> （判定不含调度依赖），不靠本地抽签。这也说明一个方法论：**概率型竞态的判据，本地绿不算证据**。
>
> **发布**：`v0.69.2`（patch）。实证：本地复跑 `verify-published.sh`（四 module 通过）、
> `consumer-verify` 到 v0.69.2（bald-admin build+vet 通过）；bald-admin 同步升 v0.69.2。
> 门禁：gin 全量 x3、`TestTimeout` x50、bundle x5、`go test -short ./...` 全绿、-race 绿、lint 0 issues。

> **v0.69 评审收口：做 1–4，其余不做（2026-12-10）**：外部评审 12 条建议，核实后
> 两处事实错误（§4.3 把根模块 go.sum 1748 行与「最小消费者 >400 模块」当同一口径；
> §4.4 说 ADR-0005 缺失——文件与表行都在），已驳回；四条按判据采纳落地：
>
> 1. **§1.1+§1.2 停旧/卸载按实例身份**（`25d73ae1`）：复核发现比评审更广——不是
>    「renamed 分支漏了」，而是**两条分支都能停错**（按名字在「同名共存」时二义）。
>    新增 `unmountComponentInstance` 按指针定位，三条协调路径全换；`unmountComponentHead`
>    退役；`reconMount` 加 `c.Name()==name` fail-fast。判据 4 条，变异 3/3 红。
> 2. **§4.3 触发线两套口径**（`b5febf06`）：根模块（维护成本）vs 最小消费者（用户成本）
>    分表；补「真编译模块 > 20」与根模块「go.sum 行 > 2200」；把这次误读本身写进文档
>    作为「为什么口径必须写进表」的例证。
> 3. **§2.2 app 门面补 Override + 段常量 + godoc 适配器清单**（`b8b89435`）：不搬实现，
>    只加转发；`app.Reconcile` 未做（分层决定，待 archgate 论证）；新增
>    `TestAdapterCatalogAlsoInAppGodoc` 防 godoc 文字副本腐烂。
> 4. **§1.3 热更被拒不静默**（`25d73ae1` 之后一笔）：新码 `BALD-E206` + DriftKind
>    `reload-rejected`（整轮未落地，与单节点 rejected 区分），成功落盘即清空；
>    `TestHotReload_RejectedIsVisibleInDrift`。
>
> 门禁：appkit 全量 + race、docscheck、lint 0 issues、acceptance 33 腿 236 判据、
> example vet + gen --check 零差异。未做（用户明示不做）：§2.3/pkg 顶层转发、
> §3.x 英文化与外部面、§4.1 判据总表、§4.2 CHANGELOG 折叠、§2.4 preset 说明。

> **§4.1 判据索引：派生而非手抄（`e35ba59d`，2026-12-10）**：评审第 5 项（P2）采纳，但做法按判据调整。\n> 实测仓里 **66 条判据 / 14 个测试文件**（评审说「七套」严重低估），手写总表等于维护第二份事实，\n> 违反 `docs/参考/README.md` 准入规则第 3 条。改成 `scripts/judgments.py` 从判据源码的紧邻注释\n> 派生 → `docs/devel/zh-CN/判据索引.md`，`TestJudgmentsIndexMatchesCode` 对账；报错**按原因分流**\n> （「（缺注释）」→ 补注释；否则 → 忘重生成），两种修法不同不能混。补了 3 条原本无注释的判据。\n> 三个入口分工明确：AGENTS 闸门表答「跑什么」、docs/参考 README 答「文档谁守」、判据索引答\n> 「红了查什么」。判据自指闭环验活（新增它时自己先红过一次）；变异两条：删注释→红且点名补注释、\n> 手改索引→红；防空转：须含计数行且收录 ≥40 条。门禁全绿（含 acceptance 33 腿/236 判据）。\n\n> **发布 bald v0.70.0（2026-12-10，`a051250f`）**：v0.69.2 之后积了 9 个提交未发，其中\n> `app.Override` 是**新增公开面**——代码在 main 上、使用者拉不到，属「做完未交付」。\n> 本批 minor：新增 8 个导出声明（app.Override / app.Segment* ×4 / errcode.CodeHotReloadRejected\n> / pkg/appkit.DriftReloadRejected），删除面 0、无 breaking、无迁移动作；同时含一个真缺陷修复\n> （停旧按实例）与两条先前已发的 CI flaky 修复。\n>\n> 验证：`consumer-verify` 到 v0.70.0 全通过；`verify-published`（CI 同命令）四 module 全通过；\n> bald-admin 跟到 v0.70.0（`8eb9c91`，代码零改动、gen --check clean 15/71）；cli 归位 `e23a136a`。\n>\n> 顺带扫了两类「评审没提」的疑点：`.qoder/` 未入库（已在 gitignore，4.2M 本地工具产物）；\n> `cov:excl` 73 处均有理由注释（惰性 Init 不失败之类），非隐藏未测路径；四个时序高危包\n> （sse/websocket/broker/circuitbreaker）各 ×5 全绿，未发现第三个 flaky。\n\n> **真实消费者实跑 + bundle.AuthnExternal（v0.71.0，`2271d12b` / `13b03225`，2026-12-10）**：\n> 在临时目录用 sqlite 真起 bald-admin（不污染仓库），验证深度超过 build/vet：`doctor` 打出\n> **48 节点 / 160 路由 / 20 域**；服务 500ms 就绪；登录拿到 RS256 JWT；无 token 401、带 token\n> `/v1/user` 200 + 真实数据；错误是结构化 `ErrorInfo` 不是裸 500；`audit_records` 12→29 行且含\n> `subject=u-admin`；租户隔离生效（未泄漏 t-other 的 bob）；优雅停机三段日志完整。\n>\n> **实跑抓到的真问题**：启动日志一条高危措辞告警「AUTHN_UNDECLARED —— 链中无认证层，服务等同公开」，\n> 而业务路由实测 401。根因：gin 面认证挂在**域路由组**（AuthedGroup）内，bundle 只产装配层横切链、\n> 看不到域内部；既有三条出路都不对（Authn 会接第二层、Public 语义相反、统一段规则不适用）。\n> \n> 修法：新增 `bundle.AuthnExternal(reason)`——声明「认证存在但不在本链」。刻意防止它变成掩盖遗漏\n> 的开关：理由必填（空→`AUTHN_EXTERNAL_NO_REASON`）、与 Authn/Public 同给→`AUTHN_POSTURE_CONFLICT`、\n> 未声明仍告警（回归保护）；三个错误独立成因不混（修法不同）。判据 4 条 + 变异 3 条全红。\n> 发布 v0.71.0（minor，新增 1 导出）；bald-admin 用上后**告警 0 次、服务正常起**（`b19b714`），\n> 闭环验证完成。cli 归位 `88d5a72e`。\n\n> **bundle Option 语义体检（v0.72.0 / cli v0.25.1，2026-12-10）**：继续上一轮 AuthnExternal 的同类扫描，\n> 查 bundle 全部 20 个导出 Option，命中两处真问题：\n>\n> 1. **只接 Authn 不接 Authz 完全静默（安全）**：`Gin()`/`GRPCInterceptors()` 只在 authorizer != nil\n>    时挂授权层，Verify 只管认证姿态。于是「认证接了、授权忘了」能正常启动、登录成功、所有人\n>    可调所有接口——经典越权形态，此前零提示。修法不是强制 Authz（有些服务确实只认证），\n>    而是让姿态必须被决定：新增 `AuthzExternal(reason)`（与 AuthnExternal 同款三闸），\n>    Verify 拆 verifyAuthn + verifyAuthz，授权检查只在「认证已在本链」时触发。\n> 2. **`Logging(skipPaths)` 不置 logging=true**：`New(NoLogging(), Logging([...]))` 得到\n>    logging=false + 一份永远读不到的跳过表——后写覆盖直觉失效且静默。\n>\n> 配套：`warnIfUndeclaredAuthn` → `warnIfUndeclaredPosture`（它现在报两种姿态）；脚手架模板的\n> 认证 TODO 补「认证 + 授权两个决定」与「公开端点别靠 Public 全站放开」。\n>\n> **过程中发现自己的一个流程缺陷**：模板改动被裹进 `chore(release)` 提交，而 chore 属\n> nonReleasingTypes、不触发发版——cli 停在 v0.25.0，用户 go install 拿到的仍是旧 TODO。\n> 补一个 `fix(cli)` 显式登记后 cli 进批（v0.25.1），再用发布版 CLI 生成树验证提示真的到位。\n> **教训**：发布提交不应混入内容改动，否则会被提交类型掩盖。\n>\n> 判据：AuthzExternal 三闸 + 产出链告警 + Logging 覆盖 = 5 条，变异 4 条全红。门禁：bundle/middleware\n> 全量、docscheck、lint 0、acceptance 33 腿/236 判据、example --check 零差异、consumer-verify 全通过；\n> bald-admin 升级 v0.72.0 零改动（两处姿态本就已表态）。\n\n> **体检方法固化：选项语义体检（`875d5e73`，2026-12-10）**：把上一轮 bundle 体检从「一次性动作」\\\\n> 沉淀成文档 + 判据。\\\\n>\\\\n> - `docs/devel/zh-CN/选项语义体检.md`：三个问题（配了不生效？缺省怎样？与相近的会不会混？）\\\\n>   各自的可执行检查动作 + 两处真实案例（Authz 缺省静默、Logging 后写失效）+ 现役 23 个\\\\n>   Option 的结论围栏 + 五步检查清单 + 边界（姿态检查只对安全层有意义，CORS 不需要 External）。\\\\n> - `TestBundleOptionCatalogCoversCode`：代码里 `func X(...) Option` 与围栏**双向对账**——\\\\n>   新增 Option 未登记即红，清单虚构也红；防空转（<20 条视为派生失效）；双向变异验活通过。\\\\n> - devel README 补登记「选项语义体检」与「判据索引」（后者此前只在 AGENTS 与参考层交叉引用）。\\\\n> - 判据索引重生成 67 条（新增判据自指闭环：先红后重生成）。\\\\n>\\\\n> 这份文档的边界写清了：**判据守已知规格，体检找未写进规格的静默**，两者不重叠。\\\\n> 纯 docs+test，不触发发版。\\\\n\\\\n> **选项体检第二轮：api 层 39 个 + OnRole 注册序（v0.73.0，`34a80512` / `bd2bbf60`，2026-12-10）**：\\\\n> 把上一轮 bundle 层的方法用到业务作者直接用的声明面（`pkg/appkit/api` 39 个 Option）。\\\\n> **只命中一处真缺陷**：`OnRole` 应用时读 `d.Role`，而 Option 按注册序应用——先 OnRole 后\\\\n> WithRole（先说「api 角色下加这个」、再说「我是 api 角色」）会让包内接线**静默丢弃**，\\\\n> 服务起得来但那个角色少一块面。探针实测 `OnRole(\"api\", ConfigFile(\"x\")).Apply(&Decl{})` → 空。\\\\n>\\\\n> 修法**不猜测意图**：应用时 `d.Role == \"\"` 记一笔 `Decl.RoleScopedDropped`（引擎记录位），\\\\n> `compilePlan` fail-fast 并给两种修法；「角色已声明、只是不匹配」仍是合法静默跳过\\\\n> （多角色二进制常态，不能被误伤）。判据 4 条 + 变异验活（删记录分支 → 两条红）。\\\\n>\\\\n> 其余 38 个都有对应校验或显式文档，本轮登记结论：`WithHTTP`/`WithHTTPContract` 双给报错、\\\\n> `WithUnimplementedSegments` 拼错计划期报错、`WithHealth(nil)` 等同未声明、config 四源优先级\\\\n> 与 gRPC 三条选项的覆盖关系都在注释里连续说明。\\\\n>\\\\n> 副产品：对账判据的**正则隐患**被修掉——`\\([^)]*\\)` 对函数类型参数（`BeforeStart(fn func(ctx) error)`）\\\\n> 漏匹配，api 层 39 个里有 8 个是这种形状，窄正则会把它们当「不存在」。文档扩成两栏（bundle 23 / api 39），\\\\n> 两栏各一条对账判据，双向变异验活。消费者：`_example` 的 OnRole 是先 WithRole（安全），\\\\n> bald-admin 无 OnRole 用法，升级 v0.73.0 零代码改动。\\\\n\\\\n> **选项体检第三轮：retry 族 12 个配置入口（v0.74.0，`e1182b41` / `e54728de`，2026-12-10）**：\\\\n> 这一族的缺陷形状与前两层不同——**配了一个明显有意图的值、被静默改成别的**。三处实测（探针先确认、再修）：\\\\n> `WithMaxAttempts(0)` 静默保留默认 3（想关重试→重试三次）；`WithBackupMaxRetries(0)` 静默钳到 1；\\\\n> `NewHedger(0)` 让 timer 立即触发、每次调用都发备份（下游负载静默放大）。\\\\n>\\\\n> **统一原则**：下界违反（语义方向反转）→ panic（与 `encoding.MustRegister` 同款）；\\\\n> 上界限幅（方向不变）→ 保留 + 文档写明。判据 5 条 + 四条变异验活，其中\\\\n> `CapsAboveTwo` 专门防「只测 panic 把上界钳制误删」。\\\\n>\\\\n> 消费者实证：bald-admin 的 authd 在调用前自己写了 `if rt.MaxAttempts >= 1` 守卫——\\\\n> 「框架把非法值静默吃掉、逼消费者自己校验」正是要消除的重复税。升级 v0.74.0 后测试全绿。\\\\n>\\\\n> 体检累计 74 个配置入口（bundle 23 / api 39 / retry 12），命中 4 处（Authz 缺省、Logging 后写、\\\\n> OnRole 顺序、retry 三处非法值）。文档三栏各一条对账判据，判据索引 69 条。\\\\n\\\\n> **判据可信度体检（`04a94478`，2026-12-11）**：第五轮体检换了对象——不查 Option，
> 查**判据自己**。方法：对没有防空转措辞的 22 条判据逐个变异验活。
>
> **实测出一条真缺口**：删掉 `cards/assembly.md`（声明 `assembly-plan-impure`），
> 全部 docscheck 仍绿。两层根因——① `TestCheckerRuleRegistryMatchesCLI` 只对账
> check.go ↔ registry ↔ docscheck 镜像三者内部，不读卡文件，而 checkers.go 头注释
> 的设计约束是「未声明的 checker 是死代码」；② `TestConventionCards` 下限写 6 而
> 实际 26 张，删 20 张照样绿。
>
> 修法：新增 `TestCheckerRulesAreDeclaredByCards`（checker 必须被某张卡声明，双向边界
> 变异验活三条），卡片下限 6→26，`docs/参考/README.md` 准入规则加第 4 条「防空转」。
> 顺手发布 v0.75.0（第四轮跨族 `broker.WithCodec("")` 修复此前未发版）。

> **消费者运行期验证（`a17df254`，2026-12-11）**：P0-9 的第三条腿。前两条（空目录起项目、
> 存量升级）都是静态的；这条真起服务，断言六件事：探针、认证链路、**并发 120 请求零 5xx**、
> **热更换芯生效且可逆**、**热更被拒可见（BALD-E206）**、**停机组件真回收**。
>
> 实测富余：手工加压跑过 **4314 请求 + 6 次热更交叠**，零 5xx、零连接错误、零 panic/race、
> fd 无增长；`audit backend mounted/unmounted` 成对出现，250ms 优雅退出无残留。
>
> **结论：v0.69–v0.75 那批修复（顺序确定性、按实例卸载、协调轮次串行、Replace 停机屏障）
> 在真实消费者上经受住了**——本轮没有发现新缺陷。
>
> 两次验活假绿都记了教训：① 变异 `config.file.watch:false` 无效（与
> `app.WatchConfigFile(true)` 是两条独立路径）；② 变异框架源码仍不变红——消费者编译用
> **已发布版本**，工作区不进去；加临时 replace 后才验红（断言 4/5 双红）。
>
> 观察口径的坑（已写进脚本头与 testing-and-ci.md）：验证日志级别热更**必须发业务请求**，
> `/healthz` 在 bundle 的 skip 表里永不写日志——用它观察会误判「热更不生效」，这个误判
> 花掉过一轮排查。
> **pkg/ 能力包归位（ADR-0008，v0.76.0，`73ff0d3c` / `ee4cb6e0`，2026-12-11）**
>
> 用户问「对用户来说只有一个入口了吧，任何模块」——实测答案是**否**：bald-admin 要 import
> 63 个不同的 bald 包，官方脚手架 20+ 个；`app` 只被 2 个文件用到。装配入口收敛了，
> **业务能力（authn/store/authz/contextx/audit/middleware 等 8 个包）没有**。
>
> 采纳 B（顶层转发壳）：17 个顶层包 + 真身不动，只有类型别名与函数转发，删除面 0。
> 归位依据是仓里已有的「顶层契约包 + 子目录实现」体系（cache/ broker/ registry/ oss/ log/ metrics/）。
>
> **逐个设计的证据**（不是机械搬运）：18 个候选里 1 个必须拒绝——`pkg/metrics` 与顶层
> `bald/metrics` 同名不同义（请求级 vs 传输级，顶层 doc.go 自己写着）；`pkg/appkit*` 也不归位
> （装配引擎，app/assembly 已是它的门面）。唯一例外 `pkg/appkit/segment` → `bald/segment`。
>
> 生成器 `internal/facade` + `tools/facadegen`（go/ast + printer，与 API 快照同技术）：200+ 声明
> 手写必漏。判据两条反向对账，变异三条全红。
>
> **archgate 在归层前是红的**（新包不属于任何层）——门禁按设计工作，不是事后补。
>
> **外部实证的意外收获**：全新模块 `go mod tidy` 会撞历史模块劫持（`bald/pkg@v0.18.0` 提供同名
> `bald/pkg/middleware` → ambiguous import），必须显式 require 根模块——但**新增的 17 个顶层包
> 完全不受影响**（不在 `bald/pkg` 前缀下）。所以新路径在外部消费者里是开箱可用的，这给了
> 「新代码走顶层」除美观之外的第二个理由。
>
> 未做（用户未要求）：bald-admin 迁移到新路径（保留 `pkg/` 可用的证明）、`pkg/` 删除（大版本再议）。
> **app 门面补全（v0.77.0，`e4cd175c` / `15e5c75a`，2026-12-11）**
>
> ADR-0008 解决了「业务能力」入口，但 `app` 自己还差**生成物与业务代码实际会用到**的符号——
> 等于「一个入口」只对最小场景成立。按真实调用实测缺口后补 6 个转发（`app` 19 → 25 导出）：
>
> | 补的 | 谁在用 |
> >|---|---|
> | `app.Doctor` | 脚手架 `command.go`（doctor 必须与 serve 同一份 Options） |
> | `app.App` / `app.NewApp` | 管理面持实例取资源面（bald-admin 15 / 3 处） |
> | `app.Bind` | 业务参数绑 flag（3 处） |
> | `app.Compile` | `bald plan` 内核 |
> | `app.WithHTTPContract` | 契约 `server.http.middleware` 段消费口 |
> | `app.Registrar` | 覆盖服务发现注册中心 |
>
> **刻意仍不收**：`NewReconcileCtx`（mech 面，`app` 包注释明确 mech 是第二跳）、
> `StandardLoggerProvider`（自定义日志链）、`BuildTags`/`EvaluateBuildConstraint`（变体构建）、
> `NewHarness`（测试工具）。
>
> **生成器模板同步**：`command.go` 的 `appkit.Doctor` → `app.Doctor`，去掉 `pkg/appkit` import。
> 实测新生成的树：`appkit.*` 从 8 处 → **0**，`app.*` 13 处，bald 包从 20+ → **5 个**
> （`app` / `pkg/appkit/api` / `pkg/appkit/appcli` / `pkg/middleware/bundle` / `bconf/gen/go` / `health`）。
>
> **一条刻意停下的线**：生成物里残留的 `api.Option`/`api.Component`/`api.VariantImpl` 不再收进 `app`。
> 理由——`domains.gen.go` 是**机器产物**不是用户手写的第一跳，而 `api` 正是「契约词汇」层；
> 把它们塞进 `app` 会让第一跳变重（变体/组件/计划缓存），与门面存在的理由相反。
> 「第一跳轻」优先于「生成物 import 数最少」。
>
> 门禁：docscheck（围栏 19→25、判据索引重生成）、archgate、lint 0、build、api-diff、
> acceptance 33/236、example vet + `--check` 零差异、cli 全量、`consumer-verify v0.77.0`、
> `consumer-runtime-verify` 六条、bald-admin build/vet/test 全绿。
> **包精简结论 + 合并重复 testapi（v0.78.0，`8e4480fc` / `3deed380`，2026-12-12）**
>
> 用户问「下一步可以精简包吗」。实测 179 个包，其中 **92 个只有 1 个非测试文件**，
> 但逐个核对后**绝大多数有架构理由**：
>
> | 候选 | 数量 | 为什么不并 |
> |---|---:|---|
> | `*/contract` | 37 | 「实现零 bconf 依赖」的边界；单个 contract 的第三方依赖面就 **57 个模块**，合并 = 最小消费者拉入全部 SDK |
> | `encoding/*`、`selector/*` | 13 | 按需 import 的插件位（不用 proto 就不拉 protobuf） |
> | `*/testapi` | 2 | **无理由**——已合并 |
>
> **结论：包数不该减。** 每个包在换「按需 import」，合并的代价直接违反依赖预算的结论。
>
> 唯一该并的：`transport/{kafka,rabbitmq}/testapi` 各有一份**逐字节相同**的
> `Hygrothermograph`，且**两处包名都叫 `api`**（目录/包名不一致 + 与 `pkg/appkit/api` 撞名）。
> 合并到 `transport/internal/testmsg`，删两个目录。它从未在稳定性分级登记、实测零外部引用，
> 所以 breaking 只存在于理论（v0.x 按 minor 发，CHANGELOG 手写迁移段）。
>
> 新判据 `TestNoPerAdapterTestMessagePackages`（archgate）双向：禁止 `testapi` 包目录再出现
> （连名字都禁，因为这轮的问题恰好是名字）+ `internal/testmsg` 必须被 ≥2 个适配器引用
> （退化成私有件就并回去，别留空壳）。变异两条全红。
>
> 顺带修索引盲区：`scripts/judgments.py` 只扫 docscheck 与 cli，**漏了 archgate 的 12 条**
> （其中一条还缺紧邻注释，已补）。索引 72 → **84 条**。
> **边界修正：本仓承诺 vs 消费者自持（`934ccf8f`，2026-12-12）**
>
> 核对 bald-admin 时发现它的 OpenAPI 与前端生成物停在 25 天前（proto 新增 55 个端点全缺），
> 而两处文档合起来会被读成「契约没问题」：
>
> - `示例前后端契约同步设计.md` 状态行写「已落地」，现在补「**新鲜度由消费方维护**」，
>   并新增「哪些不归本仓」：机制设计归本仓，跑生成/保持同步归消费方的 buf+orval CI。
>   实测口径：机制完好、配置齐全，生成物仍可停在 25 天前——**「落地」≠「保持同步」**。
> - `testing-and-ci.md` 的消费者腿补「能证明/不能证明」边界：证明的是**消费者与本仓
>   发布物之间的接口**（API 兼容 + 能起服务），**不证明消费者内部自洽**（自己的生成树
>   漂移、前后端契约、TODO 都不在视野）。门禁绿只说明「框架没给消费者添新伤」。
>
> **刻意不加判据**：跨仓跨语言事实，本仓无视野，写判据只会空转——守住边界本身才是目的。
> 纯文档，不触发发版（docs 属 nonReleasingTypes）。
> **pkg/ 物理迁移（ADR-0009，v0.79.0 / v0.80.0 / cli v0.26.0，2026-12-12）**：用户问「pkg 怎么迁移」，
> 方案 B（词汇公开 + 引擎入内）获采纳，命名定为 `bald/api` + `bald/requestmetrics`。
>
> **5 批拓扑迁移**（`daa43e41` / `8aeadeb1` / `6a1d6e3c` / `3a886a4e` / `7a3c527f`）：
> 30 个包全部离开 `pkg/`；引擎进 `internal/appkit`（**误用编译期显形**，这是 ADR-16 当时看不到的收益）；
> `pkg/metrics` → `requestmetrics`（与传输级 `metrics` 区分）。
>
> **过程中真实踩到的坑（都已修，且写进 ADR 迁移步骤）**：
> - sed 只扫 `.go` 漏了 `.tmpl` → e2e 的 `go mod tidy` 红
> - 全仓 sed 扫到 `bconf/gen/**/*.pb.go` 的**注释** → 生成物被改，`TestGeneratedMatchesProto` 红（还原生成物）
> - `layerOf` 是**最长前缀**：`segment` 同时出现在 api 与 compose（壳条目没删）→ 层违规
> - `forbid` 规则里的 `bald/pkg*` 失效 → 规则数 3→2（pkg→contrib 那条由层矩阵接管）
> - acceptance 表 6 行的 `dir=pkg` → `internal`
> - 分层守卫模板 banned 列表还写 `pkg/appkit` → 生成物守卫失效
>
> **消费者的真实缺口**（迁移后才暴露）：`StandardLoggerProvider`（生产码装饰 logger 的唯一入口）、
> `NewHarness`、`NewReconcileCtx` —— 补了 `app` 门面 4 项转发（v0.80.0，门面 25→29）。
> 消费者的局部变量 `app` 遮蔽门面包名 → 手写文件 import 用别名 `baldapp`；踩过一次
> 「`baldapp.Run(ctx)` 误替换实例方法 `app.Run(ctx)`」导致 e2e 死锁 5min。
>
> **终态**：`pkg/` 不存在；两条新判据 `TestPkgDirIsGone`（含 `docs/历史/` 豁免以外的全仓）
> 与 `TestNoPkgImports`（AST 只认 import 声明，生成物注释不误报）钉住回潮；facadegen 与
> 两条壳判据退役。**ADR-PKG 从 open-items 移除，只剩 CHECK-ARCH-SYNC（卡在仓外脚本）**。
>
> **两仓验证**：`consumer-verify v0.80.0` 绿、`consumer-runtime-verify` 六条全过（bald-admin `1d3b680`，
> 148 文件改动）。门禁：docscheck、archgate、lint 0、check-cites 0 阻塞、acceptance 33 腿 236 判据。

> **CHECK-ARCH-SYNC 关闭（2026-12-12）**：open-items 表**清空**——这是历史上第一次。
>
> 关闭方式值得记：差异真实（`globMatch` 尾部 `*` 段边界 vs 仓外脚本的裸 startswith），
> 但仓外 `check-arch.py` / go-gate 技能**全域搜索无结果**（本仓、`~/.loomy`、`~/.claude`、
> `~/.qoder`、`~/.config` 均无），本仓无从同步。于是按 ADR-PKG 同一办法：把不可达的一边
> 降级为「可选镜像」，把语义**发布成规范**（`.arch.json meta.glob_match` 改为本仓权威口径，
> 由 `TestGlobMatchSegmentBoundary` 钉死）。差异从「债务」降级为「其他实现的兼容性问题」。
>
> 判据随之第三次演进：open-items 下限 `3 → 1 → 0`。空表合法，但必须写「当前无开放项」
> 声明，否则判红——静默空表与被误删同形。四条验活夹具分别覆盖闭集外状态、空判据、
> 空表无声明、空表+声明通过。
>
> 现值：**开放项 0 条**。架构侧「助手可独立推进」的清单见底。

> **装配边界两个 PR（2026-12-12，`007d4c88` / `828b4e73`）**：按外部复评的建议范围，只做两件、
> 目录不动，其余（`planning/` 拆包、`app.App` 包装、`assembly` 补导出）留待本轮结果再评。
>
> **PR1 契约钩子批次所有权**（可独立合并/发布）：`resolveContractFaces` 在整批钩子成功前
> 持有已取得的清理函数；中途失败时由它释放并交还零值 `contractFaces`（调用方不会拿到
> 「部分所有权」句柄而二次关闭）。释放期出错用 `errors.Join` **附带**上报，原始钩子错误
> 仍可 `errors.Is` 认出。回归覆盖三种形态：HTTP 成功后 gRPC 失败、连续两个 gRPC 中第二个
> 失败、全部成功不提前关闭；变异「defer 永不清理」→ 两条 partial-failure 判据同时红。
> 既有两条判据（装配成功但启动失败 / 钩子全部求值后校验失败）都晚于这个失效点，覆盖不到。
>
> **PR2 启动消费计划**（`internal/appkit/assembly_plan.go`，三步：取得快照 → 推导计划 →
> 按计划构建）：
> - `compilePlan` 与 `assemble` 共用 `derivePlan`；`finalizeAssembly` 直接 `installPlan(ap.plan)`，
>   删掉末期 `planFrom` 重推——「预检展示的就是要执行的」从巧合变成构造。
> - 钩子产物与变体 WrapHTTP 写进**构建视图**（声明副本），原始声明不被写回；WrapHTTP 改
>   「推导期只登记、构建期套用」（推导期套 nil 会把 panic 留给第一个请求）。
> - 边界写进测试：无副作用的是「从快照推导计划」，不是「取得快照」；L3 段覆盖仍在预检
>   （不把运行期错误提前成装配期错误）。
> - 三条验收各配变异：预检执行钩子 → 红；构建重推计划（指针不同）→ 红；钩子写 `in.decl`
>   → 红。既有三条测试按新语义更新（GRPCSeesLoadedSegment 改断言「不回写」、
>   RollbackOnAssembleError 改名并改期望 0 次（更早 fail-fast）、ReapplyIsIdempotent 改断言
>   「登记 1 次」）。
> - 顺带恢复切分时丢掉的 `OnRole` fail-fast（放回 derivePlan 最前，预检与启动同处报错）。
>
> **未发版**：本轮是内部重构 + 一处行为改进（错误更早），`release-plan` 无发布触发项；
> 等复评后再决定是否随下一批发。另修一处上轮遗留：cli v0.26.0 的 ldflags 路径修复漏了
> `_example` 重派生（`1a740f62`）。
> **装配边界收口（2026-12-12，`5f583e29` / `796bc74d` / `387abf5e`）**：复评确认「预检不构建资源」
> 已成立，但要求先解决两处再拆 `planning/`。本轮按它给的顺序 1→2→3 收口，**目录仍然不动**。
>
> **1 钩子交接点**（`5f583e29`，可独立发布）：HTTP 契约钩子返回 `(nil, closeFn, nil)` 时——资源已建成、
> 面没接上——旧顺序「查 err → 查 handler==nil → 才登记 closeFn」把 closeFn 随拒绝一起丢了。改成
> err == nil 后**先接管 closeFn 再校验 handler**；批次所有权、`errors.Join` 附带上报、正常停机序不变。
> 判据 `TestContractFace_NilHandlerClosesHookResource`（计数恰好 1，不需 Run/Stop）；变异（校验挪回前面）→ 0 而红。
>
> **2 配置所有权**（`796bc74d`）：`derivePlan` 复制了声明却把 `in.cfg` 原指针交给反射写补丁的
> `applyVariantPatches`——调用方快照被改写（`app.env` dev→prod），同一对象推第二次起点已不是 dev，
> `variant-patch` 诊断凭空消失，补丁后校验失败还留下半应用配置。现在推导先 `proto.Clone` 出**本轮有效
> 配置**并全程只用它，产物新增 `assemblyPlan.cfg`，`compilePlan` 返回 `compiledPlan{plan, cfg, providers}`
> ——「计划 B + 配置 A」在类型上无法构造。**活契约仍是调用方那个对象**（flag 绑定与 `ApplyScope.Config`
> 都持它）：由构建阶段 `adoptEffectiveConfig` 显式装回（内容相同不动手，避免把已绑定的子消息指针摘空），
> 预检路径不构建因此永不改写快照；`syncBootstrap` / `hotReload` 改为落有效配置（原落 `candidate`）。
> 三条验收 + 两次变异各自复现红：`TestDerivePlan_InputSnapshotImmutable`、
> `TestDerivePlan_FailureLeavesSnapshotIntact`、`TestAssembly_BuildConsumesPatchedConfig`。
>
> **3 跨过 Run 的双快照**（`387abf5e`，带 `!`）：装配把 `plan := ap.providers` 捕获进执行闭包，而
> `syncBootstrap` 合并完整快照后 `installPlan(next)` ——段存在性 gate 在 `newProviderPlan`（L2），所以
> flag 层/契约源层新增一个段就能让 App **报告**一个永远没人构建的节点。裁决取「先补可观察行为」：
> 在执行受影响节点之前 `BALD-E104` 明确失败，点名新增/消失/形状改变的节点（比 phase/priority/segments/
> dependsOn/teardownAfter/reload/strategy，**不比 DesiredHash**——只改值必须照常生效），并给出两条出路
> （预装载可见层，或做成 `reload: reconcile`）。被否路线：把构造整体挪到最终规划之后（配置源本身是
> Provider 的产物，会造出「先有配置还是先建配置源」的循环）、放宽成告警（「展示了却没构建」是静默）。
> 判据 `TestRun_ValueOnlyChangeKeepsPlanAndBuild`（逐项核对活动计划节点 == 真实 Build 记录与终值）/
> `TestRun_TopologyChangeFailsBeforeBuild`（变异删掉检查 → Run 一路阻塞到超时，即旧行为）。
> 新码同步进 `errcode` 与错误码表；语义收紧在《稳定性分级》累积表登记，指南加 §1.1。
>
> **真实消费者 HEAD 级实测**（不是 build/vet 那层）：`bald-admin` 的 git worktree + 临时 `replace` 指向
> 本仓工作区，跑 `go test ./... -short` 全绿——含 `internal/bootstrap` 的装配路径 e2e
> （`TestAssemblyPath_ReadyAfterStart`，真 assemble + Run）与 `internal/apiserver/e2e`（54s）。它的 `config`
> 段源（nacos）供的是业务键，决定拓扑的段都在本地文件层，故 E104 对它惰性；worktree 已删、两仓未污染。
>
> **未发版**：`fix(appkit)!` 一条属语义收紧，须随下一批 minor 发布（0.x 的 breaking 由 minor 承载）并带
> 迁移段；另两条是缺陷修复。门禁全绿：build/vet、`go test ./... -short`、`-race ./internal/appkit`、
> `task lint` 0 issues、`task api-diff` 无差异、`task acceptance` 33 条腿 236 判据、docscheck。
> **`planning/` 拆包仍未做**——现在拆的是一条已被判据钉住的边界，而不是靠人记纪律。

> **推送后 CI 复评（2026-12-12，`25962d89` 之后）**：main 五块红，成因两类，与本轮三笔无关——
>
> **① 文档判据在干净检出里判红（已修，本笔）**：`test` / `race` / `published` 三块同一个根因
> `TestDocsRetiredSurfacesAreMarked`。该判据以 `_example/bald` 作「第二存在性根」，而它描述的
> `api/gen` 是 buf 产物、已 gitignore——跑过 codegen 的本地判绿，干净检出判红。两份 devel 文档
> 改成从仓库根锚定（`_example/bald/api/gen`，与该表既有写法同形，形状上不再落进「能力目录/子段」
> 的取意规则），并把这条写法约定连同复现证据写进判据注释。**验活是双向的**：干净 worktree 先复现
> 红（两处 `api/gen`）→ 修后判绿 → 本地（含生成物）同样判绿；docscheck/archgate 全量绿、
> `task check-cites` blocking 0、判据索引无漂移。
>
> **② govulncheck 可达漏洞（未动，等一句口径）**：`vuln` / `example` 两块红，全部命中同一批修复线
> ——GO-2026-7052/7051/7049/7039/7038/7037 只修在 **go1.27.5** 与 **golang.org/x/net v0.64.0**，
> 而作业 pin 的是 1.27.4、三个 module（`.` / `./cli` / `./cobramcp`）钉 x/net v0.60.0。1.27.5 已可取
> （实测下载成功）、v0.64.0 在 proxy 上可见，所以这是「该升版」而不是「无解」。没有顺手做的原因：
> 工具链 pin 由 `TestWorkflowGoVersionsAgree` 要求全作业一致（十余处一起动），x/net 升版跨三个 module
> 且要各跑一遍门禁——是一笔独立的依赖升版，且按惯例应与发版窗口同批记账，不宜塞进装配边界的尾巴。

> **推送后 CI 收尾 + 复评最后一条缺口（2026-12-13，`d6626fb2` / `eb631f1c`）**：两类改动，按
> 「先清红、再补判据」的顺序落地，`planning/` 仍不动。
>
> **① govulncheck 六条可达漏洞（`d6626fb2`，可独立发布）**：推送后 main 五块红，两类成因。
> 文档判据已在 `e8ec0567` 修好（干净检出把 `api/gen` 判成幽灵能力面）；剩下的 `vuln`/`example`
> 是依赖与工具链**双双**落后——六条漏洞（GO-2026-7052/7051/7049/7039/7038/7037）的修复线
> 只有 `golang.org/x/net@v0.64.0` 与 go1.27.5 两条。13 处 `go-version` pin 1.27.4→1.27.5，
> 四个 module 取 x/net@v0.64.0 后 tidy（连带 x/text 0.44、x/sys 0.50、x/tools 0.52）。
> 依赖面账目：nodes 1996→2005，其余四项不变；+9 全是 x/ 族**同模块多版本并存**（x/net 在图里
> 同时有 0.61/0.63/0.64 作为中间 require 边），无新增模块名、无新增直接依赖，四条拆模块触发线
> 均未触及。取证：go1.27.5 下五个 module `govulncheck` 全绿。
>
> **② 静态链所读的段（`eb631f1c`，`fix(appkit)!`，须随下批 minor + 迁移段）**：复评留的
> 最后一条可观察缺口——契约钩子在构建阶段把 `server.*.middleware` 求值成链，链不再重造；
> 配置源层/flag 层要到 `syncBootstrap` 才合并，于是「后加载层改写这两个段」此前静默（配置
> 里写着限流、进程里没有链）。处置与《启动拓扑定型》同一条哲学：冷启动 `BALD-E207` 明确失败，
> 热更 `BALD-E206` 拒绝候选；**范围刻意只收这两段**（其它段被源层覆盖照常生效，有判据钉住）。
> 四条判据 + 三条变异验活（各自只打红对应一条）。
>
> **一条可复用的判据：消费者 e2e 的「no such table」是成员侧既有 flake，不是本仓回归。**
> 现象：替换到本工作区后 `internal/apiserver/e2e` 整包红（languages/roles/role_policies 表不存在），
> 但单测过滤跑同一批用例是绿的。分三步定性：① 同一工作树**未替换** v0.80.0 跑 3 次 → 0/0/9；
> 本改动 3 次 → 0/9/0（同一失败类、同一量级）；② 单用例 `-run` 过滤绿、整包才红 →
> 顺序/共享状态相关；③ 在测试里加一条探针查询即整包转绿 → 时间敏感。结论：`file::memory:?cache=shared`
> 的池化竞态（成员侧 `openDB` 注释已记录该竞态与单连接缓解），不据此判本仓红。**教训**：跨仓验证
> 遇到整包红时，先用「未替换基线跑 N 次」取失败率，再决定是不是自己引入的——只看一次红会误判。
>
> **门禁**：build/vet、`go test ./... -short`、`-race ./internal/appkit`、`task lint` 0 issues、
> `task api-diff` 无差异、`task acceptance` 33 腿 236 判据、docscheck（码表/围栏/依赖预算）全绿；
> 判据索引无漂移（`internal/appkit` 的判据不进派生索引）。
>
> **发布 bald v0.81.0（2026-12-13，`c900d439`）**：`v0.80.0..HEAD` 共 16 个提交，`release-plan`
> 定级 **minor**（新增 2 个导出声明 `errcode.CodeStartupTopology` / `CodeLateLayerRewroteChain`，
> 删除面 0），本批含 2 条 `fix(appkit)!`，属 0.x 的 breaking 由 minor 承载。
>
> **CHANGELOG 手写迁移小节**（工具只从 `BREAKING CHANGE:` 页脚生成，本批两条提交正文详述、
> 页脚缺省）：① 终态快照改变节点集 → `BALD-E104`；② 后加载层改写链已读的 middleware →
> `BALD-E207`（热更侧 `BALD-E206`）。两条的共同迁移动作是「把决定执行形状的配置放进预装载
> 可见的层」，只改值的覆盖不受影响；并注明本批同带的依赖升版要求 `go mod tidy` + go1.27.5。
> 稳定性分级「已发生的语义收紧」表的两行由「未发版」改为 `v0.81.0` 并带实现提交号。
>
> **发布四步**：`release-plan`（HEAD `70a02d6a`）→ `release-sync --write`（`_example/bald`、
> `cobramcp` 的 require → v0.81.0）→ `release-changelog --write` + 手写迁移 → `release-tag
> --apply --push`。中途被「HEAD 比计划多出非发布改动 docs/参考/稳定性分级.md」拦了一次——
> 那是计划在改文档之前算的，按纪律**重跑 plan** 而不是绕过。
>
> **cli 不进批（判据，不是遗漏）**：`cli/go.mod` 的 require 按工具宿主延期口径在 tag 落地后
> 单独归位（`ef40c68c chore(deps): cli 归位 bald v0.81.0`）；重跑 plan 得「自上次 tag 以来没有
> 需要发版的提交」——`chore(deps)` 属 `nonReleasingTypes`，且这次升版未改变 cli 的用户可见行为，
> 故按「不为记账凑空补丁」的口径不发 cli。生成树锚点 `defaultLibVersion` 维持 `v0.68.0`：它满足
> 「已发布且不超前」的判据，本批也没有模板要教的新符号，改它会让所有新生成树的 require 跳到
> v0.81.0（跨仓行为变化），不属本批范围。
>
> **发布后实证（四层）**：① 空目录 `go get github.com/kalandramo/bald@v0.81.0` + 编译跑一段
> 用 `errcode.CodeStartupTopology` / `CodeLateLayerRewroteChain` 的程序（输出 `BALD-E104 BALD-E207`）；
> ② `sh scripts/verify-published.sh` 全 module 按声明版本 build+test 通过；③ `task consumer-verify
> -- v0.81.0` → bald-admin `1d3b680` 在 v0.81.0 上 build+vet 通过（连带 x/net 0.60→0.64 等归位）；
> ④ CI run `49096301111` 首跑 `example` 红了、**同提交重跑转绿**（见下一条）。
>
> **flaky 定性：`example` 作业的 `bind: address already in use`（存量，非本批引入）**。证据：
> 同一提交 `ef40c68c` 重跑即绿；CI 日志里是 `testkit.FreeAddr`（bind→读端口→close，TOCTOU）
> 与另一台服务器同时取 `:0` 撞上同一端口（ws 先绑到 http 刚探测释放的 39499），随后 `:9092`
> （示例配置里 MCP 的固定端口）被前一个未停干净的应用占住，形成级联 5s 超时。它不进本批：
> 不改 tag（已发即不可改）、不放宽判据、不加 sleep。修法方向留给下一轮：要么框架侧支持
> 「接收既有 listener」，要么示例测试改成顺序取端口并在 bind 失败时重试一次——两者都要先
> 证明变异能稳定复现（`-count` 拉高 + GOMAXPROCS 变换），否则是拿 sleep 糊。
>
> **bald-admin 正式迁移到 v0.81.0（2026-12-13，`527ad61`）**：发布后消费者落位，仓内改动只有
> `backend/go.mod` / `go.sum`（12 + 36 行），**零代码改动**——v0.81.0 无删除面，两条语义收紧
> 对本工程都不在适用面上（证据见下）。
>
> **配套**：bald v0.80.0 → v0.81.0；`bconf` 维持 v0.35.0、`cli` 维持 v0.26.0（本批未发版）。
> x/ 族随 bald 归位（crypto 0.57→0.60 / net 0.60→0.64 / sync 0.24→0.25 / sys 0.48→0.50 /
> text 0.42→0.44），其中 `x/net v0.64.0` 是依赖面的修复线。**bald-admin 的 `vuln` 作业此前连续三笔红
> （`9eac4cb5` / `f37d2014` / `1d3b6801`），根因分两层**：依赖侧是 `x/net v0.60.0`（随本次升级修好），工具链侧是 stdlib 六条
> （GO-2026-7052/7051/7049/7039/7038/7037）只修在 `go1.27.5`——**依赖升版覆盖不到**。
> 迁移后首跑（run `49099172005`）`vuln` 仍红，正是这一层露出来；补 `942e3dc` 把 go 指令提到
> 1.27.5（该仓 CI 用 `go-version-file` 读 go 指令，单点口径）后转绿。
>
> **两条 breaking 的适用性判定（不是「应该没事」，是各自核过）**：
> - `BALD-E104` 启动拓扑定型：本工程拓扑段（`server.*` / `database.sql` / `registry.*` …）全部
>   在本地配置文件层；`config.nacos` 是**最低优先级**层，只补本地未定义的键（`bald-admin.yaml.example`
>   的 `config` 注释即此口径），不引入拓扑段。仓内 `configs/bald-admin.yaml` 只有 `app.name`，
>   说明部署侧供的是全量本地文件——这条前提若被改动（把拓扑段挪去 nacos），E104 会明确报错，不会静默。
> - `BALD-E207` 静态链段冻结：grep `WithHTTPContract|WithGRPCOptionsContract` **零命中**，中间件链由
>   `bundle.FromMiddleware` 经段 Provider 翻译，不在该检查面内。
>
> **门禁（CI 等价）**：build / vet / `gen app --check`（15 文件零差异）/ `go test ./... -short`（含 e2e）/
> `go test -race`（全部包，排除依赖外部服务的 e2e）/ golangci-lint v2.15.0（0 issues）。
> `gen domain --check` 需 buf，本机未装，按既有口径不在本仓 CI 等价腿内（bald-admin 侧由它自己的
> `buf-contract` 作业覆盖）。
>
> **运行期取证**（sqlite 临时环境，真起服务 + doctor）：healthz/readyz 200；无 token 401；登录 200 +
> JWT(638)；admin 访问 `/v1/user` 200；并发 120 请求零 5xx；热更换芯可逆；热更被拒 `BALD-E206` 可见；
> 停机 18ms 无残留；doctor 20 域 / 9 段全消费（3 条既有 warning：2 条已授权 override + opaque 预算）；
> 27 张表、种子 users 3 / roles 3 / languages 7 / tenants 3；审计落集 `subject=u-admin`→`tenant=t-default`、
> `subject=bob`→`tenant=t-other` 归属正确；跨租户隔离：bob（t-other，viewer）列表仅见自身 1 条，
> admin 作**平台上下文**见全部 3 条（与种子备注一致，非泄漏）。`consumer-runtime-verify` 6/6 通过。
>
> **CI 首跑闭环**：迁移提交 `527ad61` → run `49099172005`（`test`/`race`/`lint` 绿、`vuln` 红）；
> 工具链提交 `942e3dc` → run `49099959988` **全绿**（`test`/`race`/`lint`/`vuln`；`buf-contract`
> 按既有条件 skipped）。这也是「依赖升版」与「工具链升版」必须分开判断的一例：同一批公告里混着
> 依赖面与 stdlib 面，只看其一就会得出「升级了怎么还红」的错误结论。

> **example 作业 flake 收口（2026-12-13，`dc7ada2c` / `baf2d601`）**：`v0.81.0` 发布后 main 的 `example`
> 作业连续两次红在五个用例上。取第一次 attempt 的**原始**日志（重跑会把 `--log` 覆盖成成功那一次，
> 要用 `gh api .../runs/<id>/attempts/1/logs`）确认是两段根因叠在一起，而不是一条：
>
> **① 端口被抢（`baf2d601`）**：`testkit.FreeAddr` 是「bind :0 → 读端口 → 立刻关闭」，而示例契约里
> `server.sse.addr` / `server.websocket.addr` 写的是 `127.0.0.1:0`。实测那一轮 `websocket server listening
> addr=127.0.0.1:39499`，紧接着 `http listen 127.0.0.1:39499: bind: address already in use`——http 的
> FreeAddr 结果被进程内另一个 `:0` 绑定拿走了。**修法不是给 FreeAddr 加重试**（那只是把竞态摊开），而是让
> 套件里不再有进程内 `:0` 竞争者：`assignPortEnv` 把 grpc / http / mcp / sse / websocket 五个面全部显式
> 分配并钉在 env 层，四条起应用的 e2e（含三条直接 `appkit.Serve` 的）都走它。
> 判据 `TestStartRole_AllFacesLandOnAssignedPorts`（五面都连得上且就是分配的地址）；变异「不覆盖 MCP env」
> 实测红在 mcp 面，报错点名「退回了配置里的地址」。
>
> **② MCP 监听器泄漏（`dc7ada2c`，框架缺陷）**：一次启动失败之后，后面 4 条用例全都报
> `mcp: listen on ":9092": bind: address already in use` 并伴随 `already stopped` 然后 `started` 的矛盾顺序。
> 成因：appkit 的启动失败路径是 cancel → stopAll → `g.Wait`；Stop 到得比 Start 的绑定早时只看得见
> `started=false`，打一句 already stopped 返回；MCP 的 Start 在 `ctx.Done` 上直接 `return nil`，**不关自己
> 刚绑的监听器**（http / grpc / sse / websocket 各自都有自清理或 inShutdown 兜底，只有 MCP 没有）。
> 判据 `TestServer_StopBeforeStartLeavesNoListener`（取消先到 → Start 必须自己关，"端口可再 bind"），
> 修前确定性复现 `bind: address already in use`，修后连跑 20 次稳定。顺带把 Stop 的 `started` 交接改成
> CAS——停机现在有两条到达路径（stopAll 与 Start 收尾），Load+Store 会让两边都做一遍关闭。
>
> **两点只在本轮出现的观察**：`server.gateway.addr` 与 `server.http` 是两个段，把 http 面也钉到网关地址会让
> 两个消费者抢同一端口（试过，当场 bind 冲突）；Linux 上「刚释放的端口被紧接着的 `:0` 拿走」在 macOS 上
> 复现不出来（本地 0/200），所以这一段没有本机可跑的红绿对照——证据取自 CI 那行原始日志，修法不依赖
> 概率（直接消除竞争者）。门禁：build/vet、根 `go test ./... -short`、`-race ./transport/mcp`、`task lint`
> 0 issues、`task api-diff` 无差异、`task acceptance` 33 腿 236 判据、docscheck、example 默认形态与
> `-tags grpcgw` 两态（grpcgw 连跑 6 次全绿）。**未发版**：随下一批发布。

> **发布 bald v0.81.1（2026-12-13，`351161b5`）**：`v0.81.0..HEAD` 共 6 个提交，`release-plan`
> 定级 **patch**（无新增/删除导出面），核心是一条真缺陷修复 `dc7ada2c`（MCP 启动失败泄漏
> 监听器）+ 一条同批 CI 红的触发段修复 `baf2d601`（e2e 端口显式分配）。无 breaking、无迁移
> 动作；`bconf` 维持 v0.35.0，`cli` 本批不发版（无模板/脚手架变更，`defaultLibVersion` 锚点
> 维持 v0.68.0）。
>
> **发布后实证四层**：① `/tmp` 空目录 `go get @v0.81.1` 跑一段探针——先 `Stop` 再带已取消
> ctx 的 `Start`，同端口能再 bind（`published probe ok`），**证明发布物真含这条修复**，不是
> 「tag 打了但内容没进」；② `verify-published.sh` 全 module 按声明版本 build+test 通过；
> ③ `task consumer-verify -- v0.81.1`：bald-admin `942e3dc` 上 build + vet 通过；
> ④ 消费者正式迁移提交 `03ba96e`（`backend/go.mod`/`go.sum` 各一行，零代码改动）——本品没有
> MCP 面，这条修复对它惰性，升级价值是「依赖面停在已修版」。
>
> **为什么只发 patch 而不是攒着**：`dc7ada2c` 改的是「启动失败之后进程里还留着监听器」这条
> 可观察后果，用户侧唯一可感知的变化就是它；按「有价值的改动别裹进 chore」的纪律，它值得
> 单独一个 tag，而不是等下一批行为变更一起发。
>
> 门禁：`task lint` 0 issues、`task api-diff` 无差异、`task acceptance` 33 腿 236 判据、
> docscheck、`go test ./... -short`、`-race ./transport/mcp`、example 默认与 `-tags grpcgw`
> 两态。账目回填后发现 `release-tag --apply` 要求工作区完全干净——本轮无仓外目录落进仓库根，
> 未触发。

> **外部评审复核：静态链段冻结按面收窄 / 启动候选先行的提交时点 / 拓扑比较纳入 Kind（2026-12-14，`9d15b534` `ee174fc9` `8371d530`）**
> 按 main 做静态复核（未运行测试、未核分支头 SHA），三条断言逐条读代码核实后全成立，本轮只做这三项。
>
> 1. **跨协议误拒（`9d15b534`）**：`buildFromPlan` 用「有没有任意钩子」判快照，一满足就
>    连两面 `middleware` 一起冻，`consumedContractSegmentsDrift` 与变体预检
>    `patchSnapshot.verify` 也无条件比两段。用户侧后果很具体：只注册 HTTP 钩子的服务，
>    远程层调 `server.grpc.middleware` 会以「HTTP 链已定型」被 `BALD-E207` 拒绝，而那条链
>    根本没被钩子造过。修法是 `contractFaceConsumption` 成为唯一的面选择来源，快照分记
>    `httpConsumed` / `grpcConsumed`，冷启动、热更、变体预检共用；标记不取「段值是否为 nil」
>    ——钩子读到 nil 与「没有这一面的钩子」是两件事。顺带改正变体预检文案（预检时链还没建，
>    「was already built」不成立）。
> 2. **启动拒绝前先写活契约（`ee174fc9`）**：`syncBootstrap` 先 `Unmarshal` / flag 覆盖 /
>    刷新身份，之后才做段检查、`compilePlan` 与拓扑定型；函数注释承诺的「拒绝的那一轮不改
>    活契约」只成立后半句。修法是候选先行：全部检查在 `proto.Clone(cfg)` 上做，通过后才把
>    同一轮合并落到活契约、刷新身份、装计划。候选初始内容是**活契约的克隆**，不是照抄热更
>    的「从默认值重建」（冷启动语义是「在预装载基线上合并」）。合并仍落在活契约对象上，
>    无变体补丁时不触动子消息指针。
> 3. **拓扑比较缺 Kind（`8371d530`）**：执行侧确实读它（`syncBootstrap` 按 `Kind=="logger"`
>    落盘已应用摘要、热更/协调按 Kind 区分 logger 与 component），同 Key 换 Kind 就是两套
>    节点表把同一节点当两种东西。Kind 进比较，`DesiredHash` 仍不入表（否则只改地址 / 超时
>    这类合法覆盖会被当拓扑变化拒）。
>
> **判据与变异验活**：新增 `TestRun_LaterLayerOtherFaceMiddlewareStillStarts`（两个方向各一条
> 子用例）、`TestContractFace_PatchGuardScopedToConsumedFace`、两条
> `TestStartupTopologyDrift_*`，并把「拒绝后 `proto.Equal(cfg, before)`」加进
> `assertStartupRejected` 与 `TestRun_TopologyChangeFailsBeforeBuild`。五次变异逐条确认真红：
> 比较无视 consumed 标记 → 跨面两条红；面选择退回「有任意钩子即两面」→ 新增两条红而既有的
> 正向 / 无钩子两条不动；候选退回 `cfg` 本身 → 两条 E207 子用例与 E104 用例都红在新断言上；
> 去掉 Kind 比较 → Kind 那条红；把 `DesiredHash` 并入 → 值变化那条红。
>
> **没做的（评审建议里刻意不做的）**：`planning/` 不拆、不加公开 API、不动 `DesiredHash`。
> 门禁：`task lint` 0 issues、`task acceptance` 33 腿 236 判据、docscheck、根 `go test ./... -short`、
> `cli` 全量测试、`-race ./internal/appkit/... ./assembly/ ./app/...`；三笔提交各自单独
> checkout 到 worktree 复验 build + vet + 对应判据。**未发版**：随下一批发布。

内容由AI生成

---
AIGC:
  Label: "1"
  ContentProducer: 001191340100MA8QP9WJ5400000
  ProduceID: 4fc9e130-96dd-4d93-866d-264d7f7ede9a:95f4953c-8f1b-4e40-9b80-3fe085658cc0
  ReservedCode1: ""
  ContentPropagator: 001191340100MA8QP9WJ5400000
  PropagateID: 4fc9e130-96dd-4d93-866d-264d7f7ede9a:95f4953c-8f1b-4e40-9b80-3fe085658cc0
  ReservedCode2: ""
---
