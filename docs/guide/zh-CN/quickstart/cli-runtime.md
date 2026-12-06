# CLI 运行时

> 生成树里的 `main` 只有三行委托，剩下的机制都在 `pkg/appkit/appcli`。本页讲那些**你会
> 直接碰到**的行为：版本、插件转发、`--log.*` 的覆盖链、以及 flag 出错时的表现。

## 1. 委托了什么

`cmd/<app>/app/command.go` 只声明「这个角色跑什么」，其余由框架承担：

| 机制 | 说明 |
|---|---|
| 根命令 | cobra 根与默认 `serve` 行为 |
| `--config` | 内化在 `appkit.Serve`，不需要业务手写 pflag 扫描 |
| flag 错误 UX | `FParseErrWhitelist` 白名单 + 统一的错误出口 |
| `--version` / `version` | 见 §2 |
| 插件转发 | 见 §3 |

业务子命令经 `appcli.WithSubcommands(...)` 挂进 `command.go`，与默认 serve 并存。

## 2. 版本注入

构建时注入：

```bash
go build -ldflags "-X github.com/kalandramo/bald/pkg/appkit/appcli.Version=v0.1.0" -o demo-svc ./cmd/demo-svc
./demo-svc --version    # v0.1.0
```

未注入时回退构建信息的模块版本。本地 `go run`（devel 构建）不挂 `--version`——宁可没有，
不打印假版本。

## 3. 插件转发

```bash
./demo-svc hello    # 若 hello 不是已知子命令，执行 PATH 里的 demo-svc-hello
```

约定与 kubectl 相同：前缀是二进制名。要改前缀用 `appcli.WithPluginPrefix`。这条机制让
「团队内部小工具」可以独立发布，不必并进主二进制。

## 4. `--log.*` 的覆盖链

`--log.level=error` 这类 flag 的顶层键名 `log` 与契约段 `logger` 不同名，所以框架把它们
摘出配置合并树，在契约校验之后写进 `logger` 段（冷启动与热更新同一路径）。

因此：

- `--log.level=error` 是**压过配置文件**的覆盖，不是「新增一个配置源」；
- `--log.rotate.enabled=false` **压不过**契约里已置真的值——proto3 标量无 presence，分不出
  「写了 false」和「没写」。

这条差异看起来琐碎，但它决定「为什么我传了 false 还是开着」。要真正关掉，改配置文件。

## 5. flag 出错时的表现

未登记的 flag 不会被静默忽略：`FParseErrWhitelist` 只放行框架登记过的键，其余在解析阶段
报错并以非零码退出。这与「配置键写错启动失败」是同一条口径——错的地方要响。

## 6. 相关

- 命令面全清单：[CLI 命令面](../../../参考/CLI%20命令面.md)（含 `gen` 各子命令与 `doctor`）
- 生成树入口链：[生成物树](generated-tree.md)
- 配置契约与 `StrictContract`：[配置契约](config-contract.md)