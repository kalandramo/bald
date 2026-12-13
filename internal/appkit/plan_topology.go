package appkit

// plan_topology.go 守住「服务宣布已启动时展示的计划」与「它真正执行的节点表」同源。
//
// 边界是这样形成的：装配按**预装载快照**推导计划（derivePlan），构建阶段只按这一份
// 计划逐节点执行；BeforeStart 的 syncBootstrap 再把完整快照（flag 层、契约源层这些
// 装配期还拿不到的输入）合并进活契约并重算计划投影——重算本身是对的（输入变了，
// 投影该跟着变）。问题是执行侧手里始终是装配期那份 entries：若合并改变了段存在性或
// Provider 的规划判断，App 会报告计划 B 却按 A 构建——B 多出来的节点没人建，A 里的
// 节点照建，doctor 与 --plan 的说法一起失真。
//
// 处置是**在执行受影响的业务节点之前明确失败**，而不是把构造整体挪到最终规划之后：
// 配置源本身就是 Provider 的产物（先建出 config 段 Provider 才有那份配置），挪顺序
// 会造出「先有配置还是先建配置源」的循环。也不放宽成告警——「展示了却没构建」的节点
// 是运维看不见的功能缺失，正是本仓一路在挡的静默。
//
// 判据刻意不是「整份配置哈希变了」：绝大多数变更只改值——节点集、阶段、顺序都不动，
// 构建期读的还是同一个活契约指针，终值照常生效。只有会影响执行决策的差异才算漂移：
// 节点增删、节点类型（Kind，运行期分发读它）、阶段迁移、段集合、依赖、优先级、停机约束、
// 协调策略。

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kalandramo/bald/api"
	"github.com/kalandramo/bald/errcode"
)

// startupTopologyDrift 返回两份计划之间「会改变执行」的差异，空切片表示拓扑一致。
//
// 消息按节点 Key 排序，同一份输入必得同一段文案（报错也要可 diff）。
func startupTopologyDrift(prev, next *api.Plan) []string {
	if prev == nil || next == nil {
		return nil
	}
	was := make(map[api.ResourceKey]api.Node, len(prev.Nodes))
	for _, n := range prev.Nodes {
		was[n.Key] = n
	}
	seen := make(map[api.ResourceKey]bool, len(next.Nodes))
	var out []string
	for _, n := range next.Nodes {
		seen[n.Key] = true
		old, ok := was[n.Key]
		if !ok {
			out = append(out, fmt.Sprintf("+ %s [%s] appears only in the final snapshot — assembly did not plan it, so nothing will build it",
				n.Key, nodeShape(n)))
			continue
		}
		if diffs := nodeShapeDiff(old, n); len(diffs) > 0 {
			out = append(out, fmt.Sprintf("~ %s %s", n.Key, strings.Join(diffs, ", ")))
		}
	}
	for _, n := range prev.Nodes {
		if !seen[n.Key] {
			out = append(out, fmt.Sprintf("- %s [%s] disappears in the final snapshot — assembly already planned it",
				n.Key, nodeShape(n)))
		}
	}
	sort.Strings(out)
	return out
}

// nodeShape 是节点的执行形状摘要（出现在报错里，帮人一眼看出漂的是哪一类）。
func nodeShape(n api.Node) string {
	return fmt.Sprintf("kind=%s phase=%s priority=%d segments=%v dependsOn=%v reload=%s",
		n.Kind, n.Phase, n.Priority, strings.Join(n.Segments, "|"), n.DependsOn, n.Reload)
}

// nodeShapeDiff 比较两个同名节点的执行形状。
//
// Kind 在比较之列，因为它不是展示文字：执行侧按 Kind 分发（启动同步找 Kind=="logger" 的
// 节点落盘已应用摘要，热更/协调路径按 Kind 区分 logger 与 component）。同 Key 换 Kind
// 就意味着一份计划里该节点被当成另一种东西，而执行侧用的是另一份。
//
// DesiredHash 不在比较之列：它是「期望态的值」，由协调路径处理，不是拓扑；把它算进
// 漂移就等于用「整份配置变了」拒绝启动。Reason/Opaque/Origin 同理只作描述。
func nodeShapeDiff(a, b api.Node) []string {
	var d []string
	if a.Kind != b.Kind {
		d = append(d, fmt.Sprintf("kind %s -> %s (runtime dispatch reads it: logger/component handling branches on kind)", a.Kind, b.Kind))
	}
	if a.Phase != b.Phase {
		d = append(d, fmt.Sprintf("phase %s -> %s (built in a different stage than planned)", a.Phase, b.Phase))
	}
	if a.Priority != b.Priority {
		d = append(d, fmt.Sprintf("priority %d -> %d", a.Priority, b.Priority))
	}
	if !sameElems(a.Segments, b.Segments) {
		d = append(d, fmt.Sprintf("segments %v -> %v", a.Segments, b.Segments))
	}
	if !sameElems(a.DependsOn, b.DependsOn) {
		d = append(d, fmt.Sprintf("dependsOn %v -> %v", a.DependsOn, b.DependsOn))
	}
	if !sameElems(a.TeardownAfter, b.TeardownAfter) {
		d = append(d, fmt.Sprintf("teardownAfter %v -> %v", a.TeardownAfter, b.TeardownAfter))
	}
	if a.Reload != b.Reload {
		d = append(d, fmt.Sprintf("reload %s -> %s", a.Reload, b.Reload))
	}
	if a.Strategy != b.Strategy {
		d = append(d, fmt.Sprintf("strategy %s -> %s", a.Strategy, b.Strategy))
	}
	return d
}

// sameElems 顺序敏感的切片比较：依赖序与停机约束的次序都是声明语义。
func sameElems[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// topologyDriftError 把漂移清单包成启动失败：现场信息（哪个节点、漂的是哪一项）留在
// 原文里，码只负责让它可被引用与记账（与 L3 同一形状）。
func topologyDriftError(problems []string) error {
	return errcode.Wrap(errcode.CodeStartupTopology, fmt.Errorf(
		"appkit: the final config snapshot changes the startup topology, and only the nodes planned at assembly get built:\n  %s\n"+
			"  hint: 把决定节点拓扑的配置放进预装载可见的层（本地配置文件 / 声明默认值），或让这个节点在完整快照下保持同一形状；\n"+
			"        需要运行期增删节点就把它做成可协调节点（reload: reconcile），由配置协调路径而不是启动序列承担\n"+
			"  see: docs/guide/zh-CN/Bald 装配计划与 doctor.md",
		strings.Join(problems, "\n  ")))
}
