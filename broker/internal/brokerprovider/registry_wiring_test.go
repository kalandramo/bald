// registry_wiring_test.go 钉住 brokerprovider 的 registry 分派（ADR-0004 一期收口）：
//
//  1. Spec 给了 BuildWithRegistry 时，Build 闭包把 s.App.Codecs() 传给工厂——
//     这是「WithCodecs 对 broker 族生效」的接线点，断了整条语义就白做；
//  2. App 为 nil（手工装配/测试）时传 nil 表，工厂自行回退包级默认表；
//  3. BuildWithRegistry 优先于 Build（两者同给时，后者不该被调用）。
package brokerprovider

import (
	"context"
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// codecsStub 只覆盖 Codecs()，其余方法集由嵌入的 api.Runtime 接口继承。
// 这样 stub 满足 api.Runtime 而不必逐个实现七个方法——判据只关心 Codecs 一件事。
type codecsStub struct {
	api.Runtime
	reg *encoding.Registry
}

func (s codecsStub) Codecs() *encoding.Registry { return s.reg }

func noopBuild(context.Context, *bootstrapv1.Broker) (any, func(), error) {
	return "built", nil, nil
}

// TestBuildBroker_PassesAppCodecs App 有表时把同一张表交给工厂。
func TestBuildBroker_PassesAppCodecs(t *testing.T) {
	reg := encoding.NewRegistry()
	got := (*encoding.Registry)(nil)
	spec := Spec{
		BuildWithRegistry: func(codecs *encoding.Registry) func(context.Context, *bootstrapv1.Broker) (any, func(), error) {
			got = codecs
			return noopBuild
		},
	}
	scope := api.ApplyScope{App: codecsStub{reg: reg}}
	if _, _, err := buildBroker(spec, context.Background(), &bootstrapv1.Broker{}, scope); err != nil {
		t.Fatalf("buildBroker: %v", err)
	}
	if got != reg {
		t.Fatalf("factory received %p, want the App-scoped registry %p", got, reg)
	}
}

// TestBuildBroker_NilAppPassesNilTable App 为 nil 时传 nil 表（工厂据此回退）。
func TestBuildBroker_NilAppPassesNilTable(t *testing.T) {
	called := false
	spec := Spec{
		BuildWithRegistry: func(codecs *encoding.Registry) func(context.Context, *bootstrapv1.Broker) (any, func(), error) {
			if codecs != nil {
				t.Fatalf("codecs = %p, want nil when App is nil", codecs)
			}
			called = true
			return noopBuild
		},
	}
	if _, _, err := buildBroker(spec, context.Background(), &bootstrapv1.Broker{}, api.ApplyScope{}); err != nil {
		t.Fatalf("buildBroker: %v", err)
	}
	if !called {
		t.Fatal("BuildWithRegistry 未被调用")
	}
}

// TestBuildBroker_RegistryWinsOverBuild 两者同给时 BuildWithRegistry 优先。
func TestBuildBroker_RegistryWinsOverBuild(t *testing.T) {
	spec := Spec{
		Build: func(context.Context, *bootstrapv1.Broker) (any, func(), error) {
			t.Fatal("Build 不该被调用（BuildWithRegistry 优先）")
			return nil, nil, nil
		},
		BuildWithRegistry: func(*encoding.Registry) func(context.Context, *bootstrapv1.Broker) (any, func(), error) {
			return noopBuild
		},
	}
	if _, _, err := buildBroker(spec, context.Background(), &bootstrapv1.Broker{}, api.ApplyScope{}); err != nil {
		t.Fatalf("buildBroker: %v", err)
	}
}
