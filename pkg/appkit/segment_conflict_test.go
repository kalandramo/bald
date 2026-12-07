package appkit

import (
	"context"
	"strings"
	"testing"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// 本文件钉 ADR-0001 的落点：同段多声明**默认报错**，唯一合法通道是
// api.OverrideSegment。这组用例的价值不在覆盖率，而在**失败文本可照做**——
// 迁移期用户唯一的支撑物就是那条报错。

// dupSegmentCfg 给冲突用例一份最小契约：server.sse 段存在，两个 Provider 才
// 都进入触发集合（段不存在时 Build 跳过，但冲突判定在触发之前，仍然判）。
func dupSegmentCfg(t *testing.T) string {
	return writePlanConfig(t, "dup-segment", "server:\n  sse:\n    addr: \"127.0.0.1:0\"\n")
}

// TestCompile_DuplicateSegmentWithoutOverrideFails 钉判据 1：报错，且文本含
// 两个 Provider 身份、段路径、以及一行可直接粘贴的 OverrideSegment 片段。
func TestCompile_DuplicateSegmentWithoutOverrideFails(t *testing.T) {
	cfgPath := dupSegmentCfg(t)
	_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		fixedNodeProvider([]api.SegmentPath{"server.sse"}, api.Node{Key: "sse-a", Kind: "server", Phase: api.PhaseServe, Priority: testNodePriority}),
		fixedNodeProvider([]api.SegmentPath{"server.sse"}, api.Node{Key: "sse-b", Kind: "server", Phase: api.PhaseServe, Priority: testNodePriority}),
	)
	if err == nil {
		t.Fatal("同段双声明且无 OverrideSegment 必须报错（v0.64.0 起不再静默末者胜）")
	}
	msg := err.Error()
	// 两个声明者的声明序（#0 / #1）是区分「手误两次」与「刻意的装饰接线」的唯一线索。
	for _, want := range []string{
		`segment "server.sse" is declared by 2 providers with no explicit override`,
		"#0", "#1",
		`api.OverrideSegment("server.sse",`,
		"v0.64.0",
		"docs/架构决策/ADR-0001-重复段默认报错.md",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("冲突报错缺 %q:\n%s", want, msg)
		}
	}
}

// TestCompile_DuplicateSegmentAuthorizedSucceeds 钉判据 2：登记覆盖后编译通过，
// 且落选者留 override 警告（谁被谁接管仍然可见——否则「显式」只是换了个报错口）。
func TestCompile_DuplicateSegmentAuthorizedSucceeds(t *testing.T) {
	cfgPath := dupSegmentCfg(t)
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.OverrideSegment("server.sse", "装饰接线替换生成的裸接线"),
		fixedNodeProvider([]api.SegmentPath{"server.sse"}, api.Node{Key: "sse-a", Kind: "server", Phase: api.PhaseServe, Priority: testNodePriority}),
		fixedNodeProvider([]api.SegmentPath{"server.sse"}, api.Node{Key: "sse-b", Kind: "server", Phase: api.PhaseServe, Priority: testNodePriority}),
	)
	if err != nil {
		t.Fatalf("显式授权后应编译通过: %v", err)
	}
	if !hasWarning(p, "override", "server.sse") {
		t.Fatalf("授权覆盖仍必须留 override 警告: %+v", p.Warnings)
	}
	// 末位声明者接管：只有 sse-b 的节点在计划里。
	var keys []string
	for _, n := range p.Nodes {
		keys = append(keys, string(n.Key))
	}
	joined := strings.Join(keys, ",")
	if !strings.Contains(joined, "sse-b") || strings.Contains(joined, "sse-a") {
		t.Fatalf("接管者应是末位声明者 sse-b，实际节点: %s", joined)
	}
}

// TestCompile_OverrideSegmentRejectsAmbiguousAuthorizations 钉判据 3 的三条：
// 同路径登记两次、理由为空、登记了无人声明。
func TestCompile_OverrideSegmentRejectsAmbiguousAuthorizations(t *testing.T) {
	cfgPath := dupSegmentCfg(t)
	provider := func(key string) api.Provider {
		return fixedNodeProvider([]api.SegmentPath{"server.sse"}, api.Node{Key: api.ResourceKey(key), Kind: "server", Phase: api.PhaseServe, Priority: testNodePriority})
	}

	t.Run("同路径登记两次", func(t *testing.T) {
		_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
			api.OverrideSegment("server.sse", "理由一"),
			api.OverrideSegment("server.sse", "理由二"),
			provider("sse-a"), provider("sse-b"),
		)
		if err == nil || !strings.Contains(err.Error(), "declared more than once") {
			t.Fatalf("err = %v, want 同路径登记两次报错", err)
		}
	})

	t.Run("理由为空", func(t *testing.T) {
		_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
			api.OverrideSegment("server.sse", "   "),
			provider("sse-a"), provider("sse-b"),
		)
		if err == nil || !strings.Contains(err.Error(), "empty reason") {
			t.Fatalf("err = %v, want 空理由报错", err)
		}
	})

	t.Run("是空缺路径", func(t *testing.T) {
		_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
			api.OverrideSegment("", "理由"),
			provider("sse-a"),
		)
		if err == nil || !strings.Contains(err.Error(), "empty segment path") {
			t.Fatalf("err = %v, want 空路径报错", err)
		}
	})

	t.Run("登记了无人声明", func(t *testing.T) {
		// 路径写错（server.ssee）时静默忽略等于把「覆盖没生效」藏起来。
		_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
			api.OverrideSegment("server.ssee", "路径笔误"),
			provider("sse-a"),
		)
		if err == nil || !strings.Contains(err.Error(), "no provider declares this segment path") {
			t.Fatalf("err = %v, want 无人声明报错", err)
		}
	})
}
