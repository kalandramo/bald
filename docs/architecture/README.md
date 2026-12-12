# docs/architecture — 架构制品索引

## 按问题找文档（先读这里）

| 你关心的事 | 先读 |
|---|---|
| 这个仓库现在是什么结构 | [current-architecture.md](current-architecture.md) |
| 改动该跑什么门禁、CI 怎么分作业 | [testing-and-ci.md](testing-and-ci.md) |
| 依赖面有多大、涨了多少 | [dependency-budget.md](dependency-budget.md) |
| 哪里有风险、消解条件与动手顺序 | [risk-review.md](risk-review.md) |
| 架构债登记了什么、还剩什么 | [architecture-debt-remediation.md](../历史/迁移/architecture-debt-remediation.md)（ADR-1…18；状态复核见文末一节） |
| 最近一轮架构评审查出了什么 | [architecture-review-20261130.md](../历史/评审/architecture-review-20261130.md)（独立复审 R-1…R-10 + 5 条次级观察；基线 `f0017d6f`） |
| 这些发现怎么排期修复 | [architecture-review-20261130-remediation.md](../历史/评审/architecture-review-20261130-remediation.md)（批次 A–F、逐条判据与闸门、继承挂账） |
| 上一轮架构评审查出了什么 | [architecture-review-20261128.md](../历史/评审/architecture-review-20261128.md)（增量 N-1…N-7；N-1 附冻结规格，N-7 四面生成接线已随 bconf v0.33.0 / cli v0.20.0 落地） |
| 请求/消息/生命周期怎么流 | [flows.md](flows.md) |
| bald 的 AI 化（规范蒸馏卡 / CLI 通道）还缺什么 | [onexai-gap-review.md](../历史/评审/onexai-gap-review.md) §4 状态总览、§7 CLI 缺口复核 |
| 框架哪里对用户不友好、快赢排期 | [developer-experience-review.md](../历史/评审/developer-experience-review.md) |
| 传输统一（方案 S）的取舍依据 | `docs/devel/zh-CN/Bald 中间件设计.md` §传输统一的取舍 |

本索引最近更新 **2026-12-06**。格式源使用 `c4model`（Structurizr DSL）与 `graphviz`（DOT）。

| 文件 | 回答的问题 | 状态 |
|---|---|---|
| `current-architecture.md` | 这个仓库现在是什么结构？分层、SPI、装配主干、模块拓扑 | 现状，引用已逐条核对 |
| `bald-c4.dsl` | C4 landscape / 服务上下文 / 模块容器视图源 | **已机器校验**：`structurizr-dsl` 6.2.4 解析通过，3 张视图导出 + graphviz 渲染均无告警 |
| `module-deps.dot` | 4 个发布单元的依赖分层，跨层回边高亮 | **已渲染**：`dot -Tsvg` 退出码 0、stderr 为空（S2 扁平化后 6 节点 / 9 边；原 32 节点 / 52 边的 95-module 形态随 `archive/pre-flatten` 冻结，`pkg` 已不是 module） |
| `flows.md` | 请求/消息/生命周期/发现/缓存/可观测怎么流；哪些真接线 | 现状，引用已逐条核对 |
| `flows.dot` | 上述主流程的图源 | **已渲染**：`dot -Tsvg` 退出码 0、stderr 为空（40 节点 / 39 边） |
| `risk-review.md` | 哪里有风险、严重度、消解条件、动手顺序 | 含自评局限一节（§9） |
| `open-items.md` | **还剩哪些架构债**：唯一开放项入口，闭集状态 + 来源与关闭判据（R-9） | 2026-12-02 首版；`docscheck.TestOpenItemsClosedVocabulary` 逐行校验状态闭集与非空 |
| `dependency-budget.md` | 依赖面基线：直接依赖数、模块节点数、`go.sum` 行数、可达漏洞数 | 由 `scripts/dep-budget.sh --stable` 生成；`TestDependencyBudgetMatchesSnapshot` 逐行对账 |
| `race-coverage.md` | race 门禁的四类覆盖差额与整包豁免包清单（R-7） | 2026-12-02 首版；与 `.github/race-skip.txt` 同源 |
| `testing-and-ci.md` | 门禁矩阵、CI 作业与集成后端、`-race` 范围、作业文件的坑 | 现状；命令与 `.github/workflows/ci.yml` 逐一对应 |
| `render/*.svg` | 上面两份 `.dot` 与 `.dsl` 三张视图的渲染快照 | 由 graphviz 16.1.0 生成，改源后需重跑（见「校验工具与命令」） |

> **已迁出本目录**：评审原文与架构债排期（2026-11 以来的各轮评审、AI 化缺口对照、
> DX 体检、ADR-1…18 历史排期）已按「现役 / 历史」分层迁至 `docs/历史/`，
> 索引见[评审](../历史/评审/README.md)与[迁移](../历史/迁移/README.md)。
> 本目录只保留现役制品：现状、流、图、风险登记册、开放项清单、race 覆盖。

> **引用核对的唯一口径**：`task check-cites`（= `python3 docs/architecture/tools/check_cites.py --strict`）。脚本把制品里每个 `路径:行号` 抽出（行内省略文件名的简写按就近文件解析），逐条打开源文件回读该行；按脚本自身位置锚定仓库根、POSIX 分隔符归一化，Windows 与 POSIX 结果一致。`--strict` 只对**非历史账目**制品的失效引用判红——`risk-review.md` 按「只追加不改写」保留当时快照，其悬空引用属历史事实，豁免清单在脚本输出中显式打印。当前结果以 `task check-cites` 输出为准，**本文件正文区不记录散文快照**（机器判据 `TestReadmeHasNoProseCitesSnapshot` 按正文区判定）。
>
> 这个检查的边界：它只能证明「被写成引用的那些行号」对得上，**不能证明叙述本身正确**——没有行号的定性判断（如「零 importer」「性能更好」）仍需人工复核。同理，渲染/解析通过只证明图源语法与视图装配合法，不证明建模判断正确。

## 校验工具与命令

`tools/` 下是三份可复跑的校验器（本轮真实执行过，命令与结论见上表）：

```bash
# 1) 引用回读：抽每个 路径:行号 并打开源文件比对（在仓库根执行）
python3 docs/architecture/tools/check_cites.py            # 末尾打印 checked/problems
task check-cites                                          # 严格门禁：非豁免制品有失效引用即非零退出
# 2) DOT 结构自检（括号配平、边两端均已声明）
python3 docs/architecture/tools/check_dot.py docs/architecture/module-deps.dot docs/architecture/flows.dot
# 3) 真实渲染（需 graphviz），产物入库到 render/
dot -Tsvg docs/architecture/module-deps.dot -o docs/architecture/render/module-deps.svg
dot -Tsvg docs/architecture/flows.dot -o docs/architecture/render/flows.svg
# 4) C4 DSL 解析 + 视图导出（需 JDK 21 + Maven；structurizr-cli 不在 Maven Central，故用官方库）
mvn -f docs/architecture/tools/dsl-validate/pom.xml \
    org.apache.maven.plugins:maven-dependency-plugin:3.7.1:copy-dependencies -DoutputDirectory=libs
javac -cp "docs/architecture/tools/dsl-validate/libs/*" -d /tmp/dslclasses \
    docs/architecture/tools/dsl-validate/Validate.java
java -cp "/tmp/dslclasses:docs/architecture/tools/dsl-validate/libs/*" Validate \
    docs/architecture/bald-c4.dsl /tmp/c4out   # 打印 PARSE OK / 视图清单 / VALIDATION: n problems
dot -Tsvg /tmp/c4out/landscape.dot -o docs/architecture/render/c4-landscape.svg
dot -Tsvg /tmp/c4out/services_view.dot -o docs/architecture/render/c4-services_view.svg
dot -Tsvg /tmp/c4out/modules_view.dot -o docs/architecture/render/c4-modules_view.svg
```

`render/` 是上面这些命令的渲染快照（5 张矢量 SVG），入库是为了不装 graphviz 也能看图；改了 `.dot` / `.dsl` 之后请重跑 3)、4) 一并更新，否则快照会与源不一致。

> **4) 的前置条件本轮缺失**：本机 `java` 与 `mvn` 均不在 PATH（`/usr/libexec/java_home` 无可用 JDK，Homebrew 无 temurin/openjdk/maven），
> 因此 `bald-c4.dsl` 沿用上一轮「`structurizr-dsl` 6.2.4 解析通过、VALIDATION 0 problems」的结论——该结论仍成立的前提是**本轮没有改动 `.dsl`**（确实未改）。
> jar 依赖仍缓存在 `docs/architecture/tools/dsl-validate/libs/`，装回 JDK 21 即可复跑。唯一待精确化的 `.dsl` 措辞：`contrib` 容器描述里的 `database` 其实无独立 `go.mod`（属根 module）。

本轮实测环境：graphviz 16.1.0、Temurin JDK 21.0.13+9、Maven 3.9.16、`structurizr-dsl`/`structurizr-export` 6.2.4。

## 重新生成

三份 `.md` 是人工整理的证据结论，不自动重生成。两个 `.dot` 与 `.dsl` 是文本源，改动后按上一节「校验工具与命令」重跑 1)–4)。

行号引用会随代码演进漂移。核对锚点：`internal/appkit/appkit.go`（Run/stopAll/waitForEndpoints）、`middleware/bundle/bundle.go`（Gin/GRPCInterceptors 链序）、`transport/server.go:14-22`、`broker/broker.go:9-33`、`.github/workflows/ci.yml`、`Taskfile.yml`。

## 已知未覆盖

- 运行时/部署拓扑（仓内无 IaC，无 trace/日志样本）
- bald-admin 侧的消费真实情况（另一仓库）
- `transport/mcp` + `cobramcp` 的工具调用回合、`workflow/argo`（仓内零消费者）

## 修订记录

历史修订流水已迁至[架构索引修订记录](../历史/迁移/架构索引修订记录.md)，只追加不改写。索引本文只保留「哪份文档回答什么问题」与校验命令。
