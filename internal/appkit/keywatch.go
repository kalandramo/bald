// keywatch.go 实现配置增量协调的第一层：key 级变更订阅
// （见 docs/devel/zh-CN/应用框架设计.md）。
//
// 背景：appkit.OnConfigChange 是全量回调——配置任何变更都触发，业务在其中
// 重新 Unmarshal 完成热重载。多数热更新场景只关心个别 key（日志级别、监听
// 地址、auditor 后端），全量回调把「哪些变了」的 diff 责任推给每个业务。
// OnKeyChange 把 diff 下沉到框架：只有订阅的 key 新旧值确实不同才触发：
//
//	app := appkit.NewApp(
//	    mech.OnKeyChange("http.addr", func(old, new string) {
//	        log.Info(ctx, "http.addr changed", "old", old, "new", new)
//	    }),
//	    appkit.OnConfigChange(func(m map[string]any) { /* 全量重载，仍可用 */ }),
//	    ...
//	)
//
// 语义（由 keywatch_test.go 固化）：
//   - 启动时以首次加载值为基线（首次变更前不触发）；
//   - 仅当新值 != 旧值才触发（同值刷新不触发）；
//   - fn 与 OnConfigChange 共存：先跑全量回调，再分发 key 订阅；
//   - 未开启 watch（WatchLocalFile/Remote 均未配置）时永不触发。
//
// 并发语义与 OnConfigChange 相同：分发发生在 config.Load 的变更回调内（其
// 合并树已重建完毕）。fn 应轻量（改状态、切引用、记日志），不要在其中调用
// config 重载/注入类操作或长时间阻塞。
//
// 导出构造面在 pkg/appkit/mech（mech.OnKeyChange）；本文件的未导出
// onKeyChangeOpt 是引擎透传与包内测试共用的写入面。
package appkit

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
)

// keyWatchState 封装 key 级配置订阅的状态与互斥锁。
type keyWatchState struct {
	mu       sync.Mutex
	watchers []keyWatcher
	// dispatchMu 是**显式**的分发串行锁（A-9 收口）：整轮 fire 期间持有，
	// 订阅回调彼此互斥、按变更序执行。此前串行性借「bootstrap/config 的
	// apply 持 notifyMu 跨越用户回调」这条隐式上游不变量成立——上游一旦
	// 改成「先放锁再回调」，本层静默失去串行保证；现在不变量由本层自持，
	// 与上游持锁策略无关。
	dispatchMu sync.Mutex
	generation atomic.Uint64
}

// keyWatcher 记录一个 key 级订阅：fn 是回调，last 是上次观测值，armed 表示
// 已建立基线（首次加载后置位，未武装前只建快照不触发）。
type keyWatcher struct {
	key   string
	parts []string
	fn    func(old, new string)
	last  string
	armed bool
}

func newKeyWatcher(key string, fn func(old, new string)) keyWatcher {
	return keyWatcher{key: key, parts: strings.Split(key, "."), fn: fn}
}

func (w *keyWatcher) pathParts() []string {
	if len(w.parts) != 0 {
		return w.parts
	}
	return strings.Split(w.key, ".")
}

// armKeyWatchers 在配置首次加载完成后为全部订阅建立基线快照。
func (a *App) armKeyWatchers() {
	a.keyWatch.mu.Lock()
	defer a.keyWatch.mu.Unlock()
	for i := range a.keyWatch.watchers {
		w := &a.keyWatch.watchers[i]
		w.last = a.cfg.store.GetStringParts(w.pathParts())
		w.armed = true
	}
	a.keyWatch.generation.Add(1)
}

// wrapKeyWatch 包装用户全量回调：先跑全量（保留既有行为），再分发 key 订阅，
// 最后跑期望态协调（配置变更是协调的主要触发源）。
func (a *App) wrapKeyWatch(user func(map[string]any)) func(map[string]any) {
	return func(m map[string]any) {
		if user != nil {
			user(m)
		}
		a.dispatchKeyWatch()
		a.runReconcilers(context.Background())
	}
}

// dispatchKeyWatch 逐 key 比对新值，仅对确实变化的订阅触发 fn。
// 状态比对与 last 提交在 mu 内完成（与 armKeyWatchers 互斥，并发 dispatch
// 不会双触发）；fn 在 mu 外分发——回调里触碰订阅面（armKeyWatchers 等）
// 不会自死锁。
//
// 串行性由本层的 dispatchMu **显式**保证（A-9）：整轮 fire 持锁，两轮变更
// 的分发不交错、同 watcher 不并发回调。此前该保证借「bootstrap/config 的
// apply 持 notifyMu 跨越用户回调」的隐式上游不变量成立——上游策略一改
// （先放锁再回调）本层静默失去串行；现在不变量住在本层，与上游无关。
// 代价与旧行为一致：回调里再触发 config 重载属重入，两条路径下都会阻塞，
// 文档要求回调轻量（见包注释）。
func (a *App) dispatchKeyWatch() {
	a.keyWatch.dispatchMu.Lock()
	defer a.keyWatch.dispatchMu.Unlock()
	type keyFire struct {
		fn         func(old, new string)
		old        string
		new        string
		generation uint64
	}
	a.keyWatch.mu.Lock()
	generation := a.keyWatch.generation.Load()
	var first keyFire
	var firstSet bool
	var fireBuf [8]keyFire
	fires := fireBuf[:0]

	for i := range a.keyWatch.watchers {
		w := &a.keyWatch.watchers[i]
		if !w.armed {
			continue // 未武装（loadConfig 未完成）不触发
		}
		cur := a.cfg.store.GetStringParts(w.pathParts())
		if cur == w.last {
			continue
		}
		fire := keyFire{fn: w.fn, old: w.last, new: cur, generation: generation}
		if !firstSet {
			first = fire
			firstSet = true
		} else {

			fires = append(fires, fire)
		}
		w.last = cur
	}
	a.keyWatch.mu.Unlock()

	if firstSet && first.fn != nil {
		a.dispatchKeyFire(first.fn, first.old, first.new, first.generation)
	}
	for _, f := range fires {
		a.dispatchKeyFire(f.fn, f.old, f.new, f.generation)
	}
}

// dispatchKeyFire 在回调前复核基线，丢弃重入 armKeyWatchers 造成的陈旧事件。
func (a *App) dispatchKeyFire(fn func(old, new string), old, new string, generation uint64) {
	if fn == nil || a.keyWatch.generation.Load() != generation {
		return
	}
	fn(old, new)
}
