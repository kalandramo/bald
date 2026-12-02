# race 覆盖差额清单（承诺 vs 实跑）

> 建立于 2026-12-02（R-7）。口径：仓库对外承诺的是「竞态门禁覆盖全部模块」，
> CI 实跑的是 `scripts/race.sh` 的 `go test -short -race`（逐模块、逐包）。
> 本清单把两者的差额逐项列明，避免「承诺全量、实跑一腿」的口径漂移。
> 机器判据：`internal/docscheck` 的 `TestRaceCoverageGapEnumeration` 校验本文件
> 与 `.github/race-skip.txt` 同源，缺项即红。

## 一、未进 race 的作业腿（按运行形态）

| 腿 | 入口 | 为什么不在 `scripts/race.sh` 范围内 |
|---|---|---|
| 主测试（`-short`）的拼接与覆盖合并 | `.github/workflows/ci.yml` 的 `test` 作业 | 同一批包在 race 腿里另跑一遍 `-short -race`；覆盖率 profile 只在 `test` 腿产出，race 腿不重复上传 |
| 非 `-short` 集成用例 | 同一 workflow（`ci`）的 `integration` / `integration-kubernetes`（已下线）等作业 | 需要外部服务（etcd / consul / redis / nacos）与真端口；`-race` 下时序被放大，且这些用例等信号、可能长挂 |
| `_example/bald` e2e 与装配骨架 | 同一 workflow（`ci`）的 `example` 作业、`task example-e2e` | 需 buf 生成 proto Go 产物并启动真实进程；不在根/子模块的 `go list ./...` 包集合内 |
| 生成树验收（`TestTree_EndToEndTimed` / `TestTree_AuthzClosedLoop`） | 同一 workflow（`ci`）的 `test` 作业单独一步 | 非 `-short` 用例，`scripts/race.sh` 的 `-short` 过滤器天然排除 |
| proto 契约与非 short 单元测试 | `task acceptance` 系列 | 以生成物/协议一致性为目标，不属并发路径，且依赖 buf/protoc 前置 |

结论：`-short -race` 覆盖的是**可由 Go 测试驱动且不需要外部服务/生成前置**的包；
其余腿的差额是本表列明的形态差异，不是遗漏。

## 二、整包豁免（口径与代偿）

格式与消费方：`.github/race-skip.txt` 的 `./<包目录>` 前缀条目；`scripts/race.sh`
按「等于前缀或落在其下」整包剔除。

| 包前缀 | 覆盖的包 | 豁免理由 | 代偿机制 |
|---|---|---|---|
| `./log/aliyun` | `log/aliyun`、`log/aliyun/contract` | aliyun-log-go-sdk v0.1.131 的 `ProducerMonitor.wg` 在 `Start()` 起的 goroutine 里才 `Add(1)`，与 `Close()` 的 `Wait()` 并发；SDK 自身 WaitGroup 用法错误，bald 侧无可修点。实测 `TestLogger` / `TestLog` / `TestMappingOffline_AllSixRowsReachWire` 等构造+Close 用例均会偶发踩中 | 本清单逐项登记 + docscheck 同源判据；上游 SDK 升级后手工重跑两包 `-race`，能过即摘除豁免 |

**为什么撤回「块数自愈」承诺**：原先 race-skip.txt 声称「有人把 bald 侧竞争
引进来时块数会超过 1+1，那时该修的是 bald」。但整包剔除后这两包**永不进 race**，
块数恒为 0，那条判据没有触发路径，属于空头承诺。2026-12-02 曾尝试收窄到用例
粒度（`-skip` 精确排除触发用例），实测跳过 `TestLogger` 后 `TestLog` 仍踩同一
SDK 竞态——竞争在 SDK 的 Start/Close 路径上偶发，几乎每个构造 logger 再 Close
的用例都可能触发，用例级豁免不可靠。因此改为诚实口径：整包豁免 + 本清单代偿，
不再写无法兑现的自愈承诺。

## 三、口径纪律

- 新增整包豁免必须在 `.github/race-skip.txt` 写明理由，并同步登记到本文件；
  仅写「上游竞争」不算理由，须指明竞争字段与调用路径。
- 整包豁免须附「实测哪条用例踩了哪块竞争、bald 侧为何无解」的证据；本文件
  是差额的唯一人读清单，`race-skip.txt` 是唯一机器消费清单，两者条目必须一一对应。
- 上游 SDK 升级后必须重跑豁免包的 `-race`；能过即从 `race-skip.txt` 与本文件
  同时摘除——这是整包豁免唯一的退出路径。
- 不允许通过给 `scripts/race.sh` 增加「整模块跳过」来回避竞争；清单为空或
  全部被剔除时，脚本按「闸门静默失效」判红。
