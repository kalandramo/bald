// decl.go 是引擎侧的 Decl 构造与拷贝：Decl 本体（纯数据词汇）住在
// pkg/appkit/api；本文件只有「缺省值」与「声明 → 运行态 App」两条搬运逻辑。
//
// 历史注记：Decl 曾与 App 同居引擎包内（含私有字段）。词汇下沉 api 后，
// 「运行期可变状态不得住进纯数据声明」被彻底执行——原 Decl.variantState
// （变体首次应用基线）搬到 App 私有字段，引擎侧 applyVariantEffects 以显式
// baseline 参数传递（见 variant.go）。
package appkit

import (
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/requestmetrics"
)

// defaultDecl 返回带缺省值的空声明（NewApp 的构造起点；Serve 路径的运行期
// Decl 由 buildRuntimeDecl 显式合成，不经此缺省）；
// 缺省值与旧 New 的结构体字面量逐字段一致：ID 随机实例后缀，元数据默认值，
// 停机预算默认值。EffectTimeout/ComponentTimeout 刻意留 0=未声明，由
// newFromDecl 从 stopTimeout 派生；探针路径同样不预填——空值即「未声明」，由
// WithHealth 置默认）。
func defaultDecl() api.Decl {
	return api.Decl{
		ID:          defaultInstanceID(),
		Name:        "bald-app",
		Version:     "v0.0.0",
		StopTimeout: defaultStopTimeout,
	}
}

// newFromDecl 从声明构造 App（构造期拷贝：引擎消费的运行态字段从 Decl
// 逐字段拷入，运行期追加与并发保护仍归 App 私有字段）。效应账本按声明
// 序入账——运行期 addEffect 在同一账本继续追加，停机按入账逆序回放。
func newFromDecl(d api.Decl) *App {
	// 阶段预算的单一来源：未显式声明的 EffectTimeout/ComponentTimeout 从
	// stopTimeout 派生（见 phaseBudgetFor）。
	budget := phaseBudgetFor(d.StopTimeout)
	a := &App{
		id:           d.ID,
		name:         d.Name,
		version:      d.Version,
		cfgNamespace: d.ConfigNamespace.Value(),
		stopTimeout:  d.StopTimeout,
		registrar:    d.Registrar,
		servers:      d.Servers,
		beforeStart:  d.BeforeStart,
		afterStart:   d.AfterStart,
		beforeStop:   d.BeforeStop,
		afterStop:    d.AfterStop,
		provides:     d.Provides,
		identity:     d.Identity,
		httpHandler:  d.HTTPHandler,
		resources:    make(map[string]any),
		codecs:       d.Codecs,
		metricsRec:   requestmetrics.New(meterNameFor(d.Name)),
		done:         make(chan struct{}),
		startedCh:    make(chan struct{}),
		effects: effectLedger{
			timeout:    orDuration(d.EffectTimeout, budget),
			timeoutSet: d.EffectTimeout > 0,
		},
		components: componentState{
			declared:   d.Components,
			timeout:    orDuration(d.ComponentTimeout, budget),
			timeoutSet: d.ComponentTimeout > 0,
		},
		auditor: auditorSlot{
			sink: d.Auditor,
		},
		reconcile: reconcileState{
			items: make(map[string][]reconItem),
		},
		plan: planState{
			applied:         make(map[api.ResourceKey]string),
			nodeReconcilers: make(map[api.ResourceKey]NodeReconciler),
		},
		args: append([]string(nil), d.Args...),
		cfg: appConfig{
			cfgFile:          d.ConfigFile,
			remote:           d.RemoteConfig,
			layers:           d.ConfigLayers,
			env:              d.Env,
			watchFile:        d.WatchConfigFile,
			onChange:         d.OnConfigChange,
			bindings:         d.Binds,
			strictContract:   d.StrictContract,
			businessSections: d.BusinessSections,
		},
	}
	if len(d.Effects) > 0 {
		a.effects.entries = make([]effectEntry, len(d.Effects))
		for i, e := range d.Effects {
			a.effects.entries[i] = effectEntry{name: e.Name, undo: e.Undo, deferred: e.Deferred}
		}
	}
	if len(d.Requires) > 0 {
		a.requires = make([]requirement, len(d.Requires))
		for i, r := range d.Requires {
			a.requires[i] = requirement{component: r.Component, caps: r.Caps}
		}
	}
	if len(d.KeyWatches) > 0 {
		a.keyWatch.watchers = make([]keyWatcher, len(d.KeyWatches))
		for i, w := range d.KeyWatches {
			a.keyWatch.watchers[i] = keyWatcher{key: w.Key, fn: w.Fn}
		}
	}
	if len(d.Reconciles) > 0 {
		a.reconcile.reconcilers = make([]reconciler, len(d.Reconciles))
		for i, r := range d.Reconciles {
			a.reconcile.reconcilers[i] = reconciler{name: r.Name, fn: r.Fn}
		}
	}
	return a
}
