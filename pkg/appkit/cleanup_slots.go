// 清理槽位域（ADR-8 拆分自 bootstrap.go）：cleanupSlots 是阶段 B 产物的
// cleanup 账本——同键 replace（热更换芯）/ fill（首发）/ effects（停机 Effect
// 回放）；storeProduct 系列把 Provider 产物按顶层段落进资源面并落槽。
package appkit

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// loggerSlot 掌管装配期到停机期的全局 Logger 生命周期：阶段 A 装入默认 Logger
// 并记住原全局 Logger；阶段 B 与热更新经 swap 原子切换并冲刷旧后端；失败回滚或
// 停机经 restore 恢复原全局 Logger 并释放最新后端。
type loggerSlot struct {
	old     log.Logger
	cleanup atomic.Pointer[func()]
	// installed 记录「本槽真的接管过全局 Logger」。restore 只在该标志为真时
	// 才写全局表——否则会抹掉别的 App。
	//
	// 这个窗口是可达的：closeLogger 的 defer 在 loadConfig 成功后注册，而
	// install 发生在阶段 B（框架 BeforeStart 内）；中间的 Resolve 失败（能力
	// 缺失 fail-fast）会让一个**从未 install 过**的 App 走到 restore。单 App
	// 时无害（|SetLogger(nil)| 回退 nop），一进程两 App 时会把先启动那个的
	// 全局 Logger 抹成静默——正是 ADR-0004 要支持的多实例场景。
	installed atomic.Bool
	// mu/cur 是「此刻生效的 Logger」。它让 App 作用域容器（ADR-0004 一期）有
	// 一个**不读全局表**的取值点：单进程单 App 时两者恒等，多 App 才能真正各自
	// 一套。空槽（从未 install）时 App.Logger() 回退全局表。
	//
	// 用 RWMutex 而不是 atomic.Value：Logger 是接口，atomic.Value 要求每次
	// Store 的具体类型一致——nopLogger 与 slog 后端混存会直接 panic（实测踩到）。
	mu  sync.RWMutex
	cur log.Logger
}

// current 读此刻生效的 Logger（未安装时返回 nil）。
func (l *loggerSlot) current() log.Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.cur
}

// setCurrent 记录此刻生效的 Logger。
func (l *loggerSlot) setCurrent(lg log.Logger) {
	l.mu.Lock()
	l.cur = lg
	l.mu.Unlock()
}

// install 装入阶段 A 默认 Logger 并保存装配前的全局 Logger 与初始释放钩子。
func (l *loggerSlot) install(boot log.Logger, cleanup func()) {
	l.old = log.GetLogger()
	if cleanup == nil {
		cleanup = func() {}
	}
	l.cleanup.Store(&cleanup)
	l.installed.Store(true)
	l.setCurrent(boot)
	log.SetLogger(boot)
}

// swap 原子切换全局 Logger 并同步兑现旧后端 cleanup（先切句柄、再冲刷旧缓冲，
// 保证带缓冲后端的尾批不因热切换丢失）。
func (l *loggerSlot) swap(next log.Logger, cleanup func()) {
	if cleanup == nil {
		cleanup = func() {}
	}
	l.setCurrent(next)
	log.SetLogger(next)
	if old := l.cleanup.Swap(&cleanup); old != nil {
		(*old)()
	}
}

// restore 恢复装配前的全局 Logger 并兑现当前生效后端的 cleanup。
//
// 幂等且**有所有权**：只有本槽确实 install 过才动全局表（CompareAndSwap 同时
// 给出「只执行一次」与「只能由装过的那一方执行」）。未装过的槽（比如在阶段 B
// 之前就失败退出的 App）调用它是空操作——否则会把另一个在跑 App 的 Logger 抹成
// 静默。cleanup 的 Swap(nil) 是第二重幂等（并发/重复回滚不二次释放）。
func (l *loggerSlot) restore() {
	if !l.installed.CompareAndSwap(true, false) {
		return // 未装过，或已还原过
	}
	l.setCurrent(l.old)
	log.SetLogger(l.old)
	if old := l.cleanup.Swap(nil); old != nil {
		(*old)()
	}
}

func newCleanupSlots(plan *providerPlan) *cleanupSlots {
	s := &cleanupSlots{
		cleanups:  make(map[api.ResourceKey]*api.Cleanup, len(plan.teardown)),
		order:     plan.teardown,
		name:      plan.effectName,
		loggerKey: plan.loggerNode.Key,
	}
	for _, key := range plan.teardown {
		c := api.Cleanup(nil)
		s.cleanups[key] = &c
	}
	return s
}

// replace 以新 cleanup 替换节点槽位并同步兑现旧钩子（配置协调路径；
// 返回旧钩子的错误，调用方决定是否仅记日志）。
func (s *cleanupSlots) replace(ctx context.Context, key api.ResourceKey, c api.Cleanup) {
	slot := s.cleanups[key]
	if slot == nil {
		return
	}
	old := *slot
	*slot = c
	if old != nil {
		if err := old(ctx); err != nil {
			log.Error(ctx, "appkit node cleanup failed during reconcile", "node", string(key), "error", err)
		}
	}
}

// fill 填充节点槽位（同 Key 只 Build 一次；聚合分支保留给防御性重复填充，
// 后填者先执行）。
func (s *cleanupSlots) fill(key api.ResourceKey, c api.Cleanup) {
	slot := s.cleanups[key]
	if slot == nil || c == nil {
		return
	}
	if *slot == nil {
		*slot = c
		return
	}
	prev := *slot
	*slot = func(ctx context.Context) error {
		if err := c(ctx); err != nil {
			return err
		}
		return prev(ctx)
	}
}

// effectDecls 生成停机 Effect 声明：按停机序逆序注册，回放即停机序（I5）。
//
// AR-1 分层：全部槽位（provider 资源回收）登记为 deferred——它们在 stopAll
// 阶段 5（Dispose 之后）回放，而非阶段 0。此前整槽位进阶段 0，server 排空与
// 钩子期间拿到的是已关闭的资源。
//
// **logger 恢复不在这里**：它由 App 在 Run 退出的最后一刻执行（loggerSlot 由
// App 持有，见 App.closeLogger）。原因是它是唯一「关闭后所有日志都消失」的
// 资源：一旦它先于收尾日志回放，`appkit stopped` 与排在它之后的清理失败日志
// （audit 用 TeardownAfter ["*"] 就排在最后）全部落进恢复后的静默 logger。
// 2026-12-06 的消费者端到端判据实测到了这个形状：退出码 0、有 received
// signal、没有 stopped。收尾日志可见性属于可观测性契约，不是实现细节。
func (s *cleanupSlots) effectDecls() []api.EffectDecl {
	decls := make([]api.EffectDecl, 0, len(s.order))
	for i := len(s.order) - 1; i >= 0; i-- {
		key := s.order[i]
		name := s.name[key]
		if key == s.loggerKey {
			// 停机序里保留 logger 的位置（TeardownAfter 推导要用它），但回放
			// 动作交给 App 的退出路径（App.closeLogger）；这里显式跳过，
			// 不制造「已回放过」的错觉。
			continue
		}
		slot := s.cleanups[key]
		decls = append(decls, api.EffectDecl{
			Name: name,
			Undo: func(ctx context.Context) error {
				if c := *slot; c != nil {
					return c(ctx)
				}
				return nil
			},
			Deferred: true,
		})
	}
	return decls
}

// noopCleanupFn 把 Cleanup 转成无参聚合用闭包（config 层 cleanup 聚合）。
func noopCleanupFn(c api.Cleanup) func() {
	if c == nil {
		return nil
	}
	return func() { _ = c(context.Background()) }
}
