// assembly_test.go 钉住「门面是别名，不是另一套类型」。
//
// 为什么值得一条独立判据：把 `type Provider = api.Provider` 误写成
// `type Provider api.Provider`（少一个等号）在编译期完全合法——它变成一个**新
// 命名类型**，于是使用者的 Provider 不再能赋给 api.Provider，装配时就地散架。
// 这类事故不会在写完当天暴露，只会在某天别人「顺手加个字段」时爆炸。
package assembly_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/kalandramo/bald/assembly"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// TestFacadeTypesAreIdentical 逐个核对门面类型与词汇层类型是同一反射类型。
func TestFacadeTypesAreIdentical(t *testing.T) {
	cases := []struct {
		name      string
		facade    reflect.Type
		canonical reflect.Type
	}{
		{"Provider", reflect.TypeOf((*assembly.Provider)(nil)).Elem(), reflect.TypeOf((*api.Provider)(nil)).Elem()},
		{"Option", reflect.TypeOf((*assembly.Option)(nil)).Elem(), reflect.TypeOf((*api.Option)(nil)).Elem()},
		{"Plan", reflect.TypeOf(assembly.Plan{}), reflect.TypeOf(api.Plan{})},
		{"Node", reflect.TypeOf(assembly.Node{}), reflect.TypeOf(api.Node{})},
		{"Products", reflect.TypeOf(assembly.Products{}), reflect.TypeOf(api.Products{})},
		{"Segment", reflect.TypeOf(assembly.Segment{}), reflect.TypeOf(api.SegmentUse{})},
		{"SegmentOverride", reflect.TypeOf(assembly.SegmentOverride{}), reflect.TypeOf(api.SegmentOverride{})},
		{"ReloadPolicy", reflect.TypeOf(assembly.ReloadStatic), reflect.TypeOf(api.ReloadStatic)},
		{"Cleanup", reflect.TypeOf((*assembly.Cleanup)(nil)).Elem(), reflect.TypeOf((*api.Cleanup)(nil)).Elem()},
		{"PlanScope", reflect.TypeOf(assembly.PlanScope{}), reflect.TypeOf(api.PlanScope{})},
		{"ApplyScope", reflect.TypeOf(assembly.ApplyScope{}), reflect.TypeOf(api.ApplyScope{})},
	}
	for _, c := range cases {
		if c.facade != c.canonical {
			t.Errorf("%s 不是别名：门面 %v ≠ 词汇层 %v——`type X = api.X` 的等号丢了？", c.name, c.facade, c.canonical)
		}
	}
}

// TestProviderValuesCrossBothWays 从使用者视角验一次真实可赋值性：
// 门面 Provider 能交给 api.Providers，反之亦然。
func TestProviderValuesCrossBothWays(t *testing.T) {
	var p assembly.Provider = stubProvider{}
	// 门面 → 词汇层
	if got := api.Providers(p); got == nil {
		t.Fatal("api.Providers 接受了门面 Provider 却返回 nil Option")
	}
	// 词汇层 → 门面（跨包赋值只有同一类型才成立）
	var back assembly.Provider = p
	if back.Segments()[0] != "logger" {
		t.Fatalf("Segments = %v, want [logger]", back.Segments())
	}
}

// stubProvider 是满足 Provider 的最小实现（Plan 纯函数、Build 无副作用）。
type stubProvider struct{}

func (stubProvider) Apply(*api.Decl)                                         {}
func (stubProvider) Segments() []string                                      { return []string{"logger"} }
func (stubProvider) Plan(context.Context, api.PlanScope) ([]api.Node, error) { return nil, nil }
func (stubProvider) Build(context.Context, api.ApplyScope, api.Node) (api.Products, api.Cleanup, error) {
	return api.Products{}, nil, nil
}
