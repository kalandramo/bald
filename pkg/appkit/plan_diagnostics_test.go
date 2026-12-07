package appkit

import (
	"context"
	"strings"
	"testing"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// TestOverrideWarnings_NamesDeclarationAndDoc 钉 override 诊断的可处置性：同段双
// 声明在「声明照旧 + custom 装饰末者胜」这条配方下，两条 Provider 往往是同一个类型
// ——只报 %T 等于什么都没报。文案必须给出声明序（谁覆盖谁）与文档出口锚点。
func TestOverrideWarnings_NamesDeclarationAndDoc(t *testing.T) {
	d := &api.Decl{
		Providers: []api.Provider{
			fixedNodeProvider([]api.SegmentPath{"server.sse"}, api.Node{Key: "sse-generated", Kind: "server"}),
			fixedNodeProvider([]api.SegmentPath{"server.sse"}, api.Node{Key: "sse-decorated", Kind: "server"}),
		},
		SegmentOverrides: []api.SegmentOverride{{Path: "server.sse", Reason: "decorated接线替换生成接线"}},
	}
	ws := overrideWarnings(d)
	if len(ws) != 1 {
		t.Fatalf("overrideWarnings = %+v, want 1", ws)
	}
	got := ws[0].Message
	for _, want := range []string{
		`segment "server.sse" has 2 declarations`,
		"#0", "#1",
		"authorized by api.OverrideSegment",
		"see: docs/guide/zh-CN/Provider 接入 - contract.AppProvider",
		"#31-生成树里给某个服务面加业务装饰",
		"decorated接线替换生成接线",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("override 诊断缺 %q:\n%s", want, got)
		}
	}
	if ws[0].Code != "override" || ws[0].Subject != "server.sse" {
		t.Errorf("诊断坐标 = %s/%s, want override/server.sse", ws[0].Code, ws[0].Subject)
	}
}

// TestOverrideWarnings_LoserProviderNeverPlans 走一次真实编译口：诊断进
// Plan.Warnings，且**落选 Provider 整体不进 Plan/Build**（newProviderPlan 的
// owned 判定），所以同段双声明只会起一台服务器——用两个不同节点 Key 把它钉死，
// 否则「丢节点」与「丢 Provider」两种实现都能过计数断言。
func TestOverrideWarnings_LoserProviderNeverPlans(t *testing.T) {
	cfgPath := writePlanConfig(t, "override-msg", "server:\n  sse:\n    addr: \"127.0.0.1:0\"\n")
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.OverrideSegment("server.sse", "decorated接线替换生成接线"),
		fixedNodeProvider([]api.SegmentPath{"server.sse"}, api.Node{Key: "sse-generated", Kind: "server", Phase: api.PhaseServe, Priority: testNodePriority}),
		fixedNodeProvider([]api.SegmentPath{"server.sse"}, api.Node{Key: "sse-decorated", Kind: "server", Phase: api.PhaseServe, Priority: testNodePriority}),
	)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if !hasWarning(p, "override", "server.sse") {
		t.Fatalf("Plan.Warnings 缺 override 诊断: %+v", p.Warnings)
	}
	for _, w := range p.Warnings {
		if w.Code == "override" && !strings.Contains(w.Message, "#1") {
			t.Errorf("诊断未标声明序: %s", w.Message)
		}
	}
	var keys []api.ResourceKey
	for _, n := range p.Nodes {
		for _, s := range n.Segments {
			if s == "server.sse" {
				keys = append(keys, n.Key)
			}
		}
	}
	if len(keys) != 1 || keys[0] != "sse-decorated" {
		t.Fatalf("server.sse 节点 = %v, want 只有末声明的 sse-decorated（输的 Provider 应整体不进计划）", keys)
	}
}
