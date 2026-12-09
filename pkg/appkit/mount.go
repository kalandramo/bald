// mount.go 实现运行时可逆挂载（见 docs/devel/zh-CN/应用框架设计.md；
// agent-native 的最小前置，也是期望态 diff-apply 的底层支撑）。
//
// 设计（对照论文时间可组合性在运行期的延伸）：
//   - mech.Registry[T].Mount/Unmount：
//     装配期 Register（不可逆、冲突报错）的**运行期对偶**——可逆挂载、
//     undo 幂等。两个语义必须分开：装配期错误
//     应 fail-fast（panic 合理），运行期变更必须可回滚（效应账本语义）。
//   - App.MountComponent/UnmountComponent：把组件生命周期扩展到运行期——
//     挂载即 Start 并纳入停机序列（stopAll 阶段 4 逆序 Dispose），卸载即移除并
//     立即 Dispose。管理面热插拔、agent 工具挂载共用此原语。
//   - 运行时重组天然一条审计事件（§6.2 自修改审计）：AuditEvent{Object:"component",
//     Action:"mount"/"unmount", Subject:ctx 中的管理面身份}，旁路不阻断。
//
// 典型管理面用法：
//
//	func mountHandler(app *appkit.App) gin.HandlerFunc {
//	    return func(c *gin.Context) {
//	        comp := newComponentFromRequest(c)
//	        if err := app.MountComponent(c.Request.Context(), comp); err != nil {
//	            c.JSON(500, ...); return
//	        }
//	        // 请求 ctx 的业务身份经 Identity 端口取值 → 审计事件携带 subject
//	    }
//	}
package appkit

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/audit"
)

// auditorSlot 封装 appkit 自身审计事件 sink 及来源标记（显式注入优先于契约产物）。
type auditorSlot struct {
	mu           sync.RWMutex
	sink         audit.Auditor
	fromContract bool
}

// ErrNotRunning 表示 App 尚未运行（Run 之前）或已退出——运行期原语仅可在
// Run 存活期间使用。
var ErrNotRunning = errors.New("appkit: app not running")

// errComponentsDisposed 表示组件系统已进入停机销毁（stopAll 阶段 4 执行后），
// 不再接受新的挂载。
var errComponentsDisposed = errors.New("appkit: components already disposed")

// ---- App：运行期组件热插拔 ----

// MountComponent 运行中动态挂载组件：立即 Start 并纳入停机序列（stopAll 阶段 4
// 逆序 Dispose，顺序=挂载序）。管理面热插拔/agent 工具挂载的承载原语；装配期
// 静态组件用 Components Option。
//
// 产生一条 mount 审计事件（Subject 经身份端口 Identity 取 ctx 业务身份，
// 缺省空——管理面 handler 声明 Identity 适配即可带上身份），审计旁路不阻断挂载。
//
// 竞态闭环：组件系统停机销毁（阶段 4）开始后拒绝新挂载；若销毁与挂载并发竞争，
// 挂载方的 Start 会随之回滚 Dispose——保证「挂载失败 = 无副作用」。
func (a *App) MountComponent(ctx context.Context, c api.Component) error {
	if !a.running.Load() {
		return ErrNotRunning
	}
	if c == nil {
		return errors.New("appkit: MountComponent: nil component")
	}
	if err := a.runHook(ctx, a.components.timeout, "component:"+c.Name()+":start", c.Start); err != nil {
		return wrapComponentStartErr(c.Name(), err)
	}

	a.components.mu.Lock()
	if a.components.disposed {
		a.components.mu.Unlock()
		// 组件系统已销毁：回滚本次 Start，保持挂载失败=无副作用。
		_ = a.runHook(ctx, a.components.timeout, "component:"+c.Name()+":rollback", c.Dispose)
		return errComponentsDisposed
	}
	a.components.started = append(a.components.started, c)
	a.components.mu.Unlock()

	log.Info(ctx, "appkit component mounted", "component", c.Name())
	a.auditComponent(ctx, "mount", c.Name())
	return nil
}

// UnmountComponent 运行中卸载组件：从停机序列移除并立即 Dispose（此后 stopAll
// 不再触碰）。卸载最新挂载的同名条目（LIFO）；未挂载返回错误。
// Dispose 失败仅记日志——组件已从序列移除，维持卸载结果（旁路语义）。
//
// **同名共存时它是二义的**（MountComponent 不拒绝重名）。手里持有具体实例时请
// 用 unmountComponentInstance（协调器与 Replace 都走那条）；本方法服务「只有名字」
// 的调用面（如管理面按名摘组件）。
func (a *App) UnmountComponent(ctx context.Context, name string) error {
	if !a.running.Load() {
		return ErrNotRunning
	}
	a.components.mu.Lock()
	idx := -1
	for i := len(a.components.started) - 1; i >= 0; i-- {
		if a.components.started[i].Name() == name {
			idx = i
			break
		}
	}
	if idx < 0 {
		a.components.mu.Unlock()
		return fmt.Errorf("appkit: component %q not mounted", name)
	}
	c := a.components.started[idx]
	a.components.started = append(a.components.started[:idx], a.components.started[idx+1:]...)
	a.components.mu.Unlock()

	if err := a.runHook(ctx, a.components.timeout, "component:"+name+":dispose", c.Dispose); err != nil {
		log.Error(ctx, "appkit component unmount dispose failed", "component", name, "error", err)
	}
	log.Info(ctx, "appkit component unmounted", "component", name)
	a.auditComponent(ctx, "unmount", name)
	return nil
}

// unmountComponentInstance 按**实例身份**卸载一个具体组件（`==` 定位，非按名）。
//
// 为什么需要这条路径：按名字找实例在「同名多实例共存」时是二义的——
// MountComponent 不拒绝重名（同名共存是被支持的状态），于是 LIFO 会取到最后
// 挂上的那个、取首会取到最早的那个，都可能不是调用方手里那个实例。
// 换芯停旧（Replace）与协调器卸载都必须精确指向**自己手里**的实例：前者停错
// 就等于停掉了另一个条目的在役组件（ADR-0003 的不变量），后者会「表里删了、
// 实际没停」。
//
// 语义与 UnmountComponent 一致：出队 + Dispose（失败仅记账，旁路）+ 审计。
func (a *App) unmountComponentInstance(ctx context.Context, c api.Component) error {
	if !a.running.Load() {
		return ErrNotRunning
	}
	if c == nil {
		return errors.New("appkit: unmount component: nil component")
	}
	name := c.Name()
	a.components.mu.Lock()
	idx := -1
	for i := 0; i < len(a.components.started); i++ {
		if a.components.started[i] == c {
			idx = i
			break
		}
	}
	if idx < 0 {
		a.components.mu.Unlock()
		return fmt.Errorf("appkit: component %q (instance %p) not mounted", name, c)
	}
	a.components.started = append(a.components.started[:idx], a.components.started[idx+1:]...)
	a.components.mu.Unlock()

	if err := a.runHook(ctx, a.components.timeout, "component:"+name+":dispose", c.Dispose); err != nil {
		log.Error(ctx, "appkit component unmount dispose failed", "component", name, "error", err)
	}
	log.Info(ctx, "appkit component unmounted", "component", name)
	a.auditComponent(ctx, "unmount", name)
	return nil
}

// ListComponents 返回当前纳入停机序列的组件名（装配期 + 运行期挂载的合集，
// 按启动/挂载序排列），供管理面观测端点使用。
func (a *App) ListComponents() []string {
	a.components.mu.Lock()
	defer a.components.mu.Unlock()
	names := make([]string, 0, len(a.components.started))
	for _, c := range a.components.started {
		names = append(names, c.Name())
	}
	return names
}

// resolveAuditor 返回 appkit 自身审计事件的接收后端，解析顺序固定为：
// 显式注入（auditorOpt）→ 契约 audit 段产物（storeProduct 兜底写入）→ Nop。
// 永不返回 nil。
func (a *App) resolveAuditor() audit.Auditor {
	if aud := a.auditorValue(); aud != nil {
		return aud
	}
	return audit.NopAuditor()
}

// auditorValue 是审计后端字段的内部读取口（测试断言类型/来源时使用；
// 业务取 sink 请走 resolveAuditor，它保证永不返回 nil）。
func (a *App) auditorValue() audit.Auditor {
	a.auditor.mu.RLock()
	defer a.auditor.mu.RUnlock()
	return a.auditor.sink
}

// installContractAuditor 写入契约 audit 段产物：显式注入（fromContract
// 为 false）优先，协调替换只在现有 sink 来自契约或尚未注入时生效。
//
// 例外：显式注入的是 *DynamicAuditor 时，代理本身是长期存活的句柄，契约产物的
// 刷新应落到其当前目标（Store）而非替换指针——否则已构造期快照该代理的中间件
// 会继续持有旧句柄，审计段热切换失效。保留 fromContract=false 标记，
// 维持「显式注入优先」的语义（被刷新的只是代理目标，不是代理本身）。
func (a *App) installContractAuditor(aud audit.Auditor) {
	a.auditor.mu.Lock()
	defer a.auditor.mu.Unlock()
	if dyn, ok := a.auditor.sink.(*DynamicAuditor); ok {
		dyn.Store(aud)
		return
	}
	if a.auditor.sink == nil || a.auditor.fromContract {
		a.auditor.sink = aud
		a.auditor.fromContract = true
	}
}

// setAuditor 直设 sink（装配期测试/显式注入路径），fromContract 标记来源。
func (a *App) setAuditor(aud audit.Auditor, fromContract bool) {
	a.auditor.mu.Lock()
	defer a.auditor.mu.Unlock()
	a.auditor.sink = aud
	a.auditor.fromContract = fromContract
}

// auditComponent 旁路发出一条运行时重组审计事件（§6.2 自修改审计原语）：
// Subject/TenantID 经身份端口（Identity Option；缺省空身份——appkit 不
// import pkg/authn）；Auditor panic/错误仅记日志，绝不阻断挂载/
// 卸载本身（与审计中间件 recordSafely 同一纪律）。
func (a *App) auditComponent(ctx context.Context, action, name string) {
	defer func() {
		if r := recover(); r != nil {
			log.Error(ctx, "appkit component audit panicked", "panic", r)
		}
	}()
	subject, tenant := "", ""
	if a.identity != nil {
		subject, tenant = a.identity(ctx)
	}
	a.resolveAuditor().Record(ctx, audit.AuditEvent{
		Subject:  subject,
		TenantID: tenant,
		Object:   "component",
		Action:   action,
		Result:   audit.ResultAllow,
		Meta:     map[string]any{"component": name},
	})
}
