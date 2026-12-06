# 生成物树

> `bald gen app` 落下来的每个文件是干什么的，以及**重新生成时会发生什么**。
> 主路径见[快速入门](README.md)。

## 1. 树长什么样

```text
demo-svc/
├─ appspec.json                                    # 用户物：声明真相源，生成器永不读写
├─ cmd/demo-svc/main.go                            # 生成物：≤25 行，装配知识为零
├─ cmd/demo-svc/app/command.go                     # 生成物：cobra 根 + 唯一 MustRun 调用
├─ cmd/demo-svc/app/custom.go                      # 生成一次：CLI 自定义接线（customSubcommands）
├─ internal/bootstrap/assemble.gen.go              # 生成物：Options() 是装配的全部
├─ internal/bootstrap/domains.gen.go               # 生成物：业务域清单（暂空，占位）
├─ internal/bootstrap/custom.go                    # 生成一次：装配自定义接线（customOptions / newGRPCChain / variantOpts）
├─ internal/bootstrap/seed/seed.go                 # 生成一次：演示种子数据
├─ internal/bootstrap/seed/policies.go             # 生成一次：默认授权策略行
├─ internal/apiserver/apiserver.go                 # 生成一次：HTTP 装配钩子（加业务路由处）
├─ internal/apiserver/layering_invariant_test.go   # 生成物：biz 层不 import 装配层的守卫测试
├─ api/buf.yaml / api/buf.gen.yaml                 # 生成物：buf 模块与生成配置
├─ configs/demo-svc.yaml                           # 生成物：契约配置（由 AppSpec 派生）
└─ taskfile.yml                                    # 生成物：task run / verify / proto
```

## 2. 三态归属

这一节决定「改动会不会被生成器冲掉」，值得先读完再动手。

| 态 | 标记 | 重新生成时 |
|---|---|---|
| **生成物** | 文件头 `DO NOT EDIT` | 内容以生成器为准，重写；已存在时需 `--adopt` 放行 |
| **生成一次** | seeded | 只在文件不存在时落盘；重生成输出 `kept:` 跳过（`--adopt` 也不覆盖），此后归你 |
| **用户物** | — | `appspec.json` 与你的业务代码，生成器永不读写 |

所以「改行为」的正规路径是：改 `appspec.json` → 重新生成 → `--check` 确认零差异。直接改
生成物会在下一次生成时被覆盖，改 `--check` 则会当场报差异。

`--check` 的 JSON 形态（`--json`）逐条给出 `{code, kind, path}`，`kind` 是
`missing` / `out-of-date` / `stale` 三值。

## 3. 入口链只有三跳

```text
main.go（≤25 行）→ app.Execute()（cobra 根）→ app.MustRun(ctx, bootstrap.Options()...)
```

装配知识全部在 `internal/bootstrap/assemble.gen.go` 的 `Options()`：

- `app.Standard()`：server / audit / logger 三类框架自有后端的段驱动 Provider；
- `app.ConfigFile` / `app.WatchConfigFile` / `app.StrictContract()`；
- 传输面能力声明：HTTP 是 `WithHTTPContract(apiserver.NewRouter)`；gRPC 面由 `app.WithGRPC`
  注册服务，链钩子 `WithGRPCOptionsContract(newGRPCChain)` 在 seeded 的 `customOptions` 里登记；
- 探针装配。

地址、日志、TLS 等可配置项不写死在代码里——由 `configs/<app>.yaml` 按契约键驱动。

`server.http.middleware` / `server.grpc.middleware` 两段也真的会被读：钩子在契约装载后求值，
段经 `bundle.FromMiddleware` / `bundle.FromGRPCMiddleware` 进链。改 YAML 里的 `rate_limit`
当场能测出来；写一段 `circuit_breaker` 则多一层下游持续 5xx 时的拒绝（见
[熔断与中间件](../熔断与中间件.md)）。

## 4. 加业务域会多出什么

`bald gen domain` 会落域包（声明值骨架）、逐域 handler、以及 `domains.gen.go` 的清单扇出；
装配侧不需要手改——域清单本身就是生成物。完整流程见
[用 bald CLI 起步新服务](../用%20bald%20CLI%20起步新服务.md)。