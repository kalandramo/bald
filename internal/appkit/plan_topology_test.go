package appkit

// plan_topology_test.go 钉住《启动拓扑定型》比较项的边界本身：
//
//	TestStartupTopologyDrift_KindIsExecutionShape  同 Key 换 Kind → 算漂移（执行侧按 Kind
//	                                               分发，不是展示文字）
//	                                               + 只换 DesiredHash → **不**算漂移
//
// 第二条与第一条同等重要：范围一旦放宽成「整份节点不等就算漂移」，只改地址、超时这类
// 合法值也会被拒绝启动——那才是这条检查最容易退化的方向。

import (
	"strings"
	"testing"

	"github.com/kalandramo/bald/api"
)

// node 是构造比较输入的助手：一份「形状完整」的静态节点。
func node(kind, desiredHash string) api.Node {
	return api.Node{
		Key:         "biz.thing",
		Kind:        kind,
		Segments:    []string{"biz.thing"},
		Phase:       api.PhaseBootstrap,
		Priority:    10,
		Reload:      api.ReloadReconcile,
		DesiredHash: desiredHash,
		Origin:      api.OriginProvider,
	}
}

// TestStartupTopologyDrift_KindIsExecutionShape：Kind 属于执行形状。
//
// 执行侧确有读它的地方：syncBootstrap 在装新计划后找 Kind=="logger" 的节点落盘已应用
// 摘要，热更/协调路径按 Kind 区分 logger 与 component。同 Key 换 Kind 意味着「宣布的计划」
// 与「按旧节点表执行」对该节点的处理不同，正是这条检查要拦的形态。
func TestStartupTopologyDrift_KindIsExecutionShape(t *testing.T) {
	prev := &api.Plan{Nodes: []api.Node{node("component", "h1")}}
	next := &api.Plan{Nodes: []api.Node{node("logger", "h1")}}

	problems := startupTopologyDrift(prev, next)
	if len(problems) == 0 {
		t.Fatal("同 Key 只换 Kind 未被认作拓扑漂移（执行侧会按另一份节点表处理它）")
	}
	if got := strings.Join(problems, "\n"); !strings.Contains(got, "kind component -> logger") {
		t.Fatalf("漂移文案必须点名 kind 的变化，got：%s", got)
	}
}

// TestStartupTopologyDrift_ValueOnlyChangeIsNotDrift：只换期望态摘要不算漂移。
//
// DesiredHash 是协调路径的「值」，绝大多数配置变更只影响它；把它算进拓扑漂移就等于用
// 「整份配置变了」拒绝启动。
func TestStartupTopologyDrift_ValueOnlyChangeIsNotDrift(t *testing.T) {
	prev := &api.Plan{Nodes: []api.Node{node("component", "h1")}}
	next := &api.Plan{Nodes: []api.Node{node("component", "h2")}}

	if problems := startupTopologyDrift(prev, next); len(problems) > 0 {
		t.Fatalf("只改 DesiredHash 不该拒绝启动（值覆盖必须照常生效），got：%v", problems)
	}
}
