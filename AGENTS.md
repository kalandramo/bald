# AGENTS.md

本仓库是 **bald**：Go 服务声明式装配框架（多 module 库 + 官方 CLI）。给在本仓工作的 AI/人的最小作业指引。
规范全文走 `bald convention`（本仓自己的蒸馏卡就住在 `cli/internal/convention/cards/`）：

```bash
bald convention overview        # 先看有哪些规范卡（26 张 / 216 条规则，覆盖装配/契约/门禁/运维）
bald convention get <卡id>      # 卡全文；项目自定义卡放 .bald/conventions/ 自动并入
```

## 仓库事实（动手前必读）

- **4 module 仓**（根 + `bconf`/`cli`/`cobramcp`，2026-11 扁平化后）：库面全部住根模块
  （`go get github.com/kalandramo/bald@vX.Y.Z` 单一依赖面），`go test ./...` 仍须在每个 `go.mod` 目录内跑。
- **CLI 是零 replace 独立 module**（`cli/`）：`go install github.com/kalandramo/bald/cli/cmd/bald@latest` 可装；
  同仓库只能以已发布 tag 依赖（如 `bconf v0.36.1`），**禁止给 cli 加 replace**（那是它存在的意义）。
- **生成树是声明的函数**：`_example/bald` 的 owned 产物（`appspec.manifest.json` 清单内 DO NOT EDIT 文件）
  禁止手改，改 `appspec.json` 后 `bald gen app --adopt` 重新生成，`--check` 必须零差异。
- **加业务域的入口是 `bald gen resource --domain <d> --kind <k>`**（契约 + 实体 + 域声明 + 重派生一条命令）；
  它默认不写 `appspec.json`，`--apply-decl` 才回写并自动重派生。多角色树要用 `--role` 说明新域归谁服务
  （Gate1 要求 `meta.roles[].domains` 并集 == `domains[]` 全集）。

## 硬门禁（提交前全过）

| 闸门 | 命令 | 什么时候 |
|---|---|---|
| lint | 按 `scripts/list-modules.sh` 列出的每个 module 执行 `golangci-lint run ./...`（配置在根 `.golangci.yml`） | 每次提交 |
| race | `sh scripts/race.sh`（模块清单由 `scripts/list-modules.sh` 派生） | 每次提交 |
| 漏洞 | 按 `scripts/list-modules.sh` 列出的每个 module 执行 `govulncheck ./...`（只拦代码可达） | 每次提交 |
| 文档 | `go test ./internal/docscheck/` | 改了 docs/ 或架构制品 |
| API 快照 | `sh scripts/api-diff.sh`（app / assembly / transport 的导出签名逐行比对；有意改动用 `sh scripts/api-diff.sh --write` 重生成并进评审） | 改了门面或 transport 契约 |
| workflow | `actionlint .github/workflows/ci.yml`（workflow 文件自身由独立 workflow-lint 作业校验） | 改了 `.github/workflows/*.yml` |
| 生成物 | `(cd _example/bald && go vet ./...)` / `bash scripts/acceptance-gate.sh all` | 改了生成器或 AppSpec |
| 生成树自证 | `bald check`（= `gen verify`，只读：app 树 + 域产物是否与声明一致） | 改完 appspec.json 后、提交前 |
| 存量消费者 | `sh scripts/consumer-verify.sh [版本]`（bald-admin 作靶子：升版本 → build + vet；缺省目标=最新 root tag） | 改了公开面（api/门面/生成物）后、发版后 |
| 消费者运行期 | `sh scripts/consumer-runtime-verify.sh`（真起 bald-admin：探针/认证/并发零 5xx/热更可逆/热更被拒可见/停机干净） | 改了协调、热更、停机或认证链路后；发版前 |
| 规范卡 | `cd cli && go run ./cmd/bald convention check --fail-on-findings` | 改了 `cli/internal/convention/` |

被判红时查哪里：`go test` 打出 `--- FAIL: TestXxx`，去 [判据索引](docs/devel/zh-CN/判据索引.md)
查这条盯住什么（该表由判据源码的紧邻注释派生；更新时运行 `python3 scripts/judgments.py --write`）。

## 设计判据（J1–J9）

取舍问题的裁决依据在 [docs/devel/zh-CN/设计判据.md](docs/devel/zh-CN/设计判据.md)：
零调用不是删除依据（J1）、重复税抽单一闸门（J2）、出站客户端默认超时（J3）、身份不完整 fail-closed（J4）、
显式声明不推断（J5）、协议只承诺协议形状（J6）、未实现配置段 fail-fast（J7）、契约不超承诺（J8）、
配置取值只有契约一条通道（J9）。做「保留/删除/收敛」类决定前先对照。

## 写代码纪律

- **复用优先**：落笔前查 [docs/devel/zh-CN/框架契约总览.md](docs/devel/zh-CN/框架契约总览.md)（能力地图），
  已有能力一律复用；同一不变量出现第二份实现 = 重复税，回 appkit/docscheck 收闸门。
- **贡献/修改蒸馏卡**：卡放 `cli/internal/convention/cards/*.md`，规则行带 `<卡id>-rNN` ID 与
  `[强制]/[建议]/[参考]` 前缀；`sources:` 指向真实母文档；`checks:` 只能声明注册表内 checker
  （docscheck 闸门全部校验）。好规则三问：在什么场景下、做什么、做到什么程度。
- **提交**：Conventional Commits，中文 subject；发布走 `bald release`，不手工打 tag。
