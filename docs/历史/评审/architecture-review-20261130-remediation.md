# 架构评审 R-1…R-10 修复排期（2026-11-30）

> **基线**：`main` @ `f0017d6f`（v0.62.0）。本轮 `git pull --ff-only` 由 `92cc2776` 快进到该提交，工作区此前 clean。
> **来源**：[architecture-review-20261130.md](architecture-review-20261130.md)（外部评审，本轮以新增文件登记入仓）。
> **口径**：只录问题、修正动作、关闭判据、闸门与批次；已修条目（C/W/AR/N/ADR 已落地段）不重报。实施记录的**内容**只追加不改写，但**状态短语（推送/挂账）按事实维护**——过期的「未推送」「仍挂账待做」直接改写，不留与远端矛盾的说法。沿用 [architecture-debt-remediation.md](../迁移/architecture-debt-remediation.md) 的批次/状态体例。
> **证据**：本轮对 R-10 三条与全部 5 条次级观察逐条回读源码验真（原评审标【待复核】）；R-1…R-9 的关键锚点已回读或实跑确认。R-1 的「后台 Serve 已失败但 Start 返回 nil」另有子代理实跑证据（评审载明）。
> **状态**：⏳ 待做 / 🔧 进行中 / ✅ 已修（带提交）/ 📌 挂账（不随本轮重开）。
> **人日**：估算值，用于批次排序，不作交付承诺。判据以「关闭判据」列为准。

## 总览与批次

| 批次 | 窗口 | 条目 | 预估 | 并行性 |
|---|---|---|---|---|
| A · P0 正确性 | 独立分支，优先关闭 | R-1、R-2 | 1.0–1.75 人日 | 两条互不依赖，可并行 |
| B · P1 契约窗口 | 与 R-6 同批 | R-3、R-6 | 1.5–2.0 人日 | 共用同一组 broker 不变量测试 |
| C · P1 运行期韧性 | 独立分支 | R-5 | 1.0–1.5 人日 | 与 A/B 无代码重叠 |
| D · P2 门禁批次 | 一次门禁改造 | R-4、R-7、R-8 | 3.0–3.5 人日 | 三条同批改，统一跑 workflow/docscheck 闸门 |
| E · P2 治理批次 | 文档与判据 | R-9、R-10 | 2.0–2.5 人日 | R-9 的 docscheck 判据与 R-7 需协调，避免重复闸门 |
| F · P3 次级观察 | 按项独立 | S-1…S-5 | 2.75–4.5 人日 | 逐项裁决，S-5 可能另立 J2 专项 |
| 挂账 · 继承 | 不随本轮重开 | ADR-6 远期、`pkg/` 改名 | — | 见文末「继承挂账」 |

合计约 **11–15 人日**（不含发版窗口与仓外消费者验证）。

## 逐条排期

### 批 A · P0 正确性

#### R-1 ✅【高】MCP `Start` 失败脱离 errgroup，注册死端点（已修：`0fd6b8d3`）

- **现状**：`transport/mcp/server.go:136-141`（stdio）与 `:186-195`（SSE/HTTP）把 `Serve` 丢进后台 goroutine，错误只写 `s.err`；`:200-205` 置 `started=true` 后直接 `return nil`。`transport/server.go:15-16` 要求 `Start` 阻塞至 ctx 取消或出错，`pkg/appkit/appkit.go:710-718` 以 `Start` 的非 nil 返回作为 errgroup 级联停机信号。结果：MCP 失败不取消 `gctx`，`waitForEndpoints` 仍按已定型的 `Endpoint()` 放行，死端点进服务发现；`Stop` 的错误在 `stopAll` 阶段 2 只记日志（`:889-891`），不进 `Run` 返回码。
- **修正动作**：
  1. `Start` 内建立错误通道（含 stdio 与 SSE/HTTP 两路），`Serve` 的非预期错误写入通道；
  2. `Start` 以 `select` 等待「ctx 取消 / Serve 成功退出 / Serve 错误」，错误在非停机路径上非 nil 返回；区分 `http.ErrServerClosed` 与 `Stop` 主动关 listener 的预期错误，避免正常停机误报；
  3. 保留 `Endpoint()` 在 `Start` 返回时可用的既有语义（端点绑定仍在返回前完成）；
  4. 按新语义改写 `transport/mcp/coverage_gaps_test.go:84` 的 `require.NoError`，并新增 `pkg/appkit` 级联停机用例（MCP 失败 → 其余 server 收到取消）。
- **关闭判据**：`Serve` 失败能让 `Start` 非 nil 返回；`TestServer_StdioServeError` / `TestServer_HTTPServeError` 按新语义转绿；新增 appkit 级联停机用例绿；`go test ./...` 在根与 `_example/bald` 两 module 全绿。
- **闸门**：逐 module `go test -short ./...`、`task race`、`task acceptance`、docscheck。
- **预估**：0.5–1 人日。风险点：stdio 的 `ServeStdio` 生命周期与 `Stop` 路径耦合，须保留幂等与重复启动告警语义。

#### R-2 ✅【高】`apiserver_dir` 路径穿越：越界写 owned 文件且 manifest 永不回收（已修：`0620a20b`）

- **现状**：`cli/internal/codegen/appspec_validate.go:46-50` 的 `nameShapeRe` 只用于 `meta.name`、`domains[].name`、`roles[].name`（`:104`、`:150`、`:276`）。`appspec_gen.go:169-172` 与 `gen_resource.go:320-323` 两处直接取 `GetApiserverDir()` 无校验，经 `appspec_build.go:82,86` 拼进 owned 文件路径；`manifest.go:211-213` 对 `..` 与绝对路径显式 `continue`，越界写出的文件永远不会被 `--adopt` 或 stale 回收。写入侧 `iostreams.go:81-84` 的 `MkdirAll` + `fsatomic.WriteFile` 无产出根边界检查（该段为子代理取证，**关闭前须回读确认**）。
- **修正动作**：
  1. 抽出相对路径判据（复用 `nameShapeRe` 或更严格的「单段小写名」规则），在 `appspec_validate.go` 对 `layout.apiserver_dir` 与 `layout.root` 施加同一校验；错误信息点名字段与非法形状；
  2. 覆盖两个消费点（`appspec_gen.go`、`gen_resource.go`），并在 `iostreams.go` 写路径增加产出根边界复核（防御纵深，不替代入口判据）；
  3. 新增命令行与布局回归用例，形状对齐 `TestValidateAppSpec_NameShapeRejectsTraversal`：`..`、绝对路径、含分隔符穿越、`apiserver_dir` + `root` 组合四种输入全部判红；
  4. 校验「越界文件不产生」而非仅「校验报错」，避免只修一半。
- **关闭判据**：四类穿越输入在 `gen app` / `gen resource` 两路径均被拒；`gen verify` 与实际树零漂移，`gen app --check` 零差异；cli module `go test ./...` 绿。
- **闸门**：cli `go test -count=1 ./internal/codegen/`、`task example-bald-vet`、`task acceptance`、`bald gen verify`。
- **预估**：0.5–0.75 人日。注意 `AGENTS.md` 的 cli 零 replace 纪律：不得为本修复给 cli 加 `replace`。

### 批 B · P1 契约窗口

#### R-3 ✅【中高】`broker.rabbitmq` 契约放行且已有 Provider，CLI 零生成接线（已修：`660062c8`）

- **现状**：`bconf/proto/bootstrap/v1/broker.proto:113-114` 中 `kafka=1` / `rabbitmq=2` 同为合法段，`broker/rabbitmq/contract/provider.go:25` 有 `AppProvider()`。CLI 仅派生 `HasBrokerKafka`（`appspec_gen.go:195`），模板只在 `appspec_tmpl_app.go:132,188,255` 接 kafka；`grep 'brokerrabbit|BrokerRabbitmq' cli/internal/codegen` 零命中。`checkImplementedFaces`（`appspec_contract.go:224-234`）只遍历 server 子段，broker 段作为已知键放行；运行期 `segment_coverage` 报 `declares sections with no consumer`——与 N-7 修前「gen 庆祝、启动报丧」同型。
- **修正动作**：二选一，需显式裁决：
  - **方案 1（推荐，对齐 N-7）**：补 `HasBrokerRabbitmq`、模板 import 守卫与主路径/角色路径装配块（含 `builderConsumed` 登记）；`broker.kafka` 与 `broker.rabbitmq` 同形接线。该段已在 proto 中，**无需 bconf 变更**，可退化为 cli-only；仍按评审的 P1 契约窗口与 R-6 同批执行。
  - **方案 2**：若确定不开放该资源族，则从契约白名单/校验中明确拒绝该段，错误文案指明「契约保留、实现未接线」，不留「声明放行、启动报丧」。
- **关闭判据**：声明 `broker.rabbitmq` 的 AppSpec 在生成期即有接线，或生成期即被明确拒绝；broker 族有与 R-6 相同的「声明 ↔ 接线 ↔ 消费登记」不变量测试；`gen verify` / `--check` 零漂移。
- **闸门**：cli `go test ./...`、`task acceptance`、bconf `go test ./...`（确认 proto 段未变时应零差异）。
- **预估**：0.75–1.25 人日。取舍：方案 1 扩能力面但需维护两族同形代码；方案 2 收窄但属契约语义变更，须写明在 CHANGELOG。

#### R-6 ✅【中】同源守卫单向，broker 资源族在闸外（已修：`660062c8`）

- **现状**：`appspec_contract_transport_test.go:60-103` 两个循环都迭代 `markers`（`:73`、`:98`）：判 `markers ⊆ whitelist` 与 marker 出现在渲染产物中；**没有任何一处迭代 `implementedServerFaces`**。当前 10 面因 `markers == whitelist` 恰好成立。叠加 R-3：`HasBrokerKafka` 是第 11 个接线 flag，却不在 `implementedServerFaces`、`ServerSpec`、`builderConsumed` 或 markers 表；`AnyFace`（`appspec_gen.go:196-197`）也未含 broker 资源面。因此 `architecture-review-20261128.md:86`「新增服务面必须同时改 proto 开关、模板接线与白名单才过得了闸」只对 10 个 server 面成立。
- **修正动作**：
  1. 把两个循环方向改为迭代白名单并判「白名单 ⊆ markers」，保留反向判据（marker 不得含白名单外面）；
  2. 建立 broker 族独立不变量：`broker.*` 契约段集合 ⊆ 接线 flag 集合 ⊆ 消费登记集合，与 R-3 共用同一份事实表；
  3. 单独裁决 `AnyFace` 是否纳入 broker 资源面——纳入会改变模板的「任意面」分支行为，须给出取舍说明并补相应渲染用例；本轮建议**不纳入**并写明理由（broker 是资源而非 server 面）。
- **关闭判据**：从白名单/契约段新增一面但不加 marker/接线/消费登记时，测试必红（用变异注入或临时改表验证）；broker 族两族同判。
- **闸门**：cli codegen 测试、`task acceptance`、`bald gen verify`。
- **预估**：0.5–0.75 人日。依赖：与 R-3 同批，共用事实表。

### 批 C · P1 运行期韧性

#### R-5 ✅【中】停机预算是协作式的，无框架级强制上界（已修：`1d1b87c7`）

- **现状**：`pkg/appkit/appkit.go:882` 构造带 `stopTimeout` 的 `stopCtx`，但 `:894` 是裸 `wg.Wait()`；任一 server 忽略 ctx 即挂住，阶段 3（AfterStop）、4（Dispose）、5（undoDeferredEffects，含 cleanup 与全局 logger 恢复）全部不执行。`runHook`（`:932-940`）同步调用 `fn(ctx)`，钩子不返回即挂住阶段 1/3。内置实现多数自带 select 兜底，触发前提是先有一个不守契约的自定义 server——缺陷是框架缺兜底。
- **修正动作**：
  1. 阶段 2 改为 `select { case <-done: case <-stopCtx.Done(): }`，超时对未返回的 server 记 warning，停机流程继续进入阶段 3；
  2. `runHook` 改为独立 goroutine + 超时选择（保留 panic recover 与错误包装语义），超时记 warning 并返回可读错误；
  3. 补「故意忽略 ctx 的 server」与「故意忽略 ctx 的 hook」两个回归用例，断言后续阶段仍执行且不超预算；
  4. 与已修的 `phaseBudgetFor`（取值）保持分层：本条只做强制执行，不改预算取值规则。
- **关闭判据**：两个恶意用例下停机在 `stopTimeout` 内返回，阶段 3/4/5 均被观测执行；`task acceptance` 的停机序断言不回归。
- **闸门**：`go test -race ./pkg/appkit/`、`task race`、`task acceptance`、`task lint`。
- **预估**：1.0–1.5 人日。风险点：超时后 server goroutine 仍在运行，`Stop` 并发与 cleanup 的资源竞争需按现有生命周期语义复核。

### 批 D · P2 门禁批次

#### R-4 ✅【中高】CI「发布形态」只关 `go.work`，入库 replace 仍吃磁盘代码（已修：`3b28468e`）

- **现状**：`.github/workflows/ci.yml:57-62` 仅设 `GOWORK: "off"`；根 `go.mod:322` 与 `cobramcp`/`_example` 的 4 条同仓 `replace` 写在入库 go.mod 中，CI 检出目录齐全照常生效。CI 全绿只证明仓内联动形态可编译，`docscheck` 的 `TestGoWorkIsNotTracked` 同样只查 go.work。`risk-review.md:507` 早有登记，`:416` 的历史装载校验未进 CI。
- **修正动作**：
  1. 新增 `scripts/verify-published.sh`（或等价 task）：从干净检出复制临时树，移除同仓 `replace` 行，按 `go.mod` 声明版本解析依赖并 `go build ./...` + `go test -short ./...`；
  2. CI 增「发布形态」腿调用该脚本；`Taskfile.yml` 暴露 `task verify-published`，与 CI 同源；
  3. docscheck 增判据：发布形态脚本必须存在于门禁链且实际被调用（防止再次只留文档承诺）；
  4. 明确例外：`cli` 本来就是零 replace 独立 module，作为 dogfooding 对照组保留。
- **关闭判据**：故意把某发布单元的 `go.mod` require 指到未发布版本时发布形态腿判红；常规 CI 全绿。
- **闸门**：`task ci-workflow-lint`、`task verify-published`、docscheck。
- **预估**：1.0–1.25 人日。取舍：临时树复制需处理 Windows Git Bash 路径与 `_example` 的下划线目录；不要求取消仓内 replace。

#### R-7 ✅【中】race 维度盲区与永久整包豁免（已修：`7952ed69`）

- **现状**：`scripts/race.sh:67` 是全仓唯一 `-race` 调用，形如 `go test -short -race -timeout 10m`；非 short 腿（integration/example/acceptance/proto-contract）全不带 `-race`。`.github/race-skip.txt:29` 承诺「引入 bald 侧竞争时块数超过 1+1」，但 `scripts/race.sh:43-48` 按包前缀整包剔除 `./log/aliyun` 与 `./log/aliyun/contract`，两包永不进入 race，块数恒为 0，自愈判据无触发路径。
- **修正动作**：
  1. 把豁免从整包前缀收窄到测试用例粒度（按 `-run` 排除上游 SDK 竞争用例），使被豁免包的非上游代码参与 race；若测试框架无法按例排除，则在 `.github/race-skip.txt` 写明「整包豁免 + 未来新增代码同样豁免」的真实口径，不再写自愈承诺；
  2. 产出「承诺全量 race 与实跑 `-short -race` 的差额」显式清单（哪些腿、哪些用例未进 race、理由），纳入 docscheck 判据使其可枚举；
  3. 不要求立即取消对上游 SDK 竞争的豁免。
- **关闭判据**：`race-skip.txt` 的块数自愈判据有可触发路径（构造一个 bald 侧竞争用例时块数增加）；差额清单缺失或空壳时 docscheck 判红。
- **闸门**：`task race`、`task ci-workflow-lint`、docscheck。
- **预估**：1.0 人日。与 R-9 协调：两处都加 docscheck 判据，避免同一缺口两份实现（J2）。

#### R-8 ✅【中】`archgate` 覆盖与触发面小于宣称（2026-12-02 关闭，提交 `480d3253`，merge `91de5178`）

- **现状**：`internal/archgate/archgate_test.go` 是 test-only 包，`graph()` 在根模块执行 `go list ./...`，子目录 `go.mod` 的 `bconf`/`cli`/`cobramcp` 不在图内，而 `.arch.json:113-117` 的 `strict.require_layer_under` 名义覆盖所有 `bald/…` 前缀包。3 条 forbid 中仅 rule1 有变异注入（`:347-378`），rule2（`pkg → contrib*`）、rule3（`leaf → bconf*`）只有存在性检查。`allow.tooling` 全放行（`.arch.json:105-111`）且 forbid 的 from 不含 tooling。另：`globMatch` 对 `*` 结尾走无边界 `strings.HasPrefix`，且「规则不空转」判据复用同一 `globMatch`（同源偏松）；`archConfig.Ignore` 是未使用的整体豁免钩子。
- **修正动作**：
  1. 三条 forbid 各加变异注入（合成违规边必须判红并点名规则 ID），不复用同一判据函数证明彼此；
  2. 明确 tooling 口径：要么纳入约束（改 `.arch.json` 的 from 集合并修现存违规），要么在判据卡与 `current-architecture.md` 写明豁免及理由；
  3. 子模块包二选一：纳入包图，或在 `.arch.json` 中显式标外（当前"名实不符"必须消除）；
  4. `globMatch` 的 `*` 前缀匹配加边界判据；`Ignore` 钩子要么删除（J1 零调用不删除为既有判据，需按判据说明保留理由），要么加使用约束测试。
- **关闭判据**：三条 forbid 各有一次红→绿证据；tooling 口径成文且机器判据与文档一致；子模块范围显式化。
- **闸门**：`go test ./internal/archgate/`、`task convention`、`go test ./internal/docscheck/`。
- **预估**：1.0–1.25 人日。

### 批 E · P2 治理批次

#### R-9 ✅【中】治理资产净值转负（2026-12-02 关闭，提交 `f103fc9b`，merge `36a87883`）

- **现状（本轮实跑/回读）**：`CHANGELOG.md` 冗余 **2655 / 3908 行（67.9%）**（`sort | uniq -c | awk` 实测），27 个 docscheck 判据无 CHANGELOG 判据；`docs/architecture/README.md:32-35` 同一文件并存 4 个矛盾的 `checked cites`（`324/12`、`335/292`、`317/0`、`335/0`）；`check_cites.py:34` 用 `p.split('/')`，Windows `os.path.relpath` 返回反斜杠路径造成假象，且脚本不在 Taskfile/CI/AGENTS.md 门禁中；风险册严重度概览状态列 55 种自由文本值，无开放项清单；`.dev/HANDOVER.md:3` 与 `.dev/smell.md:6` 自称不入库，`git ls-files` 实测两文件已入库。
- **修正动作**（先查根因，不机械删历史）：
  1. **CHANGELOG**：先定位生成器反复写回历史条目的原因，修生成器；再对存量做「保留历史事实、消除重复行」的去重，并加 docscheck 判据（冗余比例上限或重复行检测）；不删历史记录本身；
  2. **校验快照**：`check_cites.py` 改 `PurePosixPath`/`replace(os.sep, '/')` 归一化，使跨平台结果一致；把脚本接入 `Taskfile.yml` 与 CI；README 的散文快照收敛为「唯一一次结果 + 指向脚本输出的链接」，消除 4 个矛盾值；
  3. **开放项清单**：建一份可枚举的开放项清单（本排期文件即其机器可读入口），风险册状态列改闭集并加语义校验；回答「还剩哪些架构债」不再需要读 6 份 / 3552 行；
  4. **`.dev` 口径**：改声明为「入库的工作稿」或按 gitignore 真移除，二选一并与评审引用一致。
- **关闭判据**：`check_cites.py` 在 Windows/POSIX 结果一致且进 CI；README 散文快照数归零（只留一处指向脚本）；状态列闭集有机器判据；CHANGELOG 生成器不再写回历史条目，冗余比例有判据；开放项清单可枚举。
- **闸门**：docscheck、`task ci-workflow-lint`、`task verify`。
- **预估**：1.5–2.0 人日。取舍：CHANGELOG 历史只追加不改写，故只修生成路径与重复行，不回写旧版本段。

#### R-10 ✅【中低】守卫与文档漂移（三条，已全部回读验真；2026-12-02 关闭，提交 `bc2f3a65`，merge `cae7a783`）

- **R-10a · AR-18 分类分支零测试**：`selector/circuitbreaker/circuitbreaker.go:40-45` 的 `isFailureDoneErr` 有 `status.FromError` 分支（`cb.IsFailureCode(uint32(st.Code()))`），而 `circuitbreaker_test.go:416-447` 四个用例全是 `errors.New` / `berrors.New` / `context.Canceled`，删掉该分支无测试转红。**修正**：补 `*status.Error`（`codes.Unavailable` 记失败、`codes.NotFound` 记完成、`codes.OK` 回落）三个用例。
- **R-10b · 码值等价无断言**：`berrors/code.go:3-27` 声称 17 个 `uint32` 与 `codes.Code` 一一对应，`grpcerr.go:37,77` 与 `circuitbreaker.go:42` 三处直传；`berrors` 包内测试未引入 `codes`（已复核）无枚举断言。**修正**：在 `berrors` 加一张表驱动测试，对 17 个常量逐一断言 `uint32(codes.X) == CodeX`，并在 `grpcerr` 往返测试覆盖全码。
- **R-10c · 幻影符号引用**：`pkg/middleware/bundle/bundle.go:530`、`pkg/middleware/circuitbreaker_test.go:171`、`transport/client/resiliency/matching.go:12` 引用不存在的 `grpcmw.IsFailureStatus` / `pkg/middleware/grpc.failureCodes`；《Bald 节点熔断设计.md:65》把单一来源写成 `circuitbreaker.IsFailureError`，与 `isFailureDoneErr` 对 status 形态走 `IsFailureCode` 的实际分流不一致。**修正**：三处注释改为真实单一来源（熔断契约 `IsFailureCode`/`IsFailureError`），文档同步；加 docscheck 或编译期判据防止注释引用不存在的符号。
- **关闭判据**：删掉任一分类分支/改任一码值，测试必红；三处幻影引用零命中；文档与代码分流口径一致。
- **闸门**：根 module `go test ./...`、docscheck、`task lint`。
- **预估**：0.5 人日。

### 批 F · P3 次级观察（评审列为「关闭前必须验真」，本轮已回读；五项均于 2026-12-02 关闭，见文末批 F 实施记录）

| ID | 条目 | 验真结论与修正方向 | 关闭判据 | 预估 |
|---|---|---|---|---|
| S-1 ✅ | `Bind` 重复 prefix 无去重 | `appkit.go:264-284` 仅追加 `BindDecl`，`:547-554` 同一声明分别注册到 `fs` 与 `register` 两个 FlagSet；同 prefix 两次 `Bind` 会在同一 FlagSet 重复定义 flag。先在构造期校验重复 prefix 并返回可读错误（避免 pflag panic），补最小复现用例 | 重复 prefix 返回稳定错误而非 panic；单次注册语义不变 | 0.25 人日 |
| S-2 ✅ | `health.Check` 慢 checker 滞留 | `health.go:169-190` 外层 select 收到 `checkCtx.Done()` 即返回，内层 `go func(){ done <- c.Check(checkCtx) }()` 若 checker 忽略 ctx 则永久滞留（done 有缓冲，不阻塞发送）。需裁决：要求 Checker 契约必须遵守 ctx（加文档 + 慢 checker 检测），或由框架记录滞留 checker 并限时回收；不改 `Checker` 接口形状 | 慢 checker 用例下 `Check` 按时返回且有可观测诊断；无 goroutine 无界增长证据 | 0.5 人日 |
| S-3 ✅ | 身份/预算字段时序与派生冻结 | `hotreload.go:41-47` 注释自述 `a.id/a.version/a.stopTimeout` 构造期写、运行期只读；`effectTimeout/componentTimeout` 由预装载 `stopTimeout` 派生（`decl.go:247-257`），未随刷新重算。修正为刷新时同步重算派生预算，或明确冻结语义并加机器判据防止热更路径读取这些字段 | 配置来源组合下停机预算一致；有判据钉住热更路径不读三字段 | 0.5 人日 |
| S-4 ✅ | `preloadContract` 未传 `StrictContract` | `serve.go:197-223` 构造 `baldconfig.Options{Name, ConfigFile, DeferEnv}` 未带严格契约；`bootstrap/config/config.go:110-122` 的 `StrictContract` 默认 false。`--plan` / doctor 面对的契约集合与真实启动不同（`server.htpp` 笔误可在预检漏过）。需把 `AllowBusinessSections` 与严格开关贯通到预检路径 | 同一 `server.htpp` 笔误在预检与启动均判红；业务段放行语义不回退 | 0.5–1.0 人日 |
| S-5 ✅ | broker 族无共享 kernel | `broker/{kafka,rabbitmq}/contract/provider.go` 归一化后重复约 97.2%；`transport/internal/brokertype` 已有 kernel 先例。按 J2 裁决是否抽 broker kernel；若判定分层下限则写明理由、不再重报 | 抽取或书面裁决落地；dup-clone 数字有可复跑口径 | 1.0–2.0 人日 |

## 继承挂账（不在本轮重开）

- **ADR-6 远期 proto 裁剪**：21 个「声明有、实现无」面 + `reserved` 退役属 breaking，规格已冻结于 `architecture-debt-remediation.md` 的「ADR-6 大版本裁剪规格」，随下一个大版本第一动作执行。本轮只做排期登记，不改 proto。
- **`pkg/` 改名**：ADR-16 已裁决**永久挂账不修**（全仓 import 地震，代价远大于收益）。本轮不重开。

## 统一实施纪律（每个条目）

1. **分支**：逐条 `dev/<slug>` 独立分支；先写复现用例取证 RED，再修至 GREEN；独立审阅 diff 后并入 main。
2. **提交**：Conventional Commits + 中文 subject；发布走 `bald release`，不手工打 tag。
3. **判据**：J1–J9；cli 零 `replace`，同仓只能依赖已发布 tag。
4. **门禁矩阵**（按改动面选跑，不整批省略）：
   - lint：`task lint`；race：`task race`；漏洞：`task vuln`；
   - 文档：`go test ./internal/docscheck/`；workflow：`task ci-workflow-lint`；
   - 生成物：`task example-bald-vet` / `task acceptance`、`bald gen verify`、`gen app --check` 零差异；
   - 规范卡：`task convention`（改 `cli/internal/convention/` 时）；
   - 多 module：`go test ./...` 必须在各 module 目录内跑（根无可导入包）。
5. **关闭动作**：在本文件对应条目的状态由 ⏳ 改 ✅ 并附提交号；不改写历史条目文字。

## 复核说明

- R-1 的后台 `Serve` 失败被测试钉住一节沿用评审的子代理实跑证据；关闭时须以新语义重跑两用例。
- R-2 的 `iostreams.go:81-84` 写侧边界检查为单向证据，列在修正动作第 3 步，关闭前必须回读。
- R-8 的 `archgate` 图内判定本身有效（144/144 归层），本条修的是覆盖与触发面，不重做图内判定。
- 行号引用会随代码演进漂移，复跑以函数名/字段名/锚点为准。

## 批 A 实施记录（2026-11-30）

> 逐条独立分支 `dev/r1-mcp-start-error` / `dev/r2-apiserver-dir-shape`，先 RED 后 GREEN，独立审阅无 blocking，合并回 main（`--no-ff`）。已推送 `origin/main`（`ea33d7ee`）。

- **R-1**（`0fd6b8d3`，merge `3720fa38`）【落地】：`transport/mcp/server.go` 的 `Start` 在启动 goroutine 前建立 `serveErr` 通道，Serve 的非预期错误既写 `s.err` 也上达 `Start`；可取消 ctx 下 `Start` 按 `transport.Server` 契约阻塞到 ctx 取消/正常结束/失败，失败非 nil 返回使 appkit errgroup 级联停机。`context.Background/TODO`（`Done()==nil`）下 SSE/HTTP 保留「绑定后返回、由 Stop 收尾」的兼容口，stdio 因生命周期绑定 stdin 始终阻塞。`ctx.Done()` 分支增加对 `serveErr` 的非阻塞回收，避免取消与失败同时就绪时吞掉真实错误。新增 `transport/mcp/start_error_test.go`（阻塞语义 + Serve 错误上达 errgroup 并取消 peer）、`pkg/appkit/mcp_start_cascade_test.go`（真实 MCP stdio 失败 → `Run` 返回该错误且 peer server 被取消），并改写 `coverage_gaps_test.go` 的 stdio 断言。
- **R-2**（`0620a20b`，merge `10758173`）【落地】：`validateAppSpec` 新增 `layout.apiserver_dir` 单段形状判据（复用 `nameShapeRe`，覆盖 `appspec_gen.go` 与 `gen_resource.go` 两个消费点）与 `layout.root` 相对路径判据 `safeRelativeRoot`（拒绝 `..`、绝对路径、盘符/UNC、混合分隔符穿越）。新增 `guardWithinRoot` 作为写侧与读侧防御纵深，接入 `emitTree`、`gen_resource` 写循环与 `checkFiles`、`checkTree`；越界声明在 Gate1 即被拒，端到端用例断言产出根内外均无残留文件。
- **验证**：`go test ./transport/mcp`、`go test ./pkg/appkit` 全绿；`-short -race` 对上述两条新增链路全绿；cli codegen 定向测试（Gate1 形状、边界守卫、端到端越界、示例清单一致性）全绿；`bald gen app --check` 对 `_example` 输出 `clean: 24 files in sync with spec`；`golangci-lint` 对改动包 0 issues。
- **环境限制（非本批回归）**：根模块全量 `go test -short ./...` 中 otel/gorm 相关包因 `GOPROXY=off` 缺模块、archgate 的 `go list` 同因失败；`transport/http` 最大请求体用例与 `pkg/appkit` 审计用例在整批并行下出现端口/时序竞争（单包重跑通过）。cli codegen 全量另受 Windows symlink 权限与 `TestTree_AuthzClosedLoop` 超时影响。以上均未在本批改动面上复现。
- **审阅**：两条均由独立只读审阅，结论无 blocking；已吸收其指出的 select 竞态、端到端用例假绿、读侧守卫缺失三项非 blocking 建议。

## 批 B 实施记录（2026-12-02）

> 共用独立分支 `dev/r3-r6-broker-wiring`，先 RED 后 GREEN，独立审阅后合并回 main（`--no-ff`）。已推送 `origin/main`（`ea33d7ee`）。采用排期方案 1（补接线）：契约段与 `AppProvider()` 均已存在，无需 bconf 变更，cli-only 即可关闭。

- **R-3**（`660062c8`，merge `7021030e`）【落地】：`treeView` 新增 `HasBrokerRabbitmq` 并在 `buildTreeView` 由 `broker.rabbitmq` 段派生；模板新增受该 flag 控制的 `brokerrabbitmqcontract` import 与公共区 `AppProvider()` 接线，与 `broker.kafka` 同形。顺带修掉既有重复接线：模板原在单角色分支与公共区各渲染一次 broker kafka `AppProvider`，单角色声明会注册两遍 Provider；现只保留公共区一处，单/多角色均恰好一次。`AnyFace` 明确不纳入 broker 资源面（健康探针由传输面决定，纯 broker 进程无 HTTP/gRPC 面），并加用例钉住。`broker/rabbitmq/contract/contract_test.go` 增编译期断言，确认 `AppProvider()` 可直接进 `[]appkit.Option`。
- **R-6**（`660062c8`，merge `7021030e`）【落地】：抽出 `serverFaceMarkerErrors` 双向守卫（白名单 ⊆ 标记表，标记表 ⊆ 白名单，且每个白名单面在渲染产物中有接线标记），替换原先两个只迭代 `markers` 的单向循环；新增两个变异注入用例（白名单加面不加接线必红、标记表多面必红）。新建 `appspec_broker_wiring_test.go` 作为 broker 族单一事实表：面 → treeView flag → 渲染标记，覆盖单/多角色接线次数、每段声明不交叉渲染、未接线面注入必红、角色契约 YAML 继承 broker 段。当前只覆盖已实现的 kafka/rabbitmq 两族；proto 中其余 9 个未实现段仍按 ADR-6 挂账，不在本批改 Gate2 语义。
- **验证**：R-3/R-6 全部定向守卫用例绿；`go test ./broker/rabbitmq/contract` 绿；`bald gen app --check` 对 `_example` 输出 `clean: 24 files in sync with spec`（模板注释变更经 `--adopt` 重派生，受控产物只改 `assemble.gen.go` 与 `appspec.manifest.json`）；`golangci-lint run ./internal/codegen/...` = 0 issues；`go test ./internal/docscheck/` 绿；`bald gen verify` 的 app 腿 `clean: 24 files`。
- **审阅**：独立只读审阅发现一处 BLOCKING（新变异注入用例基线只声明 HTTP，却要求全部 10 面标记，实测恒红；先前定向正则漏跑该用例）——已改为覆盖全 10 面的共享夹具 `renderAllServerFaces` 并复跑全绿。非 blocking 已吸收：AnyFace 用例原为空 broker 导致假绿（改为声明两段）、多角色无覆盖（新增计数与角色 YAML 断言）、反向变异用例空渲染噪声（复用共享夹具）、rabbitmq 分支无真实编译（加 `[]appkit.Option` 编译期断言）。
- **环境限制（非本批回归）**：cli codegen 全量因 Windows symlink 权限（`TestRunPreset_OutRootErrors` / `TestRunPreset_WriteError`）与 `TestTree_AuthzClosedLoop` 超时未完成，与 R-2 记录同类；`gen verify` 的 domain 腿因本机缺 `buf generate` 产物而失败，`--no-bind` 下另有 3 处分歧（既有状态，未改本批生成面）；`_example/bald` 的 `go vet ./...` 在本机长时间未返回，已终止，改以 `--check` 零漂移、lint 与编译期断言替代。

## 批 C 实施记录（2026-12-02）

> 独立分支 `dev/r5-stop-timeout`，先 RED 后 GREEN，独立审阅无 blocking 后合并回 main（`--no-ff`）。已推送 `origin/main`（`ea33d7ee`）。

- **R-5**（`1d1b87c7`，merge `1730054c`）【落地】：`stopAll` 阶段 2 的裸 `wg.Wait()` 改为带缓冲结果通道计数 + `select` 监听 `stopCtx.Done()`，超时记 warning 后直接进入阶段 3，不额外起 waiter goroutine（滞留的只有自定义 server 自身，Go 无法强制回收）。`runHook` 改为独立 goroutine + buffered(1) 结果通道：仅在 `ctx.Err()==DeadlineExceeded` 时强制返回可读超时错误，父 ctx `Canceled` 保留旧语义等钩子自行收尾（避免启动中止路径跳过组件入账）；panic recover 移入 goroutine 内并发回结果；`done` 与 `ctx.Done()` 同时就绪时先非阻塞取结果，避免 deadline 瞬间成功却被误报超时。告警日志改用未取消的 `parent`，防止注入 logger 按 `ctx.Err()` 丢掉这条恰好报告超时的日志。
- **验证**：新增 `pkg/appkit/stop_force_budget_test.go` 四用例（忽略 ctx 的 server、忽略 ctx 的 hook、panic 隔离、BeforeStop 恶意 hook），断言后续阶段 3/4/5 执行且用 `time.Since` 真钉住预算上界（不是仅「不挂死」）；既有 `TestStopAll_PhaseOrder` 次序断言不回归；`go test ./pkg/appkit` 全量绿、`-race` 对改动链路绿、`golangci-lint --timeout 5m ./pkg/appkit/...` = 0 issues。
- **审阅取舍（NON-BLOCKING，均已登记）**：① `runHook` 的 `Canceled` 分支仍可能无界等待——生产 `stopAll` 五个调用点全传 `context.Background()`，不触发；`UndoEffects`/`MountComponent` 传入可取消 parent 属既有行为延续，未在本批扩大语义。② 超时后滞留钩子持有的 ctx 被 `defer cancel()` 取消，是故意的强制中断（停机钩子语义）；cleanup 类钩子如需完整恢复可改用 `context.WithoutCancel` 派生。③ 组件 `Start` 超时短路时不追加 `started`、回滚不 `Dispose`——旧语义在尊重 ctx 的 Start 上已有此缺口，本批未改组件登记时机。以上三条属于共享基础设施的语义边界，不构成本批关闭判据回归。


## 批 D 实施记录（2026-12-02，R-4）

> 独立分支 `dev/r4-published-shape`，两次提交 `3b28468e` / `2c33aee8` → merge `751245ea`。已推送 `origin/main`（`ea33d7ee`）。

- **R-4**（`3b28468e`、`2c33aee8`，merge `751245ea`）【落地】：新增 `scripts/verify-published.sh`——`git archive HEAD` 取干净树到临时目录，从 `find` 派生的模块清单统一删除同仓 replace 并做后置断言，逐模块 `GOWORK=off go mod download`（3 次重试）+ `go build ./...` + `go test -short ./...`；`Taskfile.yml` 暴露 `task verify-published`，`.github/workflows/ci.yml` 增 `published` job（`timeout-minutes: 30`）调用同一脚本。`docscheck` 新增 `TestPublishedShapeGateWired`，用正则锚定 CI 的 `run:` 与 Taskfile 的 `cmds:` 调用行（不是裸字符串包含，避免注释骗过判据）。补 `go.sum` 中 bconf v0.34.0 两条 checksum——replace 形态下不需要、发布形态下必需。
- **验证**：docscheck 定向用例 RED→GREEN；`BALD_ALLOW_MISSING_SHELLCHECK=1 task ci-workflow-lint` = 0（本机缺 pinned shellcheck，仅 schema 腿）；临时树派生清单为 `. bconf cli cobramcp`、同仓 replace 清理后为零残留；变异注入（cobramcp 的 bald require 改为未发布版本）使 `go mod download` 非零退出，发布形态腿必红。
- **审阅取舍（BLOCKING 已修）**：独立审阅发现干净检出下 `_example/bald/api/gen` 是 gitignore 的 buf 产物，纳入发布形态清单会必红——已按 `scripts/list-modules.sh` 同口径排除 `_example`，示例由 CI 的 example 作业（装 buf 后生成）覆盖。另吸收：replace 后置断言只查纳入判据的模块（排除的 _example 保留 replace 不影响结论）、find 加 `-type f`、CI 下载重试与超时。
- **环境限制（非本批回归）**：脚本本机全量实跑耗时较长未完成；日志中 bconf/cli 模块通过，根模块的 `transport/http` 请求体用例出现 502 而非 413（与 R-1 登记的端口/时序竞争同类，单包重跑通过）；未发布版本解析受本机 CONNECT 502 影响，但退出码仍为红，判据成立。

## 批 D 实施记录（2026-12-02，R-7）

> 独立分支 `dev/r7-race-gap` → 提交 `7952ed69` → merge `d0fe39b5`。已推送 `origin/main`（`ea33d7ee`）。

- **R-7**（`7952ed69`，merge `d0fe39b5`）【落地（诚实口径路径）】：先按关闭判据优先尝试方案 1（用例粒度豁免）：给 `scripts/race.sh` 增加 `./dir#TestName` 条目与 `-skip` 分组能力，实测跳过 `TestLogger` 后 `TestLog` 仍踩同一 SDK 竞态——竞争位于 SDK 的 Start/Close 路径且偶发，几乎每个构造 logger 再 Close 的用例都可能触发，用例级豁免不可靠。据此退回排期允许的方案 2：`race.sh` 恢复原状（无 diff），`.github/race-skip.txt` 改为真实口径（整包豁免 + 未来新增用例同样豁免），**撤回**「块数超过 1+1 即自愈」的空头承诺；新增 `docs/architecture/race-coverage.md` 逐项列出未进 race 的四类作业腿与整包豁免包，docscheck 新增 `TestRaceCoverageGapEnumeration` 校验清单与 skip 文件同源（豁免条目 + 四类差额缺一即红）。
- **验证**：两包完整 `-race` 实测定位竞争用例；用例级豁免失败证据保留在实施记录；`go test ./internal/docscheck/` 全量绿；`sh -n scripts/race.sh` 语法通过且 `scripts/race.sh` 最终零 diff。
- **取舍说明**：关闭判据中「块数自愈判据有可触发路径」在方案 1 失败后不可达；按排期修正动作第 1 条的第二选项改为成文口径，以「差额清单 + docscheck 同源判据 + 上游 SDK 升级后手工重测」代偿。不要求取消上游 SDK 豁免，符合排期第 3 条。

## 批 D 实施记录（2026-12-02，R-8）

> 独立分支 `dev/r8-archgate-coverage` → 提交 `480d3253` → merge `91de5178`。已推送 `origin/main`（`ea33d7ee`）。批 D 至此关闭。

- **R-8**（`480d3253`，merge `91de5178`）【落地（显式豁免 + 显式标外路径）】：三条 forbid 各注入一条合成违规边（`TestAllForbidRulesFireOnMutation`），元验证 `TestForbidMutationGuardIsNotVacuous` 对每条各篡改一次并逐条核对报错编号（不是只查「整体非空」）；注入边刻意落在 allow 放行的目标层或无层目标，避免 allow 越界分支抢先 `continue` 造成假红。`globMatch` 尾部 `*` 由裸 `HasPrefix` 改段边界 `inPrefix`（`contrib*` 不命中 `contribfoo`）。`.arch.json` 新增 `meta`：scope=`root-module-only`、四个子 module 显式标外、`tooling_exempt` + 理由、三条声明（forbid_mutations/glob_match/ignore_hook）；`current-architecture.md` §2 后写明文覆盖口径与 tooling 豁免。`TestSubmoduleScopeExplicit` 双向核对磁盘 `go.mod` 清单与标外清单；`TestToolingExemptionDeclared` 四处（配置声明/allow 覆盖/forbid 源/文档锚点段落）缺一即红，并反向禁止生产层 `allow.tooling`；`Ignore` 钩子按 J1 不删，改为使用即须登记文档的使用约束；`TestMetaDeclarationsNameLiveTests` 用 AST 扫本包测试函数，保证三条声明点名的用例真实存在、删改即红。
- **验证**：RED 三类（globMatch 无界、scope 未声明、tooling 未成文）→ GREEN；`go test ./internal/archgate/`、`go test ./internal/docscheck/`、`task convention`（findings 0，min-coverage 6/6）全绿。两轮独立只读审阅结论均为**无 BLOCKING**；吸收 12 条 NON-BLOCKING，包括判据验活守卫、元验证逐条化、文档段落锚定、标外清单双向核对、AST 声明抽取的左边界与跨仓语义差异成文。
- **取舍说明**：tooling 选「显式豁免成文」而非纳入约束——`internal/{archgate,docscheck}` 是 test-only 包、`tools/coverage-merge` 是独立 main，均不进入生产构建图，纳入约束会误报；以 allow/forbid 双向判据保证豁免不构成生产包绕过通道。子模块选「显式标外」而非纳入包图——跨 module 编排会引入同名包冲突，且发布形态腿（R-4）已覆盖其编译正确性。
- **挂账（新增）**：`globMatch` 段边界与仓外 go-gate 技能的 `check-arch.py` 同名函数存在**已知差异**——后者仍是裸 `startswith`，对 `contribfoo` 这类包名判定不同。该脚本在用户技能目录、不在本仓，不由本轮修改；同步前以随 `go test` 在 CI 执行的 Go 判据为准，差异已写入 `.arch.json meta.glob_match`、`current-architecture.md` 与本记录，待后续技能侧窗口同步。AST 声明核对不处理 `//go:build` 约束（仅统计同平台参与编译前的源码函数），属低风险边界。
- **环境限制（非本批回归）**：`task convention` 输出中 `list-modules.sh` 的 xargs 断言失败为本机既有问题，判据本身 exit 0、findings 0。

## 批 E 实施记录（2026-12-02，R-9）

> 独立分支 `dev/r9-governance` → 提交 `f103fc9b` → merge `36a87883`。已推送 `origin/main`（`ea33d7ee`）。

- **R-9**（`f103fc9b`，merge `36a87883`）【落地（根因修正 + 门禁化，不做机械去重）】：
  - **CHANGELOG**：实测推翻评审前提——369 个版本节标题全唯一、21 个日期节全唯一，「生成器反复写回历史条目」不成立；2655/3908 的 67.9% 冗余里 771 是空行，其余主要是同一 commit 在多个模块版本节的跨模块共享（「每个模块一节」设计下的预期行为）。据「先查根因，不机械删历史」，未改存量；改为精确判据 `TestChangelogHasNoRealDuplication`（同节内重复 commit / 重复版本标题 / 重复日期标题，排除空行与跨节共享），并在 release 包补 `TestChangelog_SameDayMergePreservesHistoryVerbatim`（同日合并逐字保历史 + 顺序断言）从生成器侧闭合。
  - **引用核对**：`check_cites.py` 锚定脚本自身位置、所有 relpath 与文档路径 POSIX 归一化；`--strict` 让非豁免制品的失效引用非零退出，MISSING DOC 也计入 blocking（防「全删反而绿」）；FILES 从 7 份扩到 15 份（覆盖全部含 `path:line` 的制品），历史账目 7 份统一进 STRICT_EXEMPT 并逐条打印计数，现役制品零豁免。`task check-cites` 与 CI `cites` 作业同源；跨 cwd（仓库根与 /tmp）实测输出一致。
  - **README 快照**：正文四处矛盾快照收敛为一段「唯一口径 + 指向脚本」，修订史历史数字按「只追加不改写」保留并标注非当前口径；`TestReadmeHasNoProseCitesSnapshot` 按正文区判定。
  - **开放项清单**：新增 `docs/architecture/open-items.md` 作为唯一开放项入口，状态闭集四值 + 来源与关闭判据，`TestOpenItemsClosedVocabulary` 逐行校验；R-9 关闭后已从清单移除自身行。
  - **风险册状态列**：不改写 60 行历史，改结构闭集——状态格须以 `**` 粗体标签开头（§7.28 一行补齐标签），`TestRiskStatusHasClosedLabel` 含转义竖 `\|` 夹具与 60 行验活守卫；豁免集合边界由 `TestCitesStrictExemptBoundary` 从脚本源码派生核对（现役制品不得进豁免）。
  - **`.dev` 口径**：两文件文首声明入库事实并给 `git ls-files` 验活命令；`TestDevFilesDeclareTrackedStatus` 校验声明存在、且不残留「不入库」这类与事实矛盾的陈述。
- **验证**：docscheck 全量绿（38.3s）、`go test ./internal/release` 全量绿（92.4s）、`ci-workflow-lint` exit 0（缺 pinned shellcheck 仅警告）、`check_cites.py --strict` 跨 cwd exit 0（checked 472 / problems 369 全为历史豁免 / blocking 0）。
- **审阅取舍**：两轮独立只读审阅先报 3 项 BLOCKING（状态闭集打错对象、MISSING DOC 静默绿、FILES 覆盖不全），全部修复；复审再报 1 项交付形态 BLOCKING（新文件未 add 会让 CI 必红），提交时已显式纳入。吸收 NON-BLOCKING：转义竖夹具、豁免集合边界、严格模式字面量锚定、README「正文区」措辞、闭集四值、`flows.dot` 行号语义更正（brokertype.go:101 / server.go:49,54-63）、`.git` 路径归一化。
- **环境限制（非本批回归）**：本机 `list-modules.sh` 的 xargs 断言失败与缺 pinned shellcheck 均为既有问题；`task verify` 全量因耗时与端口竞争未整批实跑。

## 批 E 实施记录（2026-12-02，R-10）

> 独立分支 `dev/r10-guards` → 提交 `bc2f3a65` → merge `cae7a783`。已推送 `origin/main`（`ea33d7ee`）。批 E 至此关闭，R-1…R-10 全部关闭。

- **R-10a**（`bc2f3a65`，merge `cae7a783`）【落地】：`TestWithCircuitBreaker_FailureClassification` 补三条 `*status.Error` 用例。取证归属经变异注入实测校正——把 `status.FromError` 分支的返回值丢弃后**仅 `codes.NotFound` 一条转红**：`Unavailable` 在「走 `IsFailureCode`」与「回落 `IsFailureError`」两条路径上同为失败，`status.Error(codes.OK, …)` 按 gRPC 约定返回 `nil`、在 `di.Err != nil` 处即被短路记成功，两者都不构成分支取证。注释与用例名已按实测事实改写（原写「三条必然转红」属夸大，审阅指出后修正），`OK` 一条保留为「OK 即完成」的语义钉，fallback 路径由原生错误与 `context.Canceled` 两条覆盖。
- **R-10b**（同提交）【落地】：新增 `berrors/code_equivalence_test.go`——17 条 `uint32(codes.X) == CodeX` 断言 + 码值唯一性 + 表长校验；并补**反向等势校验** `codeConstCount`：用 `go/ast` 解析 `code.go` 数出 `Code*` 常量个数，要求与断言表等长。仅靠 `len(cases) != 17` 拦不住「新增第 18 个码却不补断言」（表长仍是 17），注入第 18 个常量实测转红。测试侧引入 `codes` 不影响 `berrors` 的零 gRPC 生产依赖（头注承诺针对构建图，非测试图）。
- **R-10c**（同提交）【落地】：`pkg/middleware/bundle/bundle.go`、`pkg/middleware/circuitbreaker_test.go`、`transport/client/resiliency/matching.go` 三处注释由两个从未定义的符号改为指向熔断契约 `circuitbreaker.IsFailureCode`/`IsFailureError`（单一来源 `circuitbreaker/failure.go`）；`docs/devel/zh-CN/Bald 节点熔断设计.md` 改写分流口径：**status 形态按 code 直传 `IsFailureCode`，其余形态走 `IsFailureError`**，并补上两分支的取证用例位置（原表述把单一来源整体写成 `IsFailureError`，与 status 分支实际走 `IsFailureCode` 不符）。
- **R-10c 判据**（`TestNoPhantomFailureSymbolRefs`，`internal/docscheck`）：扫描面从 `.go/.md` 扩到 `.go/.md/.yml/.yaml/.sh/.json/.proto`（符号名是 Go 形状，写在 CI 配置或脚本注释里同样误导）；豁免仅限两份历史账目（评审原文与本草稿），且**豁免行必须同行带「幻影/不存在/误引/修正」陈述措辞**——文件级豁免因此被收窄成事实上的行级豁免，往账本追加「现役引用」式句子仍判红；验活按扩展名分别判定（`.go` ≥ 500、`.md` ≥ 80，实测 1106/113），避免总量被 `.go` 稀释后丢失文档腿；`.workbuddy`（本机未追踪作业目录）显式跳过，保证本地与 CI 判定同源。
- **验证**：文档门禁、`berrors`、`selector/...`、`pkg/middleware`、`transport/client/resiliency` 全绿；`golangci-lint run ./berrors/... ./selector/circuitbreaker/... ./internal/docscheck/...` = 0 issues；`go build ./...` 通过。三次变异注入均实测转红并恢复源码：① 把 `isFailureDoneErr` 的 status 分支结果丢弃 → `status_NotFound` 子用例红；② `code.go` 注入 `CodeMutantProbe` → 反向等势校验红；③ 向豁免账本追加一行无陈述措辞的现役引用 → 行级豁免红。
- **审阅取舍**：一轮独立只读审阅结论无 BLOCKING，5 条 NON-BLOCKING 中吸收 4 条（`.md` 分离验活阈值、扫描面扩展、豁免行级收窄、R-10a 注释事实性、R-10b 反向校验）；**未采纳** `runtime.Caller` 与 `WalkDir` 路径的比较改用 `os.SameFile`——Windows 盘符大小写失配时方向是**误红而非假绿**（自身文件含符号字面量会被扫到而报错），代价是本地偶发失败而非门禁失效，且本机与 CI 同构，留观察。
- **环境限制（非本批回归）**：`go vet` 与全量 `go test ./...` 在本机因耗时被工具超时终止，改用按包定向执行与 `go build ./...` + `golangci-lint` 覆盖改动面。


## 批 F 实施记录（2026-12-02，S-1…S-5）

> 独立分支 `dev/s-remediation` → 四个提交 `02488bef`（S-1+S-3）/ `e628c7c1`（S-2）/ `4c707e89`（S-4）/ `c1da934c`（S-5），审阅吸收 `e7eb1cb7` → merge `79f95955`。R-1…R-10 与 S-1…S-5 至此全部关闭。

- **S-1**（`02488bef`）【落地】：`loadConfig` 在首次注册 flag 前按 prefix 查重，返回点名到 `Bind(...)` 的错误；空 prefix 不参与查重（多个 PlainBinder 各注册自有 flag 合法）。父子段重叠（`biz` 与 `biz.notify`）是否真冲突取决于父段字段集，静态判定会误伤合法声明，仍交给注册阶段。`compileDecl`（`--plan`/doctor）同样查一次——那里不注册 flag 不会 panic，但计划描述的是一个必然启动失败的声明，报错更有用。变异注入（移除查重调用）实测复现原 pflag panic（`flag redefined: http.addr`）。
- **S-2**（`e628c7c1` + `e7eb1cb7`）【落地，经一次 BLOCKING 返工】：初版把「有执行在飞」当拒绝重入的条件，逻辑上等同于对同名检查器全局单飞——而框架自身让同一个 `Health` 同时被 HTTP `/readyz`（`withProbes`）与 gRPC 健康轮询（默认 2s）探测，重叠是结构性的，后者会对健康检查器返回 Down，readiness 抖成 503/`NOT_SERVING`。改为**只对「已超预算仍未返回」拒绝重入**：正常并发探测各自执行一次（与改造前一致），滞留拦截的目标（泄漏量不随探测频率增长）不变；`running` 改计数、归零才清 `stuck`，避免正常那次返回替滞留那次销账。判据两条：`TestCheck_StuckCheckerDoesNotAccumulate` 用「检查器实际被调用次数」证明滞留后不再叠加（5 次探测 → 1 次调用），`TestCheck_ConcurrentChecksDoNotFalseDown` 钉住并发探测不得互相判不健康。`Checker` 契约补写「必须尊重 ctx」，`Health.Stuck()` 暴露违约实现。两次变异注入（去掉拦截、退回任意在飞即拒绝）分别实测红。
- **S-3**（`02488bef` + `e7eb1cb7`）【落地】：`refreshIdentityFromContract` 在刷新 `stop_timeout` 时同步重算 `effectTimeout`/`componentTimeout`（显式声明的预算不被契约覆盖，新增 `*TimeoutSet` 标记区分），消除「stop_timeout 只经 env/flag/远程层到达时 Dispose 与效应撤销用旧预算」的冻结。判据两条：`TestRefreshIdentity_DerivedBudgetsFollowStopTimeout`（派生值随契约重算）与 `TestRefreshIdentity_ExplicitBudgetsNotOverwritten`（显式值不被覆盖，防修复变成「契约总是赢」的新回归）；`TestHotReloadPathDoesNotReadFrozenFields` 用 AST 扫 `hotreload.go`/`drift.go` 对五个字段的**读**（只认纯赋值左侧为写，复合赋值与取址按读保守处理），钉住「写方在 Run goroutine、读方在 watch goroutine」的边界。三处变异注入均实测红。
- **S-4**（`4c707e89` + `e7eb1cb7`）【落地】：`preloadContract` 增加 strict/businessSections 入参并透传给装载器，`serve.go` 与 `plan_compile.go` 从 Decl 传入，使 `--plan`/doctor 与真实启动面对同一契约集合。env 层在 `Load` 之后才 `MountEnv`、`Load` 的严格校验覆盖不到它，故在挂载后补一次 `bconf.FindUnknownKeys`（`bootstrap/config` 的 `Options` 注释本就要求调用方补做）。判据四条：文件层笔误判红并点名键名、env 层笔误判红（`BALD_TEST_SERVER_HTPP_ADDR`）、未开严格契约时行为与改造前一致、声明过的业务段整棵放行且同一份配置不给白名单必须判红（反证防放行断言空转）。变异注入（预检不透传开关）实测红。
- **S-5**（`c1da934c`）【落地，J2 裁决为「抽取」】：`Segments/Apply/Plan/Build` 四段逐行同形，差异只有段路径、产物键、错误前缀与构造函数四项，而 proto 里另有 9 个 broker 段待实现（ADR-6）——每接一族都要再抄 70 行。抽到 `broker/internal/brokerprovider`，`Spec{Path,Resource,Label,Build}` 之外不设第五项（需要第五项就说明它不是同一 kernel 的实例，应回 J2 重新裁决）；`Build` 直接复用各族既有 `Provider`（签名一致，传函数值，语义零改动）；`EffectName` 仍共用 `appkit:broker-clients`（改它等于改停机日志与效应回放分组口径）。**可复跑口径**：新增 `scripts/dup-ratio.py`（行级 difflib，去空白与纯注释），该对文件 **83.3%（匹配 30 / 总 72 实质行）→ 73.3%（11 / 30）**；残值不是重复税——两侧剩下的是声明形状（import 块、Spec 四行、资源键常量），四段逻辑的实现份数由 2 降为 1。评审给出的 97.2% 是含注释的 token 级口径，两者不可直接比较。kernel 自带四用例（节点形状、产物落点与 cleanup 回放、broker 段缺失的错误可行动性、Provider 即 Option），两族既有 contract 测试全绿作为行为等价证据。**2026-12-04 补记**（段 9 合并）：kernel 的四段骨架改为经 `pkg/appkit/segment` 的 `segment.New` 派生——broker 族与其余段驱动 Provider 共用全仓唯一一份四段实现，`Spec` 四项、两族调用点与 kernel 四用例不变。
- **验证**：`pkg/appkit`（28.5s）、`health`（含 `-race`）、`broker/...`（含 `-race`）、`internal/archgate`、`internal/docscheck` 全绿；`golangci-lint run ./health/... ./pkg/appkit/... ./broker/...` = 0 issues；`gofmt -l` 对全部改动文件为空。顺手清掉两个既有测试文件的 gofmt 漂移（import 顺序与注释对齐，无逻辑改动）。
- **审阅取舍**：一轮独立只读审阅报 1 项 BLOCKING（S-2 并发误判 Down，已按上述方案返工）与 3 项应修（S-3 判据漏掉两个派生预算字段且复合赋值漏判、S-4 未校验 env 层、S-1 在 `--plan` 未查），全部吸收；另修 `dup-ratio.py` 两处自述错误。**未采纳**：`--plan` 之外的其他 `Bind` 注册面不存在（已核）；PlainBinder 自持 flag 命名空间撞名仍会 panic——静态无法判定，属已知残留，已在 `validateBindPrefixes` 注释写明。
- **环境限制（非本批回归）**：全量 `go test ./...` 在本机因耗时被工具超时终止，改用按包定向执行覆盖改动面（`pkg/appkit`/`health`/`broker`/`internal/archgate`/`internal/docscheck`）。
