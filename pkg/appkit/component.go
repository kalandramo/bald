// component.go 实现 Server ⊂ Component 的生命周期契约
// （见 docs/devel/zh-CN/应用框架设计.md）。
//
// 背景：trace provider、metrics exporter、审计后端、缓存连接池等进程内
// 基础设施若是散装全局（Setup + 手工 BeforeStop flush），忘挂 BeforeStop
// 就丢数据（trace 退出前
// 必须 shutdown 否则丢尾批 span）。组件契约把它们统一为有生命周期的实体，与 servers
// 一起纳入 appkit 编排：顺序 Start（注册序=依赖建立序）、逆序 Dispose（停机
// 对称）、panic 隔离、独立超时——「trace 忘 flush 丢批」从文档知识变成结构保证。
//
// Component 与效应账本互补：账本管全局注册表的逆操作（低级、细粒度），
// 组件管实例生命周期（高级、结构化）。典型用法：
//
//	traceShutdown, _ := trace.Setup(...)
//	app := appkit.NewApp(
//	    mech.Components(mech.ComponentFunc("trace.provider", traceShutdown)),
//	    ...
//	)
//
// 导出构造面在 pkg/appkit/mech（mech.Components/mech.ComponentFunc/
// mech.ComponentTimeout）；本文件的未导出 componentsOpt/
// componentTimeoutOpt 是引擎透传与包内测试共用的写入面。Component 接口与
// 引擎（startComponents/disposeComponents/MountComponent）归 appkit——
// Decl.Components 的消费方，且 mech 单向 import appkit。
package appkit

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// componentState 封装 C1/A1 进程内组件的装配声明、已启动序列、停机销毁标记与独立超时。
type componentState struct {
	mu       sync.Mutex
	declared []api.Component
	started  []api.Component
	disposed bool
	// timeout 是组件 Start/Dispose 的独立预算；timeoutSet 区分显式声明与派生
	// 值，语义同 effectLedger.timeoutSet（S-3）。
	timeout    time.Duration
	timeoutSet bool
}

// wrapComponentStartErr 统一组件启动失败的错误包裹（startComponents 与
// MountComponent 共用——E11 收敛，错误文案单一真相源）。
func wrapComponentStartErr(name string, err error) error {
	return fmt.Errorf("appkit: component %q start: %w", name, err)
}

// startComponents 顺序启动全部组件；任一失败则由调用方经 stopAll 逆序 Dispose
// 已启动组件（started 跟踪保证只处理成功 Start 过的，幂等）。
func (a *App) startComponents(ctx context.Context) error {
	for _, c := range a.components.declared {
		if err := a.runHook(ctx, a.components.timeout, "component:"+c.Name()+":start", c.Start); err != nil {
			return wrapComponentStartErr(c.Name(), err)
		}
		a.components.mu.Lock()
		a.components.started = append(a.components.started, c)
		a.components.mu.Unlock()
		a.markAppliedByKey(api.ResourceKey("component." + c.Name()))
		log.Info(ctx, "appkit component started", "component", c.Name())
	}
	return nil
}

// disposeComponents 逆序 Dispose 全部已启动组件（幂等：处理完清空 started，
// 重复调用无副作用）。单个组件超时或 panic 仅记日志，不中断其余销毁（旁路语义，
// 与审计/效应撤销一致）。
//
// 运行期挂载的竞态闭环：置位 disposed（锁内）后才快照销毁——此后 MountComponent 被
// 拒绝（并回滚其 Start），保证销毁后不再有组件逃逸出停机序列。
func (a *App) disposeComponents(parent context.Context) {
	a.components.mu.Lock()
	if a.components.disposed {
		a.components.mu.Unlock()
		return
	}
	a.components.disposed = true
	started := a.components.started
	a.components.started = nil
	a.components.mu.Unlock()

	// 停机开始后归属表不再有业务含义：组件即将全部 Dispose，留着就是一组悬挂
	// 引用（Mounted()/Drift 能在停机过程中读到已死实例）。与 replace 的切引用
	// 屏障互补——那里拒绝「disposed 后再改归属」，这里清掉既有归属。
	// 锁序 components.mu → reconcile.mu，与 mount/replace 同向（单向）。
	a.reconcile.mu.Lock()
	clear(a.reconcile.items)
	a.reconcile.mu.Unlock()

	for i := len(started) - 1; i >= 0; i-- {
		c := started[i]
		if err := a.runHook(parent, a.components.timeout, "component:"+c.Name()+":dispose", c.Dispose); err != nil {
			log.Error(parent, "appkit component dispose failed", "component", c.Name(), "error", err)
		}
	}
}
