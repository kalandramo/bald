# docs/参考 — 查阅型事实

放**需要被查阅、且必须与代码一致**的事实：包清单、CLI 命令面、配置字段表、依赖预算、错误码表。这类内容的判据是「与源头同源」，不是「写得好读」。

## 准入规则

1. **有机器判据**：每个文件要么由脚本生成，要么有 `internal/docscheck` 断言盯着。没有判据的参考页会腐烂成谎言，不准进。
2. **只写当前**：不写版本演进、不写「下一版会加」。
3. **指向源头**：能由代码或脚本派生的，正文写清派生命令，不要手抄第二份。
4. **防空转**：每条判据都要能在「它守的东西被破坏」时真的变红——解析/抽取到 0 条
   时必须 fail-fast，不能因为循环没进就静默通过。数量下限要贴紧实测值（宽松下限
   只挡得住整目录清空，挡不住删掉一半）。先验活再信任：`scripts/mutate-contract.sh`
   与各判据自带的变异夹具是标准做法。

## 现在的内容

| 文件 | 断言 | 派生源 |
|---|---|---|
| [CLI 命令面.md](CLI%20命令面.md) | `TestCommandSurfaceMatchesDoc`（在 `cli/cmd/bald`） | 真实命令树 |
| [直接依赖.md](直接依赖.md) | `TestDirectDepsMatchSnapshot`（在 `internal/docscheck`） | `go mod edit -json` |
| [公开门面.md](公开门面.md) | `TestAppFacadeSurface` / `TestAssemblyFacadeSurface` | 两个门面包的导出集合 |
| [稳定性分级.md](稳定性分级.md) | `TestStabilityTiers` | 仓库真实存在的包路径与档位样本 |
| [门面 API 快照.txt](门面%20API%20快照.txt) | `TestFacadeAPISnapshot`（`sh scripts/api-diff.sh`） | `go/ast` + `go/printer` 渲染的门面签名 |
| [错误码.md](错误码.md) | `TestErrorCodes` / `TestGenCheckJSONSchema` | `errcode` 包注册表 |

两份都是快照：改了源头不改文档，`go test` 即红。体量数字（`go.sum` 行数、构建时长、二进制大小）不在这里，归 `docs/architecture/dependency-budget.md`（P0-10）。

## 判据本身在哪里查

上表列的是「参考文档 → 圈住它的判据」。反过来「判据 → 圈住什么」的全量索引在
[docs/devel/zh-CN/判据索引.md](../devel/zh-CN/判据索引.md)：由 `scripts/judgments.py`
从 `internal/docscheck` 与 `cli/cmd/bald` 的判据源码注释派生（`task judgments -- --write`
重生成，`TestJudgmentsIndexMatchesCode` 对账）。`--- FAIL: TestXxx` 出来时从那里查。