package appkit

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"google.golang.org/grpc"

	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/audit"
	"github.com/kalandramo/bald/transport"
)

// TestPlan_ImperativeSlotsVisible 钉住 §6 的 Data/Imperative 分区落点：闭包
// 不参与排序，但 effect/keyWatch/reconcile/hook 声明必须在计划里可见（否则
// --plan 漏报配置热更订阅者、停机效果与生命周期钩子）。
func TestPlan_ImperativeSlotsVisible(t *testing.T) {
	p, err := Compile(context.Background(),
		api.ConfigFile(writePlanConfig(t, "imperative", "")),
		effectOpt("cleanup-db", func(context.Context) error { return nil }),
		onKeyChangeOpt("server.http", func(_, _ string) {}),
		reconcileOpt("logger", func(context.Context, api.Reconciler) error { return nil }),
		api.BeforeStart(func(context.Context) error { return nil }),
		api.AfterStop(func(context.Context) error { return nil }),
		api.WithExtraServerFunc(func(context.Context) (transport.Server, error) { return nil, nil }),
		api.OnConfigChange(func(map[string]any) {}),
	)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	want := []api.Imperative{
		{Kind: "effect", Name: "cleanup-db"},
		{Kind: "hook", Name: "afterStop[0]"},
		{Kind: "hook", Name: "beforeStart[0]"},
		{Kind: "keyWatch", Name: "server.http"},
		{Kind: "onConfigChange"},
		{Kind: "reconcile", Name: "logger"},
		{Kind: "serverFunc", Name: "extraServer[0]"},
	}
	if !reflect.DeepEqual(p.Imperative, want) {
		t.Fatalf("imperative = %+v, want %+v", p.Imperative, want)
	}

	var out strings.Builder
	p.Explain(&out)
	for _, line := range []string{
		"imperative:", "effect       cleanup-db", "hook         beforeStart[0]",
		"hook         afterStop[0]", "keyWatch     server.http",
		"onConfigChange -", "reconcile    logger", "serverFunc   extraServer[0]",
	} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("plan output missing %q:\n%s", line, out.String())
		}
	}
}

// TestPlan_ServerCapabilitiesVisible 钉住服务器能力声明的可见化：WithHTTP/
// WithGRPC/WithGRPCOptions 的回调决定 server 实际提供什么，计划看不见注册
// 内容，但必须看得见「声明了哪一面」——否则纯 gRPC 与纯 HTTP 装配的 --plan
// 完全相同。
//
// 转码面不在此列：它是 server.http 段的 Provider 节点（transport/gateway 的
// HTTPProvider），计划里以真实节点出现而非 imperative 槽位——本函数顺带钉住
// 「声明了 driver 但没有 Provider」时不虚报网关能力。
func TestPlan_ServerCapabilitiesVisible(t *testing.T) {
	cfgPath := writePlanConfig(t, "server-caps",
		"server:\n  http:\n    addr: \"127.0.0.1:0\"\n    driver: \"grpc-gateway\"\n  grpc:\n    addr: \"127.0.0.1:0\"\n")
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.WithHTTP(http.NewServeMux()),
		api.WithGRPC(func(*grpc.Server) {}),
		api.WithGRPCOptions(func() []grpc.ServerOption { return nil }),
	)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var got []string
	for _, slot := range p.Imperative {
		if slot.Kind == "serverCapability" {
			got = append(got, slot.Name)
		}
	}
	want := []string{"grpc", "grpcOptions", "http"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("server capabilities = %v, want %v", got, want)
	}

	var out strings.Builder
	p.Explain(&out)
	for _, line := range []string{
		"serverCapability grpc", "serverCapability grpcOptions",
		"serverCapability http",
	} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("plan output missing %q:\n%s", line, out.String())
		}
	}
	if strings.Contains(out.String(), "serverCapability gateway") {
		t.Errorf("driver alone must not project a gateway capability (no provider consumes it):\n%s", out.String())
	}
}

// TestPlan_IdentityAndAuditorVisible 钉住行为值槽位的可见化：Identity 与
// 显式注入的 Auditor 都是宣布在代码里的行为，计划分析不了它们做什么，但
// 换掉它们会改变审计事件的身份与落点——必须能在计划与跨版本 diff 里看见。
func TestPlan_IdentityAndAuditorVisible(t *testing.T) {
	p, err := Compile(context.Background(),
		api.ConfigFile(writePlanConfig(t, "identity-auditor", "")),
		api.Identity(func(context.Context) (string, string) { return "u1", "t1" }),
		auditorOpt(audit.NewLoggerAuditor()),
	)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	want := []api.Imperative{{Kind: "auditor"}, {Kind: "identity"}}
	if !reflect.DeepEqual(p.Imperative, want) {
		t.Fatalf("imperative = %+v, want %+v", p.Imperative, want)
	}

	var out strings.Builder
	p.Explain(&out)
	for _, line := range []string{"auditor      -", "identity     -"} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("plan output missing %q:\n%s", line, out.String())
		}
	}
}

// TestPlan_ImperativeOrderInvariant 声明序置换不改变可见化清单（排序键
// (Kind,Name)，与节点排序同源）。
func TestPlan_ImperativeOrderInvariant(t *testing.T) {
	cfgPath := writePlanConfig(t, "imperative-order", "")
	opts := []api.Option{
		effectOpt("b-effect", func(context.Context) error { return nil }),
		effectOpt("a-effect", func(context.Context) error { return nil }),
		reconcileOpt("z-reconcile", func(context.Context, api.Reconciler) error { return nil }),
	}

	first, err := Compile(context.Background(), append([]api.Option{api.ConfigFile(cfgPath)}, opts...)...)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	reversed := []api.Option{api.ConfigFile(cfgPath), opts[2], opts[1], opts[0]}
	second, err := Compile(context.Background(), reversed...)
	if err != nil {
		t.Fatalf("Compile (reordered): %v", err)
	}
	if !reflect.DeepEqual(first.Imperative, second.Imperative) {
		t.Fatalf("imperative list depends on declaration order: %+v vs %+v", first.Imperative, second.Imperative)
	}
	if hashOf(first) != hashOf(second) {
		t.Fatal("plan hash depends on declaration order")
	}
}
