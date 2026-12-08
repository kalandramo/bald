// scope_options_test.go 钉住 AppProvider 的接线点（ADR-0004 一期）。
package contract

import (
	"testing"

	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

type asynqScopeStub struct {
	api.Runtime
	reg *encoding.Registry
}

func (s asynqScopeStub) Codecs() *encoding.Registry { return s.reg }

func TestScopeOptions_InjectsAppCodecs(t *testing.T) {
	reg := encoding.NewRegistry()
	got := scopeOptions(nil, api.ApplyScope{App: asynqScopeStub{reg: reg}})
	c := &providerConfig{}
	for _, o := range got {
		o(c)
	}
	if c.codecs != reg {
		t.Fatalf("codecs = %p, want the App-scoped registry %p", c.codecs, reg)
	}
}

func TestScopeOptions_BusinessWinsOverScope(t *testing.T) {
	appReg, bizReg := encoding.NewRegistry(), encoding.NewRegistry()
	c := &providerConfig{}
	for _, o := range scopeOptions([]Option{WithCodecs(bizReg)}, api.ApplyScope{App: asynqScopeStub{reg: appReg}}) {
		o(c)
	}
	if c.codecs != bizReg {
		t.Fatalf("codecs = %p, want business registry %p", c.codecs, bizReg)
	}
}
