# CLI 命令面

> **唯一清单**：下面的 `cli-commands` 围栏由 `cli/cmd/bald` 的 `TestCommandSurfaceMatchesDoc` 与真实命令树逐条对账——加、删、改名任一命令而不更新本文件，`go test ./cmd/bald/` 立即判红。
> `bald --help` 是同一棵树的运行时视图，内容与下表同源，不是第二份事实。
> MCP 工具面是这份清单的**子集**，边界由 `TestMCPSurface_*` 单独钉住（见 `cli/cmd/bald/main_test.go`）。

## 命令树

```cli-commands
add
add domain
check
compose
compose config
compose down
compose list
compose status
compose stop
compose up
convention
convention check
convention get
convention list
convention overview
doctor
gen
gen app
gen domain
gen proto
gen resource
gen schema
gen store
gen verify
ide
ide init
mcp
mcp cursor
mcp cursor disable
mcp cursor enable
mcp cursor list
mcp rest
mcp start
mcp stream
mcp tools
mcp vscode
mcp vscode disable
mcp vscode enable
mcp vscode list
new
plan
prd
prd translate
release
release changelog
release plan
release sync
release tag
```

## 分组

| 组 | 写还是读 | 做什么 |
|---|---|---|
| `new` | **写**（落 appspec.json + 整棵生成树） | 在空目录里一步起一个服务：`bald new <module>` = 预置声明 + 生成树（与 `gen app --preset` 同一流水线）；加速入口，不替换两步路径 |
| `check` | 读（零写入） | = `gen verify`：只读校验生成树与声明一致（app 树 + 域产物），提交前自证用 |
| `plan` / `doctor` | **写**（编译并运行树的二进制） | 转发到树自己的 `--plan` / `doctor`：计划与诊断要读 Go 声明值，静态分析给不出 |
| `add` | **写** | 向既有生成树追加声明：`add domain <name>` = 声明追加 + proto 骨架 + gen domain --adopt 重派生（与 gen 同一流水线；仅覆盖最常见形态，复杂声明手改 spec 后走 gen domain） |
| `gen` | **写**（`verify`/`schema` 只读） | 从 `appspec.json` 生成可编译骨架：`app` 整树、`domain` 域、`proto` 契约、`store` 存储、`resource` 单条 CRUD 资源；`verify` 与 `schema` 是自检出口 |
| `convention` | 读 | 工程规范蒸馏卡：`overview` 索引、`get <id>` 取卡、`check` 跑确定性检查器（CI 用 `--fail-on-findings` 拦截） |
| `compose` | **写**（起停本机容器） | 本地集成依赖（etcd / redis / nacos）的 compose 定义与生命周期 |
| `ide` | **写**（`init` 落文件） | 为 AI 会话生成引导物，说明规范去哪里查 |
| `prd` | **写**（`translate` 落文件） | PRD 工作流：需求描述 → 用户故事清单的翻译启动器 |
| `release` | **写**（打 tag、改 CHANGELOG） | 面向框架维护者：从 git 提交历史推导待发布模块与版本 |
| `mcp` | 混合 | MCP server 的启动、工具列举与编辑器（cursor / vscode）接入管理 |

## 只读面的边界

`gen verify` 是**构造上只读**的（两条腿都是 `--check`），因此允许进 MCP 工具面；`gen app` 的 `--check` 只是可选布尔，客户端不传时执行的是写树路径，所以 `gen app` 整体不进工具面——排除个别 flag 钉不住只读承诺。写命令一条都不进。

判据在 `TestMCPSurface_OnlyReadOnlyCommands` 与 `TestMCPSurface_GenVerifyIsReadOnlyByConstruction`：新增写命令时那条断言逼你先表态。

## 与文档的关系

README 与 `docs/guide/` 里出现的命令名以本清单为准。若某页教了清单外的命令，`TestCommandSurfaceMatchesDoc` 会先在本文件红，而不是等读者敲出「unknown command」。