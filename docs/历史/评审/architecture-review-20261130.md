# bald 架构评审（2026-11-30）

> **基线**：`main` @ `f0017d6f`（v0.62.0）。评审前 `git fetch origin main`，`rev-list --left-right --count HEAD...origin/main = 0 0`，工作区 clean。
> **性质**：独立复审，不是对既有登记的复述。已修条目（C-1…8 / W-1…12 / AR-1…31 / N-1…N-7 / ADR-1…18 已落地段）不重报；「已登记但未落地」的条目按现值复核后单列。
> **方法**：四路只读取证（工程结构与门禁 / 装配内核与运行期 / 契约与生成链路 / 文档治理），主会话对下列 R-1…R-10 逐条回读源码或实跑统计验真；次级观察保留子代理证据并标明待复核。
> **证据等级**：【已验真】= 主会话回读源码或实跑命令；【子代理取证】= 子代理回读/实跑，主会话未逐条复核；【待复核】= 仅单向证据，关闭前必须验真。
> **判据**：`docs/devel/zh-CN/设计判据.md` J1–J9；架构边界以 `.arch.json` 与 `internal/archgate` 为机器口径。

## 总览

框架本体的分层、契约化装配、生成树自证与门禁链在同类 Go 框架中属上乘；本轮风险集中在三处：**门禁的自证与维度盲区**、**「声明放行但无接线/无回收」的同型缺口**、**治理文档体量反噬可维护性**。

| # | 发现 | 位置 | 严重度 | 证据 | 登记状态 |
|---|---|---|---|---|---|
| R-1 | MCP `Start` 立即返回 nil，后台 Serve 错误脱离 errgroup，假启动且注册死端点 | `transport/mcp/server.go:136-205`、`pkg/appkit/appkit.go:710-718` | 高 | 已验真 + 子代理实跑 | 新发现（asynq C-6 同族残留） |
| R-2 | `apiserver_dir` 无形状校验，路径穿越写出 owned 文件且 manifest 永不回收 | `cli/internal/codegen/appspec_gen.go:169-172`、`manifest.go:211-213` | 高 | 已验真 | 新发现（AR-11 未覆盖的输入） |
| R-3 | `broker.rabbitmq` 契约放行且有 Provider，CLI 零生成接线，启动期 L3 报丧 | `bconf/proto/bootstrap/v1/broker.proto:113-114`、`appspec_gen.go:195` | 中高 | 已验真 | 新发现（N-7 同型，落在 broker 族） |
| R-4 | CI「发布形态」只关 `go.work`，入库的 4 条本地 replace 仍吃磁盘代码 | `.github/workflows/ci.yml:57-62`、`go.mod:322` | 中高 | CI 侧已验真 | 已登记未落地（历史装载校验未进 CI） |
| R-5 | 停机预算是协作式的：`wg.Wait()` 与 `runHook` 无强制上界 | `pkg/appkit/appkit.go:881-894,932-940` | 中 | 已验真（wait 段）/ 子代理取证（hook） | 新发现 |
| R-6 | N-7「双向同源」实为单向；`HasBrokerKafka` 是第 11 个接线 flag 却在三条不变量之外 | `cli/internal/codegen/appspec_contract_transport_test.go:60-103` | 中 | 已验真 | 新发现（文档-代码漂移） |
| R-7 | 全仓唯一竞态证据是 `-short -race`；race 排除按整包剔除，自愈判据永不触发 | `scripts/race.sh:43-67`、`.github/race-skip.txt:30` | 中 | 已验真（脚本）/ 子代理取证（承诺口径） | 已登记未落地 + 新发现面 |
| R-8 | `archgate` 只判根模块包图；3 条 forbid 中仅 1 条有变异注入；tooling 全放行 | `internal/archgate/archgate_test.go:179-196,347-378`、`.arch.json:105-111` | 中 | 测试面已验真 | 新发现 |
| R-9 | 治理资产净值转负：CHANGELOG 67.9% 冗余、README 4 个矛盾快照、校验器跨平台不可复现且不入门禁、无开放项清单 | `CHANGELOG.md`、`docs/architecture/README.md:32-35`、`docs/architecture/tools/check_cites.py:34` | 中 | 已验真 | 部分登记（DX-19 / ADR-13 未落地） |
| R-10 | 三处守卫/文档漂移：AR-18 分类分支零测试、码值一一对应无断言、幻影符号引用 | `selector/circuitbreaker/circuitbreaker.go:36-45`、`berrors/code.go:3-9`、`pkg/middleware/bundle/bundle.go:530` | 中低 | 子代理取证 | 新发现；关闭前须验真 |

## 一、现状快照（实证基线）

| 指标 | 实测 |
|---|---|
| 发布单元 | 4 个（`.` / `bconf` / `cli` / `cobramcp`），另有第 5 个 `go.mod` 属独立消费者 `_example/bald`；`cli` 零 replace、只依赖已发布 tag |
| 源码规模 | 1099 个 `.go`，其中 545 个 `_test.go`（文件数占比 49.6%）；`pkg/appkit` 非测试文件 46 个 |
| 架构门禁 | `.arch.json` 六层互斥 + 3 条 forbid；`archgate` 144/144 归层；变异注入 1 组（3 条合成边） |
| 文档门禁 | `docscheck` 27 个判据实测绿；markdown 相对链接 0 破链；规范卡 26 张 / 215 条，与 `AGENTS.md:7` 一致 |
| 文档体量 | `docs/**` 57 篇 / 16760 行 / ~2.0 MB；`risk-review.md` 2081 行占 docs 字节 40.6%；`CHANGELOG.md` 3908 行 |
| 服务面接线 | 10 个 server 面在白名单 / `Has*` / `ServerSpec` / `projectServer` / `builderConsumed` / 模板 / 测试标记七列同源（N-7 已落地） |

> 环境限制：本机离线，`go list ./...` 在下载依赖阶段超时，**未取到包级总数**；本轮结论不依赖该数字。

## 二、发现详情

### R-1【高】MCP `Start` 违反 `transport.Server` 契约，失败脱离编排

`transport/server.go:15-16` 明确要求 `Start`「阻塞直到 ctx 取消或出错」；`pkg/appkit/appkit.go:710-718` 用 errgroup 把 `Start` 的非 nil 返回作为唯一的级联停机信号。

但 `transport/mcp/server.go:136-141`（stdio）与 `:186-195`（SSE/HTTP）把 `Serve` 放进后台 goroutine，错误只经 `setErr` 写入自己的字段；`:200-205` 置 `started=true` 后直接 `return nil`。后果：

1. errgroup 这一支以 nil 结束，`gctx` 不取消，其余 server 不会因 MCP 失败而停；
2. `waitForEndpoints` 只查 `Endpoint()`，MCP 在 Listen 成功后已定型 → 通过，死端点被注册进服务发现；
3. `s.err` 到 `Stop` 才读出，`stopAll` 阶段 2 对 `Stop` 的错误只记日志（`appkit.go:889-891`），不进 `Run` 返回码。

子代理实跑 `TestServer_StdioServeError` / `TestServer_HTTPServeError` 均 PASS，且日志出现 `Error reading input: ...`，说明「后台 Serve 已失败但 `Start` 成功」是**被测试钉住的现值**，不是偶发竞态。与 `.dev/smell.md` C-6 只修了 asynq（`asynq/server.go:351-407` 已有 Ping + errChan）相比，MCP 是同族唯一残留。

**关闭判据**：MCP `Start` 返回前建立错误通道，`Serve` 失败能在 `Start` 上产生非 nil 返回；`coverage_gaps_test.go:84` 的 `require.NoError` 断言按新语义改写；`appkit` 级联停机测试覆盖 MCP 面。

### R-2【高】`apiserver_dir` 路径穿越：任意目录写入 + manifest 永不回收

`appspec_validate.go:46-50` 的 `nameShapeRe` 注释已自述 AR-11 的攻击形状（`../../escaped` 写出 `--out` 且清单永不回收），但形状校验只落在 `meta.name`、`domains[].name`、`roles[].name` 三处；回归测试 `app_errors_test.go:280-307` 同样只覆盖这三个名字。

未覆盖的输入是 `layout.apiserver_dir` / CLI `--apiserver-dir`：`appspec_gen.go:169-172` 直接取 `GetApiserverDir()` 无任何校验，经 `appspec_build.go:82,86` 拼进 **owned 文件**路径；`manifest.go:211-213` 对 `..` 与绝对路径显式 `continue`（防御性跳过），意味着写出去的越界文件**永远不会被 `--adopt` 或 stale 回收**。写入侧 `iostreams.go:81-84` 的 `MkdirAll(filepath.Dir(path))` + `fsatomic.WriteFile` 无产出根边界检查（此段为子代理取证，关闭前须回读）。

**关闭判据**：`apiserver_dir` 与 `layout.root` 复用 `nameShapeRe`（或更严格的相对路径判据），拒绝 `..`、绝对路径与分隔符穿越；新增与 `TestValidateAppSpec_NameShapeRejectsTraversal` 同形的命令行/布局回归用例。

### R-3【中高】`broker.rabbitmq` 声明放行但零生成接线

`bconf/proto/bootstrap/v1/broker.proto:113-114` 中 `kafka=1` / `rabbitmq=2` 同为合法契约段，两者都有 `contract.AppProvider`（`broker/{kafka,rabbitmq}/contract/provider.go:24-33`，子代理取证）。但 CLI 只派生并接线 kafka：`appspec_gen.go:195` 有 `HasBrokerKafka`，模板 `appspec_tmpl_app.go:132-134,188-193` 只有 `brokerkafkacontract`；全仓 `grep 'brokerrabbit\|BrokerRabbitmq' cli/internal/codegen` **零命中**。

Gate2 不拦：`appspec_contract.go:224-234` 的 `checkImplementedFaces` 只遍历 server 子段，`broker.rabbitmq` 作为已知键通过。运行期由 `segment_coverage` 报 `declares sections with no consumer`——与 N-7 修前「gen 庆祝、启动报丧」逐字同型，只是落点从 server 面换到 broker 资源族。`_example/bald/appspec.json` 只声明 `broker.kafka`，所以缺口在示例树上潜伏。

**关闭判据**：补 `HasBrokerRabbitmq` 与模板接线，或明确从契约白名单中拒绝该段；在 broker 族建立与 R-6 相同的「声明 ↔ 接线 ↔ 消费登记」不变量测试。

### R-4【中高】CI「发布形态」自证循环

`.github/workflows/ci.yml:57-62` 把「逐模块 tidy/build/vet/test 必须是发布形态」落地为 `GOWORK: "off"`，只防住未入库的 `go.work`；但本地 `replace` 直接写在入库的 `go.mod` 中（根 `:322` → `./bconf`，`cobramcp` 与 `_example` 各 2 条），CI 检出里目录齐全，替换照常生效。`docscheck` 的配套判据 `TestGoWorkIsNotTracked` 同样只查 `go.work` 是否入库。

因此 CI 全绿只证明「仓内联动形态」可编译，**不证明**四个发布单元按已发布 tag 的组合可编译；唯一真正按 tag 组合的模块是 `cli`（这正是它的设计意义）。`risk-review.md:507` 早已记过「task verify 与 CI 都在带 replace 的检出里跑，走的永远是本地替换」，`:416` 记载的历史装载校验（临时 worktree 删 replace、逼 Go 从代理解析真实 tag）在扁平化后未进 CI。

**关闭判据**：CI 增加发布形态腿——从干净检出复制出临时树，移除同仓 replace 后按 `go.mod` 声明版本解析依赖并 build；或把该校验固化为 `task verify-published` 并接入 workflow。

### R-5【中】停机预算无框架级强制上界

`pkg/appkit/appkit.go:881-894` 用 `context.WithTimeout(parent, a.stopTimeout)` 构造 `stopCtx` 传给每个 `s.Stop(stopCtx)`，但 `:894` 是裸 `wg.Wait()`，没有 `select` 监听 `stopCtx.Done()`；`runHook`（`:932-940`，子代理取证）同步调用 `fn(ctx)`，钩子不返回即挂住阶段 1/3。任一 server 忽略 ctx → 阶段 3（AfterStop）、4（dispose）、5（undoDeferredEffects，含 cleanup 与全局 logger 恢复）全部不执行，只能靠外部 SIGKILL。

内置实现多数自带 select 兜底（sse/websocket/asynq/cron），所以触发前提是先有一个不守契约的自定义 server —— 缺陷是**框架缺兜底**，不是现成实现已挂。这与已修的「预算取值不可配」（`phaseBudgetFor`）不同层：那是取值，这是强制执行。

**关闭判据**：阶段 2 改为 `select { case <-done: case <-stopCtx.Done(): }` 并对超时 server 记 warning；`runHook` 用独立 goroutine + 超时选择；补一个「故意忽略 ctx 的 server」的停机回归用例。

### R-6【中】同源守卫单向，broker 资源族在闸外

`appspec_contract_transport_test.go:60-103` 声称钉住「白名单 ⊆ 模板接线面」并反向判双向同源。实际两个循环都迭代 `markers`（`:73` 与 `:98`）：第一个判 `markers ⊆ whitelist`，第二个判每个 marker 出现在渲染产物中。**没有任何一处迭代 `implementedServerFaces`**，因此新增白名单面 + proto 开关 + transport 目录却漏加 marker / 模板接线时，三条测试仍全绿。当前 10 面因 `markers == whitelist` 恰好成立，属潜在缺口令而非现存错配。

叠加 R-3：`HasBrokerKafka`（`appspec_gen.go:195`）是第 11 个接线 flag，却不在 `implementedServerFaces`、不在 `ServerSpec`、不在 `builderConsumed`（12 条全是 `meta.roles.server.*`）、不在 markers 表。`architecture-review-20261128.md:86` 声称「新增服务面必须同时改 proto 开关、模板接线与白名单才过得了闸」，**只对 10 个 server 面成立**。

**关闭判据**：把两个循环的方向改为迭代白名单并判白名单 ⊆ markers；broker 族接线纳入同一组不变量；`AnyFace` 是否应包含 broker 资源面单独裁决（当前 `appspec_gen.go:196-197` 未含）。

### R-7【中】竞态证据的维度盲区与永久整包豁免

`scripts/race.sh:67` 是全仓唯一 `-race` 调用：`go test -short -race -timeout 10m`。非 short 腿（integration / example / acceptance / proto-contract）全不带 `-race`；`dx-flatten-design.md:51,136` 与 `architecture-review-20261128.md:36` 承诺的是「逐模块全量 `-race`」，未兑现。`-short` 本身有已登记理由（历史常驻监听测试已升级 `BALD_MANUAL_TESTS=1` 双门），但**用例级**执行证据有 docscheck 守卫（`TestAcceptanceTableCoversShortSkippedTests`），**竞态级**没有。

`.github/race-skip.txt:29` 承诺「有人把 bald 侧竞争引进来时块数会超过 1+1」，但 `scripts/race.sh:43-48` 按包前缀整包剔除，`./log/aliyun` 与 `./log/aliyun/contract` 根本不进入 `-race`，块数恒为 0，自愈判据没有触发路径——豁免面从「上游 SDK 的一对竞争」扩大为「这两个包及其未来全部代码」。

**关闭判据**：至少让被豁免包的非上游部分参与 race（如按测试用例粒度排除）；把「承诺全量 race 与实跑 `-short -race` 的差额」写成显式清单并纳入 `docscheck`；不要求立即取消豁免。

### R-8【中】`archgate` 的覆盖与触发面小于宣称

`internal/archgate/archgate_test.go` 是 test-only 包，`graph()` 在根模块执行 `go list ./...`，遇到子目录 `go.mod` 即不进入——`bconf` / `cli` / `cobramcp` 三个发布单元不在图内，而 `.arch.json:113-117` 的 `strict.require_layer_under` 名义上覆盖所有 `bald/…` 前缀包，名实不符。

3 条 forbid 中只有 rule1 有变异注入（`:347-378` 注入 3 条合成边），rule2（`pkg → contrib*`）与 rule3（`leaf → bconf*` 等）只受 `TestContractNotVacuous` 的「from 有源 / to 在现有 import 中出现」存在性检查，不证明触发会判红。`allow.tooling` 全放行（`.arch.json:105-111`）且 3 条 forbid 的 from 均不含 tooling，把违规 import 放进 `internal/` 或 `tools/` 即可绕过。`globMatch` 对 `*` 结尾走无边界的 `strings.HasPrefix`，且「规则不空转」的判据复用了同一个 `globMatch`（同源偏松）。`archConfig.Ignore`（`:30`）是未被 `.arch.json` 使用但随时可填入的整体豁免钩子。

图内判定本身有效：`TestPackagesFullyLayered` 144/144 归层，不误报。**关闭判据**：三条 forbid 各有变异注入；明确 tooling 层是否受约束（若豁免则写进判据与文档）；子模块包要么纳入图、要么在 `.arch.json` 中显式标外。

### R-9【中】治理资产的维护成本已压过收益

- **CHANGELOG**：`sort CHANGELOG.md | uniq -c | awk '$1>=2{s+=$1-1}END{print s}'` = **2655 冗余行 / 3908 行（67.9%）**，单行最高重复 49 次。27 个 docscheck 判据里无任何 CHANGELOG 判据。先查生成器为何反复写回历史条目，再谈去重——不要机械删历史。
- **校验快照**：`docs/architecture/README.md` 同一文件内并存 4 个互相矛盾的 `checked cites`：`324/12`、`335/292`、`317/0`、`335/0`，其中 `:32` 自称「最新一次重跑」。本基线实跑为 Windows 514 / POSIX 归一化 246。
- **校验器不可复现且不设门禁**：`check_cites.py:34` 用 `p.split('/')`，Windows 下 `os.path.relpath` 返回反斜杠路径 → 504 条 NOFILE 假象；脚本不在 `Taskfile.yml` / CI / `AGENTS.md` 门禁中，输出靠人手抄进 README 散文。
- **开放项不可枚举**：回答「还剩哪些架构债」要读 6 份 / 3552 行；`risk-review.md` 严重度概览的状态列有 55 种自由文本值，`TestRiskRegisterTableIsWellFormed` 只判形状不判语义；没有一份开放项清单。
- **`.dev` 声明与 git 事实矛盾**：`HANDOVER.md:3` 与 `smell.md:6` 自称「不入库 / 仅本机」，但 `git ls-files .dev/HANDOVER.md` 明确返回该文件；入库评审却把自称不入库的文件当证据源。

部分已被 DX-19 / ADR-13 登记为【P1 / 待执行】，本轮把「已有校验器本身不设门禁、跨平台结果差 268 条」与「CHANGELOG 冗余」作为未登记面提出。

### R-10【中低】守卫与文档的漂移

1. AR-18 为 balancer `DoneInfo.Err` 的 `*status.Error` 加了 `isFailureDoneErr` 分支（`selector/circuitbreaker/circuitbreaker.go:36-45`），但 `circuitbreaker_test.go:412-447` 的四个用例全是 `errors.New` / `berrors.New` / `context.Canceled`，删掉 `status.FromError` 分支**无任何测试转红**。
2. `berrors/code.go:3-9` 声称码值与 `codes.Code`「一一对应、不要改动」，三处 `uint32` 直传（`grpcerr.go:37,77`、`circuitbreaker.go:42`）却没有枚举 17 码的等价断言。
3. `pkg/middleware/bundle/bundle.go:530`、`circuitbreaker_test.go:171`、`transport/client/resiliency/matching.go:12` 引用全仓不存在的 `grpcmw.IsFailureStatus` / `pkg/middleware/grpc.failureCodes`；真实落点是三份同值集合，`Bald 节点熔断设计.md:65` 还把单一来源写成 `IsFailureError`，按字面取会误判 4xx。

以上三条均为子代理取证、主会话未回读，标【待复核】；当前代码没有可证实的分类误判，风险在「修复已落地但回归锁没钉住」。

## 三、次级观察（仅子代理取证，关闭前必须验真）

| 观察 | 位置 | 复核动作 |
|---|---|---|
| `Bind` 重复 prefix 无去重，第二次 `Bind("server.http", …)` 可能触发 pflag `panic("flag redefined")` | `pkg/appkit/appkit.go:264-284,547-554` | 实跑最小复现；确认是否应在构造期返回可读错误 |
| `health.Check` 超时分支只让外层返回，忽略 ctx 的内层 goroutine 滞留 | `health/health.go:169-190`、`checkers.go:134-146` | 构造慢 checker 复现 goroutine 增长 |
| `a.id` / `a.version` / `a.stopTimeout` 的「构造期写、运行期只读」仅靠注释；`effectTimeout` / `componentTimeout` 不随刷新的 `stopTimeout` 重算 | `pkg/appkit/appkit.go:914-929`、`hotreload.go:41-47` | 核对配置来源组合下的停机预算一致性 |
| `Compile` / `--plan` / doctor 的 `preloadContract` 未传 `StrictContract`，且 L3 面对的契约集合与真实启动不同 | `pkg/appkit/serve.go:197-223`、`bootstrap/config/config.go:100-109` | 用 `server.htpp` 笔误做预检 vs 启动对照 |
| broker 族无共享 kernel，`contract/provider.go` 归一化相同行 97.2% | `broker/{kafka,rabbitmq}/contract/provider.go:24-33` | 与 transport 族 kernel 的既有裁决对照，判断是否值得单独立项 |

## 四、已复核排除（不进问题单）

- cli 零 replace 与 tag 组合门禁有效；bconf 自 replace 是 no-op；版本漂移是「dogfooding + release Deferred」的设计允许形态。
- N-7 的十个 server 面七列同源；`gen verify` / `--check` 的 owned 24 / seeded 11 / domain 5 清单与实测相符。
- transport 族 kernel 已落地，dup-clone 496→283；剩余量经 CHANGELOG:410 裁决为分层下限，不重报。
- `docscheck` 绿、markdown 相对链接 0 破链、26 卡/215 规则自洽；`check_cites.py` 的问题在门禁与跨平台，不在 docscheck 本身。
- J4 身份隔离 fail-closed、keywatch 锁外分发、W-4 flag 容错、C-6 asynq、N-1 http/grpc 归位均已修；`a.servers` 等构造期写/运行期读字段有时序机制保证，不属于 R-5 的同类。

## 五、改进路线（按窗口，不裹挟）

| 窗口 | 条目 | 关闭判据 |
|---|---|---|
| P0 · 正确性（可独立分支） | R-1、R-2 | MCP 错误上达 errgroup；`apiserver_dir` 形状门禁 + 越界用例；逐 module build / `-short` test / docscheck 绿 |
| P1 · bconf + cli 契约窗口 | R-3、R-6 | broker 族接线与同源不变量双向判据；白名单/模板/投影/消费登记四列一致；`gen verify` 与 `--check` 零漂移（遵守 cli 零 replace 纪律） |
| P1 · 运行期韧性 | R-5 | 停机阶段 2 与 hook 有强制超时选择；故意忽略 ctx 的 server 回归用例 |
| P2 · 门禁批次 | R-4、R-7、R-8 | CI 有发布形态腿；race 差额清单可枚举；三条 forbid 各有变异注入；tooling 口径成文 |
| P2 · 治理批次 | R-9、R-10 | `check_cites.py` 跨平台一致并入 CI；README 散文快照归零；状态列闭集 + 开放项清单；AR-18 / 码值 / 失败码单一来源有机器判据 |
| P3 · 长期 | 次级观察、ADR-6 远期 proto 裁剪、`pkg/` 改名 | 按既有规格执行，不与上述窗口捆绑 |

## 六、评审局限

- 本轮为**静态评审 + 定点实跑**，未做全仓 `go test -race`、`task vuln`、`task acceptance` 与跨消费者（如 `bald-admin`）验证；离线环境导致包级清单未取到。
- R-10 与全部次级观察为单向证据，尚未经主会话逐条回读；写进修复排期前须复核。
- 文档现状声明「账目只追加不改写」，本评审同样以新增文件登记，不改写既有账本；行号引用会随代码演进漂移，复跑时以锚点（函数名 / 字段名）为准。
- 本次评审未覆盖运行时/部署拓扑、生产 trace 与日志样本、仓外消费者真实用法（与 `docs/architecture/README.md:77-81` 的既有未覆盖口径一致）。
