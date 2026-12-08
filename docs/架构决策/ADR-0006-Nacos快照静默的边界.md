# ADR-0006：Nacos 快照静默的边界——保留离线能力，把「未知」缩到最小

> 状态：**已裁决**（2026-12-08；`NACOS-SNAPSHOT` 从 `open-items.md` 移除）
> 日期：2026-12-08
> 相关：`risk-review.md` §7.13 第二面、`bconfig/nacos/config.go`、`bconfig/nacos/options.go`、`docs/guide/zh-CN/Bald 配置系统.md`
> 关系：**否掉两个看起来更省事的方案**（开 `DisableUseSnapShot` / 接管 SDK 全局 logger），按 ADR 准入规则成文。

## 背景

nacos-sdk-go v2 的 `GetConfig` 有**两层**「本地兜底」，行为不同：

| # | 触发条件 | 返回 | 我方能否观测 |
|---|---|---|---|
| ① 内存 failover | `cache.GetFailover` 命中（进程内已有兜底副本） | 内容 + `err == nil` | **能**：SDK 打 `… is using failover content!`（进 SDK logger） |
| ② 读盘快照 | 服务端查询失败 → `ReadConfigFromFile` 成功 | 内容 + **`err == nil`** | **不能**：这一层**一行日志都没有** |

第②层就是问题的全部：**限流或网络故障被静默成「配置没变」**，应用带着上一份配置正常启动，
而 `Load` 的调用方看到的是成功。它的危害不是「读到了旧值」（离线能力本来就要这个），而是
**读旧值这件事不可见**——运维无法区分「远端确实没变」与「远端没连上」。

同一个行为在 watch 路径上也有：`ListenConfig` 同样从 `configCacheDir` 读盘回填。

唯一的 SDK 级开关是 `DisableUseSnapShot: true`，打开它等于**删掉离线快照能力**（断网时配置
源直接判错）——这是「能力不删除」判据（J1）里要先问 owner 的那一类，所以它一直挂着。

## 决定

**保留离线快照能力，不改 SDK 配置；把「读到旧快照」这件事显式化到文档与报错里。
不接管 SDK 全局 logger，不自持快照副本。**

具体三条：

1. `clientConfig` 保持 `DisableUseSnapShot` / `NotLoadCacheAtStart` 均为**默认（false）**——
   能力不删。这条由判据守住（见「关闭判据」），防止未来有人「顺手修」成删能力。
2. **显式化**：在用户文档里写清「怎么发现这次读到的是旧快照」——查 SDK 日志里的
   `is using failover content!`（第①层）与 `ConfigQueryRequest is limited`（限流真因），
   并说明第②层没有日志，因此**判据只能是「远端不可达」这一事实本身**（看服务端探活）。
3. 第②层的不可观测性**如实登记为已知限制**，随 `bconfig/nacos` 的包注释与本节长期存在，
   不假装解决。

## 备选

### A. 打开 `DisableUseSnapShot`，服务端失败一律报错

最干净——静默变明确错误。**否掉**：它删掉的是**离线启动能力**（断网时应用起不来，而这
正是多数人用 nacos 快照的理由）。用「一个能力换取一个可观测性」不是等价交换，且违反 J1 的
边界：能力面是否保留属于 owner 决策，而 owner 已经拍过「留」。

### B. 接管 SDK 全局 logger（`logger.SetLogger`），把 warn 接进框架日志

看起来最省事——`logger` 包有导出的 `SetLogger(Logger)`。**实测后否掉**，两条理由都硬：

1. **它是包级全局，且是一次性的**：`InitLogger` 发现 `logger != nil` 直接 return，所以一旦注入，
   同进程**所有** nacos 用户（含业务自己的其它 nacos 客户端）都不再初始化文件 logger，SDK 的
   日志落点整体改变。这是「框架偷偷改第三方全局状态」，方向与 ADR-0004 相反。
2. **它只覆盖第①层**。第②层没有 warn，注入再多也抓不到——投入了全局副作用，却只买到一半。

### C. 自持快照：关掉 SDK 快照，框架自己写/读副本

理论上最优解：能力保留且完全可控（我方在读副本时**必然**能记一条日志）。**成本否决**：

- 要覆盖**两条**路径（`Load` 与 `WatchValue` 的 `ListenConfig`），不是一处；
- 要新增「快照目录」这个状态面（契约字段？默认路径？多实例共用目录的并发写？清理策略？权限？），
  等于在框架里重造一个 SDK 已经在做的事情，且我们的版本同样要长年维护；
- 收益只是「把第②层的一条日志补上」，而第②层只发生在「服务端不可达」时——那个事实本身
  用探活/服务端日志就能查到。

**登记为候选**：若将来出现「必须断网可用、且必须在应用侧知道当前值是旧值」的真实消费方，
按本节的成本清单重新评估，不要凭「应该更干净」直接开工。

### D. 只在 `Load` 里比较快照文件 mtime 推断是否来自快照

**否掉**：依赖 SDK 内部目录布局与「成功必写盘」的实现细节，跨版本会静默失效——判据的
可靠性不能建立在第三方实现细节上。

## 迁移

无需迁移：本决定**零代码行为改动**，只有文档与一条判据。

- 用户侧：`docs/guide/zh-CN/Bald 配置系统.md` 增「怎么判断读到的是旧快照」一节。
- 维护侧：`bconfig/nacos/config.go` 的 `loadFailed` 注释与本节互指，避免「注释说未修、
  实际已裁决」的漂移。

## 关闭判据

1. `clientConfig` 的 `DisableUseSnapShot` 与 `NotLoadCacheAtStart` 均为默认 false，且由
   `TestNacosSnapshotCapabilityStaysEnabled` 钉住（**变异：任一条改成 true 即红**）——这条守
   的是「将来不许无声删能力」；
2. `TestLoadFailureMentionsSnapshotRisk`：`loadFailed` 的错误文案必须提到「可能读到旧快照」
   这一候选原因与查证方向（不让报错只说「失败 N 次」）；
3. 用户文档有「怎么判断读到旧快照」一节，且列出的判据与本节两张表一致；
4. `open-items.md` 的 `NACOS-SNAPSHOT` 行移除（已裁决项不入开放清单）。

## 回滚

若第②层的不可观测性在真实运维里成为反复踩的坑：按备选 C 执行，而不是临时打开
`DisableUseSnapShot`（那会把「难排查」换成「起不来」，且是能力删除）。回滚点记在
`risk-review.md` §7.13，不重开本节。