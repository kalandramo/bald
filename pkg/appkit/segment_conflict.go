// segment_conflict.go 承载「同一契约段被多个 Provider 声明」的裁决与文案。
//
// 立规的因由（ADR-0001，2026-12-06）：此前同段多声明是**静默末者胜**，只在
// `--plan` 里留一条 warn 级诊断。于是两类完全不同的意图在日志上无法区分：
//
//	(a) 手误把同一面的接线写了两遍；
//	(b) 刻意用自研 Provider 替换框架默认后端（std.Standard() 的 std server）。
//
// 更糟的是声明顺序成了隐式 API：生成树把 customOptions(role) 展开在 Options()
// 末尾，业务 Provider 因此天然赢过生成的裸接线；生成器改一次展开位置，全仓静默
// 改行为。同仓的节点级同 Key 冲突早已要求显式 Override + Reason，段级却不会——
// 两套标准比一套宽松的规则更坏。
//
// 现在的规则：同段多声明默认**编译报错**；唯一合法通道是 api.OverrideSegment
// 登记过的路径（登记后仍是末位声明者接管，顺序语义不变，但有人写了理由）。
package appkit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// sortedSegmentPaths 给错误文案一个确定顺序：同一次错误在 CI 与本地必须逐字节
// 一致，否则「比对两次日志」这种排查手段直接失效。
func sortedSegmentPaths(owners map[api.SegmentPath][]int) []api.SegmentPath {
	paths := make([]api.SegmentPath, 0, len(owners))
	for p := range owners {
		paths = append(paths, p)
	}
	sort.Slice(paths, func(i, j int) bool { return paths[i] < paths[j] })
	return paths
}

func sortedOverridePaths(overrides map[api.SegmentPath]string) []api.SegmentPath {
	paths := make([]api.SegmentPath, 0, len(overrides))
	for p := range overrides {
		paths = append(paths, p)
	}
	sort.Slice(paths, func(i, j int) bool { return paths[i] < paths[j] })
	return paths
}

// duplicateSegmentConflict 生成一条可直接照做的冲突说明。
//
// 文案的三条硬要求（都是踩过的坑）：
//  1. 列出**全部**声明者及其类型——只报「有两个」等于让用户自己去数；
//  2. 给一行能原样粘贴的 `api.OverrideSegment(...)`——让人现翻文档是迁移期
//     最常见的卡点；
//  3. 说清「否则删掉一个」的替代路径——不是所有冲突都该用覆盖解决。
func duplicateSegmentConflict(path api.SegmentPath, idxs []int, d *api.Decl) string {
	var b strings.Builder
	fmt.Fprintf(&b, "appkit: compile: segment %q is declared by %d providers with no explicit override:", path, len(idxs))
	for _, i := range idxs {
		fmt.Fprintf(&b, "\n  #%d %T", i, d.Providers[i])
	}
	b.WriteString("\n  since v0.64.0 a duplicate segment declaration is an error; it no longer lets the last one win silently.")
	b.WriteString("\n  if the later one is meant to take over, add this line to your assembly options:")
	fmt.Fprintf(&b, "\n      api.OverrideSegment(%q, %q)", path, "why the later provider replaces the earlier one")
	b.WriteString("\n  otherwise remove one of the providers, or stop declaring this face in appspec.json.")
	b.WriteString("\n  see: docs/架构决策/ADR-0001-重复段默认报错.md")
	return b.String()
}
