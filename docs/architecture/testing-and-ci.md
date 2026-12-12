# 测试与 CI

> 这份文件回答「改动应该跑什么」。README 只给入口，判断标准都在这里。
> 判据同源：本页命令与 `.github/workflows/ci.yml` 的作业一一对应，本地绿与 CI 绿说的
> 是同一件事；两侧不同的地方单独标注。

## 1. 仓库形态：四个 module

根模块承载全部库面，另有两个独立 module 与一个工具 module：

| module | 内容 | 测试命令 |
|---|---|---|
| 根（`github.com/kalandramo/bald`） | 库面全部包 | 仓库根 `go test ./...` |
| `bconf` | 契约 proto 与生成代码 | `cd bconf && go test ./...` |
| `cli` | 官方 CLI（零 `replace`） | `cd cli && go test ./...` |
| `cobramcp` | Cobra → MCP 桥接 | `cd cobramcp && go test ./...` |
| `_example/bald` | 可跑示例（单独 module） | `cd _example/bald && go test ./...` |

`go test ./...` **不会跨 module**——它只覆盖当前目录所在的那个。想省事用
`task test`（按 `scripts/list-modules.sh` 派生的清单逐 module 跑，新增 module 不用改清单）。

`_example/bald` 的 proto 产物不入版本库，跟着做之前先 `task proto-example`（装 `buf`）。
CI 的 `example` 作业自己生成一遍，所以它永远验的是「生成 → 编译 → 运行」这条链。

## 2. 本地门禁

| 命令 | 判据 | 对应 CI 作业 |
|---|---|---|
| `task test` | 每 module `go test -short`（跳过集成） | `test` |
| `task lint` | 每 module `golangci-lint`（根 `.golangci.yml`） | `lint` |
| `task vuln` | 每 module `govulncheck`（只拦代码可达漏洞） | `vuln` |
| `task race` | 包前缀粒度筛选后的 `-race` 子集（见 §5） | `race` |
| `task acceptance` | 声明式装配验收（33 腿 / 232 判据） | `acceptance` |
| `task check-cites` | 架构制品里每个 `path:line` 引用可回读 | `cites` |
| `task api-diff` | 门面导出面签名快照（删符号/改签名即红） | `test`（内嵌判据） |
| `task ci-workflow-lint` | 作业文件 schema + run 脚本（actionlint + shellcheck pin） | `workflow-lint` |
| `task verify-published` | 移除同仓 `replace` 后按声明版本 build + test | `published` |
| `task example-bald-vet` | 示例 module build + vet | `example` |

提交前的最小集：`task test lint` + 与你改动面相关的那一条。改文档另跑
`go test ./internal/docscheck/`；改 `.github/` 另跑 `task ci-workflow-lint`。

## 3. 集成用例：`-short` 之外

主循环一律 `-short`，跳过需要真后端的用例。CI 的 `integration` 作业注入真服务后跑
非 `-short` 的那批：

| 作业 | 注入 | 覆盖的接缝 |
|---|---|---|
| `integration` | etcd、redis、nacos | 注册/发现、缓存、队列、配置源 |
| `example` | etcd、nacos | 示例 module 的装配与发现判据 |

后端清单以 `ci.yml` 的 `services` 块为准。MongoDB、Consul 与 Kubernetes 注册后端的
集成腿**已随对应能力包下线一并移除**（`contrib/store-mongo`、`registry/consul`、
`registry/kubernetes` 均已下线；能力包不在仓内，作业也不该继续起它们）。

两条防「静默失效」的约定：

- **先探活、后断言**：服务没起来是作业失败，不是二十几条 Skip；
- **判据必须出现 `--- PASS`**：`-run` 匹配到 0 个用例时返回 0，所以作业逐个套件核对
  日志里真的出现 `PASS <名字>`——用例被改名、被删、正则写错都拦得住。

本地要跑这批：`task infra-up`（docker compose，镜像/端口/env 与 CI 同源）→ 去掉
`-short` 跑对应用例 → `task infra-status` / `bald compose down`。

## 4. 发布形态与仓外消费者

三条最容易漏的腿，都在 CI 上：

- **`published`**：把仓库 `git archive` 到临时树、**移除全部同仓 `replace`**，再按各
  `go.mod` 声明的版本 build + test。它拦的是「代码只在 `replace` 形态下能编译」。
- **`consumer`**：空目录 → `go mod init` → `bald gen app`（用**仓内源码**构建的 CLI）
  → `go mod tidy` → `go build` → `/healthz` 200 → `SIGTERM` 退出码 0。它拦的是生成器
  模板漂移（模板改坏了，合并前就红）。
- **`consumer-published`**：同一套动作，但 CLI 用 `go install ...@latest`。它回答的是
  「今天照 README 做的陌生人会得到什么」，每周定时 + 手动触发。

`published` 的本地等价是 `task verify-published`（需要网络）。两条 consumer 腿的本地
等价是 `sh scripts/consumer-smoke.sh`，`BALD_CLI=<路径>` 可指定用哪个 CLI。

### 第四条腿：存量升级与运行期（不进 CI，发布前手工跑）

上面三条都从**空目录**出发或在**发布形态**上验编译。存量工程升级、以及「真跑起来」是
另外两类问题，仓内测试覆盖不到：

| 腿 | 命令 | 抓什么 |
|---|---|---|
| 存量升级（静态） | `task consumer-verify` | 消费者代码 vs 新发布物 API。2026-12-09 抓到 `internal/appkit.Route` 与 `api.Route` 是两份独立类型——生成物与 `Domain.RouteTable` 只在消费者工程里相遇，build 当场失败 |
| 运行期 | `task consumer-runtime-verify` | 探针 / 认证链路 / **并发零 5xx** / **热更换芯可逆** / **热更被拒可见（BALD-E206）** / **停机组件真回收**。2026-12-10 抓到启动日志说「链中无认证层，服务等同公开」而实测业务路由 401——静态全绿，真跑才显形 |

两条都**不进 CI**：前者需要跨仓（`../bald-admin`）与网络，后者要起长驻进程绑端口，
与 integration 作业的资源打架。改过协调/热更/停机/认证链路，或**发版前**，手工各跑一次。

**这几条腿能证明什么、不能证明什么（边界）**：

它们证明的是「**消费者与本仓发布物之间的接口**」——消费者代码能编译（API 兼容）、
服务能起来（装配与运行期契约）。它们**不证明消费者内部自洽**：消费者自己的
`appspec.json` 与生成树是否漂移、自己的前后端契约是否同步、自己的 TODO 有没有积，
都不在这些腿的视野里。

一次实测（2026-12）：`consumer-verify` 与 `consumer-runtime-verify` 全绿的同时，
消费者的 OpenAPI 与前端生成物停在 25 天前（proto 新增 55 个端点全缺）——因为生成
链路是消费方的 CI，本仓的门禁根本看不到它。所以门禁绿只说明「框架没给消费者添新伤」，
`README`/评审里不要把它写成「消费者没问题」。

运行期那条有一个观察口径的坑，写在脚本文件头：验证日志级别热更**必须发业务请求**
（`/healthz` 在 bundle 的 skip 表里，永不写日志）；用它观察会得到「热更不生效」的错误结论
——这个错误结论本身花掉过一轮排查。

## 5. `-race` 的范围与豁免

`task race` 不跑全仓：扁平化后后端 module 并入根模块，上游 SDK 自带的竞争会把整个
根模块拖红。目标派生下沉到**包前缀**粒度——逐 module `go list` 枚举包，命中
`.github/race-skip.txt` 任一前缀的包剔除，其余按 module 一批跑。

`race-skip.txt` 的每一项都带理由（哪个上游库、竞争在哪、为什么不是本仓的）。整行过滤
与清单为空同罪同判：闸门空转会直接失败，不会静默变绿。

覆盖差额（哪些包没跑 race、为什么）记在 `docs/architecture/race-coverage.md`。

## 6. 作业文件的坑

改 `.github/workflows/*.yml` 后**必须先跑 `task ci-workflow-lint`**。

GitHub 在编译期解析作业文件：`services` 下多一个未登记的键（例如写 `args` 而不是
`options`）会让整个文件被拒，表现为「0 个 job、瞬间失败」——本地 YAML 解析器完全
看不出问题。actionlint 的 schema 腿能拦这类错，run 脚本腿则靠 shellcheck，版本由
`scripts/shellcheck.version` 钉住；两侧不同版本等于判的不是同一套规则。

## 7. 覆盖率

`coverage` 作业把三处 profile 合并成一份并集报表，当前是 **advisory**（不判红）：多
数集成强相关包要真后端才跑用例，本地测不出有意义的数。逐包补到阈值后再翻成硬门。

## 8. 三条「本地绿、CI 红」的常见原因

| 症状 | 原因 | 处置 |
|---|---|---|
| `verify-published` 本地红、CI 绿 | 本机 PATH 里有 `buf` 等可选工具触发了额外腿，或上游镜像/网络差异 | 以 CI 为准；本地先确认 `git status` 干净 |
| 依赖面基线与 `go.sum` 行数对不上 | 发布形态副本里同仓 `replace` 被移除，`go.sum` 由 tidy 重算 | 该腿在无 git 检出的副本里显式跳过，只在真实检出判 |
| tag 存在性判据在 CI 跳过 | `actions/checkout` 默认浅克隆，不含 tag | 判据分三态（无版本库/浅克隆/可判），需要时在作业里设 `fetch-depth: 0` |