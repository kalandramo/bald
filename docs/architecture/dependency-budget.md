# 依赖面基线

> **这份文件要回答的问题**：这次改动让依赖面涨了多少？
> 没有基线时，答案只能靠感觉；有了基线，「加一条直接依赖」就是一次可 review 的 diff。
> 数据由 `sh scripts/dep-budget.sh --stable` 生成，`internal/docscheck` 的
> `TestDependencyBudgetMatchesSnapshot` 逐行对账——改了依赖不改本文件即判红。

## 1. 为什么是这几个量

报告 §3.8 指出的风险不是「依赖多」，而是「依赖多且无人记账」。挑指标的标准是
**可比、可解释、且与用户成本直接相关**：

| 指标 | 用户感知的对应物 | 为什么不是别的 |
|---|---|---|
| 直接 require 数 | 你 `go get` 之后 `go.mod` 里多出来的行数 | 这是作者主动选的依赖面，评审时唯一能逐个质疑的层级 |
| 传递模块节点数 | `go mod download` 的网络与磁盘成本 | 节点数比边数稳定（边数受同一模块多版本影响），可作为「依赖图有多肥」的单一数字 |
| `go.sum` 行数 | 供应链审计面（每个 hash 都可能被要求核对） | 与节点数不完全等价：同一模块多版本会各占两行 |
| 可达漏洞数 | 你要不要紧急升级 | 用 govulncheck 的「代码可达」口径，不用 CVE 总数——后者会把用不到的库也算进来 |

## 2. 基线快照

采集口径：根模块（`github.com/kalandramo/bald`）。
刷新方式：`sh scripts/dep-budget.sh --stable`，把输出整段替换下面的围栏。

```dep-budget
module-graph-nodes 1996
module-graph-edges 6382
require-direct 63
require-indirect 248
go.sum-lines 1748
```

> 采集时的提交与工具链不写进围栏：它们随每次提交变化，写进去会让判据永远红。
> 需要追溯「哪个提交引入了涨幅」用 `git log -p -- go.mod go.sum`。

## 3. 怎么读一次 diff

- **直接依赖 +1**：这是一次架构决定，不是顺手。要看它换来什么能力，以及能否
  只放进子包（`contrib/*`、`transport/*` 的后端各自成包，不装就不用付）。
- **节点数 +N 但直接依赖没变**：说明某个包的传递依赖变胖了。优先查是不是引入了
  会拖进 k8s / 云 SDK 全家桶的库。
- **`go.sum` 行数涨得比节点数快**：同一模块出现多版本，通常是某个后端钉了旧版。
  这类分裂最终会变成编译期的 ambiguous import 或运行期的行为差异。
- **可达漏洞数 > 0**：`task vuln` 会同时红，先修再谈基线。

## 4. 不在这里量的东西

| 量 | 去哪看 | 为什么不放这 |
|---|---|---|
| 冷构建耗时 | `sh scripts/dep-budget.sh`（advisory 段） | 墙钟受机器负载支配，同提交两次能差一倍；做成判据只会被人加 `continue-on-error` 废掉 |
| 最小消费者二进物体积 | `scripts/consumer-smoke.sh` 输出的 `svc-binary-bytes` | 只有在**生成树 + 裁剪后的依赖图**上才有意义；在这里造一个假的最小 main 等于测了个不存在的东西 |
| `_example/bald` 的依赖面 | 同上（示例是 consumers 的一员） | 它有 `replace` 指向仓内，不反映发布形态 |