# bald

[![release](https://img.shields.io/github/v/tag/kalandramo/bald?sort=semver&label=latest%20tag)](https://github.com/kalandramo/bald/releases)
[![license](https://img.shields.io/github/license/kalandramo/bald)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/kalandramo/bald.svg)](https://pkg.go.dev/github.com/kalandramo/bald)

**Bald 是一个面向 Go 服务的声明式装配与生命周期框架。** 你用一份 `appspec.json` 声明服务需要哪些 HTTP / gRPC 面、配置源与基础设施能力，Bald 生成可维护的应用骨架，并在启动前把配置、依赖和装配拓扑检查一遍——配置键拼错、声明的段没人消费、拓扑成环，都在进程跑起来之前报出来。

## 为什么用 Bald

三条贯穿全仓的设计，也是它与普通 Web 框架的分界：

- **计划先于构建**：Provider 先把声明算成可打印、可比较的装配计划（Plan），再构建运行时资源（Build）；副作用只发生在构建、启动、协调与清理。
- **生成物三态**：owned 由生成器确定性重写、seeded 首次生成后归你、user 生成器不碰；`bald gen … --check` 必须零差异。
- **配置 fail-closed**：未知键、无人消费的顶层段、未显式放行的业务段，启动即失败，不静默退化成零值。

## 适合 / 不适合

**适合**：要把 HTTP / gRPC / SSE / WebSocket、配置、服务发现、消息、缓存、存储统一装配起来的 Go 服务，尤其是装配拓扑需要被 review、多人协作的服务。

**不适合**：只想要一个最小 HTTP 路由库的项目——直接用 `net/http` 或 Gin 更轻；只想要依赖注入容器的项目，Bald 的装配面比它宽得多。

与常见框架的分工：Gin 是 HTTP 路由与中间件库（Bald 的 web 流水线默认就绑 Gin），Bald 管它之下的装配与生命周期；Kratos 以 proto 为中心组织微服务，Bald 的重心是「声明 → 计划 → 构建」这条链和生成物归属，协议只是能力包之一。

## 5 分钟跑起一个服务

这一节不是示意：`scripts/consumer-smoke.sh` 在**空目录**里逐字跑它（CI 的 `consumer` 作业），断言 `go mod tidy` 通过、`go build` 通过、`/healthz` 返回 200、`SIGTERM` 后退出码 0。命令一旦对不上，`docscheck` 判红。

> 想一步到位：`bald new example.com/demo-svc` 在空目录里直接落预置声明并生成整棵树（`--preset` 缺省 webserver，全部可选值见 `bald new --help`——那是唯一清单，列七个：webserver / worker / fullstack / mqserver / jobserver / mcpserver / clitool），打印的下一步就是下面这条命令链。两步手工路径仍是判据路径，`bald new` 只是它的加速入口。

**1. 装 CLI**（它住在独立 module，零 `replace`，所以 `go install` 装得上）：

```bash
go install github.com/kalandramo/bald/cli/cmd/bald@latest
```

把 `@latest` 换成具体 tag 就钉住生成器行为。

**2. 在你的服务目录里写一份最小声明** `appspec.json`（只需 `meta` + `bootstrap.server`）：

```json
{
  "meta": {
    "name": "demo-svc",
    "module": "github.com/you/demo-svc",
    "desc": "我的第一个 bald 服务"
  },
  "bootstrap": {
    "server": {
      "http": { "addr": ":8080" },
      "grpc": { "addr": ":9090" }
    }
  }
}
```

**3. 生成、构建、跑起来**：

```bash
go mod init github.com/you/demo-svc
bald gen app --spec appspec.json
go mod tidy
go build -o demo-svc ./cmd/demo-svc
./demo-svc
```

生成器会在 `go.mod` 里钉住当前兼容的 Bald 根模块版本，避免 Go 代理解析到旧布局；一般不需要手动修改这条 require。遇到 `ambiguous import` 见[排错](docs/guide/zh-CN/排错.md#go-mod-tidy-报-ambiguous-import-怎么办)。

**4. 验两件事**：

```bash
curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/healthz   # 200

bald gen app --check      # 零写入：生成物与声明不一致就报差异，退出码非 0
```

## 从零到自证：四条命令串成一条链

上面一节是「起一个空服务」。这一节把日常动作的四条命令串成一条链：**new**（起服务）→ **add domain**（加业务域）→ **check**（提交前自证）→ **plan / doctor**（排查装配）。

```bash
bald new example.com/demo-svc                    # 1. 空目录一步起服务
bald add domain greet                            # 2. 既有树加一个业务域
bald check                                       # 3. 提交前自证：生成树与声明一致
bald plan                                        # 4a. 打印装配计划（每个节点的优先级/依赖）
bald doctor                                      # 4b. 打印诊断（装配摘要 + 缓存基线）
```

各自的口径：

- **`new`**：在空目录落预置声明并生成整棵树，等价于 `gen app --preset`。目录必须为空——它是新服务的起点，不是往既有仓库塞生成物。
- **`add domain`**：给既有树加一个业务域，一条命令做五件事（声明追加 → proto 骨架 → 重派生域产物 → 刷 app 清单 → 双 check 收尾）。连字符域名也支持：`add domain my-thing` 会把它驼峰化成 `MyThing` 作 Go 标识符、下划线化成 `my_thing` 作包路径。
- **`check`**：`gen verify` 的顶层别名，零写入。只读校验生成树与声明一致，有差异即非零退出。提交前跑它。
- **`plan` / `doctor`**：转发到生成树自己的二进制。`plan` 打出完整节点表（优先级、依赖、segment），`doctor` 打出装配摘要和缓存基线。多角色树要 `--cmd` 指名。

## 最小代码长什么样

生成树里，一个 `main` 只有这么多：

```go
package main

import (
    "context"

    "github.com/kalandramo/bald/app"
)

func main() {
    app.MustRun(context.Background(),
        app.Standard(),                                  // 框架自有后端：HTTP/gRPC/审计/日志
        app.ConfigFile("configs/demo-svc.yaml"),         // 契约文件（由 appspec.json 派生）
        app.WithHTTP(router),                            // 声明本进程的 HTTP 面
    )
}
```

装配声明住在生成的 `internal/bootstrap/assemble.gen.go`，业务代码只写业务。写自己的 Provider
用 `github.com/kalandramo/bald/assembly`——适配器作者不需要认识装配引擎内部。

## 仓库结构

```
bald/
├── app/  assembly/        # 公开门面：业务应用作者 / 适配器作者
├── internal/appkit/            # 装配引擎（计划、构建、生命周期、停机）
├── transport/ broker/ cache/ registry/ metrics/ log/ …   # 契约 + 多实现
├── bconf/  cli/  cobramcp/   # 独立 module：契约 proto / 官方 CLI / MCP 桥
├── docs/                  # 概念 / 参考 / 指南 / 架构 / 历史
└── _example/bald/         # 可跑的最小示例
```

四个 module，`go test ./...` 在每个 `go.mod` 目录内跑；门禁矩阵、集成后端与 CI 作业见
[测试与 CI](docs/architecture/testing-and-ci.md)。

## 文档入口

| 你想 | 读 |
|---|---|
| 先懂 5 个核心词 | [装配模型](docs/概念/装配模型.md) |
| 懂启动 / 热更 / 停机的顺序 | [生命周期](docs/概念/生命周期.md) |
| 从头跑通并加第一个端点 | [快速入门](docs/guide/zh-CN/quickstart/README.md) |
| 接一面能力（写 Provider） | [Provider 接入](docs/guide/zh-CN/Provider%20接入%20-%20contract.AppProvider%20与段%20Provider.md) |
| 用服务发现 / 配熔断 | [服务发现](docs/guide/zh-CN/服务发现.md)、[熔断与中间件](docs/guide/zh-CN/熔断与中间件.md) |
| 启动报错怎么处置 | [排错](docs/guide/zh-CN/排错.md)、[错误码](docs/参考/错误码.md) |
| 看当前架构与分层 | [当前架构](docs/architecture/current-architecture.md) |
| 查 CLI 命令、依赖、门面 | [参考](docs/参考/README.md) |
| 参与贡献 | [CONTRIBUTING](CONTRIBUTING.md) |

启动报错里印出的 `see: docs/...` 就是权威出口；其余先查 `bald convention get <卡id>`。

## 示例

| 目录 | 定位 |
|---|---|
| [`_example/bald`](_example/bald) | 最小能力示例：HTTP/gRPC 双协议、配置四源、内存↔GORM 切换、web 流水线（绑定/校验/响应） |
| [kalandramo/bald-admin](https://github.com/kalandramo/bald-admin) | 官方参考范例（独立 monorepo）：真实业务端到端验证段驱动装配与域化 |

## License

Apache-2.0，见 [LICENSE](LICENSE)。安全问题请按 [SECURITY](SECURITY.md) 私下报告。