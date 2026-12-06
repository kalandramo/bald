# 支持

## 先查这三处，能省一轮来回

1. [README 第一步](README.md)：从空目录跑通一个服务的最小路径。
2. [快速入门](docs/guide/zh-CN/quickstart/README.md) 与[用户手册索引](docs/guide/zh-CN/README.md)：加配置、加域、接 proto、授权接线。
3. `bald convention get <卡id>`：装配、契约、门禁、运维四类规范卡，共 26 张。

启动报错里印出的 `see: docs/...` 就是权威出口——顺着它走，不要先搜博客。

## 提问渠道

| 你要 | 去哪 |
|---|---|
| 报 bug（含生成物、CLI 行为） | [Bug 模板](.github/ISSUE_TEMPLATE/bug_report.md) |
| 提能力或改进建议 | [Feature 模板](.github/ISSUE_TEMPLATE/feature_request.md) |
| 用法疑问 / 设计讨论 | 先按上面「先查」三步自查，仍不通再开 issue 并选 Bug 或 Feature 模板（在描述里写「问题」） |
| 安全漏洞 | [SECURITY.md](SECURITY.md)（不要开公开 issue） |
| 贡献代码 | [CONTRIBUTING.md](CONTRIBUTING.md) |

## 提问时带上这些

- `bald` 版本（`bald --version`）与 Go 版本（`go version`）。
- 你跑的命令与完整输出（含退出码），别只贴最后一行。
- 配置片段与 `appspec.json` 的相关段（**删掉密钥、地址里的内网信息**）。
- 已经试过什么、排除了什么。

## 响应预期

维护者按周处理 issue：能当场答的当天回，需要复现的会在 issue 里留判据。**没有服务等级承诺**——这是 v0.x 的开源项目，不是付费支持；但每条 issue 都会有明确结论（修 / 不修 / 转 ADR / 挂账），不会悬着。

## 不在支持范围

- 消费者业务代码的调试（我们只保证框架契约面）。
- 第三方后端（etcd / nacos / kafka / redis 等）自身的运维问题。
- 未发布分支上的行为（`main` 之外的实验分支可能随时回滚）。