package appkit

// mech_opts_test.go 收拢包内单测使用的机制层 Option 写入辅助。
// 生产代码的导出构造面在 pkg/appkit/mech（mech.Effect/Provides/Components/...）；
// 本包单测因不能反向 import pkg/appkit/mech 而保留这些包内测试辅助，不再混入生产文件。

import (
	"context"
	"time"

	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/audit"
)

func effectOpt(name string, undo func(ctx context.Context) error) api.Option {
	return optionFunc(func(d *api.Decl) { d.Effects = append(d.Effects, api.EffectDecl{Name: name, Undo: undo}) })
}

// deferredEffectOpt 登记一条资源回收类效应（AR-1 分层：停机阶段 5，Dispose 之后逆序回放）。
func deferredEffectOpt(name string, undo func(ctx context.Context) error) api.Option {
	return optionFunc(func(d *api.Decl) {
		d.Effects = append(d.Effects, api.EffectDecl{Name: name, Undo: undo, Deferred: true})
	})
}

func effectTimeoutOpt(d time.Duration) api.Option {
	return optionFunc(func(decl *api.Decl) { decl.EffectTimeout = d })
}

func providesOpt(caps ...string) api.Option {
	return optionFunc(func(d *api.Decl) { d.Provides = append(d.Provides, caps...) })
}

func requiresOpt(component string, caps ...string) api.Option {
	return optionFunc(func(d *api.Decl) {
		d.Requires = append(d.Requires, api.RequireDecl{Component: component, Caps: caps})
	})
}

func componentsOpt(comps ...api.Component) api.Option {
	return optionFunc(func(d *api.Decl) { d.Components = append(d.Components, comps...) })
}

func componentTimeoutOpt(d time.Duration) api.Option {
	return optionFunc(func(decl *api.Decl) { decl.ComponentTimeout = d })
}

func onKeyChangeOpt(key string, fn func(old, new string)) api.Option {
	return optionFunc(func(d *api.Decl) { d.KeyWatches = append(d.KeyWatches, api.KeyWatchDecl{Key: key, Fn: fn}) })
}

func reconcileOpt(name string, fn api.ReconcileFunc) api.Option {
	return optionFunc(func(d *api.Decl) { d.Reconciles = append(d.Reconciles, api.ReconcileDecl{Name: name, Fn: fn}) })
}

func auditorOpt(a audit.Auditor) api.Option {
	return optionFunc(func(d *api.Decl) { d.Auditor = a })
}
