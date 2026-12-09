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

## 5. 发布单元拆分：实测数据与结论（2026-12-08，`8173d07e`）

> 回答的问题（排期 §6 候补 6）：根模块要不要按适配器拆成 6–10 个发布单元。
> 排期定的口径是「先看数据；无『某重型适配器明显拉高基线』就不拆」。下面是复核过的数据。

**三个量、三条命令**（都可原地重跑）：

```bash
# ① 基线：最小骨架自己需要的第三方模块数（去重后）
go list -deps -f '{{if .Module}}{{.Module.Path}}{{end}}' ./app \
  | sort -u | grep -v '^github.com/kalandramo/bald' | wc -l        # → 13
# ② 适配器独占：某适配器比基线多需要的模块数
for p in registry/nacos/contract oss/s3/contract metrics/otel/contract \
         contrib/store-gorm transport/kafka/contract cache/redis/contract; do
  printf '%-28s %s\n' "$p" "$(comm -23 \
    <(go list -deps -f '{{if .Module}}{{.Module.Path}}{{end}}' ./$p | sort -u) \
    <(go list -deps -f '{{if .Module}}{{.Module.Path}}{{end}}' ./app | sort -u) | wc -l)"
done
# ③ 消费者实态：bald new 的树 tidy 之后
cd /tmp/probe && bald new example.com/probe --dir . && go mod tidy
grep -c '^\t' go.mod                      # → 66（其中 61 是 indirect）
awk '{print $1}' go.sum | sort -u | wc -l  # → 266
```

**实测结果**：

| 观测 | 数字 | 读法 |
|---|---|---|
| 基线（`app` 自身的第三方模块） | **13** | 只做 HTTP+gRPC 的服务，模块面很轻 |
| `registry/nacos` 独占模块 | **45** | 最重的一个；nacos SDK 全家桶 |
| `oss/s3` 独占 | 18 | aws-sdk 分支 |
| `metrics/otel` 独占 | 16 | otel exporters |
| `contrib/store-gorm` 独占 | 13 | gorm 驱动 |
| `transport/kafka` 独占 | 5 | sarama/kgo |
| `cache/redis` 独占 | 3 | go-redis |
| 最小消费者 `go.mod` require | 66（61 indirect） | 根模块的所有直接依赖都进了图 |
| 最小消费者 `go.sum` 模块 | 266 | 其中重型者多为 `/go.mod` 哈希行 |
| 消费者的**编译**面 | 只有 otel 一家 | `go.sum` 里 sarama / aws-sdk 只有 `/go.mod` 行（不编译），nacos / gorm 完全不出现 |

**结论：不拆，保持单一根模块。**

理由按权重排：

1. **编译面没有被拉高**。用户不 import 的后端就不编译——nacos（独占 45 个模块）在最小消费者里**完全不出现**，sarama / aws-sdk 只有 `/go.mod` 哈希。真正编进去的只有 otel，而它是 `app.Standard()` 自带的可观测后端，不是「某个适配器偷偷拉高」。
2. **拆分的代价是扁平化刚消灭的那笔债**：6–10 个 go.mod 的版本配套矩阵、跨模块 `replace`、ambiguous import 风险（P0-9 实测过这条路是断的）。为一个**不编译**的依赖面付这个代价不划算。
3. 数字本身不到「明显拉高」的量级：266 个 go.sum 模块、63 个直接依赖，属于中型 Go 服务的正常范围。

**什么时候重新打开这个决定**（四条触发线，任一越过即复核）。注意四个量**不同口径**，不能横比——根模块数是维护成本，最小消费者才是用户实际付出的成本：

| 口径 | 量 | 当前 | 触发线 | 为何是这个口径 |
|---|---|---:|---:|---|
| 最小消费者 | `go.sum` 模块数 | 266 | **> 400** | 用户实际下载/解析的集合（含不编译的 `/go.mod` 行） |
| 最小消费者 | 真编译的第三方模块数 | 13 | **> 20** | 二进制体积与冷构建的用户体验 |
| 根模块 | `require-direct` | 63 | **> 80** | 框架自身的维护面（升级矩阵大小） |
| 根模块 | `go.sum` 行数 | 1748 | **> 2200** | 供应链审计面；与上面的 400 **不是同一个量**（行数 ≠ 模块数，根模块 ≠ 消费者） |

外加一条定性触发：出现「用户没 import、却真的被编译进二进制」的重型包（判据：消费者的 `go.sum` 里出现云 SDK / k8s / 大模型 SDK 的 **zip 哈希行**，而不只是 `/go.mod` 行）。

> 上一轮曾把 400 与根模块的 1748 行误当同一口径（误判「触发线已失效」）。两者量纲与范围都不同：1748 是**行数**且是**根模块**，400 是**模块数**且是**最小消费者**——266 < 400，线仍然有效。这条误读本身就是「为什么要把口径写进表」的理由。

> 另：上一轮把「> 20 真编译模块」写进了结论段但没进快照。它才是用户成本的直接度量（当前 13），补入表格。

> 这些阈值都写成了可执行的量，不是「感觉大了再说」——这正是第 1 节说的「把代价变成一次 diff」。