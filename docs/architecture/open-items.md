# 架构开放项清单（机器可读入口）

> R-9 立项目的：回答「还剩哪些架构债」不再需要读 6 份 / 3552 行文档。本文件是
> **唯一开放项入口**；已关闭项不在此登记（它们留在各自的历史账目里，按
> 「只追加不改写」保留）。状态列是**闭集**，`internal/docscheck` 的
> `TestOpenItemsClosedVocabulary` 逐行校验：出现闭集外的值即报红。
>
> 与本清单同源的账目：`architecture-review-20261130-remediation.md`（本轮修复
> 排期，逐条带关闭判据）、`risk-review.md`（历史风险登记，含 owner-gated 项）、
> `architecture-debt-remediation.md`（ADR-1…18 历史排期）。新增开放项须同步本清单。

## 状态闭集

| 值 | 语义 |
|---|---|
| `待修` | 已验真、有判据、未实现 |
| `进行中` | 已立分支或已写判据，尚未关闭 |
| `挂账` | 有明确裁决暂不修（owner-gated / 永久挂账 / 远期窗口） |
| `待同步` | 跨仓或跨实现的已知差异，等待对应窗口 |

## 开放项

| ID | 项 | 状态 | 来源与关闭判据 |
|---|---|---|---|
| ADR-6 | 远期 proto 裁剪（21 面 + reserved） | 挂账 | `architecture-debt-remediation.md`；规格已冻结，随下一个大版本第一动作 |
| ADR-PKG | `pkg/` 改名 | 挂账 | 同上；ADR-16 永久挂账，不重开 |
| NACOS-SNAPSHOT | §7.13 第二面：快照把限流静默成「配置没变」 | 挂账 | `risk-review.md` §7.13；唯一开关 `DisableUseSnapShot` 会删离线快照能力，owner-gated |
| CHECK-ARCH-SYNC | `globMatch` 段边界与仓外 `check-arch.py` 的裸前缀语义差异 | 待同步 | `.arch.json meta.glob_match` + R-8 实施记录；脚本在用户技能目录不在本仓，同步前以 Go 判据为准 |
| SEG9-A1 | allow 矩阵合法化的三对层双向边（engine↔families 7/42、kernel↔families 13/2、kit↔families 13/13） | 挂账 | `risk-review.md` §11 A-1；关闭判据：families→engine 包级导入边收口为 0（`go list` 数边复跑口径），随下一个大版本 |
| SEG9-A2 | 20 个 contract 包为 Provider 词汇整包 import `pkg/appkit`，`ApplyScope.App` 无编译期收窄 | 挂账 | 同上 A-2；判据：contract 包 import 收敛到窄词汇面，`find` 整包依赖数 = 0，属 API 形状改动随大版本 |
| SEG9-A3 | `Provider.Build` 返回 `any`、资源面按字符串键展开，写错子键编译器不响 | 挂账 | 同上 A-3；判据：产物落点类型化（泛型句柄直落），破坏性改动随大版本 |
| SEG9-A4 | 引擎↔适配器两个相反接线方向并存，std 壳与对偶常量 `driverGRPCGateway` 是其代价 | 挂账 | 同上 A-4；判据：接线单方向化（依赖 SEG9-A2 的窄接口先落地），对偶值改编译期对账 |
| SEG9-A5 | 一次计划编译做两遍冲突裁决 + 拓扑排序（J2 重复执行） | 待修 | 同上 A-5；判据：compile 路径复用 `newProviderPlan` 已序结果，`plan_compile.go` 无第二次 `orderNodes` 调用 |
| SEG9-A6 | `os.Args` 在装配路径被读四处，新增框架 flag 要记得喂齐所有扫描点 | 待修 | 同上 A-6；判据：入口单次扫描产出 args 值对象，`grep -c os.Args pkg/appkit/serve.go pkg/appkit/config_load.go` 归一 |
| SEG9-A7 | `Plan.Hash`/`inputHash` 吞序列化错误返回空串，空串进缓存键并被 doctor 当一致（J4） | 待修 | 同上 A-7；判据：摘要失败上抛或落不可相等哨兵，空串不再是合法摘要 |
| SEG9-A8 | Decl 用「值 + 旁路 set 位」表达三态（probe 路径/健康间隔） | 待修 | 同上 A-8；判据：改显式可选值对象，包内改动非破坏，新增可覆盖字段不再配影子 bool |
| SEG9-A9 | keywatch 分发串行性依赖 `bootstrap/config` 持锁跨回调的隐式上游不变量 | 待修 | 同上 A-9；判据：串行化显式搬回 appkit 分发层，或加静态守卫/测试钉住上游持锁语义 |
| SEG9-A10 | 段族表无 `logger`/`workflow` 行，接远端日志后端与 argo 仍须手写四件套 | 待修 | 同上 A-10；判据：补 `segment.families` 行 + `segment_test` 用例，指南 §2.2 与 assembly-r11 同步撤例外说明 |

## 维护纪律

- 关闭一项：从本表**移除**该行（不是改状态为「已修」——已修项不入开放清单），
  并在对应排期文件回填提交号。
- 新增一项：须同时给出来源文件与关闭判据；状态只能取闭集四值之一。
- `docscheck` 校验：状态闭集 + 每行有来源与判据列 + 本表至少一项（防空表静默绿）。
