// plan_explain.go 是计划的人读渲染（--plan 默认格式）。渲染住在词汇层：
// 输入只有 [Plan] 数据，展示口径（flags/行序）因此与引擎解耦。
package api

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Explain 输出人读格式（--plan 默认）。
func (p *Plan) Explain(w io.Writer) {
	fmt.Fprintf(w, "app: %s %s (env=%s)\n", p.App.Name, p.App.Version, p.App.Env)
	if p.Role != "" {
		fmt.Fprintf(w, "role: %s\n", p.Role)
	}
	fmt.Fprintf(w, "input: %s\n", p.InputHash)

	fmt.Fprintln(w, "nodes:")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, n := range p.Nodes {
		var flags []string
		origin := string(n.Origin)
		if n.Variant != "" {
			origin = "variant:" + n.Variant
		}
		flags = append(flags, origin)
		if n.Opaque {
			flags = append(flags, "opaque")
		}
		if n.Override {
			flags = append(flags, "override: "+n.Reason)
		}
		if n.Reload != ReloadStatic {
			flags = append(flags, "reload="+n.Reload.String())
		}
		if n.Reload == ReloadReconcile && n.Strategy != StrategyInPlace {
			flags = append(flags, "strategy="+n.Strategy.String())
		}
		fmt.Fprintf(tw, "  %s\t%s\tpriority=%d\t%s\n", n.Phase, n.Key, n.Priority, strings.Join(flags, ", "))
		if len(n.Segments) > 0 {
			fmt.Fprintf(tw, "\t\t\tsegments=%s\n", strings.Join(n.Segments, ","))
		}
		if len(n.DependsOn) > 0 {
			deps := make([]string, len(n.DependsOn))
			for i, d := range n.DependsOn {
				deps[i] = string(d)
			}
			fmt.Fprintf(tw, "\t\t\tdependsOn=%s\n", strings.Join(deps, ","))
		}
	}
	_ = tw.Flush()

	fmt.Fprintf(w, "opaque: %d node(s)\n", p.OpaqueCount)

	if len(p.Routes) > 0 {
		fmt.Fprintln(w, "routes:")
		for _, r := range p.Routes {
			rpc := ""
			if r.RPC != "" {
				rpc = " -> " + r.RPC
			}
			fmt.Fprintf(w, "  %-12s %-7s %s%s\n", r.Domain, r.Method, r.Path, rpc)
		}
	}

	if len(p.Variants) > 0 {
		active := 0
		for _, v := range p.Variants {
			if v.Active {
				active++
			}
		}
		fmt.Fprintf(w, "variants: %d (active %d)\n", len(p.Variants), active)
		for _, v := range p.Variants {
			state := "declared"
			if v.Active {
				state = "active"
			}
			fmt.Fprintf(w, "  %-8s %-20s when=%s\n", state, v.Name, VariantWhenLabel(v))
			for _, eff := range VariantEffectLines(v) {
				fmt.Fprintf(w, "           %-20s %s\n", "", eff)
			}
		}
	}

	fmt.Fprintln(w, "segments:")
	for _, s := range p.Segments {
		var status []string
		if len(s.Consumers) > 0 {
			keys := make([]string, len(s.Consumers))
			for i, k := range s.Consumers {
				keys[i] = string(k)
			}
			status = append(status, "consumers="+strings.Join(keys, ","))
		}
		if s.Framework {
			status = append(status, "framework")
		}
		if s.Whitelisted {
			status = append(status, "whitelisted")
		}
		if len(status) == 0 {
			status = append(status, "unconsumed")
		}
		fmt.Fprintf(w, "  %-20s %s\n", s.Path, strings.Join(status, ", "))
	}

	if len(p.Imperative) > 0 {
		fmt.Fprintln(w, "imperative:")
		for _, it := range p.Imperative {
			name := it.Name
			if name == "" {
				name = "-"
			}
			fmt.Fprintf(w, "  %-12s %s\n", it.Kind, name)
		}
	}

	if len(p.Warnings) > 0 {
		fmt.Fprintln(w, "warnings:")
		for _, warn := range p.Warnings {
			subject := ""
			if warn.Subject != "" {
				subject = " [" + warn.Subject + "]"
			}
			fmt.Fprintf(w, "  %s %s%s: %s\n", warn.Level, warn.Code, subject, warn.Message)
		}
	}
	if ph, err := p.Hash(); err != nil {
		fmt.Fprintf(w, "plan hash: <unhashable: %v>\n", err)
	} else {
		fmt.Fprintf(w, "plan hash: %s\n", ph)
	}
}

// VariantWhenLabel 是变体条件的展示形态：无条件声明显式写 (always)，
// 避免空串在 --plan 输出里读成「没条件」。
func VariantWhenLabel(v VariantDecl) string {
	if v.When == "" {
		return "(always)"
	}
	return v.When
}

// VariantEffectLines 是变体增量的可读行（--plan/doctor 共用）：未命中的
// 变体也列出增量声明，运维不需要命中才知道「这个分叉会加什么」。
func VariantEffectLines(v VariantDecl) []string {
	var out []string
	for _, c := range v.Effects.Components {
		line := "component " + c.Name
		if c.Config != "" {
			line += " (segment " + c.Config + ")"
		}
		out = append(out, line)
	}
	for _, r := range v.Effects.Routes {
		line := "route " + strings.ToUpper(strings.TrimSpace(r.Method)) + " " + strings.TrimSpace(r.Path)
		if r.RPC != "" {
			line += " -> " + r.RPC
		}
		out = append(out, line)
	}
	for _, p := range v.Effects.Patches {
		line := "patch " + p.Path + "=" + p.Value
		if p.Reason != "" {
			line += " (reason: " + p.Reason + ")"
		}
		out = append(out, line)
	}
	return out
}
