# 用 bald CLI 起步新服务（bald gen app）

> 定位：面向 **bald 使用者**（从零起步的开发者）的分步指南：安装 CLI → 写 AppSpec → 生成骨架 → 起服务 → 加域 → 接授权。框架内部设计见 [Bald 声明式装配设计](../../devel/zh-CN/Bald%20声明式装配设计.md)（目标骨架、生成物维度）与 [代码生成工具设计](../../devel/zh-CN/代码生成工具设计.md)；本页只讲「怎么装、怎么写、怎么跑」。
> 形态基准：仓库示例 [`_example/bald`](https://github.com/kalandramo/bald/blob/main/_example/bald)——本页代码块均与该示例或生成器模板逐语句对账。
> 状态：已实现。端到端路径已由生成树的 `--check` 与三态授权闭环测试钉住（见文末「验证」）。
> **外部项目口径**：本页里的 `api/proto`、`api/protos`、`proto` 是**使用方工程**的
> proto 候选根（`gen domain` 的扫描布局），不是本仓的包路径——本仓的 `api/` 是装配词汇层。

---

## 1. 前置条件

- Go ≥ 1.27.5（bald `go.mod` 声明 `go 1.27.5`）。
- 网络可达 `https://goproxy.cn`（国内默认可用）或 `proxy.golang.org`。
- 一个 Go module 项目（下文以 `example.com/my-service` 为例，按需替换）。
- 服务本身只需 bald 库；**代码生成器是独立 CLI**，不随业务代码引入。

## 2. 安装 CLI

```bash
go install github.com/kalandramo/bald/cli/cmd/bald@latest
bald --help   # 验证安装
```

- 要**钉住生成器行为**，把 `@latest` 换成具体 tag（如 `@v0.7.2`）。
- **不装二进制**、在既有工程里直接跑：`go run github.com/kalandramo/bald/cli/cmd/bald@<tag> gen …`。
- **一步起项目**：`bald new example.com/my-service` 在空目录里直接写预置 `appspec.json`（`meta.name`/`meta.module` 已替换）并生成整棵树，等价于 `bald gen app --preset webserver --name my-service --module example.com/my-service --out ./my-service` 的三段流水线；`--preset` 可选 `webserver` / `worker` / `fullstack` 等（`bald new --help` 列出全部）。目标目录必须为空——往既有树里加生成物仍走下面的分步流程。
- CLI 提供 6 个生成子命令：`gen app`（装配骨架目录树）、`gen domain`（域驱动生成物）、
  `gen proto`（CRUD proto 骨架）、`gen store`（实体骨架）、`gen resource`（一条命令加资源
  链路，见 §6.1）、`gen verify`（只读校验生成树与声明一致，见 §4.3）。gen 之外还有
  `convention`（查规范，AI 会话的规范通道）、`compose`（本地集成依赖，README 有速查）、
  `prd`（会话翻译提示词）与 `ide init`（生成 AI 工具的引导物）。
- **日常动作在顶层**（不在 `gen` 下）：`bald check`（= `gen verify`，提交前自证）、
  `bald plan` / `bald doctor`（转发到树自己的二进制打印装配计划与诊断，多角色树用 `--cmd` 指名）、
  `bald add domain`（既有树加域，见 §6.1）。

### 2.1 多发布单元升级守则

bald 是 **4 个独立发布单元**的仓库：聚合根 `github.com/kalandramo/bald`、契约 `bald/bconf`、
工具 `bald/cli`、桥接 `bald/cobramcp`。业务工程升级时按三条守则核对，缺一步都可能在
「升级成功」后当场编译失败：

1. **按 CHANGELOG 的「本批版本配套」表核对 require 组合**。每批 CHANGELOG 顶部附有各
   发布单元本批版本的内部依赖现值（如 `bald v0.61.0 → bconf v0.33.1`）；升级聚合根时把
   工程里 `bald/bconf` 的 require 对齐到表列版本，再 `go mod tidy`（从各 module tag 解析）。
2. **`bald/cli` 依赖要靠 blank import 钉住**。`bald/cli` 不是任何源码的 import，
   `go mod tidy` 看不见它、会把 require 删掉，下一次 `go run` 就断。在工程里放一个只带
   build tag 的工具文件——不参与普通构建但 tidy 因此保留 require：

   ```go
   //go:build tools

   package tools

   import _ "github.com/kalandramo/bald/cli/cmd/bald"
   ```

   不想加工具文件就固定用 `go run github.com/kalandramo/bald/cli/cmd/bald@<tag> …`
   （版本落在脚本里而不是 go.mod）。
3. **tag 发布后不可改写**。goproxy 缓存不可变，发布批的版本组合以 tag 为准；新 tag 的
   sum.golang.org 校验和收录有数小时延迟，期间报 404 属正常（见下方背景块）。

<details>
<summary>背景与坑：为什么 CLI 独立 module / 代理滞后的假失败 / 既有工程钉版本 / 校验和延迟</summary>

- **为什么 CLI 住在独立 module**：Go 为命名包按版本安装时读取目标 module 的**已发布**
  `go.mod`，含任何 `replace` 就拒绝（实测拆分前 `v0.31.0`/`v0.36.0`/`v0.37.0` 三个根 tag
  同一条错误：`The go.mod file for the module providing named packages contains one or
  more replace directives`——根 `go.mod` 有 19 条指向目录的 `replace`）。`cli/go.mod`
  因此必须零 `replace`，仓库根做不到（风险评审 §3.4 的方案 B）。
- **按 tag 装是真路径，不是纸面承诺**：`cli/v0.1.0`（拆分后第一个 tag）实测过——零
  `replace` 的 scratch module 里安装成功且 `bald --help` 正常；代理上该 tag 的 `go.mod`
  原文 replace 条数为 0。
- **源码检出**（改生成器本身，或代理未索引到新 tag）：`git clone https://github.com/kalandramo/bald.git && cd bald/cli && go install ./cmd/bald`。注意 `cli/` 只在拆分之后的 ref 上存在；装的 tag 决定生成器行为。
- **代理索引滞后是发布后的第一类假失败**：2026-11-03 同批发 `cli/v0.1.0`、`pkg/v0.2.1`、
  根 `v0.37.1`，goproxy.cn 对后两者先返 `temporarily unavailable`，goproxy.io 立即可用。
  滞后期内 `go get github.com/kalandramo/bald/pkg@v0.2.1` 不会报「找不到版本」，而是退到
  **同名的根模块老 tag**（根历史里有 v0.1.0…v0.2.9），报 `module
  github.com/kalandramo/bald@v0.2.1 found, but does not contain package
  github.com/kalandramo/bald/pkg`——那是路径遮蔽，不是 tag 丢了；换代理或等索引即可。
- **既有工程钉住 go run 的版本**：`bald/cli` 不是任何源码的 import，`go mod tidy` 看不见
  它、会把 require 删掉，下一次 `go run` 就断。惯例是加只带 build tag 的工具文件
  `tools/tools.go`（`//go:build tools` + `import _ "github.com/kalandramo/bald/cli/cmd/bald"`）——
  不参与普通构建但 tidy 因此保留 require（bald-admin 实测四步全绿）。不想加工具文件就
  用 `go run …/cmd/bald@v0.1.0 …`（版本落在脚本里而不是 go.mod）。
- **新 tag 发布后 sum.golang.org 校验和收录有延迟**（数小时），期间装载可能报
  `verifying module ...: 404 Not Found`——属正常现象，稍后重试。

</details>

## 3. AppSpec：从预设起步，到手写演进

AppSpec 用一份 JSON 声明应用的装配形态——开通哪些 server、挂哪些组件、声明哪些能力依赖、带哪些业务域。它是**唯一真相源**：改装配先改 AppSpec 再重新生成，不要手改生成文件。

本节分三段：**预设起步**（一条命令定型）→ **手写字段参考**（要改什么查哪里）→ **预设到手写的演进**（何时脱离预设、怎么平滑过渡）。

### 3.0 预设起步（推荐）

不想从空白 JSON 开始时，用内置预设一条命令定型（DX-25）：

```bash
bald gen app --preset webserver --name my-service --module example.com/my-service --out ./my-service
cd my-service && go mod tidy && go build ./...
```

- 七个预设：`webserver` / `worker` / `jobserver` / `mqserver` / `mcpserver` / `clitool` / `fullstack`；`--name` / `--module` 覆盖预设占位符，经 protojson 回写进 `appspec.json`（不是文本替换）。
- 预设只落声明起点（AppSpec），生成树仍需 `go mod tidy` 解析依赖（见 §4 出口提示）。
- 预设产物由 `TestPresetsPassGates` 在 CI 里逐套 gen → `--check` 覆盖，改生成器不会让预设静默漂移。

什么时候**不要**直接用预设：需要多角色（api + worker）、自定义变体、或已有 AppSpec 要演进——这几类从 §3.1 的字段参考手写更直接。

### 3.1 字段参考（JSON 字段名即 protojson 形式）

| 字段 | 类型 | 说明 |
|---|---|---|
| `meta.name` | string | 应用/命令名：决定 `cmd/<name>/` 与 `configs/<name>.yaml`；契约 `app.name` 缺省取它 |
| `meta.module` | string | 你的 Go module 路径（生成文件 import 前缀，必填） |
| `meta.desc` | string | 应用短描述（落在 command.go 的 Short 与文件头） |
| `components[]` | 数组 | `{kind, name, configPrefix, params}`；kind 白名单当前仅 `heartbeat`（Gate1 生成期校验） |
| `capability.provides[]` | string[] | 本进程提供的能力（启动期 fail-fast 校验） |
| `capability.requires[]` | 数组 | `{component, caps[]}`：组件对能力的依赖；`caps` ⊆ `provides`（Gate1 校验） |
| `bootstrap` | 对象 | bconf 契约段（15 段整棵带入）——**唯一真相源**；生成物 `configs/<app>.yaml` 由它经 protoreflect 派生 |
| `bootstrap.server.http` / `bootstrap.server.grpc` | 对象 | 传输面：`{addr, driver, middleware}` / `{addr}`——段存在即开通 |
| `bootstrap.audit.backends[]` | string[] | 审计后端期望态（列表序即 MultiAuditor 广播序） |
| `layout.root` | string | 产出根目录（默认 `.`） |
| `layout.apiserverDir` | string | apiserver 目录名（默认 `apiserver`） |
| `layout.strictContract` | bool | 生成物是否 emit `api.StrictContract()`（proto3 optional 保 presence：未声明 = **true**） |
| `bundle.normalized` | bool | 装配期 bundle 归一化声明（audit object/action 双传输同源） |
| `domains[]` | 数组 | 显式域清单 `{name, goPackage}` + 声明形态三选一：`service`（单数）/ `services`（复数，同域聚合多个 proto service）/ `httpOnly`（纯 HTTP 域，无 proto 派生）；`protoPackage` 可选（§6） |
| `variants[]` | 数组 | 构建期变体 `{name, when, buildTags[], description, effects{components[], patches[]}}`：`when` 是 `go/build/constraint` 表达式（如 `grpcgw && !nacos`），`buildTags` 是 && 糖（与 `when` 互斥）；声明恒进计划（`--plan`/`doctor` 的 `variants:` 段按 `declared`/`active` 列出并展示增量），命中的变体把 `effects`（组件 + bootstrap 字段补丁）并入真实装配；`//go:build` 实现由独立 tag 文件注册，与声明计划期对账（漂移即启动失败），不再产 `ambient` |

契约段纪律：传输面、审计后端等一律声明在 `bootstrap`（唯一真相源）。旧快捷方式字段 `server` / `auditBackends` / `bundleNormalized` 已移除——protojson 解析会直接报 `unknown field`，请把对应声明迁到 `bootstrap.server` / `bootstrap.audit.backends` / `bundle.normalized`。

### 3.2 示例

最小可跑：

```json
{
  "meta": {
    "name": "my-service",
    "module": "example.com/my-service",
    "desc": "演示服务"
  },
  "bootstrap": {
    "server": {
      "http": { "addr": ":8080" },
      "grpc": { "addr": ":9090" }
    }
  }
}
```

带组件/能力/审计的完整形态见 `_example/bald/_scratch/appspec.sample.json`；带业务域的声明见 `_example/bald/appspec.json`（greet 域）。

### 3.3 从预设到手写的演进

预设生成的 `appspec.json` 就是普通 AppSpec，手写与预设没有第二套格式——演进分三步：

1. **改声明**：直接编辑 `appspec.json` 的对应字段（如给 `bootstrap.server` 加 `grpc`、往 `domains[]` 加域）。
2. **重新派生**：`bald gen app --spec appspec.json --check` 先看差异，确认后 `--adopt` 重写 owned 生成物；seeded 文件（含 `go.mod`）保留，user 文件不碰。
3. **扩面**：新增业务域用 `bald gen resource --spec appspec.json --domain <域> --kind <资源>`（§6.1），一条命令补契约/实体/声明并派生绑定。

预设是起点不是轨道：一旦字段超出预设覆盖面，就按手写声明维护，不必回退到预设重来。改名/换 module 用 `--name` / `--module` 重跑预设会覆盖现有 `appspec.json`，已有手写改动时请改用直接编辑字段。

## 4. gen app：生成目标目录树

```bash
bald gen app --spec appspec.json   # 应用名与产出路径以 AppSpec 为准
```

flag：`--spec`（必填，AppSpec JSON 路径）、`--out`（产出根，默认 `layout.root` 或 `.`）、`--adopt`（覆盖 owned 生成物并更新清单）、`--check`（零写入校验）。装配形状全部由 AppSpec 声明。

### 4.1 三道门

落盘前依次过三道门：

- **Gate1（schema 门）**：`meta.name`/`meta.module` 必填、组件 kind 白名单、`requires[].caps ⊆ provides`、域 `name` 唯一 + `go_package` 必填 + import 别名不冲突、`meta.name` 与 `bootstrap.app.name` 只声明一处。报错逐条指明字段路径与非法值。
- **Gate2（契约门）**：`configs/<app>.yaml` 的键由 proto 字段描述符派生（模板不写任何裸配置键）并回读复检——生成物配置键在结构上错不了。
- **Gate3（运行期契约门）**：生成物 emit `api.StrictContract()`（`layout.strictContract` 默认 true），未知契约键启动即报。

### 4.2 生成物树与归属三态

```text
my-service/
├─ appspec.json                                    # 用户物：声明真相源，生成器永不读写
├─ cmd/my-service/main.go                          # 生成物：≤25 行，装配知识为零
├─ cmd/my-service/app/command.go                   # 生成物：cobra 根 + 唯一 MustRun 调用（serve / doctor / version）
├─ cmd/my-service/app/custom.go                    # 生成一次：CLI 自定义接线（customSubcommands）
├─ internal/bootstrap/assemble.gen.go              # 生成物：Options() 是装配的全部
├─ internal/bootstrap/domains.gen.go               # 生成物：业务域清单（暂空，占位）
├─ internal/bootstrap/custom.go                    # 生成一次：装配自定义接线（customOptions / newGRPCChain / variantOpts）
├─ internal/bootstrap/variants.gen.go              # 生成物：仅 appspec.variants 非空时落盘（声明 + 增量数据，恒进计划）
├─ internal/bootstrap/variant_<name>.gen.go        # 生成物：每变体一份，//go:build 条件编译的 init() 注册实现
├─ internal/bootstrap/seed/seed.go                 # 生成一次：演示种子数据
├─ internal/bootstrap/seed/policies.go             # 生成一次：默认授权策略行
├─ internal/apiserver/apiserver.go                 # 生成一次：HTTP 装配钩子（加业务路由处）
├─ internal/apiserver/layering_invariant_test.go   # 生成物：biz 层不 import 装配层的守卫测试
├─ api/buf.yaml / api/buf.gen.yaml                 # 生成一次：buf 模块与生成配置
├─ configs/my-service.yaml                         # 生成物：契约配置（由 AppSpec 派生）
├─ build/docker/<cmd>/Dockerfile                   # 生成一次：多阶段构建（distroless nonroot）
├─ .dockerignore                                   # 生成一次
└─ taskfile.yml                                    # 生成物：task run / verify / proto / image
```

入口链只有三跳：`main.go`（≤25 行硬预算，预算表见 `cli/internal/codegen/appspec_budget_test.go`）→ `app.Execute()`（cobra 根）→ `app.MustRun(context.Background(), bootstrap.Options()...)`。装配知识全部在 `internal/bootstrap/assemble.gen.go` 的 `Options()`：`app.Standard()`（server/audit/logger 三类框架自有后端的段驱动 Provider）+ `app.ConfigFile`/`app.WatchConfigFile` + `app.StrictContract()` + 传输面能力声明（`WithGRPC` 注册服务、`WithHTTPContract(apiserver.NewRouter)` 出 HTTP 面，按声明裁剪）+ `WithHealth`（双探针 + gRPC health 联动）+ `mech.Provides/Requires`（能力）+ `mech.Components`（组件）+ `domainOptions(role)`（域清单变参直传）。

**HTTP 与 gRPC 两条横切链都是契约驱动的**，但登记点不同：HTTP 的 `WithHTTPContract(apiserver.NewRouter)` 由 owned 的 `Options()` 出，gRPC 的 `WithGRPCOptionsContract(newGRPCChain)` 由 seeded 的 `customOptions(role)` 出（按角色分叉，只给有 gRPC 面的角色）。两个钩子函数本身都在 seeded 文件里——`internal/apiserver/apiserver.go` 的 `NewRouter(mw)` 与 `internal/bootstrap/custom.go` 的 `newGRPCChain(mw)`，它们在契约装载后拿到 `server.{http,grpc}.middleware` 段并调 `bundle.FromMiddleware`/`FromGRPCMiddleware`，所以 `configs/<app>.yaml` 里写的 `rate_limit`/`timeout`/`circuit_breaker` 真的会挡请求、真的会给 handler 一个会到期的 ctx、真的会在下游持续 5xx 时把这一层开成拒绝（端到端判据 `_example/bald/internal/bootstrap/middleware_e2e_test.go`）。链序与认证姿态仍归你：改的是 seeded 那两个文件，契约里没有 `authn` 段，`bundle.Public()` 是显式的一行。

> ⚠️ 本节的面段链（`server.{http,grpc}.middleware` → `FromMiddleware`）已 deprecated（保留至下一 major）。新声明的横切规则改用统一段 `server.unified_middleware`（路由级 selector + 双面链头生效），见《Bald 统一中间件契约》；两链并存期不冲突，但避免同一职责两边都配。旧工程的 `NewRouter() *gin.Engine` 在重生成后编译失败，迁移三步见《代码生成工具设计》§8 与本指南 §4.4。

生成器表达不了的接线（第三方 Provider、`Registrar`、gRPC 链钩子 `newGRPCChain` 的登记、`WithGRPCOptions`（要在链里用业务 `BeforeStart` 建的运行期资源才需要它）、`WithHealth` 覆盖、`WithOpaqueBudget`、业务 CLI 子命令、变体的应用级接线）放在两个 seeded 钩子文件里：`internal/bootstrap/custom.go` 的 `customOptions(role)` 追加在 `Options()` 末尾（同名单值字段末者胜；但**同一个契约段**被两个 Provider 声明时，v0.64.0 起必须先用 `api.OverrideSegment("<段路径>", "<理由>")` 显式授权，否则启动报错——见 [Provider 接入 §3.1](Provider%20接入%20-%20contract.AppProvider%20与段%20Provider.md#31-生成树里给某个服务面加业务装饰)），`cmd/<app>/app/custom.go` 的 `customSubcommands()` 与默认 serve 并存；带 `//go:build` 的文件在 `init()` 里登记 `variantOpts["<name>"]`，生成物 `variant_<name>.gen.go` 经 `customVariantOpts` 取出。

归属三态语义：**生成物（owned）**——每次重写，已存在时需 `--adopt` 放行；**生成一次（seeded）**——`seed/`、`apiserver.go` 与两个 `custom.go` 接线钩子，不存在才落盘（重生成输出 `kept:`，`--adopt` 也不覆盖），此后归你维护；**用户物**——`appspec.json` 与业务代码，生成器永不读写。

### 4.3 rerun：改声明，不改手写

```bash
vim appspec.json
bald gen app --spec appspec.json --adopt   # owned 重写；seeded 输出 kept: 跳过；用户物不动
```

只想知道「改完之后树还对不对」时用 `bald gen verify`（缺 `--spec` 时自动取当前目录的 `appspec.json`）：

```bash
bald check           # = gen verify 的顶层入口；只读：app 树 + 域产物逐字节对照声明，有差异即失败并列出文件
```

它把 `gen app --check` 与 `gen domain --check` 串成一次校验，**零写入、不执行外部命令**，所以也能安全地
交给 AI 会话（MCP 侧以只读工具暴露）。

### 4.4 从旧版 `NewRouter() *gin.Engine` 迁移

链脚手架改成契约驱动后（《代码生成工具设计》§8），重跑 `bald gen app --adopt` 会让旧 seeded 文件编译失败——`assemble.gen.go` 现在按 `api.WithHTTPContract(apiserver.NewRouter)` 消费它，而 `WithHTTPContract` 要求钩子收契约段。改三处即可，业务路由本身不动：

```go
// 旧：func NewRouter() *gin.Engine { … return router }
func NewRouter(mw *bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
	opts, closeChain, err := bundle.FromMiddleware(mw, circuitBreakerFactories()...) // 契约段 → 横切层
	if err != nil {
		return nil, nil, err
	}
	router := gin.New()
	router.Use(bundle.New(append([]bundle.Option{
		bundle.Public(), // 认证姿态仍由业务显式宣布
	}, opts...)...).Gin()...)
	exampleRoutes(router)                                // 你的业务路由原样保留
	return router, closeChain, nil
}
```

gRPC 侧把原来的 `api.WithGRPCOptions(自建链)` 搬进 seeded 的 `internal/bootstrap/custom.go`（新版脚手架就把 `newGRPCChain(mw *bootstrapv1.Server_Grpc_Middleware)` 生成在那里，落点随你），用 `bundle.FromGRPCMiddleware(mw, circuitBreakerFactories()...)` 译 `server.grpc.middleware` 段，再在同一个文件的 `customOptions` 里登记 `api.WithGRPCOptionsContract(newGRPCChain)`；业务自持的 Defaulter/Validator 继续挂在 bundle 链内侧。脚手架默认不引入熔断后端；声明了熔断段时，要在 seeded 接线里注册 `bundle/gin.SentinelFactory()` 或实现自有工厂，否则启动期会报清楚的缺少后端错误。

也可以不改：`WithHTTP`/`WithGRPCOptions` 仍在 API 面上，只是 `server.*.middleware` 段从此对你不生效（写了不报错，也不挡请求）。多角色工程还要确认角色的 `configs/<app>-<role>.yaml` 里有 middleware 段——新版生成器会从 `AppSpec.bootstrap.server` 继承，旧文件得重生成。

## 5. 起服务

```bash
go mod tidy     # 生成物只 require 根模块（appkit/bootstrap/berrors/health/log 全在里面）与 bconf，按各自发布 tag 解析；cli 是工具模块，不进 go.mod
go run ./cmd/my-service
```

- **配置**：`configs/my-service.yaml` 已由 AppSpec 派生（`app.name` 缺省取 `meta.name` 写入）。四源覆盖同一条键路径：flag `--server.http.addr=:18080` ⇔ 环境变量 `MY_SERVICE_SERVER_HTTP_ADDR` ⇔ yaml `server.http.addr`（优先级 flag > env > 本地文件 > 远程；详见[Bald 配置系统](Bald%20配置系统.md)）。多词契约键（`rate_limit`、`max_open_connections`）也能直接走 env：env 层在合树前按契约描述符把被 `_` 切开的链折回规范键，`MY_SERVICE_SERVER_HTTP_MIDDLEWARE_RATE_LIMIT_RATE=1` 就是限流速率覆盖，`StrictContract` 门禁认它。折叠只在「链唯一」时发生——同层还有别的键就说明切分点不止一处，宁可留红不误合（判据：`bootstrap/config/env_contract_test.go`）。**业务自持键（`biz.*`）没有描述符可折**，含下划线仍会被切开，命名请用点路径或避开下划线。
- **探针**：`/healthz`（存活）与 `/readyz`（就绪，依赖未就绪 503）由框架默认挂载，数据源是生成物的 `healthChecker`。
- **业务端点**：加在 `internal/apiserver/apiserver.go` 的 `NewRouter`（生成一次、归你维护）。
- **启动日志**：引擎打印 `appkit starting` → `appkit started`（声明组件后还有 `appkit component started`；注册中心生效时还有 `appkit registered`，含最终 endpoints）。
- **启动前审阅**：`go run ./cmd/my-service --plan` 打印装配计划（节点/相位/依赖/段覆盖/hash）；`go run ./cmd/my-service doctor` 输出逃逸舱诊断。两者与真实启动同源、只读，详见[装配计划与 doctor](Bald%20装配计划与%20doctor.md)。
- **计划基线**：生成物默认声明 `api.WithPlanCache(".bald/plan-cache.json")`——真实启动记录计划基线，`doctor` 报告相对上次的节点级差异。`.bald/` 是本地目录，记得进 `.gitignore`。

端到端路径：gen → tidy → build → 起服务 → `GET /readyz` 200 → 优雅退出（`cli/internal/codegen/appspec_timed_test.go` 可复跑）。

## 5.1 plan 与 doctor：看装配的两种视角

计划与诊断都要读 Go 声明值、走 appkit 装配，静态分析给不出来——所以 CLI 不另造一套算法，
而是**转发到树自己的二进制**：

```bash
bald plan      # = go run ./cmd/<app> --plan：节点、阶段、优先级、段覆盖
bald doctor    # = go run ./cmd/<app> doctor：计划摘要、opaque 节点、段四态、缓存基线
```

- 首次运行会按 `go.mod` 解析依赖（需网络），之后走缓存。
- 多角色树有多个 `cmd/<name>-<role>`，用 `--cmd <name>` 指名；只有一个时自动选中。
- 这两条会**编译并运行你的代码**，所以它们不在 MCP 工具面里（AI 会话拿不到）。

## 6. gen domain：新增业务域

一个业务域 = 手写两样 + 一行声明。**最常见形态（单 service 域）有一条命令 shortcut**：

```bash
bald add domain greet            # = 声明追加 + proto 骨架 + gen domain --adopt 重派生
```

它做三件事：appspec.json 追加 `DomainSpec`（name / protoPackage / service / goPackage 按约定派生，声明了 roles 的树同步补进角色 domains）、落一份 proto 服务骨架（与 `gen proto` 同模板；`--no-bind` 跳过注解派生绑定，buf 不可用或 REST 面手写时用）、重跑 gen domain --adopt，收尾自验 gen app / gen domain 两道 --check 全干净。派生结果是 scaffold：名字、字段都归你改。最常见形态之外（services 复数、deps、连字符域名）手改声明后走下面的两步路径。

完整的手工路径：

一个业务域 = 手写两样 + 一行声明：

1. **域 proto**：落在 `api/proto`、`api/protos` 或 `proto` 任一候选根下（`google.api.http` 注解会被派生成 REST 路由表与授权动作投影）。
2. **域包**：在 `domains[].goPackage` 指向的包里导出 `api.Domain` 声明值——钩子由引擎在既定时点消费：`Declare`/`ApplyNode`（声明节点并按计划执行：读自己的配置段、构造能力、挂 REST 路由）、`Reconcile`（热更协调）、`Services`（gRPC 注册自持）。逐行范本：[`_example/bald/greetv1/domain.go`](https://github.com/kalandramo/bald/blob/main/_example/bald/greetv1/domain.go)。
3. **声明**：在 AppSpec 的 `domains[]` 加 `{name, protoPackage, service, goPackage}`，`service` 必须是实际 proto 的 `<package>.<Service>` 全名。一个域聚合多个 service 用 `services: [...]`（与 `service` 互斥）；没有 proto、REST 面纯手写的域用 `httpOnly: true`（与两者及 `protoPackage` 互斥）。

然后生成：

```bash
bald gen app --spec appspec.json --adopt    # 重写 owned：默认策略行等随域声明更新（seeded kept）
bald gen domain --spec appspec.json --adopt # 重写域清单、授权投影与 REST 绑定
```

`gen domain` 产物（owned，重写需 `--adopt`）：

| 产物 | 作用 |
|---|---|
| `internal/bootstrap/domains.gen.go` | 域清单聚合（`api.Domain` 值变参直传 MustRun；与 gen app 共用同一模板） |
| `internal/apiserver/handler/convert/<d>.gen.go` | 授权动作投影（Delete→delete、List→list、Create/Update/Set/Put→write、其余→get） |
| `internal/apiserver/authz/alias.gen.go` | 授权别名表 + 默认动作聚合（proto service 派生） |
| `internal/apiserver/handler/gin/<d>.bind.gen.go` | 注解派生的 gin 绑定（`<Name>Service` 接口 + `Bind<Name>`；**默认生成**） |
| `internal/apiserver/routes/<d>.gen.go` | 同批注解的 `api.Route` 清单（域引用 `RouteTable: routes.<Name>` 即获计划可见性） |
| `<go_package>/domain.gen.go` | 域声明值骨架（**生成一次**：域包已有导出 `Domain` 时跳过——既有域包如 `_example/bald/greetv1` 不会被覆盖） |

绑定生成（默认开启）：`gen domain` 需要 proto 的 Go 类型（bind 文件 import 其 `go_package`）与 `transport/web` 依赖。Go 类型缺失时先按 `--proto-cmd` 执行 proto 阶段并复查产物——缺省值**按产出根的 buf 布局选**：树里有 `api/buf.gen.yaml`（gen app 播种的布局）时为 `cd api && buf generate`，否则裸 `buf generate`；命令失败或仍无产物即硬错误。`--check` 零写入、不执行外部命令。`--no-bind` 跳过绑定与路由清单（REST 面完全手写），`--no-routes` 只跳过清单（域保留手写 `RouteTable`）；`--rest-bind` 是已退役的兼容开关（等价于不给）。

rerun 语义：新增域 = 手写 proto + 域包 + 改 `domains[]` + 上面两条命令——装配文件改动为 0（域清单存在的意义）。Gate1 会校验 `domains[].service` 与产出根下实际 proto 匹配（扫描 `api/proto`、`api/protos`、`proto`），失配报错指明哪个域、哪个 proto 文件、实际声明了什么。详细展开见[代码生成工具设计（新增业务域）](../../devel/zh-CN/%E4%BB%A3%E7%A0%81%E7%94%9F%E6%88%90%E5%B7%A5%E5%85%B7%E8%AE%BE%E8%AE%A1.md)。

### 6.1 一条命令加资源：`gen resource`

想给已有域（或新域）加一条 CRUD 资源，不必手写 proto + 实体 + 声明再跑两遍生成：

```bash
bald gen resource --domain post --kind post            # 单角色树：只落契约与实体，打印 domains[] 片段
bald gen resource --domain post --kind post,comment \
    --apply-decl --role api                             # 回写声明并立刻重派生
```

**多角色树**（`meta.roles` 有多个角色）从第一条命令起就要带 `--role`——「哪个角色服务这个域」
是业务判断，生成器不猜，缺了直接报 `--role <name> is required`（示例树 `_example/bald` 就是
api+worker 两角色）。已落过契约再重跑时，加 `--force` 放行覆盖（拒绝重写的提示只列了
`--adopt/--force`，本命令认 `--force`）。

它做四件事，顺序固定：

1. **契约** `api/proto/<domain>/v1/<kind>.proto`——复用 `gen proto` 的 CRUD 六件套模板（`google.api.http` 注解 + buf.validate + paging/filter）；
2. **实体** `<go_package>/<kind>.go`——复用 `gen store` 的 gorm 模型骨架；
3. **声明** 追加/补全 `domains[]`（`services[]` 复数形态）；**默认不写** `appspec.json`，`--apply-decl` 才回写；
4. **重派生** 走完整的 `gen domain`（绑定/路由/授权/清单一个不漏），并刷新 app 清单。

几条刻意的边界：

- **角色归属**：AppSpec 要求 `meta.roles[].domains` 的并集等于 `domains[]` 全集（缺域 = 该域无人服务）。
  单角色树自动挂；多角色树必须 `--role <name>`——「哪个角色服务这个域」是业务判断，生成器不猜。
  写回前声明会再过一遍 Gate1，生成器写出的声明必须自己合法。
- **不提供 `--no-bind`**：在 `gen domain` 里它的语义是「这棵树不该有绑定」，配合 `--adopt` 会把别的域
  已生成的 bind/routes 当陈旧产物删掉。缺 proto 的 Go 类型时会自动执行 `--proto-cmd`（默认按树布局
  选 `cd api && buf generate`）。
- **go_package 从树里读**：同一框架的两代布局都真实存在（`<module>/api/gen/go` 与 `<module>/api/gen`），
  所以先生成器探测 `api/buf.gen.yaml` 的 managed 前缀再写 `option go_package`；同包已有 proto 时直接
  沿用它的目录与 go_package。
- **`--check`** 只校验契约与实体是否与声明一致（零写入）；整树一致性交给 `gen verify`。

## 7. gen proto / gen store：契约骨架

```bash
bald gen proto greet   # → api/proto/greet/v1/greet.proto
bald gen store greet   # → ./greet.go（gorm tag + keyOf）
```

`gen proto` 产出 **CRUD 六件套**：service + List/Get/Create/Update/Delete 五个 RPC，每个 RPC 带 `google.api.http` 注解（同一个 RPC 同时暴露 gRPC 与 REST/JSON），`buf.validate` 字段校验规则，List 请求带 `bald.store.v1` 的分页与结构化过滤（`PagingRequest`/`FilterExpr`）。proto 包名用 `<name>.v1`，与 `domains[].protoPackage` 的声明口径一致（`gen domain` 的 service 校验以此对账）。常用 flag：`--out`（默认 `api/proto/<name>/v1`）、`--plural`（REST 资源段，默认 `<name>s`）、`--go-package`（缺省由 `--module` 派生）、`--module`、`--force`。

生成后把 proto 纳入 buf 模块跑 `buf generate` 得到 Go 代码（`api/buf.yaml`/`api/buf.gen.yaml` 已由 gen app 生成，**deps 与 disable 都已声明**：googleapis、protovalidate、`buf.build/kalandramo/bald-bconf`——disable 是必须的，否则 buf 会把这三个模块的 Go 代码也生成进树，与运行时注册冲突）——`taskfile.yml` 的 `task proto` 就是这一步。老树没有这三行时 `buf generate` 会报 `import "…": file does not exist`，按此补齐即可。全部生成命令遵守**不静默覆盖**：目标已存在时拒绝并提示——单文件生成器（`gen proto`/`gen store`）用 `--force` 放行，树生成器（`gen app`/`gen domain`）用 `--adopt` 收敛。

## 8. 授权接线（生成物数据 + 一个桥）

生成物已把授权的**数据面**备好，你只写一个桥：

- `internal/bootstrap/seed/policies.go`：默认策略行，从域 proto service 派生（object = service 全名去 `Service` 后缀转小写）：`admin` 覆盖六元组 get/list/write/delete/post/put，`viewer` 只读 get/list。只写 REST 四动词的历史教训是补 gRPC 面时 403——生成物已按六元组预置。
- `internal/apiserver/authz/alias.gen.go`：`ObjectAliases` 别名表（仅列 gRPC/HTTP 两侧归一化不一致的域）+ `DefaultActions` 逐 RPC 动作聚合。

装载经 `contrib/authz-casbin`（生成物只产数据、桥产行为），以下逐语句对照真实接线范本 `cli/internal/codegen/testdata/authz/bridge.go.tmpl`：

```go
// internal/apiserver/authz/bridge.go（package authz，与 alias.gen.go 同包，ObjectAliases 直接可见）
func NewAuthorizer() (baldauthz.Authorizer, error) {
	rows := make([]authzcasbin.PolicyRow, 0, len(seed.Rows))
	for _, r := range seed.Rows {
		rows = append(rows, authzcasbin.PolicyRow{Role: r.Role, Object: r.Object, Action: r.Action})
	}
	grants := []authzcasbin.Grant{
		{Subject: "u-admin", Role: "admin"},   // g 行（subject→角色）是运行期业务数据——
		{Subject: "u-viewer", Role: "viewer"}, // 真实业务从 DB 装载并随授权变更 Reload
	}
	az, err := authzcasbin.NewRows(rows, grants) // p 行策略 + g 行绑定
	if err != nil {
		return nil, err
	}
	return authzcasbin.NewAlias(az, ObjectAliases), nil // 双向别名桥接（HTTP 面 greets ⇄ 策略行 greet）
}
```

再把桥挂进 `internal/apiserver/apiserver.go` 的 `NewRouter`（对照范本 `cli/internal/codegen/testdata/authz/apiserver.go.tmpl`）：

```go
authorizer, err := demoauthz.NewAuthorizer() // demoauthz = <module>/internal/apiserver/authz
if err != nil {
	panic(err) // 策略装载失败启动即崩（fail-fast；真实业务在此记日志并退出）
}
router.Use(bundle.New(
	bundle.Normalized(),
	bundle.Authn(demoAuthn{}),   // 认证：接你的用户系统（范本 demo_authn.go.tmpl）
	bundle.Authz(authorizer),
).Gin()...)
```

语义要点：只装 p 行不装 g 行恒拒绝（默认拒绝语义，非错误）。三态全部由「生成物数据 + contrib 行为」产生，handler 无权限判断。更多细节见[认证与授权抽象设计](../../devel/zh-CN/%E8%AE%A4%E8%AF%81%E4%B8%8E%E6%8E%88%E6%9D%83%E6%8A%BD%E8%B1%A1%E8%AE%BE%E8%AE%A1.md)。

<details>
<summary>验证证据：端到端三态闭环</summary>

`TestTree_AuthzClosedLoop` 实测：`POST /v1/greets` 无 token **401**（authn 层拒绝）→ viewer **403**（策略行只有 get/list）→ admin **200**（六元组含 post）。403→200 的放行必经别名反查。

</details>

## 9. 故障排查

| 症状 | 原因与处理 |
|---|---|
| `Gate1 (spec schema): meta.name is required ...` | AppSpec 缺必填字段；报错逐条列出（含字段路径），按条补齐 |
| `components[0].kind "db" is not supported (whitelist: heartbeat)` | kind 白名单当前仅 `heartbeat`；db/redis 等经业务 Provider 接入（见[Provider 接入 - contract.AppProvider 与段 Provider](Provider%20接入%20-%20contract.AppProvider%20与段%20Provider.md)） |
| `Gate2 (contract keys ...): contract keys unknown to bconf (typo? ...)` | `AppSpec.bootstrap` 里有契约外的键；改键名或删除 |
| `config: unknown contract keys (typo? or declare in AllowBusinessSections): <keys>` | 运行期 StrictContract 拦到未知键（配置文件/env/flag 均在检查范围）；改键名，业务自持段经 `api.StrictContract("<段名>")` 白名单放行 |
| `unresolved capabilities: capability "db" (required by audit.store)` | `capability.requires` 声明的能力不在 `provides`；补齐声明 |
| `<path> already exists, refusing to overwrite (pass --adopt ... --force ...)` | 生成物已存在；树生成器（gen app/domain）用 `--adopt` 收敛，单文件生成器（gen proto/store）确认手改已备份后加 `--force` |
| 输出 `kept:` 但文件没更新 | 该文件是生成一次（`seed/`、`apiserver.go`、域骨架）——`--force` 也不覆盖，直接手改 |
| `Gate1 (domains.service vs proto): service "..." not found ...` | `domains[].service` / `services[]` 与实际 proto 失配；按报错对齐声明或 proto（§6） |
| `service and services are mutually exclusive` / `declare service or services, or set http_only ...` | 域声明形态三选一写错：`service`、`services`、`httpOnly` 只能选一种；纯 HTTP 域设 `httpOnly: true`（§6） |
| `buf generate` 报 `import "bald/store/v1/store.proto": file does not exist` | 树的 `api/buf.yaml` 缺 deps；补 `buf.build/kalandramo/bald-bconf`（外加 googleapis、protovalidate）后 `buf dep update`（§7） |
| `panic: file already registered` 或 import 指向 `api/gen/bald/store/v1` | `api/buf.gen.yaml` 缺 `disable:`，buf 把依赖模块的 Go 代码生成进树了；补 disable 三项并删除树内副本（§7） |
| `--role <name> is required: meta.roles has N roles …` | 多角色树加域必须说明归谁服务（Gate1 要求 roles 的 domains 并集 == domains 全集）；`--role api` 之类（§6.1） |
| `go: ... verifying module: ... 404 Not Found` | 按 tag 消费（`go get` 与 `go install …@tag` 同一条路径）时新 tag 的校验和收录有延迟，数小时后重试，或临时换代理；源码检出安装不走这条路（§2） |

## 10. 下一步

- [快速入门](./quickstart/README.md)：五分钟跑通最小服务。
- [代码生成工具设计（新增业务域）](../../devel/zh-CN/%E4%BB%A3%E7%A0%81%E7%94%9F%E6%88%90%E5%B7%A5%E5%85%B7%E8%AE%BE%E8%AE%A1.md)：域包三文件结构与 gen domain 全解。
- [Provider 接入 - contract.AppProvider 与段 Provider](Provider%20接入%20-%20contract.AppProvider%20与段%20Provider.md)：接数据库等第三方后端。
- [Bald 声明式装配设计（机制层）](../../devel/zh-CN/Bald%20%E5%A3%B0%E6%98%8E%E5%BC%8F%E8%A3%85%E9%85%8D%E8%AE%BE%E8%AE%A1.md)：能力/组件/热更新的机制层原语。
- [认证与授权抽象设计](../../devel/zh-CN/%E8%AE%A4%E8%AF%81%E4%B8%8E%E6%8E%88%E6%9D%83%E6%8A%BD%E8%B1%A1%E8%AE%BE%E8%AE%A1.md)：授权模型、casbin 桥与策略管理。
