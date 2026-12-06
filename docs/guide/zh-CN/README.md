# 用户手册（收敛后）

本层只留**操作路径**：怎么装、怎么起、怎么接一面能力、怎么读装配计划。
子系统「为什么长成这样」在[开发手册 `docs/devel/zh-CN/`](../../devel/zh-CN/README.md)，
「必须怎么写」在蒸馏卡（`bald convention get <卡id>`）。三者不重复收录同一份知识。

本层按「读者带着什么问题来」组织。判断该读哪份：**启动报错里印出的 `see: docs/...` 就是
权威出口**，其余先查 `bald convention get <卡id>`；子系统「为什么长成这样」在开发手册，
不在这里重复。

## 现存篇目

- [Bald 入门简介](./introduction/README.md)：认知层——bald 是什么、为什么这样设计、四条量化判据与阅读路径。
- [快速入门](./quickstart/README.md)：一条命令生成骨架到 `curl :8080/healthz` 通。配套三篇：[生成物树](./quickstart/generated-tree.md)、[配置契约](./quickstart/config-contract.md)、[CLI 运行时](./quickstart/cli-runtime.md)。
- [用 bald CLI 起步新服务](./用%20bald%20CLI%20起步新服务.md)：`bald gen app --spec` 全流程、AppSpec 参考、生成物三态（owned/seeded/user）、Gate1 校验、常见问题。
- [Bald 配置系统](./Bald%20配置系统.md)：四源优先级（flag > env > 本地文件 > 契约源层 > 远程桥）、配置键即契约字段路径、env 命名规则、多环境文件名、热更新粒度、未知键排错。**启动报错里的 `see:` 锚点指向本文，故保留**。
- [Provider 接入 - contract.AppProvider 与段 Provider](./Provider%20接入%20-%20contract.AppProvider%20与段%20Provider.md)：接一面能力的统一契约；§3.1 是「声明 + 业务装饰」的共存口径（`bald doctor` 的 override 诊断也指到这里）。
- [Bald 装配计划与 doctor](./Bald%20装配计划与%20doctor.md)：`appkit.Compile` 与 Plan IR、`--plan-format=json`、`bald doctor` 逃逸舱诊断、退出码与 CI 组合、L1–L5 等级口径。
- [服务发现](./服务发现.md)：`discovery:///` 接法、各后端服务名规则、本地起真注册中心、注册中心的三条装配路径。
- [熔断与中间件](./熔断与中间件.md)：链序、`circuit_breaker` 段怎么写、字段为 0 的语义、换算法。
- [排错](./排错.md)：按症状查——`ambiguous import`、段无消费者、同段多声明、未知键、`--check` 有差异、404、停机日志缺失。

## 按主题找（原使用手册的内容落点）

| 要做的事 | 去读 |
|---|---|
| 换/加编解码格式 | [Bald 编解码设计](../../devel/zh-CN/Bald%20%E7%BC%96%E8%A7%A3%E7%A0%81%E8%AE%BE%E8%AE%A1.md) + `encoding/README.md` |
| 日志后端与脱敏 | [Bald 日志设计](../../devel/zh-CN/Bald%20%E6%97%A5%E5%BF%97%E8%AE%BE%E8%AE%A1.md) |
| 缓存后端与 loadable 回源 | [Bald 缓存设计](../../devel/zh-CN/Bald%20%E7%BC%93%E5%AD%98%E8%AE%BE%E8%AE%A1.md) |
| 指标两套体系与埋点 | [Bald 指标设计](../../devel/zh-CN/Bald%20%E6%8C%87%E6%A0%87%E8%AE%BE%E8%AE%A1.md) |
| 审计后端与自动埋点 | [Bald 审计设计](../../devel/zh-CN/Bald%20%E5%AE%A1%E8%AE%A1%E8%AE%BE%E8%AE%A1.md) |
| K8s 双探针 | [Bald 健康检查设计](../../devel/zh-CN/Bald%20%E5%81%A5%E5%BA%B7%E6%A3%80%E6%9F%A5%E8%AE%BE%E8%AE%A1.md) |
| 错误构造与边界收口 | [Bald 错误模型设计](../../devel/zh-CN/Bald%20%E9%94%99%E8%AF%AF%E6%A8%A1%E5%9E%8B%E8%AE%BE%E8%AE%A1.md) |
| 认证/授权接线 | [认证与授权抽象设计](../../devel/zh-CN/%E8%AE%A4%E8%AF%81%E4%B8%8E%E6%8E%88%E6%9D%83%E6%8A%BD%E8%B1%A1%E8%AE%BE%E8%AE%A1.md) |
| 中间件（含 `server.unified_middleware`） | [Bald 中间件设计](../../devel/zh-CN/Bald%20%E4%B8%AD%E9%97%B4%E4%BB%B6%E8%AE%BE%E8%AE%A1.md) |
| 加一条业务域链路 | [代码生成工具设计](../../devel/zh-CN/%E4%BB%A3%E7%A0%81%E7%94%9F%E6%88%90%E5%B7%A5%E5%85%B7%E8%AE%BE%E8%AE%A1.md)，命令口径见仓库 AGENTS.md |
| Effect / 能力声明 / 热更新机制 | [Bald 声明式装配设计](../../devel/zh-CN/Bald%20%E5%A3%B0%E6%98%8E%E5%BC%8F%E8%A3%85%E9%85%8D%E8%AE%BE%E8%AE%A1.md) |
| 把 CLI 接成 MCP | [Bald Cobra MCP 桥接设计](../../devel/zh-CN/Bald%20Cobra%20MCP%20%E6%A1%A5%E6%8E%A5%E8%AE%BE%E8%AE%A1.md)（含接入姿势速查） |

## 术语速查（读手册前的最小词表）

> **命名口径**：规范单元的正式名是「**蒸馏卡**」（不写"规范卡/convention 卡"）；
> 装配单元的正式名是「**contract Provider**」（不写"段 Provider/段驱动 Provider"——
> 段驱动是**机制**名不是构件名）。各处残留变体以本表为准。

| 术语 | 一句话定义 | 详述 |
|---|---|---|
| AppSpec | `appspec.json`，装配的唯一声明真相源；改装配=改它再 `bald gen app` | 《用 bald CLI 起步新服务》§3 |
| 段驱动装配 | 契约段存在 → 对应 contract Provider 构建产物；段缺失跳过（合法） | 《Provider 接入》 |
| 契约段 | `bootstrap.*` 下的 bconf 契约字段路径（如 `server.http`、`broker.kafka`） | 《Bald 配置系统》 |
| Gate1/2/3 | 生成期 schema 门 / 生成期契约键门 / 运行期未知键门（逐层拦配置笔误） | 《代码生成工具设计》 |
| owned/seeded/user | 生成物三态：重生成覆盖 / 生成一次归你 / 生成器永不触碰 | 《用 bald CLI 起步新服务》 |
| L3 段覆盖 | 配置里出现的段必须有消费者，否则启动期报错（不静默失效） | 《Bald 装配计划与 doctor》 |
| J1–J9 | 框架取舍判据（零调用不是删除依据、配置单通道等九条） | 《设计判据》（devel 层） |
| 统一中间件契约 | `server.unified_middleware` 段：一份规则服务双协议 + 路由级 selector | 《Bald 中间件设计》 |
