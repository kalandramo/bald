---
id: wiring
title: 接线贯通纪律
level: 强制
category: contract
sources:
  - docs/devel/zh-CN/设计判据.md
  - docs/devel/zh-CN/框架契约总览.md
checks: []
---
# 接线贯通纪律

声明面与消费面必须同源贯通——本仓 2026-11-29 全仓接线审计（49 条缺陷）的最大簇
教训：option/契约「声明了但没接到底」。判据依据见 judgments 卡（J5/J8）。

- [wiring-r01] [强制] 家族选项键读写必须同源：经 OptionFamilyValue 写进 `Options.Family` 的键只能经 `broker.FamilySetting[T]` 读，SubscribeFamilyValue/PublishFamilyValue 与各自 `SubscribeFamilySetting[T]`/`PublishFamilySetting[T]` 同理——三个 options 面的 Family 互不相通，跨面读是编译错误（2026-11-30 context.WithValue 配置字典通道收口后的结构化保证；此前「19 键错读 b.options.Context」的 wiring 缺陷类已由此消灭，见 broker/kafka/option_wiring_test.go）。同面内 `[T]` 与写入值类型不符时按缺省静默处理，新键的写读两端必须同文件成对出现，并以测试从公开 setter 直驱到读取点。
- [wiring-r02] [强制] 新增导出 option/字段必须带「公开 API 全链路落到最终配置结构」的回归测试：同包直驱读侧（手工构造 context）的覆盖测试探不到写读错位，只有从公开 setter 一路打到最终配置结构的测试能钉住贯通。
- [wiring-r03] [强制] 导出 option 必须有消费者：零消费 option（注册后无任何读取点）实现消费或删除；「字段解析了但没接到底」违反 J8。新增导出面时 grep 自证消费点存在。
- [wiring-r04] [强制] 同一契约段的多条装配路径宽严必须一致：单路径守卫（同一段在 A 路径 fail-fast、B 路径静默放行）禁止，判据以更严路径为准收敛。反例：database.sql 半填段（有 driver 无 source）在 contrib/store-gorm 契约路径静默落内存 SQLite、在 contrib/database/gorm 路径 fail-fast（2026-11-29 修复）。
- [wiring-r05] [强制] 身份/加密相关构造失败一律 fail-closed：SASL mechanism 构造失败、Secure 声明却无 TLSConfig、SCRAM 未知算法名等，panic 或返回 error 收口；logErrorf 后返回空 option/静默明文禁止（J4）。默认值补齐以家族参照系为准（kafka 对齐 rabbitmq 的 AR-9 口径）。
- [wiring-r06] [强制] 远端配置源的删除语义统一「源空 = 推 nil 清层回退低优先级层」（etcd DELETE / consul nil 回调为参照系）：vault 路径缺失、http 404、k8s Deleted 静默保留最后一次值禁止（2026-11-29 已对齐）。
- [wiring-r07] [建议] 同族组件的生命周期语义跨后端对齐：Start 失败回滚、Stop/Start 对称、有界停机窗口（cron/asynq 的 10s WithoutCancel 范式）、Endpoint 走 transport.Extract——新传输族接入时对照主线（grpc/http）逐项核对，手写旁路版本是缺陷温床。
- [wiring-r08] [建议] 整体替换式 option（WithXxxConfig 提供整份配置）不得抹掉构造期默认值：用户未显式给出的字段保留 New 构造的默认（#8 同族教训——Balancers/BatchTimeout 被抹后各自回落成另一套语义）。
