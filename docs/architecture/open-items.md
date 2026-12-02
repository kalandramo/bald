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
| R-9 | 治理资产净值转负 | 进行中 | `architecture-review-20261130-remediation.md` §批 E；本清单即其第 3 条修正动作的产物 |
| R-10 | 守卫与文档漂移三条 | 待修 | 同上 §R-10a/b/c；三条均已回读验真 |
| S-1 | `Bind` 重复 prefix 无去重 | 待修 | 同上 §批 F；构造期返回稳定错误而非 pflag panic |
| S-2 | `health.Check` 慢 checker 滞留 | 待修 | 同上 §批 F；按时返回 + 可观测诊断 |
| S-3 | 派生停机预算冻结 | 待修 | 同上 §批 F；重算或冻结成文 + 机器判据 |
| S-4 | `preloadContract` 未传严格契约 | 待修 | 同上 §批 F；同一笔误在预检与启动均判红 |
| S-5 | broker 族无共享 kernel | 待修 | 同上 §批 F；抽取或书面裁决 + 可复跑 dup-clone 口径 |
| ADR-6 | 远期 proto 裁剪（21 面 + reserved） | 挂账 | `architecture-debt-remediation.md`；规格已冻结，随下一个大版本第一动作 |
| ADR-PKG | `pkg/` 改名 | 挂账 | 同上；ADR-16 永久挂账，不重开 |
| NACOS-SNAPSHOT | §7.13 第二面：快照把限流静默成「配置没变」 | 挂账 | `risk-review.md` §7.13；唯一开关 `DisableUseSnapShot` 会删离线快照能力，owner-gated |
| CHECK-ARCH-SYNC | `globMatch` 段边界与仓外 `check-arch.py` 的裸前缀语义差异 | 待同步 | `.arch.json meta.glob_match` + R-8 实施记录；脚本在用户技能目录不在本仓，同步前以 Go 判据为准 |

## 维护纪律

- 关闭一项：从本表**移除**该行（不是改状态为「已修」——已修项不入开放清单），
  并在对应排期文件回填提交号。
- 新增一项：须同时给出来源文件与关闭判据；状态只能取闭集四值之一。
- `docscheck` 校验：状态闭集 + 每行有来源与判据列 + 本表至少一项（防空表静默绿）。
