package appkit

// mech_opts_test.go 收拢包内单测使用的机制层 Option 写入辅助。
// 生产代码的导出构造面在 pkg/appkit/mech（mech.Effect/Provides/Components/...）；
// 本包单测因不能反向 import pkg/appkit/mech 而保留这些包内测试辅助，不再混入生产文件。

import (
	"context"
	"time"

	"github.com/kalandramo/bald/pkg/audit"
)

func effectOpt(name string, undo func(ctx context.Context) error) Option {
	return optionFunc(func(d *Decl) { d.Effects = append(d.Effects, EffectDecl{Name: name, Undo: undo}) })
}

// deferredEffectOpt 登记一条资源回收类效应（AR-1 分层：停机阶段 5，Dispose 之后逆序回放）。
func deferredEffectOpt(name string, undo func(ctx context.Context) error) Option {
	return optionFunc(func(d *Decl) {
		d.Effects = append(d.Effects, EffectDecl{Name: name, Undo: undo, Deferred: true})
	})
}

func effectTimeoutOpt(d time.Duration) Option {
	return optionFunc(func(decl *Decl) { decl.EffectTimeout = d })
}

func providesOpt(caps ...string) Option {
	return optionFunc(func(d *Decl) { d.Provides = append(d.Provides, caps...) })
}

func requiresOpt(component string, caps ...string) Option {
	return optionFunc(func(d *Decl) { d.Requires = append(d.Requires, RequireDecl{Component: component, Caps: caps}) })
}

func componentsOpt(comps ...Component) Option {
	return optionFunc(func(d *Decl) { d.Components = append(d.Components, comps...) })
}

func componentTimeoutOpt(d time.Duration) Option {
	return optionFunc(func(decl *Decl) { decl.ComponentTimeout = d })
}

func onKeyChangeOpt(key string, fn func(old, new string)) Option {
	return optionFunc(func(d *Decl) { d.KeyWatches = append(d.KeyWatches, KeyWatchDecl{Key: key, Fn: fn}) })
}

func reconcileOpt(name string, fn ReconcileFunc) Option {
	return optionFunc(func(d *Decl) { d.Reconciles = append(d.Reconciles, ReconcileDecl{Name: name, Fn: fn}) })
}

func auditorOpt(a audit.Auditor) Option {
	return optionFunc(func(d *Decl) { d.Auditor = a })
}
