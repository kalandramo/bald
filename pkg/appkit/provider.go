// provider.go 实现段驱动的 Provider 装配抽象（v2：Plan/Build 分离）。
//
// 核心抽象：
//
//	type Provider interface {
//	    Option                        // Provider 值可直接作为 Option 传入 MustServe/NewApp
//	    Segments() []SegmentPath       // 声明消费/归属的契约段路径
//	    Plan(ctx, PlanScope) ([]Node, error)          // 纯函数：声明阶段/优先级/依赖/停机约束
//	    Build(ctx, ApplyScope, Node) (any, Cleanup, error) // 唯一允许副作用的入口
//	}
//	func Providers(ps ...api.Provider) Option
//
// v2 把「计划」与「构建」拆开：Plan 只读契约与声明，返回带 Phase/Priority/
// DependsOn/TeardownAfter 的节点；引擎以节点为唯一排序源（不再维护
// stageBRank/cleanupOrder 手工表），Build 按节点顺序逐项执行。计划表达不了
// 的部分（Domain Wire、程序化 Registrar、命令式组件、std server）以 Opaque
// 节点进计划——如实标出，不假装可分析。
//
// 装配引擎（assemble，bootstrap.go）按 Provider 计划执行，不手写逐域调用：
//
//  1. 解析声明：收集全部 Provider，按**精确段路径**做末者胜（后声明的 Provider
//     接管同一路径——std.Standard() 的默认后端由此可被用户 Provider 覆盖；
//     不同路径并存——server.http 与 server.asynq 可同时由不同 Provider 供给）；
//     段归属重复在计划中以 override 警告显式化（只告警，不改变末者胜）。
//  2. 节点归一：每个 Provider 的 Plan 产出一个节点（Phase/Priority/Key/…）；
//     引擎校验节点阶段与段族一致（config→Configure、server→Serve、其余→
//     Bootstrap），按节点对同 Key 冲突做 I4 裁决（唯一 Override + Reason 胜出，
//     其余失败）。
//  3. 段存在性 gate：段缺失 = Provider 跳过（合法）；config 段无条件构建。
//  4. 排序：orderNodes（阶段 → Kahn 拓扑 → (Priority, Key)）是唯一排序实现。
//  5. 构建：阶段 B / 迟后阶段逐节点 Build；产物入库（storeProduct）、cleanup
//     入节点槽位。
//  6. 停机：teardownOrder 由「Apply 逆序 + TeardownAfter」推出停机序（audit
//     等节点可声明 ["*"] 排到最后），Effect 按停机序的逆序注册。
//  7. L3 覆盖检查（segment_coverage.go）：段实际出现 − 已消费 − 白名单，非空
//     即启动期报错。
//
// logger 与 app 两个段**不在 Provider 构建循环里**：它们的消费是无条件的，
// 且 logger 承载两阶段重建与热更——logger Provider 的 Plan 节点进计划，
// Build 经 loggerSource 专用通道调用（见 bootstrap.go）。
package appkit

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/kalandramo/bald/errcode"
	"github.com/kalandramo/bald/pkg/appkit/api"

	"google.golang.org/protobuf/reflect/protoreflect"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// segmentPathKnown 判定白名单条目是否为 BootstrapConfig 的真实字段路径
// （逐级消息型字段）。空路径 / 未知字段 / 末端非消息型均判未知。
func segmentPathKnown(path string) bool {
	if path == "" {
		return false
	}
	m := (&bootstrapv1.BootstrapConfig{}).ProtoReflect()
	for _, name := range strings.Split(path, ".") {
		fd := m.Descriptor().Fields().ByName(protoreflect.Name(name))
		if fd == nil || fd.Kind() != protoreflect.MessageKind || fd.IsList() {
			return false // repeated message 不是段：Value.Message() 撞上 list 会 panic
		}
		m = m.Get(fd).Message()
	}
	return true
}

// ---------------------------------------------------------------------------
// 段路径工具
// ---------------------------------------------------------------------------

// segmentTop 返回段路径的顶层段名（"database.sql" → "database"）。
func segmentTop(path string) string {
	if i := strings.IndexByte(path, '.'); i >= 0 {
		return path[:i]
	}
	return path
}

// segmentPresent 按路径判定契约段是否实际出现：逐级以 protobuf 反射下钻，
// 消息型字段非 nil 即 present（与 presentTopLevelSegments 同一判定语义）。
// cfg 为 nil 或中途缺字段 → false。
func segmentPresent(cfg *bootstrapv1.BootstrapConfig, path string) bool {
	if cfg == nil || path == "" {
		return false
	}
	m := cfg.ProtoReflect()
	for _, name := range strings.Split(path, ".") {
		if !m.IsValid() {
			return false
		}
		fd := m.Descriptor().Fields().ByName(protoreflect.Name(name))
		if fd == nil || fd.Kind() != protoreflect.MessageKind || fd.IsList() {
			return false // 顶层段与中间层均为消息型；标量与 repeated 不构成段路径
		}
		v := m.Get(fd)
		if !v.Message().IsValid() {
			return false
		}
		m = v.Message()
	}
	return true
}

// presentChildSegments 枚举 msg 已出现的直接子段（消息型字段非 nil），
// 按字段声明序返回段名。供 server 子段覆盖检查使用（替代 bootstrap
// serverSections 手工枚举表——段名由契约反射给出，新子段自动纳入）。
//
// google.protobuf 的 well-known types（Duration/Value/FieldMask 等）是值
// 类型而非配置段：app.stop_timeout 是 Duration，按子段消费判定会制造
// 「app.stop_timeout 没有实现」这类噪音，故跳过。
func presentChildSegments(msg protoreflect.Message) []string {
	var out []string
	fields := msg.Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if fd.Kind() != protoreflect.MessageKind || fd.IsList() {
			continue
		}
		if strings.HasPrefix(string(fd.Message().FullName()), "google.protobuf.") {
			continue
		}
		if msg.Get(fd).Message().IsValid() {
			out = append(out, fd.TextName())
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// 装配计划：解析、分阶段、排序
// ---------------------------------------------------------------------------

// providerPhase 是 Provider 的构建时机（按其声明路径的顶层段归类）。
type providerPhase int

const (
	// phaseConstruct 构造期构建（config 段：层产出先于 App 构造，经运行期 Decl 的 ConfigLayers 生效）。
	phaseConstruct providerPhase = iota
	// phaseStageB 阶段 B（Run 期框架 BeforeStart 钩子内、业务钩子之前）。
	phaseStageB
	// phaseLate 迟后阶段（业务 BeforeStart 钩子之后；server 段——服务器构造
	// 消费业务建好的运行期资源，wiring_order_test 钉住该时序）。
	phaseLate
	// phaseLogger logger 段专用：不进循环，由引擎按两阶段+热更协议调用
	// （见 bootstrap.go 的 loggerSource 适配）。
	phaseLogger
)

// phaseByTop 按顶层段归类构建时机。除表内三类（config/server/logger）外，
// 一切段——含未来新增与第三方段——缺省在阶段 B 构建。
func phaseByTop(top string) providerPhase {
	switch top {
	case "config":
		return phaseConstruct
	case "server":
		return phaseLate
	case "logger":
		return phaseLogger
	default:
		return phaseStageB
	}
}

// providerEntry 把 Provider 与其 Plan 节点绑定：节点是执行与排序的唯一依据。
type providerEntry struct {
	prov api.Provider
	node api.Node
}

// providerPlan 是装配期解析完成的 Provider 计划：路径末者胜后的活跃集合，
// Plan 节点经冲突裁决（I4）与统一排序，按阶段分组。
type providerPlan struct {
	// byPath 记录每条声明路径的最终归属（末者胜；值 = active 下标+1，0 = 无归属）。
	byPath map[api.SegmentPath]int
	// active 是末者胜后的活跃 Provider（保声明序；含被程序化 Registrar 接管
	// 而跳过构建的纯 registry Provider——L3 覆盖检查仍视其段为已消费）。
	active []api.Provider

	// entries 是存活节点（冲突裁决后），按全局 apply 序排列（不含 logger）。
	entries []providerEntry
	// construct/stageB/late 是 entries 的阶段视图（阶段内 apply 序）。
	construct []providerEntry
	stageB    []providerEntry
	late      []providerEntry

	// loggerProv/loggerNode 是日志装配的专用通道（恒非 nil：零声明回退内置
	// StandardLoggerProvider）。logger 不在 entries 里——它走两阶段 + 热更协议。
	loggerProv api.Provider
	loggerNode api.Node

	// applyNodes 是停机推导的输入：logger 节点 + 阶段 B 节点（apply 序）。
	applyNodes []api.Node
	// teardown 是停机序（先执行者在前）：Apply 逆序 + TeardownAfter 约束（I5）。
	teardown []api.ResourceKey
	// effectName 是节点停机 Effect 名（键 = 节点 Key；与旧 Effect 名逐字一致）。
	effectName map[api.ResourceKey]string

	// domainNodes 是声明域节点 → 所属域（planFrom 填充）：装配期据此为
	// ReloadReconcile 的声明节点注册域协调钩子（Domain.Reconcile）。
	domainNodes map[api.ResourceKey]api.Domain

	// unimplemented 是白名单集合（查 O(1)）。
	unimplemented map[string]bool
	// warnings 是计划期诊断（同 Key 覆盖等），由 Compile 并入 Plan.Warnings。
	warnings []api.Diagnostic
}

// globalMeterSegments 点名「其 Provider 会把进程全局 OTel MeterProvider 换成
// 自己那一个」的契约段。一个进程只有一个 otel.MeterProvider，后建者顶掉先建者
// 且被顶掉一侧的全部指标静默丢失，故与 registry 同族按单选裁决。
//
// 两处写入点均为无条件调用（实测）：metrics/otel 的 New 与
// contrib/observability-otlp 的 metrics.Setup 各调一次 otel.SetMeterProvider，
// 后者还在 prometheus/otlp 两个 type 上都走同一条。段路径在此点名而不是由
// Provider 自声明：appkit 与两个适配器分属不同 module，互 require 即成模块环
// （同 bootstrap.go 的 driverGRPCGateway 口径）。代价是新写入方不会自动进表，
// 但这条代价现在有闸门盯着：internal/docscheck 的
// TestGlobalMeterWritersAreInGateTable 用 go/ast 从全仓非测试源码派生写入方个数，
// 与本表的条数比对——漏一条即判红（登记册 §7.31 残余①）。
var globalMeterSegments = map[string]bool{
	"metrics":              true,
	"instrumentation.otlp": true,
}

// providerClaimsGlobalMeter 报告该 Provider 是否声明了全局 MeterProvider 写入段。
func providerClaimsGlobalMeter(segs []api.SegmentPath) (string, bool) {
	for _, s := range segs {
		if globalMeterSegments[string(s)] {
			return string(s), true
		}
	}
	return "", false
}

// newProviderPlan 解析 Decl.Providers：路径末者胜 → 段存在性 gate →
// Provider.Plan → 节点冲突裁决 → 统一排序。校验：空段路径、跨阶段段族、
// 每 Provider 恰一节点、节点阶段与段族一致。
func newProviderPlan(ctx context.Context, d *api.Decl, cfg *bootstrapv1.BootstrapConfig, settings map[string]any) (*providerPlan, error) {
	plan := &providerPlan{
		byPath:        map[api.SegmentPath]int{},
		unimplemented: map[string]bool{},
		effectName:    map[api.ResourceKey]string{},
	}
	for _, name := range d.UnimplementedSegments {
		if name == "" {
			return nil, fmt.Errorf("appkit: WithUnimplementedSegments: empty segment path (want a BootstrapConfig field path like \"script\" or \"server.asynq\")")
		}
		if !segmentPathKnown(name) {
			return nil, fmt.Errorf("appkit: WithUnimplementedSegments(%q): unknown bootstrap segment path (want a BootstrapConfig field path like \"script\" or \"server.asynq\")", name)
		}
		plan.unimplemented[name] = true
	}
	if d.OpaqueBudget < 0 {
		return nil, fmt.Errorf("appkit: WithOpaqueBudget(%d): budget must be >= 0 (0 = unmanaged)", d.OpaqueBudget)
	}

	// 1. 路径归属：先收集每条路径的**全部**声明者，再按「同段多声明是否被
	// 显式授权」裁决。
	//
	// v0.64.0 起同段多声明默认是硬错误（ADR-0001）。此前是静默末者胜，于是
	// 「手误写了两遍」与「刻意替换框架默认后端」在日志上无法区分，且声明顺序
	// 成了隐式 API。唯一合法通道是 api.OverrideSegment 登记过的路径：那时末位
	// 声明者接管（顺序语义不变，但有人写了理由）。
	ownersByPath := map[api.SegmentPath][]int{}
	for i, p := range d.Providers {
		segs := p.Segments()
		if len(segs) == 0 {
			return nil, fmt.Errorf("appkit: provider %T declares no segments (Segments must not be empty)", p)
		}
		for _, s := range segs {
			if s == "" {
				return nil, fmt.Errorf("appkit: provider %T declares an empty segment path", p)
			}
			ownersByPath[s] = append(ownersByPath[s], i)
		}
	}

	overrides := map[api.SegmentPath]string{}
	for _, o := range d.SegmentOverrides {
		if o.Path == "" {
			return nil, fmt.Errorf("appkit: OverrideSegment: empty segment path (want a BootstrapConfig field path like \"server.http\")")
		}
		if strings.TrimSpace(o.Reason) == "" {
			return nil, fmt.Errorf("appkit: OverrideSegment(%q): empty reason; the reason is the only information this authorization carries", o.Path)
		}
		if _, dup := overrides[o.Path]; dup {
			return nil, fmt.Errorf("appkit: OverrideSegment(%q): declared more than once; exactly one authorization per segment path", o.Path)
		}
		overrides[o.Path] = o.Reason
	}

	lastOwner := map[api.SegmentPath]int{}
	var conflicts []string
	for _, path := range sortedSegmentPaths(ownersByPath) {
		idxs := ownersByPath[path]
		if len(idxs) == 1 {
			lastOwner[path] = idxs[0]
			continue
		}
		if _, ok := overrides[path]; !ok {
			conflicts = append(conflicts, duplicateSegmentConflict(path, idxs, d))
			continue
		}
		lastOwner[path] = idxs[len(idxs)-1]
	}
	if len(conflicts) > 0 {
		return nil, errcode.Wrap(errcode.CodeDuplicateSegment, errors.New(strings.Join(conflicts, "\n")))
	}
	// 登记了却无人声明该路径：几乎总是路径写错，静默忽略等于把「覆盖没生效」
	// 这件事故意藏起来。
	for _, path := range sortedOverridePaths(overrides) {
		if _, ok := ownersByPath[path]; !ok {
			return nil, errcode.Wrap(errcode.CodeBadOverride,
				fmt.Errorf("appkit: OverrideSegment(%q): no provider declares this segment path; the path is likely misspelled (see: docs/架构决策/ADR-0001-重复段默认报错.md)", path))
		}
	}
	owned := map[int]bool{}
	for _, i := range lastOwner {
		owned[i] = true
	}

	// 2. 活跃集合 + Plan 纯推导。段存在性 gate 在此一次完成：config 段无条件
	// （源可独立于契约 config 段存在）、logger 恒规划（两阶段协议）、其余段
	// 缺失即跳过（合法，L2）。
	scope := api.PlanScope{Config: cfg, Decl: d, Role: d.Role, Settings: settings}
	var (
		allEntries []providerEntry
		haveLogger bool
		// registry 是单选域：契约同时声明 registry.etcd 与 registry.consul 且
		// 两者 Provider 都在时，后建者会静默覆盖先建者——计划期直接报错，
		// 不留给运行期。
		registryOwners []string
		// globalMeterOwners 同族单选：见 globalMeterSegments。
		globalMeterOwners []string
	)
	for i, p := range d.Providers {
		if !owned[i] {
			continue
		}
		segs := p.Segments()
		plan.active = append(plan.active, p)
		for _, s := range segs {
			plan.byPath[s] = len(plan.active) // 1-based；后写覆盖前写 = 末者胜
		}
		ph, err := providerPhaseFamily(p)
		if err != nil {
			return nil, err
		}
		// 显式 Registrar 实例接管 registry 段：纯 registry Provider 整体跳过
		//（程序化接管 = 刻意覆盖）。
		if d.Registrar != nil && providerAllTop(p, "registry") {
			continue
		}
		if ph != phaseConstruct && ph != phaseLogger && !providerTriggered(cfg, p) {
			continue
		}
		planned, err := p.Plan(ctx, scope)
		if err != nil {
			return nil, fmt.Errorf("appkit: provider %v: plan: %w", segs, err)
		}
		if len(planned) != 1 {
			return nil, fmt.Errorf("appkit: provider %v returned %d plan nodes; exactly one is required", segs, len(planned))
		}
		node, err := plan.normalizeNode(p, planned[0])
		if err != nil {
			return nil, err
		}
		if ph == phaseLogger {
			if haveLogger {
				return nil, fmt.Errorf("appkit: multiple logger providers declared (%v); only one may consume the logger segment", segs)
			}
			haveLogger = true
		}
		if segmentTop(string(segs[0])) == "registry" {
			registryOwners = append(registryOwners, string(segs[0]))
		}
		if s, ok := providerClaimsGlobalMeter(segs); ok {
			globalMeterOwners = append(globalMeterOwners, s)
		}
		allEntries = append(allEntries, providerEntry{prov: p, node: node})
	}

	if len(registryOwners) > 1 {
		return nil, fmt.Errorf("appkit: multiple registry providers triggered (%v); registry is single-select "+
			"(one process registers with one registry center) — remove the extra registry segment or the extra provider", registryOwners)
	}

	if len(globalMeterOwners) > 1 {
		return nil, fmt.Errorf("appkit: multiple providers install the process-global OTel MeterProvider (%v); "+
			"one process has one meter provider — the later build would silently drop every metric of the earlier "+
			`one. Keep one of these segments ("metrics" or the instrumentation backends that push via OTel)`, globalMeterOwners)
	}

	// 3. 零 logger 声明回退内置 Provider（阶段 A 引导 logger 的持有者）：
	// 计划与执行同源，logger 节点恒存在。
	if !haveLogger {
		p := StandardLoggerProvider()
		planned, err := p.Plan(ctx, scope)
		if err != nil {
			return nil, fmt.Errorf("appkit: builtin logger provider: plan: %w", err)
		}
		if len(planned) != 1 {
			return nil, fmt.Errorf("appkit: builtin logger provider returned %d plan nodes; want 1", len(planned))
		}
		node, err := plan.normalizeNode(p, planned[0])
		if err != nil {
			return nil, err
		}
		allEntries = append(allEntries, providerEntry{prov: p, node: node})
	}

	// 4. 同 Key 冲突裁决（I4）→ 统一排序（阶段 → 拓扑 → (Priority, Key)）。
	nodes := make([]api.Node, len(allEntries))
	for i, e := range allEntries {
		nodes[i] = e.node
	}
	survivors, warns, err := resolveNodeConflicts(nodes)
	if err != nil {
		return nil, err
	}
	plan.warnings = warns
	surv := make([]api.Node, 0, len(survivors))
	byIndex := make(map[api.ResourceKey]providerEntry, len(survivors))
	for _, i := range survivors {
		surv = append(surv, nodes[i])
		byIndex[nodes[i].Key] = allEntries[i]
	}
	ordered, err := topoOrder(surv)
	if err != nil {
		return nil, err
	}

	// 5. 依 apply 序重建 entries，并抽出 logger 专用通道。
	for _, n := range ordered {
		e := byIndex[n.Key]
		e.node = n
		if segmentTop(e.node.Segments[0]) == "logger" {
			plan.loggerProv = e.prov
			plan.loggerNode = e.node
			continue
		}
		plan.entries = append(plan.entries, e)
	}
	for _, e := range plan.entries {
		switch e.node.Phase {
		case api.PhaseConfigure:
			plan.construct = append(plan.construct, e)
		case api.PhaseBootstrap:
			plan.stageB = append(plan.stageB, e)
		case api.PhaseServe:
			plan.late = append(plan.late, e)
		}
	}

	// 6. 停机序：logger 先于阶段 B 应用（阶段 A 引导），故 apply 序为
	// [logger, stageB...]；停机序 = 逆序 + TeardownAfter。
	plan.applyNodes = append(plan.applyNodes, plan.loggerNode)
	for _, e := range plan.stageB {
		plan.applyNodes = append(plan.applyNodes, e.node)
	}
	order, err := teardownOrder(plan.applyNodes)
	if err != nil {
		return nil, err
	}
	plan.teardown = order
	for _, n := range plan.applyNodes {
		plan.effectName[n.Key] = n.EffectName
	}
	return plan, nil
}

// normalizeNode 补齐 Plan 节点的缺省字段并校验其与 Provider 声明的一致性。
// 缺省：Segments=Segments()、Kind=首个段顶层名、Origin=provider、
// EffectName="appkit:"+Key；Phase 必须与段族一致（config→configure、
// server→serve、其余→bootstrap）。
func (p *providerPlan) normalizeNode(prov api.Provider, n api.Node) (api.Node, error) {
	declared := sortedUniqueSegmentPaths(prov.Segments())
	if n.Key == "" {
		return api.Node{}, fmt.Errorf("appkit: provider %v plan returned a node with empty key", declared)
	}
	if len(n.Segments) == 0 {
		n.Segments = api.SegmentPathsToStrings(declared)
	}
	n.Segments = sortedUnique(n.Segments)
	for _, s := range n.Segments {
		if !containsSegmentPath(declared, api.SegmentPath(s)) {
			return api.Node{}, fmt.Errorf("appkit: provider %v plan node %q consumes undeclared segment %q", declared, n.Key, s)
		}
	}
	if n.Kind == "" {
		n.Kind = segmentTop(n.Segments[0])
	}
	if n.Origin == "" {
		n.Origin = api.OriginProvider
	}
	if n.EffectName == "" {
		n.EffectName = "appkit:" + string(n.Key)
	}
	switch n.Phase {
	case api.PhaseConfigure, api.PhaseBootstrap, api.PhaseServe:
	default:
		return api.Node{}, fmt.Errorf("appkit: provider %v plan node %q declares unsupported phase %s (want configure, bootstrap or serve)", declared, n.Key, n.Phase)
	}
	ph := phaseByTop(segmentTop(n.Segments[0]))
	if want := phaseFor(ph); n.Phase != want {
		return api.Node{}, fmt.Errorf("appkit: provider %v plan node %q phase %s does not match its segment family (want %s)", declared, n.Key, n.Phase, want)
	}
	// 协调器只在阶段 B 注册（bootstrap.go 按 plan.stageB 登记）；logger 走
	// 专用热更协议。config/server 段节点声明 reconcile 只会得到一个永远
	// Missing 的漂移记录——计划期拦下，不留给运行期告警。
	// Strategy 是协调的子策略轴：只有 reload=reconcile 的节点有协调动作，
	// 其他档位声明策略是计划说谎（J5：显式声明，不基于空值推断）。
	if n.Strategy != api.StrategyInPlace && n.Reload != api.ReloadReconcile {
		return api.Node{}, errcode.Wrap(errcode.CodeStrategyMixed,
			fmt.Errorf("appkit: provider %v plan node %q declares strategy=%s, but strategy is only meaningful with reload=reconcile (drop it or declare reload=reconcile)", declared, n.Key, n.Strategy))
	}
	if n.Reload == api.ReloadReconcile && ph != phaseStageB && ph != phaseLogger {
		return api.Node{}, fmt.Errorf("appkit: provider %v plan node %q declares reload=reconcile, but %s-phase providers have no hot-reload path "+
			"(config/server nodes are rebuilt only on restart)", declared, n.Key, segmentTop(n.Segments[0]))
	}
	return n, nil
}

// providerPhaseFamily 取 Provider 全部声明路径的共同构建时机；跨族报错
// （一次 Build 无法同时服务两种调用时机与两份 scope 约定）。
func providerPhaseFamily(p api.Provider) (providerPhase, error) {
	segs := p.Segments()
	ph := phaseByTop(segmentTop(string(segs[0])))
	for _, s := range segs[1:] {
		if got := phaseByTop(segmentTop(string(s))); got != ph {
			return 0, fmt.Errorf("appkit: provider %v declares segments across build phases — split it into one Provider per phase", segs)
		}
	}
	return ph, nil
}

// providerAllTop 报告 Provider 的全部声明路径都属于 top 段。
func providerAllTop(p api.Provider, top string) bool {
	segs := p.Segments()
	if len(segs) == 0 {
		return false
	}
	for _, s := range segs {
		if segmentTop(string(s)) != top {
			return false
		}
	}
	return true
}

// providerTriggered 报告 Provider 至少一条声明路径出现于契约。
func providerTriggered(cfg *bootstrapv1.BootstrapConfig, p api.Provider) bool {
	for _, s := range p.Segments() {
		if segmentPresent(cfg, string(s)) {
			return true
		}
	}
	return false
}

// sortedUniqueSegmentPaths 是 sortedUnique 的段路径版（去重 + 排序，输入不动）。
func sortedUniqueSegmentPaths(in []api.SegmentPath) []api.SegmentPath {
	out := make([]api.SegmentPath, len(in))
	copy(out, in)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	j := 0
	for i, v := range out {
		if i == 0 || out[i-1] != v {
			out[j] = v
			j++
		}
	}
	return out[:j]
}

// containsSegmentPath 报告 want 是否在段路径切片里。
func containsSegmentPath(in []api.SegmentPath, want api.SegmentPath) bool {
	for _, s := range in {
		if s == want {
			return true
		}
	}
	return false
}

// ownsPath 报告活跃集合中是否有 Provider 最终拥有 path。
func (p *providerPlan) ownsPath(path string) bool { return p.byPath[api.SegmentPath(path)] > 0 }

// ownerOf 返回 path 的最终归属 Provider（无归属 = nil）。
func (p *providerPlan) ownerOf(path string) api.Provider {
	i := p.byPath[api.SegmentPath(path)]
	if i == 0 {
		return nil
	}
	return p.active[i-1]
}

// httpFaceTakenByProvider 报告 server.http 段是否由**非内置** Provider 承载——
// grpc-gateway 转码面接管 HTTP 端口即此形态（gin 面让位，域路由不再挂载）。
// 内置 std HTTP Provider 拥有该段不算接管：它只在 WithHTTP 声明时才构面。
func (p *providerPlan) httpFaceTakenByProvider() bool {
	owner := p.ownerOf("server.http")
	if owner == nil {
		return false
	}
	_, std := owner.(api.StdBackend)
	return !std
}

// triggeredPaths 收集「活跃 Provider 声明路径中、实际出现于契约」的路径集合
// （供 L3 覆盖检查静态判定，不依赖构建结果）。
func (p *providerPlan) triggeredPaths(cfg *bootstrapv1.BootstrapConfig) map[string]bool {
	out := map[string]bool{}
	for _, prov := range p.active {
		for _, s := range prov.Segments() {
			if segmentPresent(cfg, string(s)) {
				out[string(s)] = true
			}
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// 构建循环
// ---------------------------------------------------------------------------

// buildResult 是单次 Build 的落账（cleanup 槽位由调用方持有）。
type buildResult struct {
	prov     api.Provider
	node     api.Node
	products api.Products
	cleanup  api.Cleanup
}

// runProviderNodes 按计划序构建节点（段存在性 gate 已在计划期完成）。sink
// 非 nil 时**逐项即时落账**（构建一个、入库一个）：阶段 B 的后段 Provider
// 依赖前段产物（audit 经 App.Database 取连接），延迟入库会破坏该依赖。落账
// 项的 cleanup 已入引擎槽位，构建失败由 Run 失败路径的 UndoEffects 回放，
// 不在此重复回滚；sink 为 nil（构造期，账本未建立）时失败逆序回滚已建项。
func runProviderNodes(ctx context.Context, entries []providerEntry, s api.ApplyScope, sink func(buildResult) error) ([]buildResult, error) {
	var built []buildResult
	for _, e := range entries {
		s.Node = e.node
		product, cleanup, err := e.prov.Build(ctx, s, e.node)
		if err != nil {
			if sink == nil {
				rollbackBuilds(built, ctx)
			}
			return nil, fmt.Errorf("appkit: provider %v: %w", e.node.Segments, err)
		}
		r := buildResult{prov: e.prov, node: e.node, products: product, cleanup: cleanup}
		if sink == nil {
			built = append(built, r)
			continue
		}
		if err := sink(r); err != nil {
			if cleanup != nil {
				_ = cleanup(ctx) // 本项未入账，就地释放（前序项由账本回放）
			}
			return nil, err
		}
	}
	return built, nil
}

// rollbackBuilds 逆序兑现已成功项的 cleanup（跨 Provider 构建失败回滚）。
func rollbackBuilds(built []buildResult, ctx context.Context) {
	for i := len(built) - 1; i >= 0; i-- {
		if c := built[i].cleanup; c != nil {
			_ = c(ctx)
		}
	}
}
