## 这个 PR 做了什么

<!-- 一段话说清动机与结果；关联 issue 用 #123 -->

## 改动面

- [ ] 库代码（根模块）
- [ ] `bconf` / `cli` / `cobramcp`
- [ ] 生成器 / 生成物（`_example/bald`）
- [ ] 文档（`docs/` 或 README）
- [ ] CI / 门禁
- [ ] 规范蒸馏卡（`cli/internal/convention/cards/`）

## 闸门输出

<!-- 贴命令与真实输出，不要只写「已通过」；被跳过的项写清原因 -->

```text
$ task lint
...

$ task race
...
```

## 破坏面

- [ ] 无破坏性变更
- [ ] 有破坏性变更：已写 CHANGELOG 的「迁移」小节，并列出受影响调用点

## 新增直接依赖

- [ ] 没有新增
- [ ] 新增：`<module>`，原因：<!-- 一句话；并更新 docs/architecture/dependency-budget.md 的基线 -->

## 生成物自证

- [ ] 未涉及生成树
- [ ] 已 `--adopt` 重派生，`bald gen app --check` 零差异（贴输出）

## 分层与契约

- [ ] 新包已在 `.arch.json` 落层，`go test ./internal/archgate/` 绿
- [ ] 没有新增「同一不变量的第二份实现」（J2）
- [ ] 公开 API 变化已对照[设计判据](../docs/devel/zh-CN/设计判据.md)（J5/J6/J8）