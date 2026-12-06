# docs/历史/评审 — 评审原文

这里放**评审报告原文**。规则只有一条：评审当时写了什么，就留什么。

## 现存

| 文件 | 评审时间 | 基线 | 一句话 |
|---|---|---|---|
| [architecture-review-20261128.md](architecture-review-20261128.md) | 2026-11-28 | `main` @ `058f4756` | 增量评审 N-1…N-7 |
| [architecture-review-20261130.md](architecture-review-20261130.md) | 2026-11-30 | `main` @ `f0017d6f` | 独立复审 R-1…R-10 + 5 条次级观察 |
| [architecture-review-20261130-remediation.md](architecture-review-20261130-remediation.md) | 2026-11-30 | 同上 | 上述发现的修复排期（批次 A–F） |
| [onexai-gap-review.md](onexai-gap-review.md) | 2026-11-07 | — | 对照 OneX Harness 的 AI 化缺口 |
| [developer-experience-review.md](developer-experience-review.md) | 2026-11-11 | — | 用户视角体检 DX-1…17 |

## 不在这里的

`risk-review.md`（风险登记册）与 `open-items.md`（开放项入口）是**活跃制品**，住在 `docs/architecture/`：它们的条目状态随修复推进变化，不是历史快照。

## 新增评审的姿势

新评审写完后放这里，并在 `docs/architecture/README.md` 的「按问题找文档」表里加一行指向它。指向**修复排期**的，排期文件也放这里；但修复**执行过程中**的状态更新写在排期文件里（按事实改写状态短语），不改评审原文。