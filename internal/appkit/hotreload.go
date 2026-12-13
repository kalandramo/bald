// 运行期配置协调域（ADR-8 拆分自 bootstrap.go）：syncBootstrap 是阶段 B 前置
// 的契约装载+校验+Logger 重建；hotReload 是热更新路径的同构重放；两者共享
// composeOnConfigChange（框架与用户回调的组合）与 rebuildLogger（Logger 换芯）。
package appkit

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/kalandramo/bald/bconf"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	baldconfig "github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/errcode"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/api"
	"google.golang.org/protobuf/proto"
)

// hotReloadGate 封装启动期热更闸门（接线审计 2026-11-29 F3）：Run 的 beforeStart
// 完成前折叠早到快照，开门后按最新快照串行补跑。
type hotReloadGate struct {
	mu      sync.Mutex
	open    bool
	pending map[string]any
	replay  func(m map[string]any)
}

// syncBootstrap 装载配置快照进契约、校验并重建 Logger（阶段 B 前置框架步骤
// ——必须在校验后重建，构造用的契约值已含文件/env 覆盖；registry 段的注册
// 中心构造已 Provider 化，在阶段 B 循环按 canonical 序进行）。
//
// **候选先行的提交时点**：合并、校验、flag 覆盖、静态链段检查、计划重算、拓扑定型
// 全部先在**私有候选配置**上做，全部通过后才写活契约、身份与计划。cfg 是构建阶段
// 交给 Provider 等持有者的**活对象**（ApplyScope.Config、flag 绑定、热更落盘目标、
// 诊断都会读它）——在拒绝的那一轮里先把它改掉，就是「启动已经失败、计划没换、但
// 持有者看到的是没有计划支撑的候选值」，失败清理与诊断会基于错误前提。
//
// 候选的初始内容是**当前活契约的克隆**（预装载值 + 已采纳的变体补丁），不是从默认值
// 重建——冷启动的语义是「在预装载基线上合并后加载层」，与热更（proto3 标量无 presence，
// 必须从默认值重建才能把开关改回零值）不同，两者不能互相照抄。
func syncBootstrap(a *App, cfg *bootstrapv1.BootstrapConfig, spec *api.Decl, logSrc loggerSource, logSlot *loggerSlot, refreshIdentity bool) error {
	m := a.Settings()
	if m == nil {
		return errors.New("appkit: settings snapshot is nil")
	}
	candidate := proto.Clone(cfg).(*bootstrapv1.BootstrapConfig)
	if err := baldconfig.Unmarshal(m, candidate); err != nil {
		return fmt.Errorf("appkit: unmarshal bootstrap config: %w", err)
	}
	if err := bconf.Validate(candidate); err != nil {
		return fmt.Errorf("appkit: validate bootstrap config: %w", err)
	}
	// CLI 覆盖落到候选契约（§7.39）：`--log.*` 的键名不是契约路径，故不进合并树，而在这里
	// 按 Changed 写进 logger 段。必须在 compilePlan 与 Logger 重建之前——计划摘要与实建
	// 后端都得反映终值。
	ApplyLogFlagOverrides(candidate, a.cfg.flagSet)
	// 静态链所读的段（见 contract_segments.go）：钩子已在构建阶段按**预装载快照**
	// 造好链，这里合并进来的配置源层若改写了同一段，链不会跟着变——继续走下去就是
	// 一个「配置里写了限流、进程里没有链」的服务。在执行受影响的业务节点之前明确
	// 失败。放在 compilePlan 之前：这一条与计划无关，先报它才不会把人引去改声明。
	if err := consumedContractSegmentsDrift(a.consumedContractSegments, candidate); err != nil {
		return errcode.Wrap(errcode.CodeLateLayerRewroteChain, err)
	}
	// 以合并后的契约（文件/env/flag/层）重算计划：配置变更 diff 的基线必须是真实
	// 生效的契约，而非装配前的预装载形态。
	cp, err := compilePlan(context.Background(), spec, candidate, m, a.variantBase)
	if err != nil {
		return err
	}
	// 启动拓扑定型（见 plan_topology.go）：完整快照若改变了「装配期规划出哪些节点」，
	// 就在这里失败——构建阶段仍按装配期的 entries 执行，继续走下去会得到一个
	// 「App 报告计划 B、进程里跑的是计划 A」的服务：B 多出的节点没人建，doctor 也说不清。
	if problems := startupTopologyDrift(a.currentPlan(), cp.plan); len(problems) > 0 {
		return topologyDriftError(problems)
	}

	// ——— 检查全过，从这里开始才动运行态 ———
	// 合并重新落到活契约对象上（而不是把候选整体盖过去）：在预装载 0 变体补丁的常见
	// 情况下这与候选逐字节相同，adoptEffectiveConfig 于是不动原对象，flag 绑定持有的
	// server.http / server.grpc 子消息指针不被 Reset 换掉（见 adoptEffectiveConfig 注释）。
	// 候选上已成功过同一段代码、同一份输入，故这里的错误分支不可达，仍照原样上报。
	if err := baldconfig.Unmarshal(m, cfg); err != nil {
		return fmt.Errorf("appkit: unmarshal bootstrap config: %w", err)
	}
	ApplyLogFlagOverrides(cfg, a.cfg.flagSet)
	// 完整快照合并会把变体补丁盖掉的那部分重放回来：derivePlan 不再改写交给它的
	// 快照，补丁效果在 cp.cfg 这份有效配置里。活契约必须与刚装进 App 的计划同源
	// （Logger 重建、阶段 B 各节点的 ApplyScope 都读它），所以整体落盘。
	// 无变体补丁时两份内容相同，adoptEffectiveConfig 不动原对象。
	adoptEffectiveConfig(cfg, cp.cfg)
	// AR-12：身份与停机预算从最终契约刷新——预装载契约没有 env/flag/remote 层，
	// assemble 期从预装载值构造的 id/version/stop_timeout 会冻结在旧值
	// （注册中心的实例 version、停机预算忽略远程层与 flag，违反 J9）。仅在
	// BeforeStart 的首次同步刷新（Run 串行，寄存器在此之后读取，无并发窗口）；
	// 热更路径不刷新——身份字段的运行期改写与 Run goroutine 的读取无同步。
	// 负载不变量：hotReload/applyPlanChange 及协调器不得读取
	// a.id/a.version/a.stopTimeout（写方在 Run goroutine，热更在 watch
	// goroutine，无同步）——未来要在热更路径读这些字段需先加同步。
	// 遗留冻结（AR-12 审阅 A1，S-3 已修）：effectTimeout/componentTimeout 由
	// phaseBudgetFor(预装载 stopTimeout) 在 newFromDecl 派生；refreshIdentityFromContract
	// 在刷新 stopTimeout 时同步重算这两个派生值（显式声明的预算不被覆盖），
	// 故 stop_timeout 只经远程/flag 层到达时，Dispose 与效应撤销也用新预算。
	// 挪到检查之后：被拒绝的那一轮同样不该留下「身份已按候选值刷新」这一步。
	if refreshIdentity {
		a.refreshIdentityFromContract(cfg)
	}
	a.installPlan(cp.plan)
	if err := rebuildLogger(cfg, logSrc, logSlot); err != nil {
		return err
	}
	for _, n := range cp.plan.Nodes {
		if n.Kind == "logger" {
			a.markAppliedByKey(n.Key)
			break
		}
	}
	return nil
}

// adoptEffectiveConfig 把推导产出的有效配置整体落回活契约对象。
//
// 只在内容真的不同时动手：多数应用没有变体补丁，此时两份内容相等，活契约对象
// 与其中已有的子消息指针都不受影响（flag 绑定持有 server.http / server.grpc 的
// 子指针，无谓的 Reset+Merge 会让它们指向已被清空的旧对象）。落盘写法沿用
// hotReload 的口径：Reset+Merge 是 protobuf 规范的整体替换，按值赋值会复制锁。
func adoptEffectiveConfig(dst, src *bootstrapv1.BootstrapConfig) {
	if dst == src || dst == nil || src == nil || proto.Equal(dst, src) {
		return
	}
	dst.Reset()
	proto.Merge(dst, src)
}

// composeOnConfigChange 把框架热更新与用户全量回调合到单一 OnConfigChange
// 槽位（Decl 该槽单写）。框架先跑：试装载/校验/计划切换/Logger 重建；随后
// 用户回调才看到契约终值与新 Logger。框架拒绝候选配置时用户回调仍执行——
// 用户可能管理契约之外的段，且 key 订阅与协调器同样按配置存储的新值分发。
func composeOnConfigChange(framework, user func(map[string]any)) func(map[string]any) {
	if user == nil {
		return framework
	}
	return func(m map[string]any) {
		framework(m)
		user(m)
	}
}

// hotReload 热更新：默认值试装载 + 校验 + 计划重算，通过后整契约原子落盘、
// 重建 Logger 并按计划差异协调节点。任一步失败都降级记日志、保留旧
// 契约，不阻断热更新流程（与审计旁路同哲学）。
// Unmarshal 只做结构转换、不校验取值，坏值必须由 Validate 拦在落盘之前。
//
// candidate 从「默认值 + 全量设置快照」重建，而不是克隆当前契约再合并：
// settings 是 Store 的完整合并结果（等价于冷启动的输入），而 proto3 标量无
// presence，合并进旧契约时零值（false/0/""）无法覆盖旧的非零值——热更把
// 开关从 true 改回 false 会静默失效。从默认值重建则天然是「按新快照求值」。
func hotReload(a *App, cfg *bootstrapv1.BootstrapConfig, spec *api.Decl, logSrc loggerSource, logSlot *loggerSlot, m map[string]any) {
	const msg = "appkit: config hot-reload"
	ctx := context.Background()
	lg := log.GetLogger()

	candidate := bconf.NewBootstrap()
	if err := baldconfig.Unmarshal(m, candidate); err != nil {
		err = errcode.Wrap(errcode.CodeHotReloadRejected, fmt.Errorf("unmarshal candidate contract: %w", err))
		a.recordReloadReject(errcode.CodeHotReloadRejected, err)
		lg.Error(ctx, msg, "err", err)
		return
	}
	if err := bconf.Validate(candidate); err != nil {
		err = errcode.Wrap(errcode.CodeHotReloadRejected, fmt.Errorf("validate candidate contract: %w", err))
		a.recordReloadReject(errcode.CodeHotReloadRejected, err)
		lg.Error(ctx, msg, "err", err)
		return
	}
	// 与冷启动同一处语义：CLI 覆盖在校验后、计划重算前落到候选契约（§7.39）。
	// 每次热更都要重新施加——候选契约是从合并树全新反序列化的，flag 不在树里，
	// 少这一次调用就会让第一次热更之后 `--log.*` 静默失效（配了以为生效，J7 那类）。
	ApplyLogFlagOverrides(candidate, a.cfg.flagSet)
	// 静态链所读的段（见 contract_segments.go）：热更同样改不动已经造好的链。这里是
	// 运行期，不能像冷启动那样终止进程——按热更的既有语义**拒绝这一次候选配置**，
	// 旧契约与旧链继续自洽（与「新契约编译不过」同一处置）。
	if err := consumedContractSegmentsDrift(a.consumedContractSegments, candidate); err != nil {
		err = errcode.Wrap(errcode.CodeHotReloadRejected, fmt.Errorf("contract segments are frozen at assembly: %w", err))
		a.recordReloadReject(errcode.CodeHotReloadRejected, err)
		lg.Error(ctx, msg, "err", err)
		return
	}
	// 计划重算在落盘前完成：新契约若无法编译（段覆盖/能力冲突等），整次
	// 热更新被拒绝，旧契约与旧计划保持一致（不做半生效）。
	cp, err := compilePlan(ctx, spec, candidate, m, a.variantBase)
	if err != nil {
		err = errcode.Wrap(errcode.CodeHotReloadRejected, fmt.Errorf("recompile plan: %w", err))
		a.recordReloadReject(errcode.CodeHotReloadRejected, err)
		lg.Error(ctx, msg, "err", err)
		return
	}
	// 原子落盘：整体替换 cfg 内容为**本轮计划所依据的那份有效配置**。禁止
	// `*cfg = *candidate`——proto 消息内嵌 MessageState（含 sync.Mutex），按值赋值
	// 会复制锁（vet copylocks）且破坏其 lazy 状态。Reset+Merge 是 protobuf 规范的
	// 整体替换写法；cp.cfg 是推导私有的副本（落盘后即弃），深拷贝成本可忽略。
	// 落 cp.cfg 而不是 candidate：变体补丁只存在于有效配置里（derivePlan 不改写
	// 交给它的快照），落 candidate 会让热更之后的活契约丢掉补丁值而计划仍按补丁
	// 规划——「配置 A + 计划 B」正是这条边界要挡掉的形态。
	cfg.Reset()
	proto.Merge(cfg, cp.cfg)

	// logger 走专用两阶段/热更协议：重建成功才落账已应用摘要，失败由 Drift
	// 如实报 Stale。
	loggerOK := rebuildLogger(cfg, logSrc, logSlot) == nil
	if !loggerOK {
		lg.Error(ctx, msg, "err", errors.New("logger rebuild failed; drift will report stale"))
	}
	// 本轮已落地：清掉上一轮的拒绝记录（否则 doctor 会一直报一条过期的
	// reload-rejected）。
	a.clearReloadReject()
	a.applyPlanChange(ctx, cp.plan, m)
	if loggerOK {
		for _, n := range cp.plan.Nodes {
			if n.Kind == "logger" {
				a.markAppliedByKey(n.Key)
				break
			}
		}
	}
}

// dispatchFrameworkReload 是框架热更的唯一入口（接线审计 2026-11-29 F3）：
// Run 的 beforeStart 完成前（闸门未开），watch 初始推送/早到变更折叠为待处理
// 快照——既不与 syncBootstrap/计划编译并发改契约，也不在计划编译基线落定时
// 插队触发半成品重建；开门后持锁执行，与启动补跑严格串行。
// replay 由装配期注入（cfg/spec/cleanup 闭包在 bootstrap 作用域）。
func (a *App) dispatchFrameworkReload(m map[string]any) {
	a.hotReload.mu.Lock()
	defer a.hotReload.mu.Unlock()
	if !a.hotReload.open {
		// 热更按全量快照重建，折叠为最新快照不丢终值（中间态覆盖无损）。
		a.hotReload.pending = m
		return
	}
	if a.hotReload.replay != nil {
		a.hotReload.replay(m)
	}
}

// openHotReloadGate 开热更闸门：契约装载/校验/计划编译在此定型。启动窗口内
// 折叠的待处理快照在锁内补跑——补跑与后续推送触发的热更严格串行。
// Run 在 beforeStart 全部完成后调用。
func (a *App) openHotReloadGate(ctx context.Context) {
	a.hotReload.mu.Lock()
	a.hotReload.open = true
	pending := a.hotReload.pending
	a.hotReload.pending = nil
	if pending != nil && a.hotReload.replay != nil {
		log.Info(ctx, "appkit: replaying config change captured during startup")
		a.hotReload.replay(pending)
	}
	a.hotReload.mu.Unlock()
}

// rebuildLogger 按契约 logger 段重建全局 Logger，并原子替换释放钩子。
//
// 换后端时旧 cleanup 被同步兑现（先切全局句柄、再冲刷旧后端）：带缓冲的
// 后端（loki batchSize 未满的尾批）在热更新切换时不丢日志。旧 cleanup 若
// 阻塞（远端不可达）由后端自身的 flush 超时上界保护。
func rebuildLogger(cfg *bootstrapv1.BootstrapConfig, logSrc loggerSource, logSlot *loggerSlot) error {
	lg, cleanup, err := logSrc.contractLogger(context.Background(), cfg)
	if err != nil {
		return fmt.Errorf("appkit: build logger: %w", err)
	}
	logSlot.swap(lg, cleanup)
	return nil
}
