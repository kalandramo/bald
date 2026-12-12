// effect.go 实现效应账本（见 docs/devel/zh-CN/应用框架设计.md）。
//
// 背景：bald 的全局注册点（store.RegisterTenant / log.SetLogger 等进程级
// 注册点）若没有逆操作记录，对共享环境的写入就是不可逆效应——覆盖即丢弃旧值。
// 进程级优雅停机（三阶段）已经落地，但组件级（进程内）的「卸载零残骸」
// 仍缺失，导致：e2e 测试全局污染、重复注册语义靠约定（InitBridges 幂等）。
//
// 效应账本把这些约定变成结构保证：任何全局写入配套登记一条逆操作（undo），
// 停机（或启动失败回滚）时逆序回放，系统恢复到装配前的干净状态
// （导出构造面见 pkg/appkit/mech 的 mech.Effect）：
//
//	old := log.GetLogger()
//	log.SetLogger(myLogger)
//	app := appkit.NewApp(
//	    mech.Effect("my-logger", func(ctx context.Context) error {
//	        log.SetLogger(old) // 恢复旧值
//	        return nil
//	    }),
//	    ...
//	)
//
// e2e 测试隔离用法（免跑完整 Run）：
//
//	app := appkit.NewApp(mech.Effect(...))
//	t.Cleanup(func() { app.UndoEffects(context.Background()) })
package appkit

import (
	"context"
	"sync"
	"time"

	"github.com/kalandramo/bald/log"
)

// effectLedger 封装 T1 效应账本的状态与并发同步。
type effectLedger struct {
	mu      sync.Mutex
	entries []effectEntry
	// timeout 是效应撤销阶段的独立预算；timeoutSet 记录它是否为声明显式给出：
	// 派生值必须在 stop_timeout 刷新时重算，显式值不被覆盖（S-3，见
	// refreshIdentityFromContract）。两者在装配期与首次同步时写入，之后只读。
	timeout    time.Duration
	timeoutSet bool
}

// effectEntry 是账本中的一条可逆效应：name 用于日志定位，undo 是逆操作。
// deferred 标记分层（AR-1）：false = 全局写入撤销（stopAll 阶段 0，先于
// BeforeStop）；true = 资源回收类（stopAll 阶段 5，Dispose 之后——server
// 排空与钩子期间组件依赖的资源必须仍然可用）。
type effectEntry struct {
	name     string
	undo     func(ctx context.Context) error
	deferred bool
}

// addEffect 运行期登记一条逆操作（幂等追加，并发安全）。
//
// 与 Option 版 Effect 的区别：Effect 在**装配期**（选项遍历时）登记；本方法
// 供运行期钩子登记——典型场景是 Run 期才发生的服务器构造：构造产物
// （cleanup）只能在构造发生的同一时刻入账，否则「构造成功但注册失败」的
// 窗口会泄漏资源。
func (a *App) addEffect(name string, undo func(ctx context.Context) error) {
	a.effects.mu.Lock()
	a.effects.entries = append(a.effects.entries, effectEntry{name: name, undo: undo})
	a.effects.mu.Unlock()
}

// UndoEffects 立即逆序回放全部已登记效应（跨层保持账本序——依赖对称的
// 完整回滚），并清空账本（幂等）。正常路径无需手动调用（Run 停机会按层
// 自动回放）；供启动失败回滚与 e2e 测试隔离使用：
//
//	t.Cleanup(func() { app.UndoEffects(context.Background()) })
//
// 单条 undo 超时或 panic 仅记日志，不中断其余回放（旁路语义，与审计一致）。
// 注意与 stopAll 的分层回放（undoGlobalEffects/undoDeferredEffects）不同：
// 完整回滚不分区——若用户经导出字段声明跨层交错的 Deferred 效应，分区回放
// 会颠倒依赖对称序，全量回滚必须保持账本原序。
func (a *App) UndoEffects(parent context.Context) {
	a.effects.mu.Lock()
	entries := a.effects.entries
	a.effects.entries = nil
	a.effects.mu.Unlock()

	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if e.undo == nil {
			continue
		}
		if err := a.runHook(parent, a.effects.timeout, "effect:"+e.name, e.undo); err != nil {
			log.Error(parent, "appkit effect undo failed", "effect", e.name, "error", err)
		}
	}
}

// addDeferredEffect 运行期登记一条资源回收类效应（AR-1 分层的运行期写入面）：
// 典型场景是 server 段 Provider 在建流/连接后登记 cleanup——它属于阶段 5 的
// 资源回收，不能进阶段 0 的全局撤销层。
func (a *App) addDeferredEffect(name string, undo func(ctx context.Context) error) {
	a.effects.mu.Lock()
	a.effects.entries = append(a.effects.entries, effectEntry{name: name, undo: undo, deferred: true})
	a.effects.mu.Unlock()
}

// undoGlobalEffects 只回放全局写入类效应（stopAll 阶段 0，AR-1 分层）：
// config-layers / middleware-chain / 用户 Effect。资源回收类留在账本，
// 由 stopAll 阶段 5（undoDeferredEffects）在 Dispose 之后兑现。
func (a *App) undoGlobalEffects(parent context.Context) {
	a.undoEffectsWhere(parent, false)
}

// undoDeferredEffects 只回放资源回收类效应（stopAll 阶段 5，AR-1 分层）。
func (a *App) undoDeferredEffects(parent context.Context) {
	a.undoEffectsWhere(parent, true)
}

// undoEffectsWhere 回放账本中 deferred 标记匹配的条目（逆序），其余保留。
// 分区回放保持各层内部相对顺序不变（与旧单层全量回放的同层顺序一致）。
func (a *App) undoEffectsWhere(parent context.Context, deferred bool) {
	a.effects.mu.Lock()
	var run []effectEntry
	kept := a.effects.entries[:0]
	for _, e := range a.effects.entries {
		if e.deferred == deferred {
			run = append(run, e)
		} else {
			kept = append(kept, e)
		}
	}
	a.effects.entries = kept
	a.effects.mu.Unlock()

	for i := len(run) - 1; i >= 0; i-- {
		e := run[i]
		if e.undo == nil {
			continue
		}
		if err := a.runHook(parent, a.effects.timeout, "effect:"+e.name, e.undo); err != nil {
			log.Error(parent, "appkit effect undo failed", "effect", e.name, "error", err)
		}
	}
}
