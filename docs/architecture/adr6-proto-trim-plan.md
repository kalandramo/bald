# ADR-6 大版本 proto 裁剪：执行清单

> **这份文件回答什么**：`server.proto` 里哪些面是「声明有、实现无」，下一个大版本要删哪些、
> 按什么顺序删、删完要改哪里。它是**待执行清单**，不是历史记录——执行完就把对应行移进
> 「已完成」，并在这份文件里写下执行提交号。
>
> **由判据对账**：`internal/docscheck` 的 `TestADR6TrimPlanMatchesProto` 把下面三张表与
> `bootstrapv1.Server` 的真实字段（名字 + 字段号）逐项比对——**三表必须恰好覆盖全部字段**，
> 多一个、少一个、字段号变了都算红。另有 `TestADR6KeptFacesMatchCLIWhitelist` 把「已实现面」
> 与 CLI 的 `implementedServerFaces` 白名单双向钉住。所以这三张表不是「大致长这样」，
> 而是**裁剪作业的唯一清单**。

## 现状：**已裁剪**（11 个面 = 10 已实现 + 1 特判）

> **执行记录（2026-12-09，`7cf5de03` 裁剪、`ab00c2e5` 发布，随 `v0.69.0`）**：21 个待裁面已删除，字段号与名字一并
> `reserved`（不复用，bconf-r02）。`server.proto` 现在只剩下面两张表的 11 个面；
> 旧配置里这些段现在是**未知键**（启动报错），删掉对应配置段即可。
> 变更细节见 CHANGELOG 的 `v0.69.0` 迁移小节。

```adr6-trim-faces
```

```adr6-kept-faces
http|1
grpc|3
sse|5
websocket|6
cron|13
mcp|15
asynq|19
kafka|21
rabbitmq|22
gateway|32
```

```adr6-special-faces
unified_middleware|33
```

字段号 `30` 已 `reserved`（曾用于 rocketmq，已退役）。裁剪时遵守 **bconf-r02：字段号与字段名
一并 `reserved`，永不复用**。

## 为什么等到了大版本才做

删 proto 字段的代价是双重的、且都不可逆：生成 symbol（`Server_X` / `GetX()`）消失是**编译期**
breaking，配置键变未知是**运行期** breaking。仓内没有 `deprecated` 选项、没有 alias 兼容层，
唯一退役手段就是 `reserved`。

所以它等到了 v0.69.0——本仓 0.x 语义下 breaking 由 **minor** 承载（`cli/internal/release/apidiff.go`：
「breaking 由 minor 承载，1.x+ 才是 major」）。决策过程见
`docs/历史/迁移/architecture-debt-remediation.md` 的「ADR-6 大版本裁剪规格」。

## 执行清单（按序，不可调换）

1. **删字段 + reserved**：`server.proto` 删上表 21 个字段与对应嵌套 message，字段号与名字
   一并 `reserved`（bconf-r02：不复用）。
2. **重出生成产物**：按 `bconf/buf.version` + `protoc-gen-go.goversion` 重出 `bconf/gen/go/**`，
   跑 `TestGeneratedMatchesProto` 验字节一致。
3. **bconf 抬版**：非 patch（breaking），CLI 的 require 在**下一轮**归位——避免 tag 尚未落地
   时 CI 红（与 v0.68.0 那次 cli 自锁延期的处置同型）。
4. **CLI 白名单复核**：`implementedServerFaces` 裁剪后应仍为 10 项（本表「已实现」那 10 个），
   `TestADR6KeptFacesMatchCLIWhitelist` 会自动守住这条。
5. **Gate2 判据适配**：`TestGate2RejectsUnimplementedFaces` 已改为**不依赖具体待裁字段**
   （走 `checkFacesImplemented` 的列表分支 + 描述符动态挑面），裁剪后不需要改它；端到端那条
   腿在「一个待裁面都不剩」时会显式记录「裁剪已完成」并继续通过，不会静默跳过。
6. **文档同步**：本文件（执行完把 21 行移走）、`docs/architecture/current-architecture.md`
   的拓扑与段清单、`docs/参考/稳定…` 里涉及这些面的条目、Provider 接入 guide 中对
   tcp / http3 / graphql / webrtc / redis_server 的取用说明。
7. **发版说明写清 breaking**：旧配置里这些段会变**未知键**，删除对应配置段后才能启动。

## 仓内影响

`_example/bald/appspec.json` 只声明 http / grpc / mcp / cron / asynq，**未使用任何待裁面**——
仓内零迁移成本。仓外消费者无法在仓内验证，这正是它必须等大版本、且发版说明要写清的原因。

## 回滚

裁剪本身不可回滚（`reserved` 不可复用是纪律）。若大版本发布后发现某个面仍有真实需求：
**新增字段用新号**、重建对应实现，而不是复活旧号——旧号复活会让「旧配置被静默接受」这类
事故重新具备条件。