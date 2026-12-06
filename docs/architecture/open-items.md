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
| SHUTDOWN-STOPPED-LOG | 停机收尾的 `appkit stopped` 落在装配前那把 logger 上，配置后端看不到（`stopAll` 阶段 5 末尾 `logSlot.restore()` 先恢复全局 logger，之后才打这一行） | 待修 | 2026-12-06 CI `consumer` 作业实测：SIGTERM 后 rc=0、日志有「received signal」、无「stopped」；关闭判据：`scripts/consumer-smoke.sh` 的停机腿可直接断言日志含 `appkit stopped`（现在只能断言 received signal），或明确记录「收尾日志不进配置后端」为设计口径并同步到用户文档 |
| BUF-CRUD-BUILD | `TestGenProto_CRUD_BufBuild` 在本机 buf 上因 `google/api/*` 与 `buf/validate/*` 被两个 BSR 模块重复引入而失败（`field number ... used more than once`） | 待修 | 基线 `f4fb4f2a` 复现，与 Q1 文档排期无关；关闭判据：`cd cli && go test ./internal/codegen/ -run TestGenProto_CRUD_BufBuild` 在本机 buf 上绿（CI 无 buf 时该腿 Skip，故长期不可见） |

## 维护纪律

- 关闭一项：从本表**移除**该行（不是改状态为「已修」——已修项不入开放清单），
  并在对应排期文件回填提交号。
- 新增一项：须同时给出来源文件与关闭判据；状态只能取闭集四值之一。
- `docscheck` 校验：状态闭集 + 每行有来源与判据列 + 本表至少一项（防空表静默绿）。
