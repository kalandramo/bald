// reconcile.go 实现期望态 diff-apply 协调器
// （见 docs/devel/zh-CN/应用框架设计.md；与 Kubernetes declarative
// reconcile 循环同型）。
//
// key 级订阅（OnKeyChange）是**事件驱动**：框架告诉你「key 从 A 变 B」，业务自己决定
// 怎么响应。协调器是**状态驱动**：业务只声明「期望是什么样」，框架拿期望态与实际态
// 做差集，只增/删/改差异部分，反复执行直到收敛。
//
// 核心差异是**收敛性**：事件模型下连续变更/部分失败/乱序会留下中间态，业务回调
// 要自己兜底；状态模型下每次协调都重读两边再 diff，失败不回滚、下次重试自然补齐
// ——即 Kubernetes controller 挂了重启也能继续收敛的原理。
//
// 典型用法（审计后端热切换，无需重启）：
//
//	app := appkit.NewApp(
//	    mech.Reconcile("audit.backends", func(ctx context.Context, r *appkit.ReconcileCtx) error {
//	        want := parseBackends(r.StringSlice("audit.backends")) // 期望态
//	        // 新增：期望有、实际无
//	        for _, name := range want {
//	            if !r.Has(name) {
//	                if err := r.Mount(ctx, name, factory(name)); err != nil {
//	                    return err // 失败不回滚，下次协调继续收敛
//	                }
//	            }
//	        }
//	        // 移除：实际有、期望无
//	        for _, name := range r.Mounted() {
//	            if !wantSet[name] {
//	                if err := r.Unmount(ctx, name); err != nil {
//	                    return err
//	                }
//	            }
//	        }
//	        return nil
//	    }),
//	    ...
//	)
//
// 导出构造面在 pkg/appkit/mech（mech.Reconcile）；本文件的未导出
// reconcileOpt 是引擎透传与包内测试共用的写入面。ReconcileCtx/ReconcileFunc
// 与协调引擎（runReconcilers 等）归 appkit——接收者方法与引擎私有状态。
package appkit

import (
	"context"
	"fmt"
	"sync"

	"github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/audit"
)

// reconcileState 封装 R1-2 期望态协调器的注册表与实际态归属跟踪。
type reconcileState struct {
	mu          sync.RWMutex
	reconcilers []reconciler
	items       map[string][]reconItem // reconciler 名 → 其管理的组件（实际态）

	// serialMu 是**协调轮次**的串行锁（ADR-0003 的「整轮串行」裁决落地）。
	//
	// 为什么需要它（而不是只靠各自的入口锁）：协调有三条入口，锁语义各不相同——
	// 配置变更经 hotReload.mu 全程持锁跑；keywatch 包装层在**锁外**又跑一次；
	// 导出的 ReconcileNow 不持任何锁。三条路径都能落到同一个协调器 fn 上，
	// 于是同一个节点可被两次协调重入（候选两次 Start、停旧停错实例）。
	//
	// 锁序单向（hotReload.mu → serialMu）；协调器 fn 内部不得再触发协调。
	serialMu sync.Mutex
}

// ReconcileFunc 的执行形状归词汇层（api.ReconcileFunc，入参是本包的
// *ReconcileCtx——它实现 api.Reconciler）。幂等约定：任意时刻重复调用都朝
// 同一终态收敛，且中间失败后再次调用能继续补齐。

// reconciler 是一个期望态协调器。
type reconciler struct {
	name string
	fn   api.ReconcileFunc
}

// ReconcileCtx 是协调函数的上下文：暴露期望态读取（Settings）与实际态操作（挂载集合）。
type ReconcileCtx struct {
	// settings 是期望态（配置）：本次协调开始时的配置快照（深拷贝，只读）。
	// 一次协调内取值一致；跨协调由框架取最新快照。经 Settings() 方法读取
	// （api.Reconciler 表面）。
	settings map[string]any

	// name 是本协调器的注册名（日志/审计定位用）。
	name string

	app *App
}

// Name 返回本协调器的注册名（api.Reconciler）。
func (r *ReconcileCtx) Name() string { return r.name }

// Settings 返回本次协调的期望态快照（api.Reconciler）。
func (r *ReconcileCtx) Settings() map[string]any { return r.settings }

// 编译期断言：协调上下文满足词汇层的 Reconciler 表面。
var _ api.Reconciler = (*ReconcileCtx)(nil)

// String 读取期望态中点路径的字符串值（缺失/nil → ""，标量 → 字符串化）。
// 薄委托 config.At + config.String（点路径读取与标量字符串化是
// 配置装载层的值语义，实现体归 bootstrap/config，appkit 只留接收者方法）。
func (r *ReconcileCtx) String(key string) string {
	v, ok := config.At(r.settings, key)
	if !ok {
		return ""
	}
	return config.String(v)
}

// StringSlice 读取期望态中点路径的字符串列表：支持 []string、[]any（yaml 列表）
// 与逗号分隔的字符串；缺失/空值返回 nil。薄委托 config.StringList（语义与
// 之完全一致——ParseStringList 的实现体已随职责边界落点迁出 appkit）。
func (r *ReconcileCtx) StringSlice(key string) []string {
	v, ok := config.At(r.settings, key)
	if !ok {
		return nil
	}
	return config.StringList(v)
}

// Mounted 返回当前实际已挂载、由本协调器管理的组件名（有序，与挂载序一致）。
// 用于「实际有、期望无」的移除判定。
func (r *ReconcileCtx) Mounted() []string {
	return r.app.reconMounted(r.name)
}

// Has 判断本协调器名下是否已挂载 name。
func (r *ReconcileCtx) Has(name string) bool {
	_, ok := r.app.reconGet(r.name, name)
	return ok
}

// Mount 挂载一个由本协调器管理的组件（记入归属，供下次 diff）。
// 语义与 App.MountComponent 一致（Start + 纳入停机序列 + mount 审计事件）。
func (r *ReconcileCtx) Mount(ctx context.Context, name string, c api.Component) error {
	return r.app.reconMount(ctx, r.name, name, c)
}

// Unmount 卸载本协调器名下的组件（移除 + Dispose + unmount 审计事件）。
func (r *ReconcileCtx) Unmount(ctx context.Context, name string) error {
	return r.app.reconUnmount(ctx, r.name, name)
}

// NewReconcileCtx 构造一个协调上下文，供测试或「手动触发协调」使用（正常路径下
// 由 runReconcilers 内部构造，无需调用方关心）。测试装置用 NewHarness 构造
// 运行态 App 后，配合本函数显式注入期望态快照驱动协调逻辑（见 harness.go）。
func NewReconcileCtx(app *App, name string, settings map[string]any) *ReconcileCtx {
	return &ReconcileCtx{settings: settings, name: name, app: app}
}

// ReconcileNow 立即执行一次全量协调（按注册序）。供测试与「配置变更后手动触发」
// 使用；配置 watch 触发路径见 runReconcilers（经 OnConfigChange 包裹）。
func (a *App) ReconcileNow(ctx context.Context) {
	a.runReconcilers(ctx)
}

// runReconcilers 顺序执行全部协调器，单个失败仅记日志（收敛语义：下次补齐）。
// 每次协调整体取一次配置快照，保证单个协调内期望态一致。
func (a *App) runReconcilers(ctx context.Context) {
	var settings map[string]any
	if a.cfg.store != nil {
		settings = a.cfg.store.Settings()
	}
	a.runReconcilersWith(ctx, settings)
}

// runReconcilersWith 以给定期望态快照执行协调（测试/手动注入用；正常路径走
// runReconcilers 由配置仓库取快照）。
func (a *App) runReconcilersWith(ctx context.Context, settings map[string]any) {
	// 轮次串行：三条入口（配置变更 / keywatch / ReconcileNow）都会落到这里，
	// 同一节点被两次协调重入会造出「两个候选同时在役」或「停旧停错实例」。
	// 代价是一轮协调的时长（典型 Mount/Unmount 毫秒级），换来的是可预测的
	// 「任何时刻至多一轮协调在跑」。
	a.reconcile.serialMu.Lock()
	defer a.reconcile.serialMu.Unlock()

	a.reconcile.mu.RLock()
	rs := append([]reconciler(nil), a.reconcile.reconcilers...)
	a.reconcile.mu.RUnlock()

	for _, rc := range rs {
		r := &ReconcileCtx{settings: settings, name: rc.name, app: a}
		err := rc.fn(ctx, r)
		if err != nil {
			log.Error(ctx, "appkit reconcile failed", "reconciler", rc.name, "error", err)
		}
		// 成功与失败都留审计痕迹（收敛语义：失败也是可观测状态，下次补齐）。
		a.auditReconcile(ctx, "reconcile", rc.name, err)
	}
}

// ---- 协调器归属跟踪（实际态） ----

// reconMounted 返回协调器 name 名下已挂载的组件名（挂载序）。
func (a *App) reconMounted(recon string) []string {
	a.reconcile.mu.RLock()
	defer a.reconcile.mu.RUnlock()
	names := make([]string, 0, len(a.reconcile.items[recon]))
	for _, it := range a.reconcile.items[recon] {
		names = append(names, it.name)
	}
	return names
}

// reconGet 取协调器名下的组件实例。
func (a *App) reconGet(recon, name string) (api.Component, bool) {
	a.reconcile.mu.RLock()
	defer a.reconcile.mu.RUnlock()
	for _, it := range a.reconcile.items[recon] {
		if it.name == name {
			return it.comp, true
		}
	}
	return nil, false
}

// reconMount 挂载并记入协调器归属（幂等：同名已挂载返回错误，避免重复）。
func (a *App) reconMount(ctx context.Context, recon, name string, c api.Component) error {
	if c == nil {
		return fmt.Errorf("appkit: reconcile mount %s: nil component", name)
	}
	// 组件名必须与归属条目名一致：归属表与停机序列是**两套键**（前者业务名、
	// 后者组件名），不一致时 unmount 会「表里删了、序列里找不到」——卸载
	// 静默无效、协调器以为已停而实例仍在跑。入口拦下，不让这种用法存在。
	if c.Name() != name {
		return fmt.Errorf("appkit: reconcile mount %s: component Name() is %q; it must equal the item name (the ownership table and the component registry are keyed differently)", name, c.Name())
	}
	// 先挂载（Start + 审计），成功后才记入归属——保证归属表与实际挂载一致。
	if err := a.MountComponent(ctx, c); err != nil {
		return fmt.Errorf("appkit: reconcile mount %s: %w", name, err)
	}
	a.reconcile.mu.Lock()
	a.reconcile.items[recon] = append(a.reconcile.items[recon], reconItem{name: name, comp: c})
	a.reconcile.mu.Unlock()
	return nil
}

// reconUnmount 卸载并移除归属（幂等：不存在返回错误）。
func (a *App) reconUnmount(ctx context.Context, recon, name string) error {
	a.reconcile.mu.Lock()
	items := a.reconcile.items[recon]
	idx := -1
	for i, it := range items {
		if it.name == name {
			idx = i
			break
		}
	}
	if idx < 0 {
		a.reconcile.mu.Unlock()
		return fmt.Errorf("appkit: reconcile unmount %s: not mounted", name)
	}
	owned := items[idx].comp
	a.reconcile.items[recon] = append(items[:idx:idx], items[idx+1:]...)
	a.reconcile.mu.Unlock()

	// 按**归属表里那个实例**卸载，不是按名字：名字在停机序列里可能对应多个
	// 实例（MountComponent 不拒绝重名），按名字会停错别人或报 not mounted
	// 而让本组件悬在序列里跑。
	// 卸载失败不恢复归属（组件已 Dispose 或未挂载）；下次协调按实际态重新判定。
	return a.unmountComponentInstance(ctx, owned)
}

// reconReplace 换芯一个组件（ADR-0003 五步，固定为引擎实现，不是业务约定）：
//
//	1 候选构建（Start 候选，不摘旧引用）
//	2 候选健康检查（组件自证：实现 HealthChecker 才检查，未实现即 Start 成功即健康）
//	3 原子切引用（归属表单点替换：读侧要么全旧要么全新）
//	4 停旧（Dispose 走既有停机预算）
//	5 更新基线（由调用方落账：applyPlanChange 的 setAppliedHash）
//
// 关键不变式：第 1–3 步任何一步失败，旧实例继续服务——配置变更失败不能造成
// 「配置已更新、资源半更新」的状态。第 4 步失败按停机语义记账，不回滚切换
// （引用已换，回滚会造成第二次切换）；基线更新只在第 5 步，此前失败 Drift
// 如实报 Stale，下次变更重试。
//
// 没有在役实例时退化为 Mount：首挂载没有「旧」可换，五步里的 2–4 无对象。
func (a *App) reconReplace(ctx context.Context, recon, name string, c api.Component) error {
	if c == nil {
		return fmt.Errorf("appkit: reconcile replace %s: nil component", name)
	}
	if !a.running.Load() {
		return ErrNotRunning
	}
	old, ok := a.reconGet(recon, name)
	if !ok {
		return a.reconMount(ctx, recon, name, c)
	}

	// 1) 候选构建：Start 候选并纳入停机序列（MountComponent 的既有语义），
	//    但归手表仍指向旧实例——「挂上了」不等于「已接管」。
	if err := a.MountComponent(ctx, c); err != nil {
		return fmt.Errorf("appkit: reconcile replace %s: build candidate: %w", name, err)
	}

	// 2) 候选健康检查：组件自证。失败时完整 Dispose 候选（无残骸），旧实例
	//    继续服务——UnmountComponent 是 LIFO，找到的正是刚挂载的候选。
	//
	// 超时预算独立于 ctx：协调调用方传入的 ctx 是整轮预算（长），健康检查
	// 只是其中一步，给它正确的独立上界才能保证「一次失败的候选不拖慢整轮
	// 收敛」。组件经 HealthCheckTimeouter 声明预算，缺省用引擎常量。
	if hc, isChecker := c.(api.HealthChecker); isChecker {
		timeout := defaultHealthCheckTimeout
		if t, ok := c.(api.HealthCheckTimeouter); ok {
			if d := t.HealthCheckTimeout(); d > 0 {
				timeout = d
			}
		}
		hcCtx, cancel := context.WithTimeout(ctx, timeout)
		if err := hc.HealthCheck(hcCtx); err != nil {
			cancel()
			// 按实例回滚候选（不按名字）：同名共存时按名字可能摘掉别人的在役
			// 实例。候选是本函数刚挂的，实例指针就在手里。
			if derr := a.unmountComponentInstance(ctx, c); derr != nil {
				log.Error(ctx, "appkit: replace candidate dispose failed", "component", name, "error", derr)
			}
			return fmt.Errorf("appkit: reconcile replace %s: candidate health check: %w", name, err)
		}
		cancel()
	}

	// 3) 原子切引用：归属表单点替换。此后漂移、Mounted() 读到的都是新实例。
	//
	// 「停机在途」屏障（ADR-0003 并发不变量的落地）：组件系统一旦进入销毁
	// （disposed=true，由 disposeComponents 在本锁内置位），候选可能已被停机
	// 快照捕获并 Dispose——此时再切引用就是把归属表指向一个已死实例，而停旧
	// 那一步也会因为条目已被出队而报「not mounted」（正常停机被记成故障）。
	// 所以切引用与销毁互斥：要么引用先切（销毁随后扫到新实例），要么拒绝切。
	// 锁序与 reconMount/MountComponent 一致（components.mu → reconcile.mu）。
	a.components.mu.Lock()
	if a.components.disposed {
		a.components.mu.Unlock()
		return fmt.Errorf("appkit: reconcile replace %s: component system is disposing (shutdown in progress); reference left on the previous instance", name)
	}
	a.reconcile.mu.Lock()
	items := a.reconcile.items[recon]
	for i := range items {
		if items[i].name == name {
			items[i].comp = c
			break
		}
	}
	a.reconcile.mu.Unlock()
	a.components.mu.Unlock()

	// 4) 停旧：按**实例身份**停（old 是切引用前从归属表取出的旧实例），失败只
	//    记账不回滚。
	//
	//    为什么不用名字：停旧必须精确指向旧实例。名字在停机序列里可能对应多个
	//    实例（同名共存被 MountComponent 允许），于是「停同名最早者」会停在别人
	//    家的在役组件，「停同名最新者（LIFO）」会停掉刚挂上的候选——两个方向都
	//    能翻车。实例身份没有歧义，也不再需要按名分支。
	if err := a.unmountComponentInstance(ctx, old); err != nil {
		log.Error(ctx, "appkit: replace old instance unmount failed (reference already switched)",
			"component", name, "error", err)
	}

	// 5) 基线：调用方（applyPlanChange）在返回 nil 后落账摘要。
	return nil
}

// Replace 换芯本协调器名下的组件（语义见 reconReplace：五步由引擎实现，
// 失败时旧实例继续服务）。
func (r *ReconcileCtx) Replace(ctx context.Context, name string, c api.Component) error {
	return r.app.reconReplace(ctx, r.name, name, c)
}

// auditReconcile 旁路发出协调审计事件（与运行期挂载/卸载同源，Object="reconciler"；
// 后端经 resolveAuditor 单一解析，与请求级审计同源）。
func (a *App) auditReconcile(ctx context.Context, action, name string, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Error(ctx, "appkit reconcile audit panicked", "panic", r)
		}
	}()
	subject, tenant := "", ""
	if a.identity != nil {
		subject, tenant = a.identity(ctx)
	}
	ev := audit.AuditEvent{
		Subject:  subject,
		TenantID: tenant,
		Object:   "reconciler",
		Action:   action,
		Result:   audit.ResultAllow,
		Meta:     map[string]any{"reconciler": name},
	}
	if err != nil {
		ev.Result = audit.ResultError
		ev.Error = err.Error()
	}
	a.resolveAuditor().Record(ctx, ev)
}

// reconItem 是协调器归属表条目。
type reconItem struct {
	name string
	comp api.Component
}
