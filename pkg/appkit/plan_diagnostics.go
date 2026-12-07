package appkit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// overrideWarnings 把「已授权的段覆盖」记进计划视图。
//
// v0.64.0 起同段多声明本身是编译错误（ADR-0001），能走到这里的都是登记过
// [api.OverrideSegment] 的组合。本函数因此不再是「隐式覆盖的事后披露」，而是
// 把**谁被谁接管、理由是什么**落到 `--plan` 里——计划是覆盖的唯一可审阅面。
//
// 文案必须带**声明序**与文档出口：在「AppSpec 声明该面 + custom.go 追加带装饰的
// 同段 Provider」这条配方下，loser 与 winner 常常是同一个类型（contract.appProvider），
// 只报两个 %T 读者看不出谁赢、该去哪处置。
const docsHintOverride = "see: docs/guide/zh-CN/Provider 接入 - contract.AppProvider 与段 Provider.md#31-生成树里给某个服务面加业务装饰"

func overrideWarnings(d *api.Decl) []api.Diagnostic {
	owners := map[api.SegmentPath][]int{}
	for i, p := range d.Providers {
		for _, s := range p.Segments() {
			owners[s] = append(owners[s], i)
		}
	}
	paths := make([]api.SegmentPath, 0, len(owners))
	for path, idxs := range owners {
		if len(idxs) > 1 {
			paths = append(paths, path)
		}
	}
	sort.Slice(paths, func(i, j int) bool { return paths[i] < paths[j] })
	var out []api.Diagnostic
	for _, path := range paths {
		idxs := owners[path]
		winIdx := idxs[len(idxs)-1]
		winner := d.Providers[winIdx]
		reason := ""
		for _, o := range d.SegmentOverrides {
			if o.Path == path {
				reason = o.Reason
				break
			}
		}
		for _, li := range idxs[:len(idxs)-1] {
			out = append(out, api.Diagnostic{
				Level:   api.DiagWarn,
				Code:    "override",
				Subject: string(path),
				Message: fmt.Sprintf("segment %q has %d declarations: #%d %T is overridden by #%d %T (authorized by api.OverrideSegment: %s); %s",
					path, len(idxs), li, d.Providers[li], winIdx, winner, reason, docsHintOverride),
			})
		}
	}
	return out
}

// whitelistWarnings 把 WithUnimplementedSegments 的逃逸舱做成计划警告。
func whitelistWarnings(pp *providerPlan) []api.Diagnostic {
	names := make([]string, 0, len(pp.unimplemented))
	for name := range pp.unimplemented {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]api.Diagnostic, 0, len(names))
	for _, name := range names {
		out = append(out, api.Diagnostic{
			Level:   api.DiagWarn,
			Code:    "whitelisted",
			Subject: name,
			Message: fmt.Sprintf("segment %q has no consumer and is acknowledged via WithUnimplementedSegments", name),
		})
	}
	return out
}

// opaqueBudgetWarnings 把「Opaque 节点数超预算」显式化（I10：逃逸舱不隐身）。
// budget<=0 表示未声明预算：不告警，但 Plan.OpaqueCount 仍供 CI 设门。
func opaqueBudgetWarnings(budget int, nodes []api.Node) []api.Diagnostic {
	if budget <= 0 {
		return nil
	}
	var keys []string
	for _, n := range nodes {
		if n.Opaque {
			keys = append(keys, string(n.Key))
		}
	}
	if len(keys) <= budget {
		return nil
	}
	sort.Strings(keys)
	return []api.Diagnostic{{
		Level:   api.DiagWarn,
		Code:    "opaque-budget",
		Subject: "opaque",
		Message: fmt.Sprintf("%d opaque node(s) exceed the budget %d: %s", len(keys), budget, strings.Join(keys, ", ")),
	}}
}

// sortAndDedupWarnings 让警告集合与声明序无关（I2 的哈希稳定性）。
func sortAndDedupWarnings(in []api.Diagnostic) []api.Diagnostic {
	if len(in) == 0 {
		return nil
	}
	sort.Slice(in, func(i, j int) bool {
		if in[i].Code != in[j].Code {
			return in[i].Code < in[j].Code
		}
		if in[i].Subject != in[j].Subject {
			return in[i].Subject < in[j].Subject
		}
		return in[i].Message < in[j].Message
	})
	out := in[:1]
	for _, w := range in[1:] {
		last := out[len(out)-1]
		if w.Level == last.Level && w.Code == last.Code && w.Subject == last.Subject && w.Message == last.Message {
			continue
		}
		out = append(out, w)
	}
	return out
}
