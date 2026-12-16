## 快速入门

用一条生成命令跑起一个 HTTP 服务：声明一份 AppSpec →
`bald gen app` 生成装配骨架 → 起服务 → 验证探针与业务端点。

本页只保留主路径。想深入某一处，看同目录的这几篇：

| 你想 | 读 |
|---|---|
| 生成出来的每个文件是干什么的、重新生成时谁会被改写 | [生成物树](generated-tree.md) |
| 配置键怎么校验、热更到什么粒度 | [配置契约](config-contract.md) |
| CLI 的 version / 插件 / `--log.*` 覆盖链 | [CLI 运行时](cli-runtime.md) |
| 注册中心与服务发现 | [服务发现](../服务发现.md) |

字段的完整参考、加域、加 proto、授权接线见[用 bald CLI 起步新服务](../用%20bald%20CLI%20起步新服务.md)。

### 1. 环境要求

- Go 1.27.5+（bald `go.mod` 声明 `go 1.27.5`）
- 一个空的服务目录。生成器会根据声明补齐 `go.mod`，无需先执行 `go mod init`。
- 官方 CLI（一次性安装；业务代码只依赖 bald 库）。CLI 住在独立 module
  `github.com/kalandramo/bald/cli`，其 `go.mod` 零 `replace`，所以按 tag 装真能跑：

```bash
go install github.com/kalandramo/bald/cli/cmd/bald@latest
```

要锁定生成器行为就把 `@latest` 换成具体 tag。只有要改生成器本身、或你的代理还没索引到
新 tag 时才走源码检出：`git clone https://github.com/kalandramo/bald.git && cd bald/cli && go install ./cmd/bald`。

装不上或版本对不上，见[排错](../排错.md)。

### 2. 声明 + 一条命令生成

bald 的起步方式是「先声明、再生成」：AppSpec（JSON）声明应用开通哪些传输面，CLI 据此生成
整套可编译的装配骨架。把下面内容存为 `appspec.json`，只需决定应用名、模块路径和 HTTP 监听地址：

```json
{
  "meta": {
    "name": "demo-svc",
    "module": "github.com/you/demo-svc"
  },
  "bootstrap": {
    "server": {
      "http": { "addr": ":8080" }
    }
  }
}
```

在服务目录生成：

```bash
bald gen app --spec appspec.json
```

本例只声明 HTTP，不需要先接入 gRPC、业务域或注册中心。生成物长什么样、重新生成会覆盖哪些文件，见[生成物树](generated-tree.md)。

### 3. 拉依赖、起服务

```bash
go mod tidy     # 拉取 Bald 根模块与契约模块
go run ./cmd/demo-svc
```

> 升级 bald 时按「多发布单元升级守则」核对 require 组合，见《[用 bald CLI 起步新服务](../用%20bald%20CLI%20起步新服务.md)》§2.1。

启动日志由引擎打印（`appkit starting` → `appkit started`）。验证探针（框架默认挂
`/healthz` 与 `/readyz`，数据源是生成物里的 `healthChecker`）：

```bash
curl -i http://127.0.0.1:8080/healthz   # 200：存活
curl -i http://127.0.0.1:8080/readyz    # 200：就绪（依赖未就绪 503，K8s 摘流量）
```

### 4. 加第一个业务端点

打开 `internal/apiserver/apiserver.go`，在 `NewRouter` 的 `return router, closeChain, nil` 之前加一条路由。这个文件只生成一次，之后由你维护：

```go
router.GET("/v1/hello", func(c *gin.Context) {
    _, _ = c.Writer.Write([]byte("hello from bald\n"))
})
```

重启后验证：

```bash
curl -i http://127.0.0.1:8080/v1/hello
```

更完整的写法（路由分组、中间件链、结构化绑定与校验、错误到 HTTP 状态码的映射）直接照抄
示例 [`_example/bald/internal/apiserver/apiserver.go`](https://github.com/kalandramo/bald/blob/main/_example/bald/internal/apiserver/apiserver.go)
的 `exampleRoutes`。

生成的 `bundle.Public()` 表示本例有意公开、没有认证层。接入认证时改为 `bundle.Authn(...)`，见[认证与授权抽象设计](../../../devel/zh-CN/认证与授权抽象设计.md)。中间件配置由 `NewRouter` 的入参消费；没有配置时使用链的默认行为，首次加路由无需改动装配代码。

### 5. 加一个配置项

配置键即契约字段路径。改地址、加自定义键、看未知键怎么被拦下来：见[配置契约](config-contract.md)。

### 6. 可选：服务注册中心

默认无注册中心。内存实现、生产后端与 `discovery:///` 的用法：见[服务发现](../服务发现.md)。

### 7. 按需增加 gRPC

需要双协议时，在 `appspec.json` 的 `bootstrap.server` 中增加 `grpc`，例如 `{ "addr": ":9090" }`，再执行 `bald gen app --spec appspec.json --adopt`。现有手写路由会保留。服务接口与业务域的接法见[用 bald CLI 起步新服务](../用%20bald%20CLI%20起步新服务.md)。

### 下一步

- [用 bald CLI 起步新服务](../用%20bald%20CLI%20起步新服务.md)：AppSpec 逐字段参考、rerun 语义、gen domain / gen proto、授权接线、故障排查表。
- [装配模型](../../../概念/装配模型.md)：五个核心词（AppSpec / Domain / Provider / Plan / Segment）。
- [产品介绍](../introduction/README.md)：设计理念。
- [Bald 配置系统](../Bald%20配置系统.md)：四源优先级链、env 命名规则、热更新粒度。
- [Provider 接入 - contract.AppProvider 与段 Provider](../Provider%20接入%20-%20contract.AppProvider%20与段%20Provider.md)：接数据库等第三方后端（范本 `contrib/store-gorm`）。
