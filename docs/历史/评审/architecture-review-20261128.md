# bald 增量架构评审（2026-11-28）

> **基线**：`main` @ `058f4756`。评审视角 = 增量：architecture-review-20261118（AR-1…31，已全部关闭；过程稿已删，仍被源码引用的三条结论留在 risk-review §58）、[architecture-debt-remediation.md](../迁移/architecture-debt-remediation.md)（ADR-1…18）、`.dev/smell.md`（C/W/S 层，2026-11-26 回填）、risk-review §7.x 登记册已收录条目**一律不重报**；登记过而未执行的，本轮执行或核销并在此标注。
> **参照系**：消费者 `../bald-admin`（12 域生产范式）与 `_example/bald`（用户照抄模板）。
> **判据**：设计判据 J1–J9；死代码按 J1 只登记不删除。
> **证据等级**：【已复现】= 实跑命令/测试；【读码确证】= 完整推理链；本轮无【疑似】级条目。

## 总览

本轮新登记 **2 条结构性缺陷 + 2 条示范/文档失真**，核销登记存量 **2 条**，执行登记存量 **1 条**：

| # | 缺陷 | 位置 | 严重度 | 证据 | 本轮处置 |
|---|---|---|---|---|---|
| N-1 | http/grpc 双面装配缝双轨：kernel 持有 transport 工厂，分层方向倒挂 | `transport/{http,grpc}/contract`、`pkg/appkit/standard.go` | 中高 | 读码确证 | **已执行**（S3，见本节末「执行记录」；规格步骤 3 有偏离：不留 Deprecated 转发） |
| N-2 | `_example` 示范教「复制框架实现」，绕开既有装饰接缝 | `_example/bald/internal/bootstrap/providers.go` | 中 | 已复现 | **已执行**：收口到 `StandardLoggerProvider(deco...)` 一行 |
| N-3 | `Bind` 文档示例引用不存在类型 | `pkg/appkit/appkit.go`（Bind 注释） | 低 | 已复现 | **已执行**：示例改业务段形态 |
| N-4 | cobramcp 双引擎同形遍历各持一份复制（`.dev/smell.md` Suggestion 存量） | `cobramcp/config.go`、`cobramcp/server.go` | 中 | 已复现 | **已执行**：收敛 `walkToolCmds` + `cmdFilterBase` |
| N-5 | cli 非原子写（smell Suggestion 存量「14 处 os.WriteFile」） | `cli/internal/**` | — | 已复现 | **核销**：现值 0 处，fsatomic 已全覆盖写面 |
| N-6 | bconf 双折叠算法（smell Suggestion 存量） | `bconf/foldkeys.go` vs `bconf/unmarshal.go` | — | 读码确证 | **降级观察**：分工有文档、原语共用 `lookupKeyFold`、`bconf/fold_invariant_test.go` 已有一致性守卫 |
| N-7 | server 声明面 ≠ 生成接线面：白名单 10 面、模板接线 6 面，其余 4 面「Gate2 庆祝、启动报丧」 | `cli/internal/codegen/appspec_contract.go`、`appspec_gen.go`、appspec.proto `ServerSpec` | 中 | 读码确证（证据链见专节） | **已执行**（bconf 变更窗口 P1–P3，2026-11-29，见专节执行记录）|

## N-1【中高】http/grpc 双面装配缝双轨，bootstrap kernel 反向 import transport —— **已执行**（S3，含规格偏离记录）

- **现象**【读码确证】：14 个能力面（cron/mcp/asynq/kafka/rabbitmq/sse/websocket/gateway/client、cache/{local,redis}、registry/{etcd,nacos}、metrics/{prometheus,otel}、broker/{kafka,rabbitmq}、contrib）全部走「`X/contract` 包 = 契约段映射 + appkit 接线」单一模式；唯独 **server.http 与 server.grpc 没有 contract 包**——其工厂 `HttpServerProvider`/`GrpcServerProvider`、选项类型 `GRPCServerOption`、Provider 签名 `ServerProvider` 住在 `bootstrap` 根包（`bootstrap/server.go`），health 后端推送循环也在 `bootstrap/health.go`。
- **倒挂边**【读码确证】：`bootstrap → transport、transport/grpc、transport/http、grpc-go、health`。kernel 模块直接依赖两个具体传输实现；`pkg/appkit/standard.go` 的 stdHTTPProvider/stdGRPCProvider 再消费 bootstrap，形成「引擎 → kernel → 具体 transport」链——所有 contract 包经 appkit 传递性背上 grpc/http 编译成本。`bootstrap/` 全仓 import 面：`pkg/appkit`、`_example`、`contrib/config-nacos`。
- **根因链**【读码确证】：`appkit.Provider` 是引擎词汇 → 契约包统一 import `pkg/appkit`（`transport/cron/contract/provider.go` 即范本）；而 std 段的 Provider **实现体就住在 appkit 包内**（`pkg/appkit/std/std.go` 头部「实现落点说明」自证）。于是 http/grpc 工厂若按 cron 模式放进 `transport/{http,grpc}/contract`，需要 appkit import 自家下游 → 模块环。当年为避环落进 bootstrap（不 import pkg，方向合法）——`contrib/config-nacos/provider.go` 头注释记录的同款约束（「把 Provider 放回任一者会形成模块环」）证明这是系统性约束而非一次失手。
- **持续代价**【读码确证】：① 同一角色的装配知识两套形状（contract 的 `Type` 常量 + `Provider()/AppProvider()` vs bootstrap 的 `WithXxx` 选项工厂），CLI `providerHints` 派生规则「server.\<face\> → transport/\<face\>/contract」对 http/grpc 不成立，靠例外表特判（`pkg/appkit/segment_coverage.go` 注释「由 std 装配，同样不入表」）；② §7.40 的「本地 pkg + 已发布 bootstrap」漂移人口由这条链放大；③ ADR-10 的 contrib/一级模块判据成文了「放哪」，没覆盖「kernel 不该认识具体 transport」这条方向判据。
- **为什么本轮不动**：修复要先把 std 段实现体拆出 appkit（打破其「包内测试不经 import 环」的现状约束）才能给 `transport/{http,grpc}/contract` 让出接线位；改动跨 `pkg`、`bootstrap`、`transport/http`、`transport/grpc`、`cli`（例外表特判回收）≥5 个 module 与 owned 生成树，且每一步受 §7.40 replace 人口约束。属立项动作，按下述规格冻结，随大版本或独立分支批次执行。

### N-1 收敛规格（冻结，按序执行）

1. 新建 `transport/http/contract` 与 `transport/grpc/contract`：**只迁**契约段→server 的映射与选项类型（不 import appkit，范本 = `transport/cron/contract/contract.go` 的「不 import bootstrap、返回自有函数类型」段）；gRPC 健康推送循环随 `GrpcServerProvider` 迁入 `transport/grpc/contract`。
2. `pkg/appkit/standard.go` 改 import 两个 contract 包。module 图新增 `pkg → transport/{http,grpc}` 边——**先审计 §7.40 人口**：33 个 replace pkg 的 module 里凡缺 `transport/http`、`transport/grpc` 相对 replace 的，补 require + replace（沿用仓内相对 replace 形态），否则远端重演「undefined」类红。
3. `bootstrap/server.go` 原符号保留为 **Deprecated 薄转发**（一个 minor），大版本删转发，`bootstrap → transport` 边随之消失，kernel 收敛回「契约装载 + 配置源工厂」单职责。
4. `pkg/appkit/segment_coverage.go` 例外表删 http/grpc 特判，统一走派生规则；guide 的 Provider 接入范本与 `bald convention` catalog 卡同步为单轨。
5. 门禁：逐 module build + test -race + `task acceptance` + `bald gen verify` + docscheck；`_example/bald` owned 树若含 bootstrap 转发引用则 `bald gen app --adopt` 重派生。

不裹挟的部分：std logger/audit Provider 的拆包（它们不 import transport，不承载倒挂边）、`pkg/` 改名（ADR-16 永久挂账）——各自独立批次。

### N-1 执行记录（2026-11-28，dx-flatten S3）

- **步骤 1**【落地】：新建 `transport/http/contract`（`Option`/`WithHandler`/`Provider`，形状照搬 `transport/gateway/contract`）与 `transport/grpc/contract`（`Option`/`WithUnaryFunc`/`WithRegister`/`WithHealth`/`Provider` + reflection 契约消费；`bootstrap/health.go` 的推送循环逐字搬入 `health.go` 更名 `NewHealthServer`）。两包均不 import appkit/bootstrap。
- **步骤 2**【落地简化】：`pkg/appkit/standard.go` 两个 std Provider 改引 contract 包。§7.40 人口审计整步作废——S2 扁平化后各族与 appkit 同 module，无 per-module require 可补。
- **步骤 3**【偏离规格：不留 Deprecated 薄转发】。实测 `bootstrap.HttpServerProvider`/`GrpcServerProvider`/`WithGRPC*`/`WithHTTPHandler`/`NewGRPCHealthServer`/`ServerProvider` 在 cli 模板、`_example/bald`、bald-admin 三处消费面**零引用**（外部全部走 `appkit.WithHTTP/WithGRPC/WithGRPCOptions/WithGRPCOptionsContract`，唯一仓内消费者是 appkit 自身）。留转发 = `bootstrap→transport/{http,grpc}` 边整轮存活，forbid 判据无法翻绿、变异测试无法证明墙存在；v0.x minor 允许破坏性变更，旧引用方冻结在已发布 tag 线上不受影响。`bootstrap/server.go`、`bootstrap/health.go` 及对应测试直接删除。
- **步骤 4**【落地】：`segment_coverage.go` 的 `providerHint` http/grpc 特判改为派生自 `builtinServerSegments` 唯一真相源（名单不在判据函数里重复）；guide《Provider 接入》§2.1 表与 §6 内置说明、`bald convention` 卡（bootstrap-r09 改写、observability-r06 落点更名）同步单轨口径。规则总数不变（205 条，改文本不新增 ID）。
- **闸门**【落地】：`.arch.json` 翻绿——S2 存量 25 条违规归零（forbid 2 条随文件删除；allow 23 条被新六层矩阵按真实角色判合法：families→kernel=contrib/config-nacos 注册模式、engine/kit→families=SPI 消费）；`--verify` 144/144 归层 100% 零 FAIL 零 WARN、`--blind-spots` 无 source 规则 0 个；新增原生门禁 `internal/archgate`（读同一份 `.arch.json`，镜像 check 语义 + 防空转 + **变异注入**：bootstrap→transport/http、transport/grpc 合成边判红并点名 forbid 规则，bootstrap→pkg/appkit 判 allow 矩阵越界）——步骤 3 的「现值 0」由此变成「判据真实存在」。
- **acceptance 表**新增 2 条 ci 腿（transport/http、transport/grpc 的 contract 行为判据），scope=ci 实测 30 腿 / 229 判据全过。
- **文档核销**：《Bald Bootstrap 设计》协议服务器/health 两节重写、《框架契约总览》能力地图「bootstrap 两类工厂」、《Bald 健康检查设计》归属表、current-architecture 关键接缝、flows.md/flows.dot 证据行、《应用框架设计》职责表、《Bald 传输层设计》头注。`module-deps.dot`/`bald-c4.dsl` 的 bootstrap 节点文字与 svg 重渲染留 S4（既有挂账）。
- **发版注意（挂 S4）**：本批属破坏性 v0 minor——`bald release` 前须确认 cli 生成模板零发射旧符号（已实测），并在 CHANGELOG 写明「v0.57.0 起 server 工厂在 `transport/{http,grpc}/contract`，旧 `bootstrap.*` 服务器工厂符号删除不留转发」。

## N-2【中】`_example` logger 示范漂移：教复制而非用接缝 —— **已执行**

- **现象**【已复现】：`_example/bald/internal/bootstrap/providers.go` 原 73 行手抄 `stdLoggerProvider` 全套四件（Segments/Apply/Plan/Build），只为给日志加脱敏装饰。而 `pkg/appkit/standard.go` 的 `StandardLoggerProvider(deco ...bslog.Option)` 注记明说「装饰只需替换默认 Provider：std.Standard() 后追传本构造器即可」；消费者 bald-admin（`internal/bootstrap/assembly.go:272`）正是这么写的。**接缝存在，示范却教复制**——`_example` 是用户照抄的模板，等价于把 J2 重复税批发给每个新应用。
- **已漂移证据**：复制版报错文案 `"logger: ... builtin path supports only \"slog\""` 与框架现行 `"appkit: ... default path supports only \"slog\";\n  remote/custom backends need a logger provider:\n    appkit.MustServe(...)"`（带教学指引）已经分叉；复制版也没有 std 的「单项直通不包 MultiLogger」注释语义锚点。框架侧协议再演进（如阶段 A 行为、EffectName 改名），复制版静默腐烂，docscheck/gen verify 都拦不住非 owned 手写文件。
- **修正**：providers.go 收敛为一行 `appkit.StandardLoggerProvider(bslog.WithFilter(...), bslog.WithAttrs(...))`；providers_test.go 从断言私有类型改为直接回归接缝产物（脱敏/service.name 判据不变）。
- **验证**【已复现】：`_example/bald` 无 tag `go build ./...` + `go test ./...` 全绿；`-tags nacos` 变体红项为本机缺 nacos/etcd 服务的环境依赖（HEAD 原样同红，已用 stash 复核），非本轮回归。

## N-3【低】`Bind` 文档示例引用不存在的类型 —— **已执行**

- **现象**【已复现】：`pkg/appkit/appkit.go` 的 `Bind` 注释示例 `appkit.Bind("http", &bootstrap.Http)` / `&bootstrap.Grpc`——`bootstrap` 模块无 `Http`/`Grpc` 类型（`rg 'type (Http|Grpc)' bootstrap/` 零命中），照抄即 `undefined`（正是 §7.40 红过的报错形状）；且 `server.http`/`server.grpc` 引擎装配时已代为 Bind（`pkg/appkit/bootstrap_assemble.go:102`、`:105`），业务再登记属重复注册源。
- **修正**：示例改为业务段形态（`Bind("biz.notify", &notify.Conf)` + 键路径/flag/env/yaml 四者一致说明与 PlainBinder 空前缀形态），并写明「契约 server 段已由引擎绑定，业务无需重复登记」。与 bald-admin 实际用法（`Bind("", svrOpts)`，PlainBinder）对齐。

## N-4【中】cobramcp 双引擎遍历复制 —— 登记存量，**本轮执行**

- **来源**：`.dev/smell.md` Suggestion 层「cobramcp 双引擎（config.go vs server.go 两套 registerToolsRecursive/cmdFilter）」，11-16 登记、未列入后续批次处理，本轮核查仍在（两份同形遍历）。
- **修正**：新增 `cobramcp/toolwalk.go`——`walkToolCmds`（叶子先序递归、过滤点、selector 按登记序求值、首配即停的**单一遍历骨架**）+ `cmdFilterBase`（hidden/deprecated/不可运行三判据）。两引擎差异全部收进 visit 回调：Config 面首配即停（返回 `stop=true`）、建工具失败短路遍历；MCPServer 面 `RegisterHandler` 失败**保留原语义**继续试后续 selector（`stop=false`），含「失败时 toolMetas/toolPaths 已写入」的既成 quirk 也不变——注册面行为零改动，只去重形状知识。
- **验证**【已复现】：`cobramcp` module `go vet` + 全量 `go test`（含 TestCmdFilter、TestNewMCPServer_HiddenDeprecatedFiltered、determinism、REST/serve 覆盖组）+ `golangci-lint run` 0 issues。

## N-7【中】server 声明面宽于生成接线面 4 面 —— S1b 侦查发现，**已执行**（bconf 变更窗口 P1–P3）

- **来源**：dx-flatten S1b（变体接线生成化）侦查 `cli/internal/codegen` 面派生逻辑时确证（2026-11-28），非重报：ADR-6 登记的是 http3/graphql/tcp/redis_server/webrtc 五面的下线残留，本条是**残留之后仍开放的 4 面**。
- **证据链**【读码确证】：
  1. **契约承诺面**：`bconf/proto/bootstrap/v1/server.proto` `message Server` 含 `sse=5`（:471）、`websocket=6`（:472）、`kafka=21`（:574）、rabbitmq 子段——四面是合法契约段。
  2. **Gate2 白名单**：`cli/internal/codegen/appspec_contract.go:201` `implementedServerFaces` 共 10 面（含上述 4 面），声明即放行。
  3. **生成器接线面**：`cli/internal/codegen/appspec_gen.go:177-184` 只派生 6 个面 flag（HasHTTP/HasGRPC/HasGateway/HasCron/HasAsynq/HasMcp，`AnyFace` 同口径），`appspec_tmpl_app.go` 的接线分支也只覆盖这 6 面——sse/websocket/kafka/rabbitmq **零生成接线**。
  4. **运行期后果**：声明这 4 面且无人手工接线时，引擎计划期 L3 报 `appkit: bootstrap config declares sections with no consumer:`（`pkg/appkit/segment_coverage.go:101`）——正是白名单注释（`appspec_contract.go:190`）自称要止血的 ADR-6 同族「gen 庆祝、启动报丧」，只是止血口径选在了「transport/ 有实现目录」而非「生成器有接线」。
  5. **多角色放大**：`ServerSpec`（`bconf/proto/bald/appspec/v1/appspec.proto:221-246`）只有 http/grpc/gateway/cron/asynq/mcp 开关，无这 4 面字段；`projectServer` 是整段覆盖投影（:233 注释），未声明的开关段在角色投影里**被裁掉**——多角色树下连手工接线的声明面都表达不了。
- **守卫缺口**：`appspec_contract_transport_test.go:26` 只钉「白名单 ⊆ `transport/` 目录」一条腿；「白名单 ⊆ 模板接线面」「白名单 ⊆ `ServerSpec` 可投影面」两条不变量无任何 gate——纯靠注释维持，与 J2（重复税抽单一闸门）相悖。
- **处置（冻结理由）**：完全生成化需三件套同改——① `ServerSpec` 加开关字段（bconf proto 变更）、② 模板接线分支、③ 白名单口径改写 + 上述两条不变量的同源测试。①被 AGENTS.md 的 cli 零 replace 纪律编排挡死（cli 只能依赖已发布 bconf tag），S1 不是该变更窗口。本轮不动代码；bconf 窗口到来时按 ①②③ 一并落地，测试与实现同批。

### N-7 执行记录（2026-11-29，bconf 变更窗口 P1–P3）

- **① `ServerSpec` 开关**【落地，已发 `bconf/v0.33.0`】：`bconf/proto/bald/appspec/v1/appspec.proto:248` 起增 `sse=9`/`websocket=10`/`kafka=11`/`rabbitmq=12` 四个 bool，注释与 cron/asynq/mcp 先例同形、字段号续接不留空洞。产物按三把 pin 现编重出（`bconf/buf.version`、由本 module protobuf 编出的 `protoc-gen-go`、`bconf/protoc-gen-go.goversion`），`TestGeneratedMatchesProto` 字节零差异。
- **② 生成接线**【落地】：`cli/internal/codegen/appspec_tmpl_app.go:120` 增四面 import 守卫，`:209`（主路径）与 `:292`（角色路径）各出四面装配块。四面的段驱动导出本来就是 `AppProvider(opts ...Option) appkit.Provider`（`transport/sse/contract/provider.go:39`、`transport/websocket/contract/provider.go:30`），裸调用即装配，授权钩子/订阅回调等业务装饰留在各自自持文件——与既有 6 面零形状差异。
- **③ 多角色投影与消费登记**【落地】：`cli/internal/codegen/appspec_validate.go:456` 起 `projectServer` 增四面分支，开关语义逐字复制 cron/asynq/mcp——角色开关开且全局有该段则整段继承（AppSpec 不复述 bconf 字段），无全局段则投影出空段（空段 = 用实现默认起该面），开关关则裁段；`cli/internal/codegen/appspec_gen.go:191` 派生四个 `Has*` flag 并入 `AnyFace`，角色 flag、else 继承分支与全局面并集（`:336`）同批补齐。`builderConsumed`（`cli/internal/codegen/appspec_validate.go:568`）登记四个 `meta.roles.server.*`，J8「契约不超承诺」的全字段消费守卫由此判到——原证据链第 5 条「多角色树下连手工接线的声明面都表达不了」已不成立。
- **④ 两条缺失不变量**【落地】：`TestImplementedServerFacesProjectable`（`cli/internal/codegen/appspec_contract_transport_test.go:48`）按 protobuf 描述符判「白名单 ⊆ `ServerSpec` 同名字段」，字段改名/删除即红；`TestImplementedServerFacesWiredByTemplate`（同文件 `:60`）以 plain + gateway 双渲染取并集，实测「白名单 ⊆ 模板接线面」，并反向判标记表与白名单双向同源（表含白名单外的面同样判红）。守卫缺口从「纯靠注释维持」升级为两条腿机器判据，新增服务面必须同时改 proto 开关、模板接线与白名单才过得了闸。
- **⑤ `_example` 实树与运行时实证**【落地】：`_example/bald/appspec.json` 的 `bootstrap.server` 增 sse（`127.0.0.1:0` + `/events`）与 websocket（`127.0.0.1:0` + `/ws`）两段，api 角色增两开关；`gen app --adopt` 与 `gen domain --adopt` 重派生后 `gen verify` clean（app 24 / domain 5 files in sync）、`gen app --check` 零漂移，worker 角色按投影规则不含这两段。运行时证据取真实 `appkit.Serve` 链（`_example/bald/internal/bootstrap/client_e2e_test.go:31`）：日志 `[sse] server listening on: 127.0.0.1:56809`、`[websocket] server listening on: 127.0.0.1:56808`、`appkit started servers=5`（http/grpc/mcp/sse/websocket）——证据链第 4 条的 L3 `sections with no consumer` 在这两面上结构性不可能了。
- **kafka/rabbitmq 有意不进实树**：两面是 broker 型消费面，`Start` 要连真 broker，而 `_example` 的启动腿在无 docker 环境跑——契约缺口的判据层次不能靠降级换绿，故由 ②③④ 的 fixture 覆盖接线与投影，与既有「`transport/{kafka,rabbitmq}` 无业务进程消费者」同口径。
- **顺带修复 #57 的第二形态**【落地】：本批次 R1 暴露 `bald release` 的消费者形态自锁——宿主模块（cli）不进批次时 sync 仍会写出它指向批内未发版本的 require 行（悬空引用）。`cli/internal/release/plan.go` 增 `Plan.HostDeferred`（PlanVersion 4），`consumerUpdates` 返回 (consumers, hostDeferred)，该行移出 Consumers 并由 `PrintPlan` 打处置指引（tag 后单独 `go get` + tidy 归位）；判据 `TestBuildPlan_DefersToolHostConsumerRequires` 覆盖延期态与 replace 窗口放行态。R1 实战两种形态各验一次：cli 以入批延期出批、admin 侧以消费归位单独 chore 提交。
- **参照系 `../bald-admin`**：未声明新面，零改动。后续若把手写 `internal/bootstrap/sse.go` 迁到生成接线，须**先删**手写的 `ssecontract` Provider 声明——同面双注册在引擎里是**合法覆盖**（末者胜、只建一台，计划里留一条 `override` 诊断），所以迁移不必摘掉手写的带装饰 Provider——口径已成文在《Provider 接入》§3.1，并有一次性副本实测（`server.sse` 节点数 1、`servers` 不增、装饰 after-build 被跑到）。
- **闸门与发版**：cli `go test -count=1 ./internal/{codegen,release}/` 全绿、`_example/bald` 全量 `go test ./...`（含 `-tags grpcgw` 计划腿）全绿、bconf 全量测试与产物字节判据绿、`gen verify` clean；发布两批——`bconf/v0.33.0`（P1，tag 95755a40）与 `bald/v0.58.0` + `cli/v0.20.0`（P2/P3，tag b711914f，CI 全绿）。发布物端到端实证：从公共代理 `go install github.com/kalandramo/bald/cli/cmd/bald@v0.20.0` 装出的二进制对本示例声明重跑 `gen app`，产物出 `ssecontract`/`wscontract` 接线与两段契约——零 replace 独立 module 的承诺兑现。ADR-6 的 http3/graphql/tcp/redis_server/webrtc 五面残留下线仍留大版本窗口，不随本条重开。
- **收尾批（2026-11-29）**：`bald/v0.59.0` + `cli/v0.21.0`（tag `db01b89d`）带出三件 N-7 的
  后续——override 诊断标出声明下标并挂 `see:` 锚点、CHANGELOG 的版本配套表改取 `go.mod` 现值、
  服务面装饰配方成文（《Provider 接入》§3.1）；蒸馏卡现值 **25 张 / 207 条**（13 条带机器判据）。
  同一日另跑了一轮无效代码与文档清理（3 条真无效删除、markdown 74→57 篇），账记在
  `risk-review.md` §8「8 收尾」，本轮未发版——含两处导出符号删除，需下一版才对消费者可见。

## 登记核销与状态回填

| 条目 | 登记处 | 本轮实测 | 处置 |
|---|---|---|---|
| cli 非原子写（14 处 os.WriteFile） | `.dev/smell.md` Suggestion | `rg 'os\.WriteFile' cli -g '!*_test.go' -g '!cli/internal/fsatomic/*'` = **0 命中**；写面已全走 `cli/internal/fsatomic`（prd/compose/ide/codegen） | 核销，登记不再挂账 |
| bconf 双折叠（foldkeys vs unmarshal 读侧兜底） | `.dev/smell.md` Suggestion「口径漂移已现端倪」 | 两实现分工成文（落树前折叠 vs 读侧兜底），共用 `lookupKeyFold` 原语，`bconf/fold_invariant_test.go` 存在一致性守卫 | 降级为观察项；再出现单侧修序时要求共享 fixture 升级 |
| transport/subscribe 0 测试 | `.dev/smell.md` 测试缺口 | `transport/subscribe/*_test.go` 不存在，仍属实 | 维持立项挂账 |
| ADR-8 assemble 余量 / ADR-6 远期 / `pkg/` 改名 | debt-remediation | 前轮已收口/已冻结 | 不重开 |

## 检查过但排除（本轮）

- `transport` 根包 import broker：实为 `transport/internal/brokertype` 适配器内部包引 broker/metrics，接口中枢自身干净——不成立。
- 依赖图 DFS 无环、越层边复核（本轮边集与 `module-deps.dot` 一致）：新增观察只有 `bootstrap→transport` 一条，已归入 N-1。
- 包级可变状态、`sync.` 原语使用、docs 层 `bootstrap.Http` 扩散（rg docs/ 零命中）：未发现新缺陷。
- admin 侧 `appkit.Bind("", svrOpts)` PlainBinder 用法与 `WithGRPCOptions/WithGRPCOptionsContract`：均走既有接缝，无框架缺口。

## 本轮改动清单

| 文件 | 改动 | 验证 |
|---|---|---|
| `_example/bald/internal/bootstrap/providers.go` | 手抄 loggerProvider → `StandardLoggerProvider(deco...)` 一行 | build + 全量 test 绿 |
| `_example/bald/internal/bootstrap/providers_test.go` | 断言从私有类型改为接缝产物 | 脱敏/service.name 判据原样通过 |
| `pkg/appkit/appkit.go` | Bind 注释失真示例修正（仅注释） | — |
| `cobramcp/toolwalk.go`（新增）、`cobramcp/config.go`、`cobramcp/server.go` | 双引擎遍历/基础过滤收敛单源 | vet + test + lint 全绿 |
| `docs/architecture/README.md` | 导航表补本评审行 | docscheck |
