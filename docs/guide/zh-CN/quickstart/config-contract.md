# 配置契约

> 配置不是「一堆键值」，是**契约字段路径**。写错一个键，行为会静默退化成零值——所以
> bald 的默认是「写错就启动失败」。本页讲怎么用、怎么被拦。
> 完整口径（四源优先级、env 命名、多环境文件、热更新粒度）见
> [Bald 配置系统](../Bald%20配置系统.md)。

## 1. 键名就是契约路径

配置键与 proto 契约的字段路径一一对应：`server.http.addr` 就是
`bootstrap.server.http.addr`。嵌套层级不另造映射，配置文件的结构等于契约的结构。

生成物 `configs/<app>.yaml` 由 `appspec.json` 的 `bootstrap` 段派生——声明改了，配置
文件跟着改（它是生成物，会被重写）。

## 2. 改一个值

编辑 `configs/demo-svc.yaml`：

```yaml
server:
  http:
    addr: ":18080"
```

重启生效。也可以不动文件，用覆盖源：

- flag：`--server.http.addr=:18080`（优先级最高）；
- 环境变量：`DEMO_SVC_SERVER_HTTP_ADDR=:18080`（前缀由契约 `app.name` 派生，生成物已把
  `meta.name` 写进该键）。

优先级链是 flag > env > 本地文件 > 契约源层 > 远程桥。

## 3. 写错一个键

故意放一个契约里没有的键进去：

```yaml
server:
  http:
    addr: ":18080"
    greeting: "hi"   # server.http 下没有这个键
```

启动即失败，报错列出全部未知键：

```text
config: unknown contract keys (typo? or pass them to appkit.StrictContract as business sections): server.http.greeting
```

这是生成物默认 emit 的 `api.StrictContract()` 在起作用：未知键（含 env / flag 来源的笔误）
启动期 fail-fast，而不是静默落零值。

两种情况要区分：

| 情形 | 处置 |
|---|---|
| 键名笔误 | 改对 |
| 业务自持的顶层段（不属于契约） | `api.StrictContract("<业务段名>")` 整棵放行 |

手写应用建议显式加这个 Option：不开它时键级笔误会被静默丢弃，只剩段级检查兜底。

## 4. 热更新

`app.WatchConfigFile(true)` 已随生成物开启。热更回调形态是
`api.OnConfigChange(func(map[string]any))`，形参是重新合并后的配置快照。

热更的粒度按**节点**算，不按文件算：声明为可协调的节点会重算期望态并收敛，声明为静态的
节点只会在下次启动生效。宿主级的东西（注册中心配置等）不支持热更，改了要重启。

热更失败不会把进程弄死：失败的那一层保留旧值并记日志，其余照常。

## 5. 排错

| 症状 | 去哪 |
|---|---|
| 启动报未知键（`BALD-E201`） | 本页 §3、[错误码](../../../参考/错误码.md) |
| 启动报「段无消费者」（`BALD-E202`） | [排错](../排错.md#启动报段无消费者bald-e202) |
| 改了 YAML 没效果 | 先确认该键属于哪个节点、热更策略是什么（`bald doctor` 的计划视图会标出来） |
| `go mod tidy` 报 ambiguous import | [排错](../排错.md#go-mod-tidy-报-ambiguous-import-怎么办) |