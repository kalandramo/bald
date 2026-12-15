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
module-graph-nodes 2005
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
| 外部消费者构建与链接成本 | `scripts/consumer-smoke.sh` 输出的 `build-dependencies`、`selected-modules`、`svc-binary-bytes` 与 `linked-symbols` | 在生成树与发布依赖上量包闭包、MVS 模块选择、二进制体积和关注集成的链接符号；工具链、平台与消费者负载相同时才可比较 |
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

外加一条定性触发：未启用的可选集成仍进入消费者构建闭包或最终链接产物。用 `go list -deps` 确认包闭包，再用 `go tool nm -size` 检查链接符号；`go.sum` 中的 zip 哈希只说明曾校验模块内容，不能证明代码已编译或链接。

> 上一轮曾把 400 与根模块的 1748 行误当同一口径（误判「触发线已失效」）。两者量纲与范围都不同：1748 是**行数**且是**根模块**，400 是**模块数**且是**最小消费者**——266 < 400，线仍然有效。这条误读本身就是「为什么要把口径写进表」的理由。

> 另：上一轮把「> 20 真编译模块」写进了结论段但没进快照。它才是用户成本的直接度量（当前 13），补入表格。

> 这些阈值都写成了可执行的量，不是「感觉大了再说」——这正是第 1 节说的「把代价变成一次 diff」。

## 6. 当前消费者复核（2026-12-15）

第 5 节保留为历史测量记录，其中 `./app` 自身的 13 个第三方模块不能代表完整生成服务的构建成本。当前按[框架设计目标 G4/G6](../devel/zh-CN/框架设计目标.md)使用仓外消费者复核：G4 最小 HTTP 生成树有 567 个构建包、51 个构建闭包模块和 471 个 MVS 模块；接入 G3 用户组件后的固定 smoke 负载为 568 个包，后两项不变。构建闭包模块数含消费者自身与 bald 模块，不能直接与历史第三方模块阈值比较。

当前 smoke 在 Go 1.27.4、darwin/arm64 上使用已发布 bald v0.81.1、`GOWORK=off`、零 `replace`。没有声明 circuit breaker 或 CRUD viewer 的默认 HTTP 服务，仍因 bundle/gin 和认证桥接的静态导入而链接 Sentinel、Prometheus client_golang 与 viewer；具体符号基线统一记录在 G6。该证据已触发边界复核，不能继续用“可选包不 import 就不编译”概括这三条依赖。

当前四个发布 module 先保留。G6 继续比较可选集成隔离方案与兼容迁移成本；新增 module 必须实测减少消费者实际依赖，并说明独立版本与发布成本。删除自动 viewer 注入或改变显式熔断行为，不能作为无行为变化的依赖优化处理。脚本输出目前用于测量，未把跨平台二进制体积或符号计数设为固定失败阈值。

比较候选库时，使用 `BALD_LIB_VERSION=<版本或提交引用> sh scripts/consumer-smoke.sh`。脚本输出实际解析的 `library-version`，随后对同一消费者执行构建、依赖统计、业务请求与组件生命周期验证；全程关闭 workspace，并断言消费者没有 `replace`。默认不设置该变量时仍验证生成器的固定依赖。候选提交必须能由 Go 模块解析取得，本地未提交的库改动不纳入该结果。

2026-12-15 补充四组临时模块快照实验，源码基线为 `7231272c`，Go 1.27.4 / darwin/arm64 / `-trimpath`。同一次实验里隔离 Sentinel 与 viewer 两条 import 边，使默认 HTTP 消费者从 568 个构建包、51 个闭包模块、471 个 MVS 模块降至 517 / 40 / 341，二进制由 43,600,258 降至 40,618,658 字节。MVS 的减少全部出现在 Sentinel 隔离组，viewer 单独隔离时 MVS 仍为 471。该实验没有修改 root require；结果说明仅凭根 module 的 require 无法推断消费者 tidy 后的模块选择，新增 module 也不是减少默认依赖图的先决条件。

实验命令如下，四组顺序运行，请勿与其他占用 8080 的消费者 smoke 并发。脚本使用本地文件代理、独立模块缓存与等长合成版本号，保存临时源码、隔离补丁、消费者脚本/教程、日志和 `results.json`。不指定 `--ref` 时使用 HEAD；源码结构不再满足隔离方法时会失败，需重新审阅实验方法。

```bash
GOTOOLCHAIN=go1.27.4 python3 scripts/consumer-isolation-probe.py --ref 7231272c
```

这些变体移除了自动 viewer 注入，并将熔断构造替换为错误，因此只量化依赖边的潜在收益，**不兼容、不可发布**。本地代理不证明发布代理可用；仅使用无认证 HTTP 负载也不证明认证、viewer 与显式熔断兼容。详细分组数据和后续四类兼容消费者要求见 G6；正式隔离实现尚未完成，继续保留四个发布 module。
