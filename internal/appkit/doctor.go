// doctor.go 实现设计 §4.9 的 doctor 报告：把装配计划的逃逸舱（Opaque 节点、
// 白名单段、被覆盖的段、警告）与 build tag 分叉集中成一份可读诊断。
//
// doctor 只读：编译计划（Compile 同一路径，不触发 Provider.Build、钩子或
// 阶段 A logger），不写文件、不联网。生成的清单校验属代码生成器职责——
// 运行期二进制不 import 生成器，报告末尾给出 `bald gen --check` 的出口提示。
package appkit

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/kalandramo/bald/api"
	"github.com/spf13/pflag"
)

// Doctor 编译装配计划并向 stdout 输出诊断报告（纯读取，可安全用于运维探针与 CI）。
// 声明了 WithPlanCache 时，报告追加一段与基线的只读对比（缓存不可读只提示，不报错）。
// `--json` 把同一份报告投影成机读形态（DX-17 下半条），契约见 docs/参考/错误码.md。
func Doctor(ctx context.Context, opts ...api.Option) error {
	d := newDecl(opts...)
	d.Args = declArgs(d)
	return doctorRun(ctx, os.Stdout, d)
}

// doctorRun 是 Doctor 的可测核心：声明已定型，输出面可注入（文本与 JSON
// 两个渲染面共用同一份计划与缓存对比，不各算一遍）。
func doctorRun(ctx context.Context, w io.Writer, d *api.Decl) error {
	jsonOut, err := parseDoctorJSONFlag(d.Args)
	if err != nil {
		return err
	}
	cfgFile, err := parseConfigFlag(d.ConfigFile, d.Args)
	if err != nil {
		return err
	}
	d.ConfigFile = cfgFile
	p, err := compileDecl(ctx, d)
	if err != nil {
		return err
	}
	cache := comparePlanCache(d.PlanCache, p)
	domains := newDomainReport(d.Domains)
	if jsonOut {
		return writeDoctorJSON(w, p, BuildTags(), cache, domains)
	}
	writeDoctor(w, p, BuildTags(), cache, domains)
	return nil
}

// parseDoctorJSONFlag 解析 doctor 的 --json：与 --config 同款 pflag 容错
// （未知 flag 容忍、畸形值 fail-fast——W-4 与 serve 同一判据）。
func parseDoctorJSONFlag(args []string) (bool, error) {
	fs := pflag.NewFlagSet("bald", pflag.ContinueOnError)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	var jsonOut bool
	fs.BoolVar(&jsonOut, "json", false, "output the diagnostic report as JSON (stdout)")
	return jsonOut, parseTolerantArgs(fs, args)
}

// domainReport 汇总业务域的声明式迁移进度（设计 §4.6 的量化口径）：声明了
// Declare 的域进入 declared（拓扑可检视），其余整块是 legacy Opaque。名称
// 排序保证同一装配字节稳定。
type domainReport struct {
	declared []string
	legacy   []string
}

func newDomainReport(domains []api.Domain) domainReport {
	var r domainReport
	for _, d := range domains {
		if d.Declare != nil {
			r.declared = append(r.declared, d.Name)
			continue
		}
		r.legacy = append(r.legacy, d.Name)
	}
	sort.Strings(r.declared)
	sort.Strings(r.legacy)
	return r
}

// write 渲染域迁移进度（无业务域时整体省略）。
func (r domainReport) write(w io.Writer) {
	total := len(r.declared) + len(r.legacy)
	if total == 0 {
		return
	}
	fmt.Fprintf(w, "\ndomains: %d (declared %d, legacy %d)\n", total, len(r.declared), len(r.legacy))
	printSegments(w, "declared", r.declared)
	printSegments(w, "legacy", r.legacy)
}

type doctorNodeSummary struct {
	phases    map[string]int
	opaque    []string
	overrides []api.Node
}

func summarizeDoctorNodes(nodes []api.Node) doctorNodeSummary {
	summary := doctorNodeSummary{
		phases:    make(map[string]int),
		opaque:    []string{},
		overrides: []api.Node{},
	}
	for _, n := range nodes {
		summary.phases[n.Phase.String()]++
		if n.Opaque {
			summary.opaque = append(summary.opaque, string(n.Key))
		}
		if n.Override {
			summary.overrides = append(summary.overrides, n)
		}
	}
	sort.Strings(summary.opaque)
	sort.Slice(summary.overrides, func(i, j int) bool { return summary.overrides[i].Key < summary.overrides[j].Key })
	return summary
}

// writeDoctor 渲染 doctor 报告。所有清单按字典序输出，保证同一计划字节稳定。
func writeDoctor(w io.Writer, p *api.Plan, tags []string, cache *planCacheBaseline, domains domainReport) {
	fmt.Fprintln(w, "bald doctor")
	fmt.Fprintf(w, "app: %s %s (env=%s)\n", p.App.Name, p.App.Version, p.App.Env)
	if p.Role != "" {
		fmt.Fprintf(w, "role: %s\n", p.Role)
	}
	fmt.Fprintf(w, "input: %s\n", p.InputHash)
	if ph, err := p.Hash(); err != nil {
		fmt.Fprintf(w, "plan:  <unhashable: %v>\n", err)
	} else {
		fmt.Fprintf(w, "plan:  %s\n", ph)
	}
	writePlanCacheSection(w, cache, p)

	// 节点：阶段分布 + 逃逸舱清单（Opaque 节点逐个列名，I10 不隐身）。
	fmt.Fprintf(w, "\nnodes: %d (opaque %d)\n", len(p.Nodes), p.OpaqueCount)
	nodeSummary := summarizeDoctorNodes(p.Nodes)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	names := make([]string, 0, len(nodeSummary.phases))
	for name := range nodeSummary.phases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Fprintf(tw, "  phase %s\t%d\n", name, nodeSummary.phases[name])
	}
	_ = tw.Flush()
	if len(nodeSummary.opaque) > 0 {
		fmt.Fprintf(w, "  opaque: %s\n", strings.Join(nodeSummary.opaque, ", "))
	}
	for _, n := range nodeSummary.overrides {
		fmt.Fprintf(w, "  override: %s (%s)\n", n.Key, n.Reason)
	}
	if len(p.Imperative) > 0 {
		// 命令式槽位可见化：闭包不进节点拓扑，但 doctor 必须如实列出。
		fmt.Fprintf(w, "  imperative: %d\n", len(p.Imperative))
		for _, it := range p.Imperative {
			name := it.Name
			if name == "" {
				name = "-"
			}
			fmt.Fprintf(w, "    %s: %s\n", it.Kind, name)
		}
	}
	if len(p.Routes) > 0 {
		// 路由清单来自域声明（Domain.RouteTable），按计划序打印。
		fmt.Fprintf(w, "  routes: %d\n", len(p.Routes))
		for _, r := range p.Routes {
			rpc := ""
			if r.RPC != "" {
				rpc = " -> " + r.RPC
			}
			fmt.Fprintf(w, "    %s %-6s %s%s\n", r.Domain, r.Method, r.Path, rpc)
		}
	}
	if len(p.Variants) > 0 {
		// 变体声明恒列出（含未命中者）：不带 tag 的构建也能看到声明了什么，
		// 命中状态只反映这个二进制怎么编的。
		active := 0
		for _, v := range p.Variants {
			if v.Active {
				active++
			}
		}
		fmt.Fprintf(w, "  variants: %d (active %d)\n", len(p.Variants), active)
		for _, v := range p.Variants {
			state := "declared"
			if v.Active {
				state = "active"
			}
			fmt.Fprintf(w, "    %-8s %-20s when=%s\n", state, v.Name, api.VariantWhenLabel(v))
			for _, eff := range api.VariantEffectLines(v) {
				fmt.Fprintf(w, "             %s\n", eff)
			}
		}
	}
	domains.write(w)

	// 段：未消费、白名单、框架自持、有消费者的段各自成组。分组只有一个
	// 数据源（classifySegments），JSON 形态与这里共用，不各算一遍。
	view := classifySegments(p)
	fmt.Fprintf(w, "\nsegments: %d (consumed %d, whitelisted %d, framework %d, unconsumed %d)\n",
		len(p.Segments), len(view.consumed), len(view.whitelisted), len(view.framework), len(view.unconsumed))
	printSegments(w, "whitelisted", view.whitelisted)
	printSegments(w, "framework", view.framework)
	printSegments(w, "unconsumed", view.unconsumed)
	if len(view.unconsumed) > 0 {
		fmt.Fprintln(w, "  hint: unconsumed segments fail startup (L3); provide a Provider or whitelist explicitly")
		fmt.Fprintln(w, "  "+docsHintL3)
	}

	if len(tags) > 0 {
		fmt.Fprintf(w, "\nbuild tags: %s\n", strings.Join(tags, ","))
	} else {
		fmt.Fprintln(w, "\nbuild tags: (none)")
	}

	fmt.Fprintf(w, "\nwarnings: %d\n", len(p.Warnings))
	for _, warn := range p.Warnings {
		subject := ""
		if warn.Subject != "" {
			subject = " [" + warn.Subject + "]"
		}
		fmt.Fprintf(w, "  %s %s%s: %s\n", warn.Level, warn.Code, subject, warn.Message)
	}

	fmt.Fprintln(w, "\ngen: run `bald gen app --check` and `bald gen domain --check` in the generated tree")
}

// writePlanCacheSection 渲染缓存基线对比：一行摘要 + 节点级差异（+ 新增 /
// - 移除 / ~ 期望态或依赖变化）。无缓存声明时整体省略。
func writePlanCacheSection(w io.Writer, b *planCacheBaseline, p *api.Plan) {
	if b == nil {
		return
	}
	switch {
	case b.Err != nil:
		fmt.Fprintf(w, "cache: %s (unavailable: %v)\n", b.Path, b.Err)
		return
	case b.Entry == nil:
		if p.Role == "" {
			fmt.Fprintf(w, "cache: %s (no baseline yet)\n", b.Path)
		} else {
			fmt.Fprintf(w, "cache: %s (no baseline for role %q)\n", b.Path, p.Role)
		}
		return
	}
	fmt.Fprintf(w, "cache: %s (baseline %s, recorded %s)\n",
		b.Path, hashPrefix(b.Entry.PlanHash), b.Entry.RecordedAt)
	if b.InputChanged {
		fmt.Fprintf(w, "  input changed since baseline: %s -> %s\n",
			hashPrefix(b.Entry.InputHash), hashPrefix(p.InputHash))
	}
	if !b.PlanChanged && b.Change.Empty() {
		// 限定判据：这里只断言装配声明（节点 + 命令式槽位 + 路由 + 变体）未变，
		// 不断言 Plan.Hash 相等——告警/段视图变化不进此判据（上方 plan: 行给出
		// 当前整份计划哈希，需要严格比对时以它为准）。诊断差异另行列出。
		fmt.Fprintln(w, "  plan unchanged: nodes + imperative slots + routes + variants")
		if len(b.Diagnostics) == 0 {
			return
		}
	}
	if b.PlanChanged {
		if b.Change.Empty() && len(b.Routes) == 0 && len(b.Variants) == 0 {
			// 装配哈希变了但节点/槽位/路由/变体身份对比为空：变化只在节点属性
			// （priority/phase/segments/opaque 等）。如实报出，不谎报 unchanged，
			// 也不假装能逐项列出。路由/变体已有自己的差异段，不再冒充属性变化。
			fmt.Fprintln(w, "  plan changed: node attributes (priority/phase/segments)")
		}
		if len(b.Change.Changes) > 0 {
			fmt.Fprintf(w, "  plan changed: %d node(s)\n", len(b.Change.Changes))
			for _, ch := range b.Change.Changes {
				switch {
				case ch.Added:
					fmt.Fprintf(w, "    + %s (%s, %s)\n", ch.Key, ch.Kind, ch.Policy)
				case ch.Removed:
					fmt.Fprintf(w, "    - %s (%s, %s)\n", ch.Key, ch.Kind, ch.Policy)
				default:
					var what []string
					if ch.From != ch.To {
						what = append(what, "desired state")
					}
					if ch.DepsChanged {
						what = append(what, "dependencies")
					}
					fmt.Fprintf(w, "    ~ %s (%s, %s): %s\n", ch.Key, ch.Kind, ch.Policy, strings.Join(what, " + "))
				}
			}
		}
		if len(b.Change.Imperative) > 0 {
			// 命令式槽位（effect/keyWatch/reconcile/hook 等）不进节点拓扑，但闭包
			// 增删同样改变运行期行为——计划缓存要回答「装配变了什么」，就逐条列出。
			fmt.Fprintf(w, "  imperative slots changed: %d\n", len(b.Change.Imperative))
			for _, ic := range b.Change.Imperative {
				mark := "+"
				if ic.Removed {
					mark = "-"
				}
				name := ic.Name
				if name == "" {
					name = "-"
				}
				fmt.Fprintf(w, "    %s %s: %s\n", mark, ic.Kind, name)
			}
		}
		if len(b.Routes) > 0 {
			// 路由清单（Domain.RouteTable / 生成物 routes.<Name>）是声明面的
			// 一部分：加一条或换一条路径都改变运行期 REST 面，逐条列出。
			fmt.Fprintf(w, "  routes changed: %d\n", len(b.Routes))
			for _, rc := range b.Routes {
				mark := "+"
				if rc.Removed {
					mark = "-"
				}
				rpc := ""
				if rc.RPC != "" {
					rpc = " -> " + rc.RPC
				}
				fmt.Fprintf(w, "    %s %s %s %s%s\n", mark, rc.Domain, rc.Method, rc.Path, rpc)
			}
		}
		if len(b.Variants) > 0 {
			// 变体声明（AppSpec.variants → Plan.Variants）是声明面的一部分：
			// 增删、条件表达式改写与命中态（Active，由二进制实际的构建约束
			// 求值决定）变化都改变装配口径，逐条列出。
			fmt.Fprintf(w, "  variants changed: %d\n", len(b.Variants))
			for _, vc := range b.Variants {
				state := "declared"
				if vc.Active {
					state = "active"
				}
				when := vc.When
				if when == "" {
					when = "(always)"
				}
				switch {
				case vc.Added:
					fmt.Fprintf(w, "    + %-20s %s when=%s\n", vc.Name, state, when)
				case vc.Removed:
					fmt.Fprintf(w, "    - %-20s %s when=%s\n", vc.Name, state, when)
				default:
					var what []string
					if vc.WhenChanged {
						what = append(what, "when")
					}
					if vc.EffectsChanged {
						what = append(what, "effects")
					}
					if vc.ActiveChanged {
						what = append(what, "active")
					}
					if vc.DetailChanged {
						what = append(what, "detail")
					}
					fmt.Fprintf(w, "    ~ %-20s when=%s: %s\n", vc.Name, when, strings.Join(what, " + "))
				}
			}
		}
	}
	if len(b.Diagnostics) > 0 {
		// 诊断（ambient 接线、覆盖裁决等）不进拓扑，但同样是声明变化：与节点
		// 差异分开列，避免把「告警变了」读成「装配变了」。
		fmt.Fprintf(w, "  diagnostics changed: %d\n", len(b.Diagnostics))
		for _, dc := range b.Diagnostics {
			mark := "+"
			if dc.Removed {
				mark = "-"
			}
			subject := ""
			if dc.Subject != "" {
				subject = " (" + dc.Subject + ")"
			}
			fmt.Fprintf(w, "    %s %s %s%s: %s\n", mark, dc.Level, dc.Code, subject, dc.Message)
		}
	}
}

// hashPrefix 截断摘要用于报告行（完整值在 plan: / input: 行）。
func hashPrefix(h string) string {
	if len(h) <= 12 {
		return h
	}
	return h[:12]
}

func printSegments(w io.Writer, label string, paths []string) {
	if len(paths) == 0 {
		return
	}
	sort.Strings(paths)
	fmt.Fprintf(w, "  %s: %s\n", label, strings.Join(paths, ", "))
}

// ---- doctor --json（DX-17 下半条）：报告的机读投影 ----
//
// 输出契约由 docs/参考/错误码.md 的 doctor-json 围栏 + internal/docscheck 的
// TestDoctorJSONSchema 对账：闭集（段四态 / 诊断级别与 code / 缓存态）不是自证
// ——常量声明在这里逐个与围栏核对，诊断 code 按生产点字面量扫描。文本形态
// （writeDoctor）与 JSON 形态共用同一份计划与段分组；差异明细只在文本形态列出。

// segmentStatus 是段在诊断报告里的四态（与文本形态的分组同义，优先级：
// 有消费者 > 白名单 > 框架自持 > 未消费）。
type segmentStatus string

const (
	statusConsumed    segmentStatus = "consumed"
	statusWhitelisted segmentStatus = "whitelisted"
	statusFramework   segmentStatus = "framework"
	statusUnconsumed  segmentStatus = "unconsumed"
)

// segmentStatusOf 给单段定态；classifySegments 与 JSON 形态都从这里取，
// 优先级只写这一份。
func segmentStatusOf(s api.SegmentUse) segmentStatus {
	switch {
	case len(s.Consumers) > 0:
		return statusConsumed
	case s.Whitelisted:
		return statusWhitelisted
	case s.Framework:
		return statusFramework
	default:
		return statusUnconsumed
	}
}

// doctorSegmentView 是段四态分组的唯一数据源。
type doctorSegmentView struct {
	consumed    []string
	whitelisted []string
	framework   []string
	unconsumed  []string
}

func classifySegments(p *api.Plan) doctorSegmentView {
	var v doctorSegmentView
	for _, s := range p.Segments {
		switch segmentStatusOf(s) {
		case statusConsumed:
			v.consumed = append(v.consumed, s.Path)
		case statusWhitelisted:
			v.whitelisted = append(v.whitelisted, s.Path)
		case statusFramework:
			v.framework = append(v.framework, s.Path)
		default:
			v.unconsumed = append(v.unconsumed, s.Path)
		}
	}
	return v
}

// cacheState 是缓存对比在 JSON 形态里的四态闭集（guide §4 的四种缓存行
// 折叠成机器可判的值：unavailable / no-baseline / unchanged / changed）。
type cacheState string

const (
	cacheUnavailable cacheState = "unavailable"
	cacheNoBaseline  cacheState = "no-baseline"
	cacheUnchanged   cacheState = "unchanged"
	cacheChanged     cacheState = "changed"
)

// doctorJSONReport 是 `doctor --json` 的输出体。数组恒为数组（不产 null）；
// domains 与 cache 在无业务域 / 未声明缓存时字段缺省。
type doctorJSONReport struct {
	App        api.AppMeta          `json:"app"`
	Role       string               `json:"role,omitempty"`
	InputHash  string               `json:"inputHash"`
	PlanHash   string               `json:"planHash"`
	Cache      *doctorJSONCache     `json:"cache,omitempty"`
	Nodes      doctorJSONNodes      `json:"nodes"`
	Opaque     []string             `json:"opaque"`
	Overrides  []doctorJSONOverride `json:"overrides"`
	Imperative []api.Imperative     `json:"imperative"`
	Routes     []api.Route          `json:"routes"`
	Variants   []doctorJSONVariant  `json:"variants"`
	Domains    *doctorJSONDomains   `json:"domains,omitempty"`
	Segments   []doctorJSONSegment  `json:"segments"`
	BuildTags  []string             `json:"buildTags"`
	Warnings   []api.Diagnostic     `json:"warnings"`
}

type doctorJSONNodes struct {
	Total  int            `json:"total"`
	Opaque int            `json:"opaque"`
	Phases map[string]int `json:"phases"`
}

type doctorJSONOverride struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

type doctorJSONVariant struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
	When   string `json:"when"` // VariantWhenLabel：无条件声明显式写 (always)
}

type doctorJSONDomains struct {
	Declared []string `json:"declared"`
	Legacy   []string `json:"legacy"`
}

type doctorJSONSegment struct {
	Path   string        `json:"path"`
	Status segmentStatus `json:"status"`
}

type doctorJSONCache struct {
	Path             string     `json:"path"`
	State            cacheState `json:"state"`
	BaselinePlanHash string     `json:"baselinePlanHash,omitempty"`
	RecordedAt       string     `json:"recordedAt,omitempty"`
	InputChanged     bool       `json:"inputChanged,omitempty"`
	Error            string     `json:"error,omitempty"`
}

// doctorJSONCacheFrom 把缓存基线对比投影成 JSON 形态。逐项差异明细只在
// 文本形态列出：JSON 给 state 与两侧哈希，CI 判据用 state == "unchanged"；
// 需要逐节点/路由/变体/诊断明细时读文本形态（doctor-r06 的 hash 判据不受影响）。
func doctorJSONCacheFrom(b *planCacheBaseline) *doctorJSONCache {
	if b == nil {
		return nil
	}
	c := &doctorJSONCache{Path: b.Path}
	if b.Err != nil {
		c.State = cacheUnavailable
		c.Error = b.Err.Error()
		return c
	}
	if b.Entry == nil {
		c.State = cacheNoBaseline
		return c
	}
	c.BaselinePlanHash = b.Entry.PlanHash
	c.RecordedAt = b.Entry.RecordedAt
	c.InputChanged = b.InputChanged
	if b.PlanChanged || !b.Change.Empty() || len(b.Routes) > 0 || len(b.Variants) > 0 || len(b.Diagnostics) > 0 {
		c.State = cacheChanged
	} else {
		c.State = cacheUnchanged
	}
	return c
}

// writeDoctorJSON 渲染 JSON 形态。输入与 writeDoctor 同源；planHash 失败
// 时不产出报告（J4 fail-closed：空摘要会被下游当稳定值比较，两条都失败的
// 计划互相「匹配」比报错危险得多）。
func writeDoctorJSON(w io.Writer, p *api.Plan, tags []string, cache *planCacheBaseline, domains domainReport) error {
	ph, err := p.Hash()
	if err != nil {
		return fmt.Errorf("appkit: doctor --json: plan hash: %w", err)
	}
	rep := doctorJSONReport{
		App:        p.App,
		Role:       p.Role,
		InputHash:  p.InputHash,
		PlanHash:   ph,
		Cache:      doctorJSONCacheFrom(cache),
		Nodes:      doctorJSONNodes{Total: len(p.Nodes), Opaque: p.OpaqueCount, Phases: map[string]int{}},
		Opaque:     []string{},
		Overrides:  []doctorJSONOverride{},
		Imperative: []api.Imperative{},
		Routes:     []api.Route{},
		Variants:   []doctorJSONVariant{},
		Segments:   []doctorJSONSegment{},
		BuildTags:  []string{},
		Warnings:   []api.Diagnostic{},
	}
	nodeSummary := summarizeDoctorNodes(p.Nodes)
	rep.Nodes.Phases = nodeSummary.phases
	rep.Opaque = nodeSummary.opaque
	for _, n := range nodeSummary.overrides {
		rep.Overrides = append(rep.Overrides, doctorJSONOverride{Key: string(n.Key), Reason: n.Reason})
	}
	if len(p.Imperative) > 0 {
		rep.Imperative = append(rep.Imperative, p.Imperative...)
	}
	if len(p.Routes) > 0 {
		rep.Routes = append(rep.Routes, p.Routes...)
	}
	for _, v := range p.Variants {
		rep.Variants = append(rep.Variants, doctorJSONVariant{Name: v.Name, Active: v.Active, When: api.VariantWhenLabel(v)})
	}
	if total := len(domains.declared) + len(domains.legacy); total > 0 {
		rep.Domains = &doctorJSONDomains{
			Declared: append([]string{}, domains.declared...),
			Legacy:   append([]string{}, domains.legacy...),
		}
	}
	for _, s := range p.Segments {
		rep.Segments = append(rep.Segments, doctorJSONSegment{Path: s.Path, Status: segmentStatusOf(s)})
	}
	if len(tags) > 0 {
		rep.BuildTags = append(rep.BuildTags, tags...)
	}
	if len(p.Warnings) > 0 {
		rep.Warnings = append(rep.Warnings, p.Warnings...)
	}
	raw, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return fmt.Errorf("appkit: doctor --json: marshal: %w", err)
	}
	_, err = w.Write(append(raw, '\n'))
	return err
}
