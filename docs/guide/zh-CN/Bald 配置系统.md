# Bald 配置系统

配置形状由 **proto 契约**声明（`bconf`），值可从 **flag / 环境变量 / 本地文件 / 远程配置中心**四路进入，
按固定优先级合并成一棵配置树，再由契约反序列化成强类型对象。改配置**不用改代码**，写错键名**启动即报**（§7）。

> 本文是使用指南：怎么配、怎么读、怎么排错。
> 设计动机与内部机制（为什么用 proto 而非 struct + mapstructure、`UnmarshalMap` 的三个坑、
> `FallbackReader` 的遮蔽语义）见 [Bald 配置系统设计](../../devel/zh-CN/Bald%20配置系统设计.md)、
> [Bald 配置源层设计](../../devel/zh-CN/Bald%20配置源层设计.md)、
> [Bald 配置契约设计](../../devel/zh-CN/Bald%20配置契约设计.md)。

## 0. 最小启动形态：默认行为

`main.go` 写一个 `MustServe`，配置文件只给 `app.name`：

```go
func main() {
    appkit.MustServe(context.Background(),
        api.ConfigFile("configs/app.yaml"), // 本地文件源（留空则按 Name 规则发现，见 §3.2）
        api.WithHTTP(router),               // 业务能力声明（配置表达不了的部分，见 §4.1）
    )
}
```

```yaml
# configs/app.yaml —— 唯一必填项是 app.name（配置命名空间来源，见 §3.1）
app:
  name: "my-app"
```

- 没写进文件的字段全部取 **proto 默认值**（`server.http.addr` 等），应用可直接跑起来。
- 没有环境变量、没有 flag、没有远程源——**一份最小 yaml 即可运行**，这是开发期的默认形态。
- 框架内化 `--config` flag（指定/覆盖本地配置文件路径），并内化 `Bind`
  `server.http` / `server.grpc` / `--log.*` 三组 flag（见 §4.1；**`--log.*` 的键不进配置合并树，改在契约校验后覆盖 `logger` 段，见风险登记册 §7.39**）。业务自定义配置段需自行
  `api.Bind`（见 §4.3）。

关键语义：**proto 默认值是基线，可被四源任意一路覆盖**。默认 `server.http.addr` 之后，
`--server.http.addr=:9090`、`MY_APP_SERVER_HTTP_ADDR=:9090`、配置文件里的 `server.http.addr`
都能改掉它——这正是「改配置不改代码」的实现方式。要调整业务默认基线，改配置文件即可
（契约在 `Serve` 内部装载，业务代码不持引用）。

## 1. 四源与优先级

```mermaid
graph TB
    subgraph sources["四路配置源"]
        F["命令行 flag<br/>--server.http.addr=:9090"]
        E["环境变量<br/>BALD_DEMO_SERVER_HTTP_ADDR=:9090"]
        L["本地文件<br/>configs/app.yaml"]
        R["远程配置中心<br/>etcd / nacos / consul / apollo / k8s / vault / http"]
    end

    F --> M
    E --> M
    L --> M
    R --> M

    M["合并（字段级，非整份替换）<br/>高优先级覆盖低优先级"] --> T["配置树 map[string]any"]
    T --> U["bconf.UnmarshalMap<br/>类型规范化 + protojson"]
    U --> V["bconf.Validate<br/>契约级校验（手写规则）"]
    V --> C["*bootstrapv1.BootstrapConfig<br/>强类型契约"]

    C --> W["appkit.MustServe<br/>按契约装配服务器/日志/DB/缓存/…"]

    style M fill:#ffe6cc
    style C fill:#d5e8d4
    style W fill:#dae8fc
```

**优先级（高 → 低）**：

```
flag  >  环境变量  >  本地文件  >  契约源层（列表首最高）  >  远程桥（基准）
```

三条容易踩的语义：

1. **flag 只取「用户显式传入」的**（`Changed==true`）。没传的 flag 不参与合并——
   否则 `--server.http.addr` 的零值会压掉配置文件里的值（这是 viper 时代的经典坑）。
2. **合并是字段级的**，不是整份替换。本地文件只写 `server.http.addr` 时，
   其余字段仍从低优先级层继承。
3. **任一层变更触发全量重合并**。所以底层更新不会冲掉上层覆盖，上层覆盖也不会污染底层基准。

## 2. 配置文件怎么写

键名即 **proto 契约的字段路径**（`bconf/proto/bootstrap/v1/*.proto`）。
同一套键路径同时适用于四源——这是「四源等价」的前提：

```yaml
# configs/app.yaml
server:
  http:
    addr: ":8080"
    driver: "grpc-gateway"   # 留空/其他值 = 业务 handler 直挂
  grpc:
    addr: ":9090"
    reflection: false        # grpcurl 等调试工具需要

logger:
  backends:
    - type: "slog"
      slog: {level: "info", format: "console", output_path: "stdout"}

registry:
  type: "nacos"
  nacos:
    server_addrs: ["127.0.0.1:8848"]
    namespace: "public"

cache:
  redis:
    addr: "localhost:6379"
    db: 0

database:
  sql:
    driver: "postgres"
    source: "host=db port=5432 user=app password=*** dbname=app sslmode=disable"
```

对应的四源写法（值等价）：

| 源 | 写法 |
|---|---|
| flag | `--server.http.addr=:8080` |
| 环境变量 | `BALD_DEMO_SERVER_HTTP_ADDR=:8080` |
| 本地文件 | `server.http.addr: ":8080"` |
| 契约源层 / 远程 | 同样的键路径（远程存同一份 yaml/json） |

> **只支持 yaml / json**。toml / hcl / ini 随 viper 退役，不再支持
> （`bootstrap/config/merge.go` 的 `decodeDocument` 会明确报错，不静默忽略）。

## 3. 环境变量与多环境

### 3.1 环境变量命名规则

规则在 `bootstrap/config/merge.go` 的 `environMap`：**应用名前缀 + 点路径**。

```
前缀 = 应用名大写、连字符转下划线，加尾下划线
负载 = 去前缀 → 全小写 → 下划线/连字符 一律视为点路径分隔符
```

配置命名空间**就是契约 `app.name`**（单一来源，B6）：它同时派生 env 前缀与多环境文件名前缀。
`app.name` 为 `bald-demo` 时：

```
BALD_DEMO_SERVER_HTTP_ADDR  →  server.http.addr
BALD_DEMO_LOGGER_BACKENDS   →  logger.backends
BALD_DEMO_CACHE_REDIS_ADDR  →  cache.redis.addr
```

命名空间按装配入口派生：

| 装配入口 | 命名空间来源 | 缺失时 |
|---|---|---|
| `appkit.MustServe` / `Serve` | 契约 `app.name`（两遍合并第一遍从文件/远程层解析） | **fail-fast**，报错见 §7 |
| `appkit.NewApp` | 回退 `Name` Option 的值 | — |

**为什么 Serve 不容许回退**：`app.name` 由配置文件供给，而 env 前缀又由它派生，构成自指——
若允许别的来源，用户改了 `app.name` 之后全部 `BALD_<旧前缀>_*` 覆盖会静默失效。所以 Serve
走**两遍合并**：第一遍只装载文件/远程层并解析 `app.name`（`DeferEnv`，env 层暂缺位），
第二遍 `Store.MountEnv(app.name)` 按派生前缀挂载 env 层、全量重合并
（`bootstrap/config/config.go` 的 `MountEnv`；端到端回归锁
`internal/appkit/namespace_test.go` 的 `TestServe_NamespaceDerivedFromContractAndEnvWorks`）。

**env 名不变红线**：这套机制只改「前缀从哪来」，不改 `NAME_` 前缀的既有语义——
现有用户的 `BALD_DEMO_*` 变量照旧覆盖文件值，且延迟挂载后热更新触发的全量重合并
仍叠加 env 层（`bootstrap/config/env_twopass_test.go` 钉住的两条红线）。

两个必须知道的约束：

- **前缀不可省**。没有 `BALD_DEMO_` 前缀的变量根本不会被读（枚举驱动，非查询驱动）。
- **契约多词键（含下划线的字段名）经 env 直接写就行**。契约里 217 个字段名含下划线（分布于 82 个 message：`rate_limit` / `server_addrs` / `max_open_connections` …；口径＝从 `BootstrapConfig` 描述符递归遍历、按 message 身份去重），而 env 负载里的 `_` 一律先切成路径分隔符——`BALD_DEMO_SERVER_HTTP_MIDDLEWARE_RATE_LIMIT_BURST` 落树成 `server.http.middleware.rate.limit.burst`。`bootstrap/config` 的 `envLayer` 在**合树之前**用 `bconf.FoldEnvKeys` 按契约描述符把这条链折回规范键 `rate_limit.burst`，于是 env 与文件写的是同一个键：env 照常压过文件，生成物默认开启的严格门禁（`api.StrictContract`）看到的也是契约名。

  可复制即跑（前两行把角色文件里的 `{rate: 1000, burst: 200}` 压成 `{1, 1}`，第二个请求即被拒；第三行改的是 gRPC 面的超时；末行演示的是另一件事，与前三行不同场景——角色文件里**没有**熔断段，单写一个 env 键就能把这一层开出来，因为「段是否存在」也由分层合并决定。要看到它真的开窗，把限流两行去掉、再给 handler 加一次 5xx）：

  ```bash
  export BALD_DEMO_SERVER_HTTP_MIDDLEWARE_RATE_LIMIT_RATE=1
  export BALD_DEMO_SERVER_HTTP_MIDDLEWARE_RATE_LIMIT_BURST=1
  export BALD_DEMO_SERVER_GRPC_MIDDLEWARE_TIMEOUT_DEFAULT_TIMEOUT_MS=50
  export BALD_DEMO_SERVER_HTTP_MIDDLEWARE_CIRCUIT_BREAKER_MIN_REQUESTS=1
  ```

  端到端实证：`_example/bald/internal/bootstrap/middleware_e2e_test.go` 的 `TestE2E_EnvOverridesContractRateLimit` / `TestE2E_EnvOverridesContractGRPCRateLimit`（`429` / `RESOURCE_EXHAUSTED`）与 `TestE2E_EnvOverridesContractCircuitBreaker`——角色文件里**不写**熔断段，只靠 env 写 `min_requests`/`open_duration_ms`/`window_ms` 就把这一层开出来（多词键靠 §7.7 的折叠在合树前与规范键同名），一次 504 之后第二发即 `503`。
  - 折叠**逐分支**进行，平级规范名优先，且规范键已被另一种形状（proto 名或 JSON 名）占据时该分支不折——真嵌套键不会被抢走，笔误（如 `RAT_LIMIT`）折不出来就照旧由严格门禁指名。「逐分支」是指同一中间节点下的兄弟分支各自判命中：`BALD_DEMO_APP_PROBE_LIVE_PATH` 与 `BALD_DEMO_APP_PROBE_READY_PATH` 一起注入时，`app.probe` 节点下长出 `live`、`ready` 两个子键，两条各自折回 `probe_live_path`、`probe_ready_path`，只删被消费的叶子路径，折不出来的分支原样留下。
  - **业务自有键（`biz.*`）没有契约描述符可折**，含下划线仍会被切成嵌套路径：请用点路径命名或避免下划线——示例里 `greetv1.readOwnConfig` 用的是 `biz.greet.delay`，不是 `delay_ms`。
  - 一次改整段配置仍可改契约文件并用 `api.ConfigFile` 追加覆盖（同名单值字段末者胜），姿势见示例的 `roleConfigOver`；文件面写整段比拼多个 env 更贴近配置的本来书写面，env 这条路现在只是**也可用**，不再是被迫绕行。

> **没有 `${VAR}` 插值与 `.env` 自动加载**。配置值不做变量替换，也不读 `.env` 文件——
> 环境变量经 `os.Environ()` 直接枚举（`merge.go` 的 `environMap`）。
> 需要给进程注入环境变量请用 shell、容器编排或 secret 挂载。

### 3.2 多环境配置

用「应用名 + 环境」组合选择默认配置文件，无需在代码里写死路径。

```go
appkit.MustServe(context.Background(),
    appkit.Name("my-app"),        // 文件发现名（configs/my-app*.yaml）
    appkit.Env("prod"),           // 多环境 → 优先找 my-app-prod.yaml
    api.ConfigFile(""),        // 留空 = 按 Name-Env 规则发现；非空 = 显式指定
    api.WatchConfigFile(true), // 本地文件热更新
)
```

两个字段各管一件事，同名最省心：代码层的 `Name` 决定**去哪找文件**；
yaml 里的契约 `app.name` 派生 **env 前缀与文件名前缀**（§3.1）。

**查找规则**（`discoverLocalFile`，`bootstrap/config/config.go`）：

| 优先级 | 目标文件名 |
|---|---|
| 1 | 显式指定的 `ConfigFile` / `--config` 路径 |
| 2 | `<Name>-<Env>.yaml`（或 `.yml` / `.json`） |
| 3 | `<Name>.yaml`（或 `.yml` / `.json`） |

搜索目录为 `.`、`./configs`、`$HOME/.config/<Name>`（依次尝试）；
扩展名尝试顺序为 `.yaml` → `.yml` → `.json`。
**扩展名是外层循环**：先把三个目录都试一遍找 `.yaml`，都没命中才换 `.yml`——
所以 `./configs/app.yml` 会**优先于** `$HOME/.config/app.yaml` 被选中。

**找不到不报错**——允许纯远程或纯 flag 配置（`discoverLocalFile` 返回空串即跳过本地层）。

因此典型布局是：

```
configs/
  my-app.yaml         # 公共基线（Env 为空时命中）
  my-app-dev.yaml     # Env=dev 时优先命中
  my-app-prod.yaml    # Env=prod 时优先命中
```

`Env` 非空时命中第 2 项，**不会**与第 3 项叠加——是「择一命中」而非「覆盖合并」
（`discoverLocalFile` 直接以 `<Name>-<Env>` 为文件名查找）。需要基线 + 覆盖的组合时，
用契约源层（§4.2）显式叠层。

> 契约 `app.env` 的作用是本地文件名拼接与 app 元数据；远程多环境请在后端连接参数里
> 自带区分，或经契约源层显式叠层。

## 4. 主程序怎么接

### 4.1 推荐入口：`app.MustRun` 约定装配

单一装配入口：`Run`/`MustRun` 内化了 `--config` 解析、契约两遍装载、四源合并、校验、热更新、
服务器构造与停机，业务只声明配置表达不了的能力。

推荐从公开门面 `github.com/kalandramo/bald/app` 进入（`app.MustRun` 就是
`appkit.MustServe`，同一实现、同一签名；旧路径继续可用）。本节为了与后文的历史示例
保持一致仍写作 `appkit.MustServe`，两者可以互换——迁移时只需换 import 与调用名：

```go
func main() {
    app.MustRun(context.Background(),
        app.ConfigFile("configs/app.yaml"),        // 本地文件源（也可省略，按 Name 规则发现）
        app.WatchConfigFile(true),                 // 监听文件变更（热更新）
        app.WithHTTP(router),                      // 声明 HTTP 能力
        app.WithGRPC(registerGRPCService),         // 声明 gRPC 能力（服务注册回调）
        // 拦截器链等运行期选项：登记工厂，在 Run 期构造点求值（能看到 beforeStart
        // 建立的依赖）。多次登记按登记序累加。TLS 不在这里——见下方说明。
        api.WithGRPCOptions(func() []grpc.ServerOption {
            return b.GRPCChain()
        }),
    )
}
```

上面是「业务自建链再交给框架」的形态。配置表达不了的只有链的**姿态**（认证/授权依赖注不注得进），链的**内容**如今也能由契约段驱动——把两个回调换成契约钩子，`server.http.middleware` / `server.grpc.middleware` 两段就在装配期被读：

```go
api.WithHTTPContract(apiserver.NewRouter),        // NewRouter(mw) 内 bundle.FromMiddleware(mw)
api.WithGRPCOptionsContract(newGRPCChain),         // newGRPCChain(mw) 内 bundle.FromGRPCMiddleware(mw)
```

钩子在契约装载后、变体与域接线之前求值一次（早于业务 `BeforeStart`，因此拿不到运行期资源——需要那类资源就继续用 `WithGRPCOptions(fn)`，两条可在同一工程并存）。`WithHTTP(handler)` 与 `WithHTTPContract` 互斥，双写报错。生成的树默认走钩子形态，口径详见[Bald 中间件设计](../../devel/zh-CN/Bald%20中间件设计.md)「契约段谁来读」。

gRPC 的 TLS 没有代码入口，由契约 `server.grpc.tls` 段决定：段缺失 = 明文监听；
段存在则经 `bconf/tlsconf` 构造 `*tls.Config`（`file` 走证书路径、`config` 走内联
PEM、给了 `ca` 即强制校验客户端证书）。HTTP 侧同源同语义，网关出站到 gRPC 后端也读
同一段——一处配置，三处生效。

flag 侧框架内化两件事：

- **`--config` 由 Serve 解析**（`internal/appkit/serve.go` 的 `parseConfigFlag`）：扫描 `os.Args`
  取路径写回 `ConfigFile`，业务侧无需手写 pflag 扫描；未知/写错的 flag 不阻断启动，
  由各自的消费方负责报错。
- **`server.http` / `server.grpc` / `--log.*` 三组 flag 由 Serve 内化 `Bind`**（前两组由契约描述符派生；`--log.*` 是手写的例外：顶层键 `log` 与契约段 `logger` 不同名、且旋钮在 `repeated` 下没有标量路径，故由框架摘出合并树、在契约校验后覆盖 `logger` 段——§7.39 已修）
  （现行范本见 `_example/bald/internal/bootstrap/assemble.go` 的装配注释）——这三块的 flag 覆盖开箱即用。

**业务自己的 flag 经 `api.Bind` 声明**（§4.3）：`Bind` 把 proto 消息或 `PlainBinder`
注册进 App 的 FlagSet，装载时进入 flag 层参与四源合并。只注册进 `cobra` / 全局 flagset 的
flag 走的是平行解析路径，**不参与**配置合并。
唯一被框架摘出合并树的是 `--log.*` 那 8 个键（清单由 `internal/appkit.LogFlagNames()` 从注册器本身派生）；
业务 flag 一律照常进树，flag > env > 本地文件的优先级链对它们完整生效。

### 4.2 远程配置与源层：`RemoteConfig` 桥 / `ConfigLayers` 显式叠层

本地文件 + env + flag 之外还有两路远端配置，按需选择：

**① `RemoteConfig` 远程桥**：把实现 `config.RemoteSource` 的后端接进来，
内部适配为**最低优先级的基准层**。kratos contrib 的 `config.Source` 经
`config.FromKratosSource` 一行桥接：

```go
src := config.FromKratosSource(nacosconfig.NewConfigSource(cli))
appkit.MustServe(ctx, api.RemoteConfig(src), /* 其余 Option */)
```

这条桥的代价是要引第三方 contrib module（nacos 那两个 contrib 各自拖一棵依赖树），
所以**仓内现在没有消费者**：`_example/bald` 的 nacos 变体已改走 ② 的源层（见下）。
能力按 reference-only 保留，接已发布的 contrib 时才用得上。

nacos 源也可走段驱动装配，免去手写桥接：`confignacos.AppProvider()` 消费契约
`config.nacos` 段（`format` 透传、参与热更新），未配置该段时返回空层列表：

```go
appkit.MustServe(ctx, std.Standard(), confignacos.AppProvider(), /* 其余 Option */)
```

> 段驱动形态要求装配里**有 config 段 Provider**：`std.Standard()` 不带它，
> 于是带 `config.nacos` 的默认构建会在启动期被判「段无消费者」而失败
> （`appkit: bootstrap config declares sections with no consumer: config`）。
> 只接一个远程源、又不想引 Provider 集合，就用下面的 ②。

**② `ConfigLayers` 契约源层**：手里已有层列表（如经 bootstrap Registry 的 `Build` 从契约
`config` 段产出）时显式传入。现行范本是 `_example/bald` 的 nacos 变体
（`internal/bootstrap/register_nacos.go`，build tag `nacos`）——它直接用仓内的
`bconfig/nacos` 造一层，不引任何仓库外依赖：

```go
src, err := nacos.New(
    nacos.WithServerAddrs("127.0.0.1:8848"),
    nacos.WithNamespace("public"), // 默认命名空间的显示名，装载时折成空 tenant
    nacos.WithGroup("DEFAULT_GROUP"),
    nacos.WithDataID("bald-demo.yaml"),
)
layer := config.Layer{Name: "nacos", Reader: src, Format: "yaml", Watch: true}
appkit.MustServe(ctx, api.ConfigLayers(layer), /* 其余 Option */)
```

下面的范本可直接跑：

```bash
docker run -d --name nacos -p 127.0.0.1:8848:8848 -p 127.0.0.1:9848:9848 \
  -e MODE=standalone -e NACOS_AUTH_ENABLE=false --platform linux/amd64 nacos/nacos-server:v2.3.2

# 默认命名空间在 HTTP 参数里是空 tenant（不是 "public"，见上面的折叠口径）
curl -X POST "http://127.0.0.1:8848/nacos/v1/cs/configs" \
  --data-urlencode "dataId=bald-demo.yaml" --data-urlencode "group=DEFAULT_GROUP" \
  --data-urlencode "tenant=" --data-urlencode "type=yaml" \
  --data-urlencode "content=biz:
    greet:
        greeting: from-nacos"

cd _example/bald && go build -tags nacos -o /tmp/demo-api ./cmd/bald-demo-api && /tmp/demo-api &
curl -s http://127.0.0.1:8080/v1/greet/alice   # {"greet":"from-nacos, alice"}
```

改一次 `content` 再 POST 同一坐标，响应跟着变——这就是 `Watch: true` 经 `ValueWatcher`
走到的「变更 → 全量重合并」路径。`biz.*` 是业务自持段，必须在
`api.StrictContract("biz")` 的白名单里（§7.1），否则严格校验把它当未知键拦下。

<details>
<summary>验证证据：本机实测热更</summary>

本机实测读到 `biz.greet.greeting`，再发布一版新值**不重启**即在同一端口生效。

</details>

契约 `config` 段一次产出多层的通用写法——**没有「注册表」这一层**，消费者按想要的优先级把
`config.ConfigProvider` 工厂的返回值拼成一个切片：

```go
var layers []config.Layer
var closers []func()
for _, p := range []config.ConfigProvider{
    envcontract.Provider(),   // 放前面 = 优先级高
    filecontract.Provider(),
} {
    l, closer, err := p(ctx, cfg) // cfg 是 *bootstrapv1.BootstrapConfig
    if err != nil {
        log.Fatal(err)
    }
    if closer != nil {
        closers = append(closers, closer)
    }
    if l != nil { // 契约里没配这一类源 → 返回 nil 层，即「无该层」
        layers = append(layers, *l)
    }
}
defer func() {
    for _, c := range closers {
        c()
    }
}()

appkit.MustServe(ctx, api.ConfigLayers(layers...))
```

`layers` 就是这个 App 的全部契约源层，顺序即优先级；`closers` 是各源自建的资源（watch 协程、
客户端连接），由装配方负责释放。契约字段 → provider Option 的翻译在 `bootstrap` 根包里，
源层（`bconfig/*`）不认识 protobuf 契约。远程中心同理，仓内的现成消费者是
`contrib/config-nacos` 的 `AppProvider()`——它在 `Build` 里调 `nacoscontract.Provider()`（import `github.com/kalandramo/bald/bconfig/nacos/contract`），
产物同样是 `[]config.Layer`，不是往任何全局表里注册。

**层序即优先级：列表首元素最高**，整体位于本地文件/env/flag 之下、`RemoteConfig` 远程桥之上
（`api.ConfigLayers` 文档注释）。任一层 reader 实现 `bconfig.ValueWatcher` 即参与热更新
（变更 → 全量重合并）。两类「没有这一层」都不是错误：契约里没配该类源时 `ConfigProvider`
返回 nil 层（调用方跳过）；源配了但当前是空文档时 `decodeDocument` 直接把空字节读成 nil map，
该层什么都不贡献。

契约 `config` 段共 9 类源可混合（§9）；`std.Standard()` 自带的 config Provider
覆盖本地 file + env 基线。

**有一类段必须在预装载就可见**：契约钩子（`WithHTTPContract` /
`WithGRPCOptionsContract`）在**构建阶段**把 `server.http.middleware` /
`server.grpc.middleware` 求值成中间件链，链造好就不再重造；而源层（远程配置中心）
要到 `BeforeStart` 才合并。于是「后加载的层改写了这两个段」只有两条路：链静默失效，
或明确失败——本仓选后者（`BALD-E207`，判据见 `internal/appkit/contract_segments.go`）。

```text
appkit: serve failed: BALD-E207: appkit: server.http.middleware changed after the
    middleware chain was built: the chain was derived from the preload snapshot
    (config file + env) at assembly time, but a later layer (config source / hot reload)
    supplied a different value; the chain is not rebuilt, so this value would take effect
    nowhere. Put the segment in a preload-visible layer, or build the chain outside the
    contract hook
```

范围收窄两层。**段维度**：只有这两个 `middleware` 段在检查之列——其它段（`server.grpc.addr`、
`logger` 等）被源层覆盖仍然照常生效，迟后阶段的构造读的是终值，计划也不对它们做判断。
**面维度**：只冻结**真的有契约钩子**的那一面。只注册了 HTTP 钩子的服务，`server.grpc.middleware`
由 gRPC 面自己的迟后构造读终值，源层改它照常生效；反之亦然。另一面本就没有链需要护住，
冻结它等于用一个不成立的前提拒绝启动。

### 4.3 业务配置段：`api.Bind` 接入 flag 层

业务自己的配置要参与 flag 覆盖，必须经 `Bind` 注册进 App 的 FlagSet：

```go
api.Bind("mybiz", &bizCfg),  // proto.Message → bconf.BindFlags 按描述符生成 --mybiz.* 层级 flag
api.Bind("", logOpts),       // PlainBinder（自带 --log.* 前缀，prefix 须传空）
```

两种形态：`proto.Message` 走 `bconf.BindFlags` 按描述符生成层级 flag；
`PlainBinder`（实现 `AddFlags(fs)`）自注册无前缀 flag。生成脚手架对日志选项的接线
就是第二种（`api.Bind("", logOpts)`）。

> **不要**再自行 `AddFlags(pflag.CommandLine, ...)`。只注册到全局 flagset 的话
> flag 值进不了四源合并——`Bind` 正是为此缺口而生。
>
> 自持顶层段（如上例 `mybiz`）记得同步传给 `api.StrictContract("mybiz")`
> 做白名单（§7.1），否则严格契约校验会把它当未知键拦下。

### 4.4 配置相关 Option 一览

装配已收敛为**单一 Option 入口**：`MustServe` / `Serve` 与 `NewApp` 共用同一套 `Option`
（`mech` 包的机制类 Option 亦同型，可混用）。配置相关的全部 Option：

| Option | 签名 | 作用 |
|---|---|---|
| `api.ConfigFile` | `ConfigFile(path string)` | 本地配置文件路径；留空按 Name-Env 规则发现（§3.2） |
| `api.WatchConfigFile` | `WatchConfigFile(watch bool)` | 本地文件热更新（fsnotify） |
| `api.RemoteConfig` | `RemoteConfig(src config.RemoteSource)` | 远程配置中心桥，最低优先级基准层（§4.2） |
| `api.ConfigLayers` | `ConfigLayers(ls ...config.Layer)` | 契约源层，列表首优先级最高（§4.2） |
| `api.StrictContract` | `StrictContract(businessSections ...string)` | 未知契约键 fail-fast；参数即业务自持顶层段白名单（§7.1） |
| `api.OnConfigChange` | `OnConfigChange(fn func(map[string]any))` | 全量热更新回调（§6） |
| `api.Bind` | `Bind(prefix string, opt any)` | 业务 flag 接入 flag 层（§4.3） |

文件发现的 `Name` / `Env` 两个通用 Option 见 §3.2；单键订阅 `mech.OnKeyChange` 与
期望态协调 `mech.Reconcile` 见 §6。

## 5. 读配置

装配后业务侧读的是**强类型契约对象**，不是 `map[string]any`：

```go
cfg := bconf.NewBootstrap()          // *bootstrapv1.BootstrapConfig，装配期被就地写回
addr := cfg.GetServer().GetHttp().GetAddr()   // proto getter，nil-safe
```

`bootstrap` 子消息**指针直通**：装配期构造的服务器在 `Start` 时实时读契约，
`BeforeStart` 阶段装载写回同一对象即生效，无需回填。

若需拿合并后的原始树（自定义段解析等）：`app.Settings()` 返回**深拷贝**快照——
已发布的快照不受后续热更新影响（copy-on-write，旧引用天然稳定）。

## 6. 热更新

三层粒度，按需选用（全在单一 Option 入口上，`mech` 两个与 `appkit` 三个可混用）：

| API | 粒度 | 说明 |
|---|---|---|
| `api.WatchConfigFile(true)` | 开关 | 监听本地文件变更（fsnotify）；远程源自身 watch |
| `api.OnConfigChange(fn)` | 全量 | `fn(map[string]any)`，整份重载（快照深拷贝，见 §5） |
| `mech.OnKeyChange("http.addr", fn)` | 单键 | `fn(old, new string)`，仅值变化才触发 |
| `mech.Reconcile("audit.backends", fn)` | 期望态 | K8s controller 式 diff：只增删变动部分 |

`mech.OnKeyChange` 语义（由 `internal/appkit/keywatch_test.go` 固化）：

- 启动时以**首次加载值为基线**，首次变更前不触发；
- 仅当新值 ≠ 旧值才触发（同值刷新不触发）；
- 与全量回调共存时：**先跑全量回调，再分发 key 订阅，最后跑期望态协调**；
  其中「全量回调」= 框架契约热更新（试装载/校验/计划切换/Logger 重建）→ 用户
  `OnConfigChange`，两步同一槽位串行，框架热更失败（保留旧契约）不影响用户回调执行；
- 未开启 watch（本地 watch 与远程源都未配）时**永不触发**。

变更流程：任一层 watch 触发 → 全量重合并 → 重建配置树 → 回调解分发。
回调内应只做轻量操作（改状态、切引用、记日志），**不要**在回调里再触发配置重载或长时间阻塞。

**哪些段支持热更新**：**配置装载本身**（`config` 源层、本地文件）、`logger` 与
`audit.backends` 段，以及**域声明的可协调节点**（含业务配置段）。`logger` 走两阶段重建
（启动默认 → 按契约重建）；`audit.backends` 支持运行期热切（走 `mech.Reconcile` 期望态
协调器）；域节点声明 `ReloadReconcile` 后，其段（框架路径或业务配置 `biz.<path>`）一变就
按节点 Key 调 `Domain.Reconcile`（`_example/bald` 的 greet 域即此形态）。
节点从新计划里消失（删段）属于拓扑变化：协调器没有拆除动作，引擎记 `restart-required`
审计与告警，旧资源存活到进程退出——不假装已收敛。

**`server.http.middleware` / `server.grpc.middleware` 在热更里也改不动**：链在装配期
已按预装载快照造好（契约钩子只求值一次），热更改**钩子读过的那一面**会被**拒绝**（`BALD-E206`，
`bald doctor` 的 drift 里有一条 `reload-rejected` 带原因），旧契约与旧链继续生效；
没有钩子的那一面照常生效（由面自己的遪后构造读终值）。
这与 §4.2 的 `BALD-E207` 是同一条规则的两个时点：冷启动终止进程，热更拒绝候选配置。

**其余能力段都不支持**（`database` / `cache` / `registry` / `broker` / `storage` / `ai` /
`workflow` / `tracer` / `metrics` / `script`）——这些段的 client 重建侵入性大，变更需重启生效。
设计上它们在阶段 B（`BeforeStart`）一次性装配，不参与热更新重合并。

## 7. 报错解读

配置系统的设计目标是**坏配置响亮失败**，不静默落到零值。

| 报错 | 含义 | 处置 |
|---|---|---|
| `config: unsupported format "toml"` | 文件格式不在 yaml/json 内 | 转 yaml 或 json |
| `appkit: bootstrap.app.name is required: the config namespace (env prefix NAME_* and multi-env file name) is derived from it; set app.name in the config file loaded via --config` | Serve 路径契约缺 `app.name`——env 前缀与多环境文件名都由它派生（§3.1） | 在 `--config` 装载的配置文件里设 `app.name` |
| `appkit: bootstrap config declares sections with no consumer:`（明细 `top-level sections with no consumer: <段名>`，或 `server.<x> is configured but has no implementation in this repo (remove the section, provide a Provider for "server.<x>", or whitelist it via api.WithUnimplementedSegments)`） | 段覆盖检查：契约声明了但装配无消费者——**段名拼错也落在这里**（拼错即无人覆盖） | 引入对应 Provider；或 `api.WithUnimplementedSegments("<段>")` 显式豁免；或删该段 |
| `config: unknown contract keys (typo? or declare in AllowBusinessSections): <keys>` | 开了 `StrictContract` 后出现契约未声明的键（§7.1） | 改键名；业务自持段加进 `StrictContract` 白名单 |
| `appkit: server.http.middleware changed after the middleware chain was built: ...`（`BALD-E207`） | 该面**声明了契约钩子**，钩子按预装载快照造好链之后，源层/热更又改写了这个段——链不会跟着变 | 把该段的值放进预装载可见的层（本地配置文件 / env），或把链的构造挪出契约钩子；热更里改同一段会被拒绝（`BALD-E206`）。没有钩子的那一面不在检查范围（它的 middleware 由面自己读终值） |
| `config: layer "nacos": Watch=true but Reader does not implement bconfig.ValueWatcher` | 层声明了 watch 但源不支持 | 去掉该层 `watch: true` |
| `bootstrap: no config source configured` | 契约 `config` 段一个源都没配，却走了 `Build` | 至少注册并配置一个源，或不用契约源层 |
| `bootstrap: provider <name>: layer Reader is nil` | provider 造了层但没给 Reader | provider 实现 bug |
| `appkit: Bind("x"): opt is nil` | `Bind` 传了 nil | 检查绑定对象 |
| `appkit: Bind("x"): opt registers its own flag prefix, prefix must be empty` | `PlainBinder` 配了非空 prefix | prefix 传 `""` |
| 校验失败（`bconf.Validate`） | 值违反契约级校验规则（地址格式、必填段等） | 按错误信息修正取值 |
| 键写错但**无报错**、值没生效 | 未开 `StrictContract` 的默认行为（`DiscardUnknown`，为业务自定义段放行） | 开 `api.StrictContract()`（§7.1）；或用 `bconf.Validate` + 契约 getter 核对键名拼写 |

「no consumer」一条值得展开：段覆盖检查（`internal/appkit/segment_coverage.go`）在启动期用
protobuf 反射枚举契约里**实际出现**的顶层段，减去本次装配真实被消费的段与白名单，
剩余即报错并列出段名——`script` 段曾是这条规则的第一个实例（全仓零消费者，
用户配置静默失效）。

### 7.1 未知键防护：`StrictContract` 让键名笔误响亮失败

proto 契约只约束**框架级**配置，业务自定义段允许自由键，所以配置装载默认**放行未知键**
（`DiscardUnknown`）——写错框架级键名时的表现是「值没生效」而非报错。这是最阴的一类故障：
照文档抄 `http.addr`，正确键是 `server.http.addr`，值静默回落默认值。

`api.StrictContract(businessSections ...string)` 把它翻转成 fail-fast（`Serve` 与
`NewApp` 双入口共用同一写入面）：装载完成后对**合并后的树**（文件 + env + flag 全部参与）
跑 `bconf.FindUnknownKeys`，契约未声明的键启动即报——只查文件会漏掉 env 的笔误，
所以校验点刻意放在合并之后。

- `businessSections` 是应用自持的配置路径白名单。顶层段（如业务自己的 `biz`/`mybiz`）
  命中后整棵子树放行；契约段内的业务子树使用点路径，例如
  `api.StrictContract("workflow.engine")` 放行 `workflow.engine.*`，而不会关闭
  `workflow` 其余字段的拼写检查。契约段名本身（如 `workflow`）不会关闭该段的
  校验。可多次调用追加。
- 对 legacy 环境变量也沿用该点路径：配置命名空间为 `bald` 时，
  `BALD_WORKFLOW_ENGINE_DEFAULT_BACKEND=postgres` 会落成
  `workflow.engine.default_backend`；应用需声明 `api.StrictContract("workflow.engine")`。
- **代码生成脚手架的产物默认开启**（appspec 未显式关闭即 emit `StrictContract()`）；
  **手写应用建议显式加一行** `api.StrictContract()`——「键写错静默失效」正是
  批 1 复盘的直接教训：校验的门造好了，没接线等于没有。
- 未开 StrictContract 时，段级拼错由段覆盖检查兜底（键级拼错仍静默）。

### 7.2 怎么判断读到的是旧快照（nacos 配置源）

nacos 配置源启用了**离线快照**（默认行为，刻意保留）：远端不可达时，SDK 会回落到本地
副本让应用继续启动。离线能力是故意保留的，但它带来一个需要你知道的代价——**「读到旧值」本身
可能不报错**。按层看：

| 情形 | 你会看到什么 | 怎么确认 |
|---|---|---|
| 内存 failover 命中（进程里已有兼底副本） | 配置正常，**不报错** | SDK 日志里有 `… is using failover content!` |
| 远端查询失败、读盘快照成功 | 配置正常，不报错；SDK 也不打日志 | 查服务端探活/服务端日志；应用侧拿不到信号（已知限制） |
| 远端失败且本地也没有快照 | `nacos: load "…" failed after 4 attempts: …` | 报错文案会带重试上界与候选真因（含限流） |

**排查顺序**：先看那句 `nacos: load … failed`（拿到真因），再看 SDK 日志里的
`is using failover content!` / `ConfigQueryRequest is limited`，最后对服务端做探活——
「应用启动成功但值没变」在 nacos 上**不等于**「远端配置没改」这一点首要记住。

**为什么不直接关掉快照**：SDK 唯一的开关 `DisableUseSnapShot` 会把「用旧值继续跑」变成
「断网起不来」，那是删能力而不是修缺陷。
若你需要「断网可用、且应用侧必须知道当前值是旧的」，那是新需求——本仓目前不提供这个信号，
需要时应当先立一份架构决策再动手，不要直接打开那个开关。

## 8. 快速排错清单

值没生效时，按优先级从高到低逐层确认（高优先级会遮蔽低优先级）：

1. 有没有传 flag？`--server.http.addr` 传了就压过一切（`Changed==true` 才参与）。
2. 环境变量前缀对不对？必须是 `<APP_NAME>_`（`bald-demo` → `BALD_DEMO_`）。
3. 本地文件路径对不对？`ConfigFile("configs/app.yaml")` 是**相对运行目录**的路径。
4. 多环境文件名对不对？设了 `Env=prod` 就找 `<Name>-prod.yaml`，**不会**回退到 `<Name>.yaml`。
   搜索目录只有 `.`、`./configs`、`$HOME/.config/<Name>` 三处（见 §3.2）。
5. 键名是不是契约字段路径？下划线会被当路径分隔符。
6. 配置文件格式是不是 yaml/json？
7. 契约源层注册序对不对？先注册的优先级高。
8. 该段是否支持热更新？只有 `config` 源层/本地文件、`logger`、`audit.backends` 支持；
   `database`/`cache`/`registry`/`broker` 等能力段改动需重启。

## 9. 契约字段速查

顶层 `BootstrapConfig` 的 15 个域（`bconf/proto/bootstrap/v1/bootstrap.proto`）：

| 字段 | 内容 |
|---|---|
| `app` | 应用元数据（`stop_timeout`、`health_poll_interval`、探针路径 `probe_live_path`/`probe_ready_path`） |
| `server` | 传输层（http / grpc / 及 31 个协议段，可多选） |
| `config` | 配置中心来源（9 个源可混合） |
| `registry` | 服务注册发现 |
| `logger` | 日志（`backends` 清单，每项 type + 参数段） |
| `tracer` / `metrics` | 链路追踪 / 指标 |
| `broker` | 消息代理（kafka / rabbitmq） |
| `storage` | 对象存储（s3；其它实现以自定义 endpoint 的 S3 兼容面接入） |
| `ai` | AI 客户端（openai / langchaingo / eino） |
| `workflow` | 工作流引擎 |
| `cache` | 缓存（local / redis） |
| `script` | 脚本引擎 |
| `database` | 数据库（gorm） |
| `audit` | 审计后端（log / store / stream） |

各段的具体启用方式见对应指南：[Bald 日志设计](../../devel/zh-CN/Bald%20%E6%97%A5%E5%BF%97%E8%AE%BE%E8%AE%A1.md)、[Bald 缓存设计](../../devel/zh-CN/Bald%20%E7%BC%93%E5%AD%98%E8%AE%BE%E8%AE%A1.md)、
[Bald 指标设计](../../devel/zh-CN/Bald%20%E6%8C%87%E6%A0%87%E8%AE%BE%E8%AE%A1.md)、[Bald 审计设计](../../devel/zh-CN/Bald%20%E5%AE%A1%E8%AE%A1%E8%AE%BE%E8%AE%A1.md)、[Bald 健康检查设计](../../devel/zh-CN/Bald%20%E5%81%A5%E5%BA%B7%E6%A3%80%E6%9F%A5%E8%AE%BE%E8%AE%A1.md)。
