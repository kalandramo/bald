# 贡献指南

给要改这个仓库的人。目标只有一个：你的 PR 能一次过门禁、二次过 review。

## 先读这三份

- [AGENTS.md](AGENTS.md)：仓库事实与硬门禁清单（改动前必读，5 分钟）
- [设计判据 J1–J9](docs/devel/zh-CN/设计判据.md)：保留/删除/收敛类决定的裁决依据
- [框架契约总览](docs/devel/zh-CN/框架契约总览.md)：能力地图，落笔前先查有没有现成的

规范全文走仓库自己的蒸馏卡：`bald convention overview` 看索引，`bald convention get <卡id>` 取全文。

## 本地环境

| 需要 | 版本/说明 |
|---|---|
| Go | 1.27.5+（`go.mod` 声明 `go 1.27.5`） |
| Task | 3.52+（`task --list` 看全部目标） |
| golangci-lint | 在 `PATH` 里，配置是根 `.golangci.yml` |
| govulncheck | 在 `PATH` 里 |
| python3 | `task check-cites` 用（`docs/architecture/tools/check_cites.py`） |
| graphviz（可选） | 只有重渲染 `docs/architecture/render/*.svg` 才需要 |

Windows 提示：`go test` 若报 `build cache is required, but could not be located`，先在 shell 里设 `GOCACHE`（指到任意可写目录）。

## 最小验证

```bash
go test ./...        # 在根模块目录
task test            # 按 scripts/list-modules.sh 派生，逐模块跑
```

仓库有 4 个 module（根、`bconf`、`cli`、`cobramcp`），外加消费者示例 `_example/bald`。改了哪个，就在那个 `go.mod` 目录里再跑一遍 `go test ./...`。

## 改动面 → 必跑检查

| 你改了什么 | 必须跑 |
|---|---|
| 任意 Go 代码 | `task lint`（errcheck/govet/ineffassign/staticcheck/unused） |
| 有并发的代码 | `task race` |
| 任何提交 | `task vuln`（只拦代码可达漏洞） |
| `docs/` 或架构制品 | `go test ./internal/docscheck/` |
| `docs/architecture/` 的行号引用 | `task check-cites` |
| `.github/workflows/*.yml` | `task ci-workflow-lint` |
| 生成器或 AppSpec | `task example-bald-vet` / `task acceptance` |
| `appspec.json` 或生成物 | `bald gen verify`（只读自证） |
| `cli/internal/convention/` | `task convention` |
| `.arch.json` 或包边界 | `go test ./internal/archgate/` |

PR 描述里贴命令与真实输出，不要只写「已通过」。

## 改包之前：三条边界

1. **分层是门禁，不是文档**：`.arch.json` 划九层，`internal/archgate` 按包图判定。新包必须先落层再写代码，否则第一天就红。
2. **实现包不得反向依赖引擎**：`transport/`、`broker/`、`cache/` 等族根是 SPI，各实现的 `contract` 子包是装配接缝，`pkg/appkit` 是编排引擎。方向错了门禁会报，别用 `internal/` 绕——那不改生产归属。
3. **同一个不变量出现第二份实现 = 重复税**：回 `appkit` / `docscheck` 收一道闸门，而不是再写一份。判据 J2。

## 新增一个能力 Provider

1. 读 [Provider 接入](docs/guide/zh-CN/Provider%20接入%20-%20contract.AppProvider%20与段%20Provider.md)（操作面）与 [Bald 声明式装配设计](docs/devel/zh-CN/Bald%20声明式装配设计.md)（为什么这样切）。
2. 实现 `api.Provider`：`Segments()` 返回**精确契约段路径**，`Plan` 必须是纯函数（不写文件、不发网络、不改全局、不构造实例），`Build` 失败即 fail-fast，成功必须同时返回幂等 `Cleanup`。
3. 产物用契约包自己导出的 `api.Key[T]` 经 `api.Put` 显式登记，键必须落在本段族之下。
4. 标准能力放 `<family>/<impl>/contract` 并导出 `contract.AppProvider(...)`；不要在适配器根包另起一套注入方式。
5. 跑 `task lint`、`task example-bald-vet`，再跑 `go test ./internal/archgate/`。

## 生成物不要手改

- `_example/bald` 里被 `appspec.manifest.json` 标为 owned（DO NOT EDIT）的文件，**禁止手改**。
- 改了 `appspec.json` → `bald gen app --adopt` 重派生 → `bald gen app --check` 必须零差异。
- 新增业务域走 `bald gen resource --domain <d> --kind <k>`；它默认不写 `appspec.json`，加 `--apply-decl` 才回写并自动重派生。
- 多角色树要用 `--role` 说明新域归谁服务（Gate1 要求 `meta.roles[].domains` 并集等于 `domains[]` 全集）。

三种文件归属：owned 归生成器、seeded 首次生成后归你、user 生成器不碰。

## 提交与发布

- Conventional Commits，中文 subject，例如 `fix(transport/http): 探针在 shutdown 期不再返回 200`。
- 一次提交只做一件事；生成物重派生与生成器改动放同一个 PR。
- **发布走 `bald release`，不手工打 tag**（坏 tag 修不回来，风险评审 §3.4 / DX-14 有先例）。

## 改文档

- 改 `docs/` 或架构制品 → `go test ./internal/docscheck/`（链接、引用、口径一致性都在里面）。
- 改 `docs/architecture/` 的引用 → `task check-cites`；`--strict` 只对非历史账目判红。
- 新增规范卡：`cli/internal/convention/cards/*.md`，规则行带 `<卡id>-rNN` 与 `[强制]/[建议]/[参考]` 前缀，`sources:` 指向真实母文档，`checks:` 只能声明注册表内的 checker。
- 用户文档只描述当前行为：批次号、风险编号、迁移前后对照进 `docs/history/` 或 ADR，不进 README 和 `docs/guide/`。

## 许可

提交即表示你同意以仓库的 [Apache-2.0](LICENSE) 许可发布你的贡献（Apache-2.0 §5 的默认条款）。
