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
	"strings"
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
		{"SegmentPath", reflect.TypeOf(assembly.SegmentPath("")), reflect.TypeOf(api.SegmentPath(""))},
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

// TestBizSegment 钉住业务段构造器的三个面：无前缀路径自动补 biz.、重复前缀
// 当场 panic（装配期编程错误，与 mech.MustRegister 同款语义；报错文案给出可
// 直接粘的修正）、空路径拒绝。
func TestBizSegment(t *testing.T) {
	if got := assembly.BizSegment("audit.policy"); got != "biz.audit.policy" {
		t.Fatalf("BizSegment(audit.policy) = %q, want biz.audit.policy", got)
	}
	// 类型身份：返回值就是 api.SegmentPath（命名类型，不是 string）。
	var v api.SegmentPath = assembly.BizSegment("greet")
	if v != "biz.greet" {
		t.Fatalf("type identity: %v", v)
	}
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("BizSegment 重复前缀应 panic")
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, `write BizSegment("greet")`) {
			t.Fatalf("panic 文案不含可粘贴修正： %v", r)
		}
	}()
	assembly.BizSegment("biz.greet")
}

// TestFacadeSegmentConstantsMatchAPI 钉住门面常量与词汇层常量同源同值：
// 手写常量表已删（ADR-0002），这里断言别名指向与值都一致，防倒退回手写副本。
func TestFacadeSegmentConstantsMatchAPI(t *testing.T) {
	cases := []struct {
		name           string
		facade, apiVal api.SegmentPath
	}{{"SegmentServerHTTP", assembly.SegmentServerHTTP, api.SegmentServerHTTP},
		{"SegmentServerGRPC", assembly.SegmentServerGRPC, api.SegmentServerGRPC},
		{"SegmentLogger", assembly.SegmentLogger, api.SegmentLogger},
		{"SegmentRegistry", assembly.SegmentRegistry, api.SegmentRegistry}}
	for _, c := range cases {
		if c.facade != c.apiVal {
			t.Errorf("%s: 门面 %q ≠ 词汇层 %q", c.name, c.facade, c.apiVal)
		}
	}
}

// stubProvider 是满足 Provider 的最小实现（Plan 纯函数、Build 无副作用）。
type stubProvider struct{}

func (stubProvider) Apply(*api.Decl)                                         {}
func (stubProvider) Segments() []api.SegmentPath                             { return []api.SegmentPath{"logger"} }
func (stubProvider) Plan(context.Context, api.PlanScope) ([]api.Node, error) { return nil, nil }
func (stubProvider) Build(context.Context, api.ApplyScope, api.Node) (api.Products, api.Cleanup, error) {
	return api.Products{}, nil, nil
}
