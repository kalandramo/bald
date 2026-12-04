package brokerprovider

import (
	"context"
	"strings"
	"testing"

	bconf "github.com/kalandramo/bald/bconf"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/pkg/appkit"
)

func testSpec(build BuildFunc) Spec {
	return Spec{Path: "broker.probe", Resource: "probe", Label: "broker/probe", Build: build}
}

// TestNew_PlanShape 钉 kernel 的节点形状：阶段 B、canonical broker 优先级、
// ReloadRestart 与共用 EffectName。各族不再各写一份，这里一份就够——但
// 各族的段路径必须落进 Key 与 Segments。
func TestNew_PlanShape(t *testing.T) {
	p := New(testSpec(func(context.Context, *bootstrapv1.Broker) (any, func(), error) {
		return nil, nil, nil
	}))

	if got := p.Segments(); len(got) != 1 || got[0] != "broker.probe" {
		t.Fatalf("Segments() = %v, want [broker.probe]", got)
	}
	nodes, err := p.Plan(context.Background(), appkit.PlanScope{})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("Plan 返回 %d 个节点，want 1", len(nodes))
	}
	n := nodes[0]
	if got, want := string(n.Key), "broker.probe"; got != want {
		t.Errorf("Key = %q, want %q", got, want)
	}
	if n.Kind != "broker" {
		t.Errorf("Kind = %q, want broker", n.Kind)
	}
	if n.Phase != appkit.PhaseBootstrap {
		t.Errorf("Phase = %v, want PhaseBootstrap", n.Phase)
	}
	if n.Priority != appkit.PriorityBroker {
		t.Errorf("Priority = %v, want PriorityBroker", n.Priority)
	}
	if n.Reload != appkit.ReloadRestart {
		t.Errorf("Reload = %v, want ReloadRestart", n.Reload)
	}
	// 各族共用同一 EffectName：改了等于改停机日志与效应回放分组口径。
	if n.EffectName != "appkit:broker-clients" {
		t.Errorf("EffectName = %q, want appkit:broker-clients", n.EffectName)
	}
	if len(n.Segments) != 1 || n.Segments[0] != "broker.probe" {
		t.Errorf("Segments = %v, want [broker.probe]", n.Segments)
	}
}

// TestBuild_MapsResourceAndCleanup 钉产物落点：BuildFunc 的返回值按 Resource
// 包进 map（引擎据此展开成 <top>.<子段>），cleanup 转成 appkit.Cleanup。
func TestBuild_MapsResourceAndCleanup(t *testing.T) {
	cleaned := false
	p := New(testSpec(func(context.Context, *bootstrapv1.Broker) (any, func(), error) {
		return "broker-instance", func() { cleaned = true }, nil
	}))

	cfg := bconf.NewBootstrap()
	cfg.Broker = &bootstrapv1.Broker{}
	out, cleanup, err := p.Build(context.Background(), appkit.ApplyScope{Config: cfg}, appkit.Node{})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	m, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("产物类型 = %T, want map[string]any", out)
	}
	if m["probe"] != "broker-instance" {
		t.Errorf("产物[probe] = %v, want broker-instance", m["probe"])
	}
	if cleanup == nil {
		t.Fatal("cleanup 不应为 nil")
	}
	cleanup(context.Background())
	if !cleaned {
		t.Error("cleanup 未回放到 BuildFunc 的清理函数")
	}
}

// TestBuild_NilBrokerSectionIsActionable 钉错误可行动性：段匹配成功但契约里
// 没有 broker 段只可能是引擎侧 bug，消息必须点名是哪个族并说明这是 bug，
// 否则用户会去改配置。
func TestBuild_NilBrokerSectionIsActionable(t *testing.T) {
	p := New(testSpec(func(context.Context, *bootstrapv1.Broker) (any, func(), error) {
		t.Fatal("broker 段缺失时不应调用构造逻辑")
		return nil, nil, nil
	}))
	_, _, err := p.Build(context.Background(), appkit.ApplyScope{Config: bconf.NewBootstrap()}, appkit.Node{})
	if err == nil {
		t.Fatal("broker 段缺失应返回错误")
	}
	for _, want := range []string{"broker/probe", "report this as a bug"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("错误缺少 %q: %v", want, err)
		}
	}
}

// TestApply_AppendsSelf 钉 Provider 即 Option：Apply 把自身追加进声明。
func TestApply_AppendsSelf(t *testing.T) {
	p := New(testSpec(func(context.Context, *bootstrapv1.Broker) (any, func(), error) {
		return nil, nil, nil
	}))
	d := &appkit.Decl{}
	p.Apply(d)
	if len(d.Providers) != 1 {
		t.Fatalf("Providers 长度 = %d, want 1", len(d.Providers))
	}
	if got := d.Providers[0].Segments(); len(got) != 1 || got[0] != "broker.probe" {
		t.Errorf("追加的 Provider Segments = %v, want [broker.probe]", got)
	}
}
