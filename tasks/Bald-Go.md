# Bald Go 框架架构与开发者体验审查报告

> 审查对象：`github.com/kalandramo/bald`  
> 审查时间：2026-12-06  
> 审查范围：仓库结构、公开 API、装配模型、模块边界、代码生成、文档体系、首次使用体验、开源项目完整性  
> 审查方式：基于当前仓库、README、架构文档、用户指南、开发手册、`go.mod`、`.arch.json` 和示例生成物进行静态审查，未包含生产环境性能压测。

## 摘要

Bald 已经不是一个简单的 Go Web 脚手架，而是一个围绕 **声明式服务装配、生命周期编排、契约驱动配置和代码生成** 构建的平台型框架。

当前最有价值的设计包括：

1. `Plan` 与 `Build` 分离，使装配拓扑能够被检查、打印和测试。
2. SPI、适配器与装配引擎之间已有明确的依赖方向，并通过 `.arch.json` 和测试门禁约束。
3. 代码生成区分 owned、seeded、user 三类文件，降低重新生成时覆盖业务代码的风险。
4. 配置段无人消费时 fail-closed，比传统框架的静默忽略更可靠。
5. 已经具备外部消费者示例、架构检查、文档检查和发布检查，工程纪律明显高于多数个人开源框架。

但目前最大的风险不是功能不够，而是：

> **维护者用于治理复杂架构的内部语言，已经大量泄漏到普通用户的产品界面。**

用户首次接触时需要同时理解 Provider、Segment、Plan、Build、Domain、Gate1–3、L1–L5、mech、contract、std、backends、四个发布单元和九层包架构。技术设计本身有逻辑，但公开心智模型过重。

建议下一阶段不要继续增加能力面，而是优先完成三件事：

1. **把普通用户 API 收敛到一个稳定门面。**
2. **把当前文档、设计记录和历史账目彻底分离。**
3. **把隐式覆盖、字符串段路径和热更新部分失败等行为改成显式契约。**

---

## 一、总体评价

| 维度 | 当前评价 | 主要问题 | 建议优先级 |
|---|---:|---|---:|
| 装配架构 | 8/10 | 核心模型较强，但公开概念过多 | P1 |
| 分层结构 | 7/10 | 内部九层合理，外部不应感知九层 | P1 |
| API 设计 | 6/10 | 包路径和术语分散，默认覆盖策略偏危险 | P0 |
| 代码生成 | 8/10 | 文件归属设计优秀，生成物仍偏重 | P1 |
| 配置与热更新 | 7/10 | 契约严格，但协调和回滚语义需进一步明确 | P1 |
| 依赖治理 | 6/10 | 聚合根降低发版复杂度，但依赖面较大 | P1 |
| 新用户体验 | 5/10 | 快速开始仍带有维护者视角 | P0 |
| 文档体系 | 5/10 | 内容丰富，但现状、历史和论证混杂 | P0 |
| 开源完整性 | 4/10 | 未检测到许可证，影响外部采用 | P0 |

---

## 二、当前架构的主要优势

### 2.1 `Plan` 与 `Build` 分离是正确方向

Provider 先通过 `Plan` 生成节点和依赖，再通过 `Build` 创建运行时资源，使框架可以在真正启动前完成：

- 拓扑排序；
- 环检测；
- 配置段覆盖检查；
- 计划打印；
- Drift 对比；
- doctor 诊断；
- `--check` 零写入检查。

这比“遍历一组初始化函数并立即产生副作用”的传统 Go 框架更容易验证。

建议继续坚持以下原则：

- `Plan` 必须是纯函数；
- 相同输入必须产生确定性相同的节点 ID、依赖和顺序；
- `Plan` 禁止网络访问、文件写入和全局注册；
- 所有副作用只能发生在 `Build`、`Start`、`Reconcile` 和 `Cleanup` 阶段。

这些规则目前从设计意图上已经存在，但应升级为公开 Provider 契约，而不只是实现约定。

### 2.2 SPI 与适配器分离较清晰

仓库已经区分：

- `transport`、`broker`、`cache`、`registry` 等稳定接口；
- 各后端实现；
- `*/contract` 装配接缝；
- `pkg/appkit` 编排引擎；
- `pkg/appkit/std` 默认组合。

当前架构文档显示根模块约有 145 个包、37 个 `contract` 目录，并用架构门禁限制反向依赖。[89]

这种模式适合能力较多的服务框架，尤其是你已经意识到“实现包不能反向依赖引擎”这一点。

### 2.3 代码生成文件三态值得保留

owned、seeded、user 三类文件，是 Bald 最值得强调的产品能力之一：

- owned：允许生成器确定性重写；
- seeded：第一次生成，以后归用户；
- user：生成器不触碰。

相比只写一句 `DO NOT EDIT`，三态设计更能支持长期升级。快速入门已经对三类文件作了说明。[87]

建议把它从“生成器内部规则”升级成 README 首页的核心卖点，因为普通用户很容易理解它带来的价值。

### 2.4 Fail-closed 的配置策略是优势

以下行为是合理的：

- 未知契约键启动失败；
- 声明了但无人消费的段启动失败；
- 业务自有段必须显式放行；
- 配置键由 protobuf 描述符派生；
- 配置错误尽量在生成期或启动期暴露。

这种设计比“拼错配置键后静默使用零值”安全得多，应继续保持。

---

## 三、架构设计建议

## 3.1 先明确 Bald 的核心边界

当前 Bald 同时覆盖：

- 应用生命周期；
- 依赖装配；
- HTTP、gRPC、SSE、WebSocket、MCP；
- 配置中心；
- 服务发现；
- 消息代理；
- 缓存、数据库、对象存储；
- 中间件；
- 认证、授权、审计；
- 工作流；
- 代码生成；
- AI/MCP 工具面。

能力完整，但容易形成“什么都做”的印象。

建议将项目定位收敛为：

> **Bald 是一个面向 Go 服务的声明式装配与生命周期框架。传输、配置、存储和消息能力是建立在装配内核上的可选能力包。**

这样可以明确：

- **核心产品**：声明、计划、构建、运行、停止、协调；
- **官方能力包**：HTTP、gRPC、配置、日志、健康检查；
- **可选适配器**：Kafka、Nacos、S3、Argo、MCP 等；
- **业务层**：Domain、路由、Service、Use Case、Store。

不要再用“支持多少后端”作为第一卖点。Bald 真正有区别度的是可检查的装配计划和代码生成边界。

---

## 3.2 内部九层可以保留，对外只暴露四层

`.arch.json` 采用较细的九层约束，适合仓库内部治理。[71]  
但用户文档没有必要理解 kernel、engine、kit、families、compose、leaf 等内部层级。

建议对外只讲四层：

```text
业务层 Domain
    ↓ 声明业务路由、服务和资源需求

应用门面 App
    ↓ Run、配置、生命周期、健康检查

装配层 Assembly
    ↓ Provider、Plan、Node、Products、Cleanup

能力与适配器
    ↓ transport、broker、cache、registry、database
```

内部则继续保留九层：

```text
公开四层模型：服务于使用者理解
内部九层模型：服务于仓库依赖门禁
```

两者不应在同一篇入门文档中混用。

---

## 3.3 收敛公开包路径

目前用户可能接触到：

- `pkg/appkit`
- `pkg/appkit/api`
- `pkg/appkit/mech`
- `pkg/appkit/std`
- `pkg/appkit/backends`
- `transport/.../contract`
- `bconfig/.../contract`

这些名字分别有合理来源，但组合起来会增加发现成本。公开 API 总览也显示 `appkit`、`api`、`mech`、`std`、`backends` 共同参与装配。[88]

建议在下一个兼容性窗口增加两个稳定门面：

```text
github.com/kalandramo/bald/app
github.com/kalandramo/bald/assembly
```

推荐职责：

```text
app
├─ Run / MustRun
├─ Option
├─ Domain
├─ ConfigFile
├─ HTTP / GRPC
├─ Health
└─ Standard

assembly
├─ Provider
├─ Plan
├─ Node
├─ Products
├─ Segment
├─ ReloadPolicy
└─ Cleanup
```

普通应用只 import `app`：

```go
app.MustRun(
    ctx,
    app.Standard(),
    app.ConfigFile("configs/demo.yaml"),
    app.Domain(greet.Domain),
)
```

只有适配器作者才 import `assembly`。

当前 `pkg/appkit/api` 可以暂时保留，并通过类型别名向新门面迁移。不要立即物理移动所有实现，否则会产生大面积 import 破坏。

---

## 3.4 段覆盖不应默认采用隐式 last-wins

当前设计允许同一段由后声明的 Provider 接管，即 last-wins。这个规则适合覆盖框架默认实现，但也容易隐藏以下错误：

- Provider 被重复注册；
- `std.Standard()` 与手动 Provider 同时消费相同段；
- option 顺序调整后，实际后端悄然变化；
- 生成代码与 `customOptions` 意外冲突。

建议改为：

> **重复消费同一精确段时默认报错，只有显式 Override 才允许覆盖。**

例如：

```go
app.Override(
    assembly.SegmentRegistry,
    nacos.Provider(),
)
```

或者：

```go
nacos.Provider(
    assembly.Replaces(std.RegistryProviderID),
)
```

诊断信息应明确列出：

```text
segment "registry" has multiple providers:
  1. std.registry
  2. nacos.registry

Use app.Override("registry", nacos.Provider()) to replace the default explicitly.
```

这会牺牲少量配置简洁度，但能显著降低大型项目中的顺序依赖。

---

## 3.5 用类型化段路径替代裸字符串

`server.http`、`broker.kafka`、`biz.<path>` 这类字符串适合展示，不适合作为主要编程接口。

建议由 bconf 描述符生成段常量：

```go
assembly.SegmentServerHTTP
assembly.SegmentServerGRPC
assembly.SegmentBrokerKafka
assembly.BizSegment("greet")
```

Provider 可以继续返回字符串用于序列化和 doctor 展示，但业务代码尽量不要手写字符串。

收益包括：

- IDE 自动补全；
- 重命名可追踪；
- 减少拼写错误；
- 更容易实现“某段被哪个 Provider 消费”的静态索引；
- JSON 输出仍可使用稳定字符串表示。

---

## 3.6 为 `Build` 和热更新补充事务语义

L4 已包含节点级 `ReloadPolicy`、Drift 和 Reconcile。[70]  
但热更新真正困难的部分不是检测变化，而是更新失败后的状态定义。

建议明确以下规则：

### Build 契约

1. `Build` 失败时，不得留下未登记副作用。
2. 返回成功后，必须同时返回幂等 Cleanup。
3. Cleanup 可以重复调用，不得 panic。
4. 多节点构建失败时，已成功节点按逆拓扑顺序回滚。
5. Cleanup 超时后必须记录节点 ID 和资源类型。

### Reconcile 契约

每个节点只能选择以下策略之一：

| 策略 | 行为 |
|---|---|
| `Ignore` | 记录 Drift，不自动处理 |
| `InPlace` | 在现有实例上更新 |
| `Replace` | 先构建新实例，成功后原子切换 |
| `RestartApp` | 返回需要重启的诊断 |
| `Reject` | 拒绝配置变更，保持旧状态 |

特别建议为 `Replace` 定义固定步骤：

```text
构建候选实例
→ 候选实例健康检查
→ 原子替换产品引用
→ 停止旧实例
→ 更新计划基线
```

如果新实例构建失败，旧实例必须继续服务，不能形成“配置已更新，但资源半更新”的状态。

### 并发约束

需要明确：

- 同一节点最多一个 Reconcile；
- 不同节点是否允许并行；
- Reconcile 与 Stop 的互斥关系；
- 配置连续变化时是排队、合并还是丢弃中间状态；
- Drift 基线何时更新。

---

## 3.7 逐步减少进程级全局状态

现有文档提到日志全局表、编码注册表、审计注入点等机制。Effect 账本能够回放全局写入，但这仍然会增加：

- 并行测试相互影响；
- 一个进程运行多个 App 的困难；
- 热重载期间新旧实例交叉；
- 初始化顺序依赖。

建议长期方向是：

```text
全局默认值：仅用于兼容和便利
App-scoped Registry：作为真实运行时依赖
```

例如：

```go
type Runtime struct {
    Logger    log.Logger
    Codecs    *encoding.Registry
    Auditor   audit.Auditor
    Metrics   metrics.Recorder
}
```

Provider 从 `BuildScope` 获得 Runtime，而不是读写包级变量。

Effect 账本仍可保留，用于无法避免的第三方全局状态，但不应成为框架内部默认依赖注入方式。

---

## 3.8 控制根模块依赖面

扁平化把大量小 module 收回根模块，解决了多模块发版和版本配套问题，这是合理的折中。当前文档显示发布单元已收敛到根模块、`bconf`、`cli`、`cobramcp` 四个。[89]

但根 `go.mod` 仍包含大量直接依赖，例如 AWS、Nacos、Consul、Vault、Kafka、Gin、Kratos、Casbin、Asynq 等。[72]

这会带来：

- `go mod graph` 体积较大；
- 漏洞扫描噪声增加；
- 用户只用 HTTP 也会在模块图中看到大量可选后端；
- 依赖升级容易触发无关能力的兼容问题；
- 根模块发布受更多第三方版本牵制。

不建议回到九十多个 module。建议先建立量化门禁，再决定是否拆分。

每个版本记录以下指标：

```text
最小 HTTP 应用：
- go mod graph 节点数
- go.sum 行数
- 首次下载大小
- 冷构建时间
- 最终二进制大小
- govulncheck 可达漏洞数
```

只有当某个重型适配器对上述指标有明显影响时，才将其移到独立扩展模块。建议最多保持 6–10 个发布单元，不要恢复“一后端一 module”。

---

## 四、分层与目录结构建议

## 4.1 建议的公开分层

```text
github.com/kalandramo/bald/
├─ app/                  # 普通应用的稳定门面
├─ assembly/             # 扩展作者使用的 Provider/Plan SPI
├─ transport/            # 传输契约与实现
├─ broker/               # 消息契约与实现
├─ cache/                # 缓存契约与实现
├─ registry/             # 服务注册发现契约与实现
├─ config/               # 配置读取与合并门面
├─ observability/        # 日志、指标、追踪的用户门面
├─ internal/             # 非公开引擎实现与门禁工具
└─ cmd/ 或独立 cli/      # 官方 CLI
```

关键规则：

1. 普通用户只需要理解 `app` 和业务 Domain。
2. 扩展作者理解 `assembly` 和某个能力 SPI。
3. 只有框架维护者理解内部九层和 `internal/archgate`。
4. 包名应描述用户概念，不描述重构阶段或内部组织方式。

---

## 4.2 简化 `*/contract` 的发现方式

37 个 `contract` 目录能解决依赖方向问题，但用户调用路径较长：

```go
brokerkafkacontract.AppProvider()
```

如果装配 SPI 已经下沉到独立稳定的 `assembly` 包，适配器包可以直接导出 Provider：

```go
kafka.Provider()
nacos.Provider()
redis.Provider()
```

理想使用方式：

```go
app.MustRun(
    ctx,
    app.Standard(),
    kafka.Provider(),
    nacos.Provider(),
)
```

可以保留内部 `contract` 子包，但在适配器根包提供转发门面。这样不会破坏现有依赖结构，又能改善发现性。

---

## 4.3 避免在公开 API 中返回无信息的 `nil`

示例生成物中的角色函数签名是：

```go
func Options(role string) []api.Option
```

未知角色返回 `nil`，依赖后续 `MustServe` 以空装配失败。[90]

这会让错误离根因更远。建议改为：

```go
func Options(role Role) ([]app.Option, error)
```

或者由生成器创建显式枚举：

```go
type Role string

const (
    RoleAPI    Role = "api"
    RoleWorker Role = "worker"
)
```

CLI 参数解析阶段就应报错：

```text
unknown role "workre"; available roles: api, worker
```

不要让角色拼写错误退化成装配失败。

---

## 五、用户体验建议

## 5.1 README 第一屏应从用户任务开始

当前 README 第一段直接出现：

- 段驱动 Provider；
- L1–L5；
- ReloadPolicy；
- Drift；
- Reconcile；
- `biz.<path>`；
- 三道门；
- `pkg/appkit/mech`。[70]

这些内容适合架构文档，不适合第一次访问仓库的用户。

建议 README 第一屏只回答四个问题：

1. Bald 解决什么问题？
2. 适合什么项目？
3. 五分钟内怎样跑起来？
4. 与普通 Gin/Kratos 项目的差别是什么？

建议定位文案：

> Bald 是一个面向 Go 服务的声明式装配框架。你用一份 AppSpec 声明服务需要的 HTTP、gRPC、配置和基础设施能力，Bald 生成可维护的应用骨架，并在启动前检查配置、依赖和装配拓扑。

然后立即给出完整可运行路径：

```bash
go install github.com/kalandramo/bald/cli/cmd/bald@latest
mkdir demo && cd demo
go mod init github.com/you/demo
bald new --name demo --http :8080 --grpc :9090
go mod tidy
go run ./cmd/demo
curl http://127.0.0.1:8080/healthz
```

如果当前 CLI 没有 `bald new`，建议增加。用户不应在第一步手写完整 `appspec.json`。

---

## 5.2 将“30 秒路径”改为“5 分钟可验证路径”

当前所谓“30 秒最小路径”仍要求：

- 安装 CLI；
- 创建目录；
- `go mod init`；
- 手写 JSON；
- 生成；
- `go mod tidy`；
- 启动；
- 验证端点。

更可信的说法是：

- “60 秒生成项目”；
- “5 分钟跑通第一个服务”。

对开源项目来说，真实可信比激进时间承诺更重要。

---

## 5.3 为新手提供任务型命令

建议逐步形成以下命令面：

```text
bald new                  创建应用
bald add domain greet     新增业务域
bald add broker kafka     增加能力声明
bald generate             生成全部 owned 文件
bald check                检查声明与生成物
bald plan                 打印装配计划
bald doctor               检查项目状态
bald explain <error-code> 解释错误并链接文档
```

当前 `gen app`、`gen domain` 对维护者很清晰，但“new/add/check/plan”更符合用户任务。

---

## 5.4 统一错误格式

建议所有 CLI 和启动错误采用统一结构：

```text
BALD-E203: segment "broker.kafka" is declared but has no provider

Expected:
  import github.com/kalandramo/bald/broker/kafka
  add kafka.Provider() to app options

Declared at:
  configs/demo.yaml:18

Documentation:
  https://...

Run:
  bald doctor
```

同时支持：

```bash
bald doctor --json
bald check --json
bald plan --json
```

JSON 至少包含：

```json
{
  "code": "BALD-E203",
  "severity": "error",
  "message": "segment has no provider",
  "segment": "broker.kafka",
  "file": "configs/demo.yaml",
  "line": 18,
  "suggestions": []
}
```

---

## 5.5 默认路径只展示 20% 的概念

建议将概念按用户阶段分级。

### 第一级：普通业务开发

只需要知道：

- AppSpec；
- Domain；
- `bald new`；
- `bald add domain`；
- `bald check`；
- `app.Run`。

### 第二级：能力接入者

再学习：

- Provider；
- Segment；
- Standard；
- Override；
- Cleanup。

### 第三级：框架扩展作者

再学习：

- Plan；
- Node；
- Products；
- Phase；
- ReloadPolicy；
- Drift；
- Reconcile。

### 第四级：框架维护者

才需要：

- 内部九层；
- archgate；
- SEG9、S2、S3 等历史批次；
- 发布单元拓扑；
- 风险登记和变异测试。

---

## 六、文档失真与结构问题

## 6.1 “当前架构”文档不应承载大量历史快照

`current-architecture.md` 标注证据日期为 2026-11-01，后续又叠加多次复核、迁移前后统计和历史模块形态；当前仓库版本已继续演进。[89]

一篇名为“当前架构”的文档同时包含：

- 当前事实；
- 旧版模块数量；
- 迁移前后对照；
- 临时风险评审编号；
- 多轮修订记录；
- 旧 tag 证据；
- 当前包分层。

这会导致读者无法判断一句话是在描述现在还是描述迁移过程。

建议拆成：

```text
docs/
├─ guide/                 用户操作文档
├─ concepts/              稳定心智模型
├─ reference/             API、配置、CLI 参考
├─ architecture/
│  ├─ current.md          只写当前事实
│  ├─ dependency-rules.md 当前依赖规则
│  └─ decisions/          ADR
└─ history/
   ├─ migrations/
   ├─ reviews/
   └─ risk-register/
```

`current.md` 不允许出现：

- “曾经”；
- “迁移前”；
- “上一轮”；
- SEG9-A1；
- N-1；
- R-8；
- 某次批次编号。

这些内容全部进入 ADR 或 history。

---

## 6.2 已发现的具体口径冲突

快速入门中仍有类似以下表述：

> 生成物 import 了哪些 bald 模块就拉哪些，pkg / bootstrap / bconf / berrors / health / log 等各按自己的 tag 解析。[87]

但当前架构文档又明确说明：

- `bootstrap`、`berrors`、`health`、`log` 等已经是聚合根模块内的包；
- 只有根、`bconf`、`cli`、`cobramcp` 是发布单元。[89]

这类失真不是链接失效检查能够发现的，因为句子语法和路径都合法，但语义已经变化。

建议增加“事实型文档断言”检查：

```yaml
facts:
  release_units:
    - .
    - bconf
    - cli
    - cobramcp
  root_module_packages:
    - bootstrap
    - berrors
    - health
    - log
```

文档中的发布单元表、README 状态和 API 总览都从同一份事实文件生成。

---

## 6.3 用户文档中应移除内部项目代号

以下词汇应从 README 和快速入门主线移除：

- SEG9-A1；
- S2、S3；
- N-1；
- R-8；
- Q7、Q9；
- ADR-6；
- “批次 4”“段 9”；
- 风险评审章节编号。

这些编号适合：

- commit；
- issue；
- ADR；
- remediation plan；
- 维护者交接文档。

不适合：

- 用户安装说明；
- API 参考；
- 运行错误；
- 新手快速入门。

用户文档只需要描述当前行为，不需要知道行为在哪一次重构中形成。

---

## 6.4 减少重复维护的架构说明

以下文档都在不同程度重复模块边界和装配架构：

- README；
- 入门简介；
- 快速入门；
- 当前架构；
- 框架契约总览；
- 开发手册 README；
- 声明式装配设计。

建议定义唯一来源：

| 内容 | 唯一来源 |
|---|---|
| 产品定位 | README |
| 用户概念 | `docs/concepts/` |
| 当前包与依赖结构 | `docs/architecture/current.md` |
| API 签名 | Go doc 自动生成 |
| CLI 命令 | CLI help 自动生成 |
| 配置字段 | protobuf/JSON Schema 自动生成 |
| 历史设计决策 | ADR |
| 迁移和风险记录 | `docs/history/` |

其他文档只链接，不复制。

---

## 6.5 行号引用应改为符号引用或固定提交链接

架构文档大量使用 `文件:行号`。虽然已有 `check-cites` 校验，但行号天然容易漂移。

建议优先引用：

- Go 符号名；
- 测试名；
- 包路径；
- 固定 commit permalink；
- 自动生成的 API 锚点。

例如：

```text
transport.Server
pkg/appkit.(*App).Run
internal/archgate.TestAllForbidRulesFireOnMutation
```

比 `appkit.go:210-565` 更稳定。

---

## 七、开源项目完整性建议

## 7.1 立即补充 LICENSE

pkg.go.dev 当前显示未检测到许可证。[1]

这是最高优先级问题。没有明确许可证时，外部用户在法律上无法确认是否可以：

- 使用；
- 修改；
- 分发；
- 用于商业项目；
- 将代码纳入公司依赖。

如果目标是广泛采用，建议选择：

- **Apache-2.0**：包含专利授权，适合基础设施和框架；
- **MIT**：最简单宽松。

对于框架项目，更推荐 Apache-2.0。

---

## 7.2 补齐公开治理文件

建议确认并补齐：

```text
LICENSE
CONTRIBUTING.md
SECURITY.md
CODE_OF_CONDUCT.md
SUPPORT.md
CHANGELOG.md
.github/ISSUE_TEMPLATE/
.github/PULL_REQUEST_TEMPLATE.md
```

其中 `CONTRIBUTING.md` 应只包含贡献者真正需要的内容：

- 本地环境；
- 最小测试命令；
- 改动面对应的检查；
- commit/PR 要求；
- 架构边界；
- 如何新增 Provider；
- 如何更新生成物。

不要把全部架构历史放进贡献指南。

---

## 7.3 改进 GitHub 项目展示

仓库描述当前为“光头佬”，不利于搜索和首次判断。[5]

建议 GitHub About 改为：

```text
Declarative service assembly and lifecycle framework for Go.
```

Topics 建议：

```text
go
golang
microservices
dependency-injection
application-framework
code-generation
grpc
configuration
service-framework
```

README 顶部建议增加：

- CI；
- Go Reference；
- License；
- Latest Release；
- Go Version；
- Coverage，可选。

---

## 7.4 明确稳定性与兼容策略

当前仍处于 `v0.x`，同时 API 和目录结构变化较快。建议增加稳定性声明：

```text
Stable:
- transport.Server
- Provider Plan/Build 基本契约
- AppSpec 核心字段
- owned/seeded/user 文件语义

Experimental:
- Reconcile
- 动态组件挂载
- MCP
- AI convention
- 部分适配器

Internal:
- archgate 规则
- 迁移批次代号
- 计划缓存文件格式
```

同时明确：

- deprecated API 至少保留几个次版本；
- 配置字段删除流程；
- 生成物升级流程；
- CLI 与根模块的兼容范围；
- 哪些变更允许在 `v0.x` 中破坏兼容。

---

## 八、测试与质量门禁建议

现有架构门禁较强，下一阶段应把重点从“文档数字一致”转向“外部消费者行为稳定”。

建议增加以下测试。

### 8.1 仓外消费者测试

CI 中创建一个真正位于仓库外的临时项目：

```text
/tmp/bald-consumer/
├─ go.mod
├─ appspec.json
└─ generated tree
```

测试：

```bash
bald gen app
go mod tidy
go test ./...
go build ./...
go run ./cmd/demo
curl /healthz
发送 SIGTERM
验证优雅停机
```

禁止依赖：

- 仓库内相对路径；
- 未提交文件；
- `go.work`；
- 本地 `replace`；
- 根仓库测试辅助包。

### 8.2 API 兼容检查

为稳定包引入 API diff 门禁：

```text
app
assembly
transport
broker
cache
registry
```

每次发版输出：

- 新增符号；
- 删除符号；
- 签名变化；
- 接口方法变化；
- 配置字段变化。

### 8.3 热更新故障测试

至少覆盖：

1. 新实例构建失败，旧实例继续工作；
2. Cleanup 超时；
3. 连续两次配置变化；
4. Reconcile 与 Stop 并发；
5. 节点替换时健康检查失败；
6. 配置源重复推送相同版本；
7. 部分节点更新成功、后续节点失败；
8. 回滚过程中再次失败。

### 8.4 依赖预算

为最小项目设预算，例如：

| 指标 | 初始目标 |
|---|---:|
| `go mod graph` 节点数 | 建立基线，单版本增长不超过 10% |
| 最小 HTTP 冷构建 | 建立基线，单版本退化不超过 15% |
| 最小二进制大小 | 建立基线，单版本增长不超过 10% |
| 可达高危漏洞 | 0 |
| 根模块新增直接依赖 | 必须在 PR 中说明原因 |

---

## 九、优先级建议

| 优先级 | 建议 | 收益 | 预计工作量 |
|---|---|---|---:|
| P0 | 添加 LICENSE | 消除采用的法律障碍 | 0.5 天 |
| P0 | 重写 README 第一屏 | 降低首次理解成本 | 1–2 天 |
| P0 | 拆分 current/history 文档 | 解决文档失真根因 | 3–5 天 |
| P0 | 重复段默认报错，覆盖必须显式 | 消除 option 顺序隐患 | 3–5 天 |
| P0 | 增加仓外生成、构建、启动测试 | 验证真实用户路径 | 2–4 天 |
| P1 | 增加 `app` 稳定门面 | 收敛普通用户 API | 5–10 天 |
| P1 | 增加 `assembly` 扩展门面 | 隔离扩展作者与普通用户 | 5–10 天 |
| P1 | 段路径类型化 | 减少字符串错误 | 3–6 天 |
| P1 | 明确 Reconcile 事务和回滚语义 | 提升热更新可靠性 | 5–10 天 |
| P1 | 统一错误码和 JSON 输出 | 改善人工与 AI 诊断 | 4–8 天 |
| P1 | 建立依赖体积基线 | 判断是否需要拆模块 | 2–3 天 |
| P2 | App-scoped registry 替代全局状态 | 改善测试隔离与多实例 | 10–20 天 |
| P2 | `kafka.Provider()` 等根包门面 | 提升适配器发现性 | 3–6 天 |
| P2 | API diff 和稳定性分级 | 降低升级风险 | 3–5 天 |

---

## 十、建议的 90 天改进路线

### 第 1–30 天：修复采用与文档问题

1. 添加 Apache-2.0 或 MIT LICENSE。
2. 重写 README，第一屏只保留定位、适用场景和五分钟示例。
3. 把 SEG9、S2、N-1、R-8 等编号移出用户文档。
4. 将 `current-architecture.md` 的历史内容迁入 `docs/history/`。
5. 修正快速入门中“所有包各按自己的 tag 解析”等过时表述。
6. 增加仓外消费者 CI。
7. 为 doctor、plan、check 增加统一错误码。

### 第 31–60 天：收敛公开 API

1. 新增 `app` 门面。
2. 新增 `assembly` 门面。
3. 普通 quickstart 只使用 `app`。
4. 扩展开发文档才使用 `assembly.Provider`。
5. 重复段改为默认报错。
6. 增加显式 Override。
7. 为常用段生成类型化常量。
8. 生成角色枚举，未知角色在 CLI 层报错。

### 第 61–90 天：加强运行时契约

1. 冻结 Build/Cleanup 语义。
2. 明确五种 ReloadPolicy。
3. 实现 Replace 的候选构建、健康检查和原子切换。
4. 增加 Reconcile 与 Stop 并发测试。
5. 建立最小应用依赖、构建时间和二进制大小基线。
6. 评估最重的 2–3 个适配器是否值得拆出根模块。
7. 发布第一份稳定 API 清单和弃用策略。

---

## 十一、建议重点保留的设计

以下设计不建议推翻：

- Provider 的 `Plan`/`Build` 分离；
- 装配计划可打印、可哈希、可比较；
- SPI 与实现包分离；
- 未消费配置段 fail-closed；
- AppSpec 作为生成声明源；
- owned、seeded、user 文件归属；
- CLI 独立 module 且零 `replace`；
- 架构依赖门禁；
- 外部示例作为真实消费者；
- 停机时逆序清理资源；
- Domain 自持业务接线；
- 生成器 `--check` 零写入。

真正需要改变的不是底层方向，而是对外呈现方式和少数默认策略。

---

## 十二、最终判断

Bald 的架构基础已经足够支撑一个严肃的 Go 服务框架。当前阶段继续增加协议和后端的边际收益较低，反而会扩大依赖和文档维护成本。

下一阶段最值得投入的是：

1. **产品边界收敛**：把 Bald 定义为声明式装配与生命周期框架。
2. **公开 API 收敛**：普通用户只面对 `app`，扩展作者才面对 `assembly`。
3. **默认行为收紧**：重复 Provider 不再隐式 last-wins。
4. **文档重新分层**：当前事实、设计决策、历史账目彻底分开。
5. **真实消费者验证**：每个版本都从空目录生成、构建、启动和停机。
6. **开源基础补全**：首先添加许可证。

一句话概括：

> Bald 目前的问题不是架构不够强，而是架构治理能力比用户需要看到的复杂得多。保留内部严谨性，同时把普通用户路径压缩到“声明、生成、运行、诊断”四个动作，会比继续扩展能力更能推动项目被真实采用。

## 下一步

1. 先确定许可证，建议 Apache-2.0。
2. 新建 `docs/history/`，迁移所有批次号、风险编号和旧拓扑记录。
3. 用一个 PR 重写 README 和 quickstart，不改代码。
4. 用一个 PR 增加仓外消费者 CI。
5. 为“重复段默认报错、显式 Override”单独写一份 ADR。
6. 在不移动现有实现的前提下，设计 `app` 和 `assembly` 两个兼容门面。
---

## 十一、执行销账（2026-12-08 追加）

> **本报告正文是 2026-12-06 的快照，不改。** 本节是后加的执行记录，供读者对照「§九 优先级建议」
> 与「§十 90 天路线」逐条核对现状。状态只用三值：**✅ 完成** / **⚖️ 有据不做**（决策已记录）/
> **⚠️ 部分完成**（残留写明）。
>
> 核对日期 2026-12-08，`main` @ `v0.68.0`。

### §九 优先级建议（14 条）

| 优先级 | 建议 | 状态 | 证据 |
|---|---|---|---|
| P0 | 添加 LICENSE | ✅ | Apache-2.0（`722182a2`），pkg.go.dev 可见 |
| P0 | 重写 README 第一屏 | ✅ | 首屏零维护者代号；`TestReadmeFirstRunMatchesConsumerSmoke` 钉住「纸面 == 判据」 |
| P0 | 拆分 current/history 文档 | ✅ | 现状视图只写现状（`TestCurrentArchitectureHasNoHistoryNarrative`），历史在 `docs/历史/` |
| P0 | 重复段默认报错，覆盖必须显式 | ✅ | ADR-0001，v0.64.0；`TestSegmentConflict` |
| P0 | 增加仓外生成、构建、启动测试 | ✅ | `scripts/consumer-smoke.sh` + CI `consumer` 作业 |
| P1 | 增加 `app` 稳定门面 | ✅ | v0.65.0；`TestFacadeTypesAreIdentical`（别名非新类型） |
| P1 | 增加 `assembly` 扩展门面 | ✅ | 同上；适配器只需 import 这一个包 |
| P1 | 段路径类型化 | ✅ | ADR-0002；`api.SegmentPath` + proto 派生常量（`zsegment.gen.go` 对账测试） |
| P1 | 明确 Reconcile 事务和回滚语义 | ✅ | ADR-0003；五策略 + Replace 五步 + 并发不变量（轮次串行 / 与停机互斥） |
| P1 | 统一错误码和 JSON 输出 | ✅ | `errcode` 注册表 + `doctor --json`；`TestErrorCodes` 三条不变量 |
| P1 | 建立依赖体积基线 | ✅ | `dependency-budget.md` + `TestDependencyBudgetSnapshot` |
| P2 | App-scoped registry 替代全局状态 | ✅ | ADR-0004 一期+二期：容器 + 四件读取口 + 作用域 codec；全局表降级为兼容默认（裁决即此形状） |
| P2 | `kafka.Provider()` 等根包门面 | ⚖️ | ADR-0005 裁决**不做**：根包转发必然成环、根包自实现要放宽 `allow.spi` 并打破「spi 零 bconf」不变量；发现性改由生成树 import + 适配器清单承担 |
| P2 | API diff 和稳定性分级 | ✅ | `scripts/api-diff.sh`（快照 app/assembly/transport）+ `稳定性分级.md`（三档 + 弃用流程 + 语义收紧累积表） |

### §十 第 1–30 天（7 条）

| 建议 | 状态 | 证据 |
|---|---|---|
| 添加 LICENSE | ✅ | 同上 |
| 重写 README，第一屏只保留定位/适用/五分钟示例 | ✅ | 首屏四段结构 |
| 把编号移出用户文档 | ✅ | `TestUserDocsHaveNoBatchIds`（S3 协议名行级豁免） |
| `current-architecture.md` 历史迁 `docs/history/` | ✅ | 旧全文留档 + 索引修订记录迁出 |
| 修正快速入门过时表述 | ✅ | 四单元口径清扫（`b5b13e6d`），`consumer-smoke` 逐字对齐 |
| 增加仓外消费者 CI | ✅ | CI `consumer` 作业 |
| 为 doctor/plan/check 增加统一错误码 | ✅ | `errcode` 六域；`BALD-E3xx` 走 CLI，`E1xx/E2xx` 走启动 |

### §十 第 31–60 天（8 条）

| 建议 | 状态 | 证据 |
|---|---|---|
| 新增 `app` 门面 | ✅ | v0.65.0 |
| 新增 `assembly` 门面 | ✅ | 同上 |
| 普通 quickstart 只使用 `app` | ✅ | guide §4 主路径只引 `app` |
| 扩展开发文档才用 `assembly.Provider` | ✅ | `公开门面.md` 的「从哪 import」三行表 |
| 重复段改为默认报错 | ✅ | ADR-0001 |
| 增加显式 Override | ✅ | `api.OverrideSegment(path, reason)`，理由必填 |
| 为常用段生成类型化常量 | ✅ | `zsegment.gen.go`（bconf 描述符派生 + 对账测试） |
| 生成角色枚举，未知角色 CLI 报错 | ✅ | `RoleSpec` 枚举 + `BALD-E302`（带可用角色清单） |

### §十 第 61–90 天（7 条）

| 建议 | 状态 | 证据 |
|---|---|---|
| 冻结 Build/Cleanup 语义 | ✅ | **ADR-0007**（本轮补）：三条不变量入 Stable 档——Plan 纯函数、Build 唯一副作用入口、Cleanup 与 Build 一一对应且只兑现一次。此前**结构稳定、判据齐全但无成文承诺**，本条正是补那句话 |
| 明确五种 ReloadPolicy | ✅ | ADR-0003：Ignore/InPlace/Replace/RestartApp/Reject 落位（正交子策略轴） |
| 实现 Replace 的候选构建、健康检查和原子切换 | ✅ | ADR-0003：五步固定为引擎实现，1–3 步失败旧实例继续服务 |
| 增加 Reconcile 与 Stop 并发测试 | ✅ | `TestReconcileRoundsAreSerialized`（在途峰值 = 1）、`TestReconReplace_SwitchBarrierInsideWindow`、`TestReconReplace_DuringShutdownNoDoubleDispose` |
| 建立最小应用依赖、构建时间和二进制大小基线 | ⚠️ | 依赖面 ✅（`dependency-budget.md`）；二进制约 ✅（`consumer-smoke` 打 `svc-binary-bytes`）；**构建时间 ⚖️ 有据不量**——墙钟受机器负载支配，同提交两次能差一倍，做成判据只会被 `continue-on-error` 废掉（`dependency-budget.md` §4） |
| 评估最重 2–3 个适配器是否值得拆出根模块 | ⚖️ | **已裁决不拆**：实测 nacos 独占 45 模块但最小消费者里完全不出现、真编译的只有 otel；三条触发线（go.sum>400 / require-direct>80 / 重型被真编译）留作复核条件（`dependency-budget.md` §5） |
| 发布第一份稳定 API 清单和弃用策略 | ✅ | `稳定性分级.md` 三档 + 弃用五步 + 配置字段「先停用再删」+ 「已发生的语义收紧」累积表 |

### 汇总

| 状态 | 条数 | 说明 |
|---|---:|---|
| ✅ 完成 | 33 | 其中 1 条（冻结 Build/Cleanup）由本轮 ADR-0007 补上 |
| ⚖️ 有据不做 | 2 | 根包门面（ADR-0005）、拆发布单元（数据裁决）；第三项「构建时间做判据」并在那条 ⚠️ 里，不重复计 |
| ⚠️ 部分完成 | 1 | 「最小应用依赖 / 构建时间 / 二进制大小基线」三项里两项已建，构建时间明确不量（墙钟不可比） |

一句话：**§九 与 §十 共 36 条建议，没有一条处于「未开始」状态**。三条不做都有 ADR 或数据支撑，
一条部分完成的部分本身有「为什么不做」的明确理由。
