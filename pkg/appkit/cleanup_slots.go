// 清理槽位域（ADR-8 拆分自 bootstrap.go）：cleanupSlots 是阶段 B 产物的
// cleanup 账本——同键 replace（热更换芯）/ fill（首发）/ effects（停机 Effect
// 回放）；storeProduct 系列把 Provider 产物按顶层段落进资源面并落槽。
package appkit

import (
	"context"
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
}

// install 装入阶段 A 默认 Logger 并保存装配前的全局 Logger 与初始释放钩子。
func (l *loggerSlot) install(boot log.Logger, cleanup func()) {
	l.old = log.GetLogger()
	if cleanup == nil {
		cleanup = func() {}
	}
	l.cleanup.Store(&cleanup)
	log.SetLogger(boot)
}

// swap 原子切换全局 Logger 并同步兑现旧后端 cleanup（先切句柄、再冲刷旧缓冲，
// 保证带缓冲后端的尾批不因热切换丢失）。
func (l *loggerSlot) swap(next log.Logger, cleanup func()) {
	if cleanup == nil {
		cleanup = func() {}
	}
	log.SetLogger(next)
	if old := l.cleanup.Swap(&cleanup); old != nil {
		(*old)()
	}
}

// restore 恢复装配前的全局 Logger 并兑现当前生效后端的 cleanup（幂等：Swap(nil)
// 保证并发/重复回滚不二次释放）。
func (l *loggerSlot) restore() {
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

// effectDecls 生成停机 Effect 声明：按停机序逆序注册，回放即停机序（I5）。logger
// 槽位特供 bootstrap-logger——恢复装配前全局 Logger 并兑现最新后端 cleanup
// （热更重建原子换槽的钩子在此收口）。
//
// AR-1 分层：全部槽位（provider 资源回收 + logger 恢复）登记为 deferred——
// 它们在 stopAll 阶段 5（Dispose 之后）回放，而非阶段 0。此前整槽位进阶段 0，
// server 排空与钩子期间拿到的是已关闭的资源；logger 恢复后 stop/Dispose 的
// 失败日志全部落进恢复前的静默 logger。分区回放保持槽位间相对顺序不变。
func (s *cleanupSlots) effectDecls(logSlot *loggerSlot) []api.EffectDecl {
	decls := make([]api.EffectDecl, 0, len(s.order))
	for i := len(s.order) - 1; i >= 0; i-- {
		key := s.order[i]
		name := s.name[key]
		if key == s.loggerKey {
			decls = append(decls, api.EffectDecl{
				Name: name,
				Undo: func(context.Context) error {
					logSlot.restore()
					return nil
				},
				Deferred: true,
			})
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
