// scope_options_test.go 钉住 AppProvider 的**接线点**（ADR-0004 一期）：
// 这是「WithCodecs 对 websocket 族生效」的唯一入口，断了整条语义就白做。
package contract

import (
	"testing"

	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// wsScopeStub 只覆盖 Codecs()，其余方法集由嵌入的 api.Runtime 接口继承。
type wsScopeStub struct {
	api.Runtime
	reg *encoding.Registry
}

func (s wsScopeStub) Codecs() *encoding.Registry { return s.reg }

func TestScopeOptions_InjectsAppCodecs(t *testing.T) {
	reg := encoding.NewRegistry()
	got := scopeOptions(nil, api.ApplyScope{App: wsScopeStub{reg: reg}})
	c := &providerConfig{}
	for _, o := range got {
		o(c)
	}
	if c.codecs != reg {
		t.Fatalf("providerConfig.codecs = %p, want the App-scoped registry %p", c.codecs, reg)
	}
}

// TestScopeOptions_BusinessWinsOverScope 业务显式给的 WithCodecs 覆盖作用域兜底。
func TestScopeOptions_BusinessWinsOverScope(t *testing.T) {
	appReg := encoding.NewRegistry()
	bizReg := encoding.NewRegistry()
	got := scopeOptions([]Option{WithCodecs(bizReg)}, api.ApplyScope{App: wsScopeStub{reg: appReg}})
	c := &providerConfig{}
	for _, o := range got {
		o(c)
	}
	if c.codecs != bizReg {
		t.Fatalf("codecs = %p, want business registry %p (business must win)", c.codecs, bizReg)
	}
}

// TestScopeOptions_NilAppKeepsOpts App 为 nil 时原样返回（不注入、不改顺序）。
func TestScopeOptions_NilAppKeepsOpts(t *testing.T) {
	before := &providerConfig{}
	bizReg := encoding.NewRegistry()
	got := scopeOptions([]Option{WithCodecs(bizReg)}, api.ApplyScope{})
	c := &providerConfig{}
	for _, o := range got {
		o(c)
	}
	if c.codecs != bizReg || before.codecs != nil {
		t.Fatalf("codecs = %p, want only the business registry (no App injection)", c.codecs)
	}
}
