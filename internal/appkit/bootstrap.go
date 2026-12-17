package appkit

// 约定装配的内部实现（assemble）：由**段驱动 Provider 循环**驱动（机制见
// provider.go）——每个资源域 = 1 个 Provider 声明 + 段存在性由契约反射给出，
// 框架内不再维护任何手工段枚举表。框架自有后端的默认 Provider 集合由
// std.Standard()（pkg/appkit/std）打包注入。
//
// 动机：显式 Option 逐项装配让业务 main.go 手写 Bind×3、BeforeStart 装载+
// 校验+重建 Logger、OnConfigChange 再装载等样板。约定装配把「契约里已有形状
// 的部分」收敛为框架约定，业务只声明配置表达不了的业务能力。
//
// 分工边界（配置驱动参数，代码声明能力）：
//
//	配置驱动（契约 / flag / env / 配置文件）：app 元数据（id/name/version/
//	env/stop_timeout）、server 地址与 TLS、日志级别/格式/输出、配置源层、
//	注册中心实例、热更新开关。
//	代码声明（配置文件表达不了）：业务 handler、gRPC service 注册、
//	拦截器链序（安全策略，如 ErrorInterceptor 必须最外层）、就绪探针的
//	下游依赖、日志装饰器（脱敏等）。
//
// 约定清单（assemble 的行为，经 Serve 触达）：
//   - App 元数据取自契约 app 段（空值回退默认）；
//   - server.http / server.grpc 段非 nil 即 Bind（flag --server.* 可覆盖契约）；
//     注意：契约有段但业务未用 WithHTTP/WithGRPC 声明能力（也没给第三方协议
//     面 Provider）时，对应 flag 变更不产生效果（没有 server 消费）——能力声明
//     在代码，是刻意的；
//   - Bind --log.* flag 壳：仅注册 flag 定义，终值以契约 logger 段为准；
//   - 启动期先用默认 Logger（阶段 A），BeforeStart 完成装载+校验后按契约
//     logger 段重建（阶段 B），停机经 Effect 恢复原 Logger 并释放后端；
//   - config 段 Provider（构造期）产出配置层（声明序=层优先级，首元素最高），
//     cleanup 挂 Effect 停机逆序释放；
//   - OnConfigChange：热更新副本试装载+校验后整契约原子落盘，并重建 Logger
//     （log.level 即改即生效）；坏配置降级记日志、保留旧契约。

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kalandramo/bald/api"

	"github.com/kalandramo/bald/audit"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/errcode"
	log "github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/registry"
	"github.com/kalandramo/bald/transport"
)

// validateCapabilities 校验代码侧能力声明与契约段的对偶关系（纯函数，无
// 副作用）：WithHTTP 需 server.http 段、WithGRPC 需 server.grpc 段、健康字段
// 需 WithHealth 且探针路径可用（见 validateHealthContract）；WithHTTP 与接管
// server.http 的转码面 Provider 同时声明时 driver 必须显式。assemble 与
// Compile 共用——`--plan` 的预检与真实启动对同一批错误 fail-fast。
//
// 调用前必须先 applyContractHealth：探针路径判的是映射后的值。
func validateCapabilities(spec *api.Decl, cfg *bootstrapv1.BootstrapConfig, pp *providerPlan) error {
	httpCfg := cfg.GetServer().GetHttp()
	grpcCfg := cfg.GetServer().GetGrpc()
	if hasHTTPFace(spec) && httpCfg == nil {
		return errors.New("appkit: HTTP face declared (WithHTTP/WithHTTPContract) but bootstrap.server.http is nil")
	}
	if spec.GRPCRegister != nil && grpcCfg == nil {
		return errors.New("appkit: WithGRPC declared but bootstrap.server.grpc is nil")
	}
	if err := validateHealthContract(spec, cfg); err != nil {
		return err
	}
	if hasHTTPFace(spec) && pp.httpFaceTakenByProvider() && httpCfg.GetDriver() == "" {
		// 业务同时给了 gin handler 和转码面 Provider：段归属按声明序末者胜，
		// 不报错就是 handler 被静默替代。显式写 driver 才算声明了取舍
		// （显式 > 隐式）。
		return fmt.Errorf("appkit: WithHTTP and a grpc-gateway provider both claim server.http; "+
			"set server.http.driver = %q to keep the transcoding face", api.DriverGRPCGateway)
	}
	return nil
}

// assemble 按契约约定装配 App——段驱动 Provider 装配引擎
// （公开入口只剩 Serve/MustServe，见 serve.go）。
//
// spec 为业务能力声明（With*/Providers 写入的 Decl，调用方已 Apply 完毕）；
// cfg 为契约，必须非 nil——Serve 路径由内部契约装载产出（bconf.NewBootstrap +
// 预装载），包内测试经显式注入 cfg 复用同一构造期语义。返回的 App 已完成全部约定装配，直接 Run 即可。
//
// 三步切分（见 assembly_plan.go）：本轮装配 = **推导计划**（纯）+ **按计划构建**
// （有副作用）。构建消费的就是这次推导出的那一份计划——不重推导、不重发现配置。
func assemble(spec *api.Decl, cfg *bootstrapv1.BootstrapConfig, settings map[string]any) (*App, error) {
	in := planInputs{decl: spec, cfg: cfg, settings: settings}
	ap, err := derivePlan(context.Background(), in)
	if err != nil {
		return nil, err
	}
	return buildFromPlan(context.Background(), in, ap)
}

// buildFromPlan 按本轮推导出的计划构建运行时资源。
//
// 两条纪律（PR2 的边界）：
//   - **不重新推导计划**：节点增删只发生在 derivePlan；这里只按 ap.providers 执行。
//   - **不重新发现配置**：配置快照已在推导前取得；readiness 阶段的完整装载只是
//     把同一来源的剩余层（flag / 契约源层）合并进 ap.cfg 这份有效配置。
//     注意：那一层合并**可以**改变节点集——完整快照与预装载基线的差异落进段存在性
//     判据时，BeforeStart 会按《启动拓扑定型》拒绝这种变化并说明是哪个节点（见
//     syncBootstrap / plan_topology.go），不允许「App 报告新计划、执行仍走旧节点表」。
//
// 运行期产物（契约钩子的 handler / gRPC 选项链、变体 WrapHTTP）写进**构建视图**
// ——derivePlan 产出的声明副本；调用方原始声明（in.decl）不被写回。
func buildFromPlan(ctx context.Context, in planInputs, ap *assemblyPlan) (out *App, err error) {
	// 构建视图：声明副本 + 本轮钩子产物。
	runtimeDecl := *ap.decl
	// 配置视图：构建阶段仍然使用调用方交进来的那个契约对象——它是**活契约**：
	// flag 绑定、Provider 的 ApplyScope.Config、热更新的落盘目标都持有它，换指针
	// 会让这些持有者各看一份配置（现状语义，不是疏漏）。
	//
	// 变体补丁只落在推导自己的副本 ap.cfg 上（derivePlan 不改写快照），所以这里
	// 由**构建阶段显式**把有效配置整体装回活契约：此后计划与配置同源，而推导本身
	// 依旧对快照无损——预检（Compile/--plan）路径根本不调本函数，调用方的对象
	// 自始至终不被写。装配失败的兜底回滚仍在下面的 defer 里，与本行无关。
	adoptEffectiveConfig(in.cfg, ap.cfg)
	cfg := in.cfg

	// 链所依据的段必须**在求值之前**记下来（见 contract_segments.go）：钩子造完链
	// 就再也不重造，而配置源层 / flag 层要到 BeforeStart 才合并进来。记下这个时点，
	// 后续才有东西可比——事后重读契约只会读到新值，拿不出「链是按哪份值造的」。
	// 只记真有钩子的那一面：另一面的 middleware 由面自己的迟后构造读终值，冻住它是误拒。
	consumedSegments := snapshotContractSegments(cfg, &runtimeDecl)

	// 契约钩子求值（机制见 contract_faces.go）：两面的 handler / 选项链按契约
	// middleware 段构造。derivePlan 已核验「变体没改过 middleware」，故这里读到的
	// 段与钩子语义假设一致。
	faces, err := resolveContractFaces(&runtimeDecl, cfg)
	if err != nil {
		return nil, err
	}
	// 求值到装配成功之间的任何失败路径都要释放钩子建的资源（限流器桶等）：
	// 成功时释放函数改由下面的停机 Effect 兑现，这里只兜错误路径。
	defer func() {
		if err != nil && faces.close != nil {
			_ = faces.close()
		}
	}()

	// 变体 WrapHTTP：推导期只登记包装函数（那时契约 handler 尚未求值），构建期
	// 按声明序套到最终 handler 上——「变体加了路由」既进计划、也进真实链。
	if len(ap.variant.wraps) > 0 && runtimeDecl.HTTPHandler != nil {
		h := runtimeDecl.HTTPHandler
		for _, w := range ap.variant.wraps {
			h = w(h)
		}
		runtimeDecl.HTTPHandler = h
	}

	// 计划是执行顺序的唯一来源；不在这里重推。
	plan := ap.providers
	spec := &runtimeDecl

	httpCfg := cfg.GetServer().GetHttp()
	grpcCfg := cfg.GetServer().GetGrpc()

	// 日志源：logger 段 Provider（零声明回退内置 StandardLoggerProvider，消费
	// Decl 的装饰器）。解析结果不落入 Decl（非用户声明），经参数传递。
	logSrc := resolveLoggerSource(spec, plan)

	// 阶段 A（默认 Logger + 计划期诊断）与构造期 config 层：两块逻辑已收拢到
	// bootstrap_assemble.go。logSlot 统一掌管装配/热更/停机期的全局 Logger 换芯与释放。
	logSlot, err := installBootLogger(logSrc, plan.warnings)
	if err != nil {
		return nil, err
	}
	layers, layersCleanup, err := buildConfigLayers(cfg, spec, plan.construct, logSlot)
	if err != nil {
		return nil, err
	}

	// 停机槽位：阶段 B 各节点的 cleanup 在 Build 成功后按节点 Key 填充；
	// Effect 按 teardownOrder 的逆序注册（I5）——回放序即节点声明的停机序
	//（Apply 逆序 + TeardownAfter），不再有手工 cleanupOrder。
	slots := newCleanupSlots(plan)
	// a 先声明再进闭包：BeforeStart 在 Run 期才执行，届时 a 已赋值。
	var a *App
	// 声明域的可协调节点键（装配末期由 registerDomainReconcilers 填充）：
	// 域 Wire 成功后逐个记为已应用——实际态由 Wire 建立。
	var domainReconcileKeys []api.ResourceKey
	// 全量计划（装配末期由 planFrom 填充）：ApplyNode 域按计划序执行声明节点，
	// 钩子在 Run 期才执行，届时本变量已赋值。
	var domainPlan *api.Plan

	// 注：配置命名空间的必填检查在 Serve（serve.go）——它在任何副作用（阶段 A
	// Logger、契约预装载）之前 fail-fast；assemble 不重复检查（测试注入契约的
	// 路径同样适用）。

	// BeforeStart 执行序：框架阶段 B → 业务钩子 → 域装配 → server 段 Provider → 额外服务器工厂。
	beforeStart := make([]func(context.Context) error, 0, 4+len(spec.BeforeStart))
	beforeStart = append(beforeStart, func(ctx context.Context) error {
		// 阶段 B 前置框架步骤：装载配置快照进契约 + 校验 + 按契约重建 Logger。
		if err := syncBootstrap(a, cfg, ap.decl, logSrc, logSlot, true); err != nil {
			return err
		}
		// 阶段 B Provider 循环：计划序（阶段内 Kahn 拓扑 + (Priority, Key)）。
		_, err := runProviderNodes(ctx, plan.stageB, api.ApplyScope{Config: cfg, Decl: spec, Role: spec.Role, App: a},
			func(r buildResult) error { return storeProduct(a, r, slots) })
		if err != nil {
			// 构建期失败的现场信息（段路径、驱动名）比任何模板都准，码只负责
			// 让它可被引用；WrapIf 不覆盖更精确的内层码。
			return errcode.WrapIf(errcode.CodeProviderBuild, err)
		}
		// L3 段覆盖检查（见 segment_coverage.go）。
		return checkSegmentCoverage(cfg, spec, plan)
	})
	beforeStart = append(beforeStart, spec.BeforeStart...)
	// 域装配钩子（机制见 domain.go）：在业务钩子之后、server 构建之前执行。
	if len(spec.Domains) > 0 {
		beforeStart = append(beforeStart, func(ctx context.Context) error {
			if err := wireDomains(ctx, a, spec, plan.domainNodes, domainPlan); err != nil {
				return err
			}
			// Wire 成功 = 声明的域资源已建到期望态：可协调节点落账，Drift
			// 不把正常启动误报为 Missing（热更路径由 applyPlanChange 落账）。
			for _, key := range domainReconcileKeys {
				a.markAppliedByKey(key)
			}
			return nil
		})
	}
	// 迟后阶段（server 段 Provider）：在业务钩子与域装配之后构建，消费已就绪的运行期资源。
	if len(plan.late) > 0 {
		beforeStart = append(beforeStart, func(ctx context.Context) error {
			_, err := runProviderNodes(ctx, plan.late, api.ApplyScope{Config: cfg, Decl: spec, Role: spec.Role, App: a},
				func(r buildResult) error { return storeServerProduct(a, r) })
			return err
		})
	}
	// 运行期额外服务器（WithExtraServerFunc）：独立于 server 段 Provider 是否存在。
	if len(spec.ServersFunc) > 0 {
		fns := spec.ServersFunc
		beforeStart = append(beforeStart, func(ctx context.Context) error {
			for _, fn := range fns {
				srv, err := fn(ctx)
				if err != nil {
					return fmt.Errorf("appkit: build extra server: %w", err)
				}
				if srv != nil {
					a.servers = append(a.servers, srv)
				}
			}
			return nil
		})
	}

	onConfigChange := composeOnConfigChange(
		func(m map[string]any) {
			// 经变量 a 转发（闭包捕获变量本身，回调时 a 已是装配产物）；
			// 不能写成 a.dispatchFrameworkReload 方法值——本字面量在 a 赋值
			// 前求值，方法值会把 nil 接收者焊死进 Decl。
			a.dispatchFrameworkReload(m)
		},
		spec.OnConfigChange,
	)

	// 直接基于 *spec 组装运行期 Decl 并实例化 App（消除 Decl → kitOpts → Decl 往返）。
	a = newFromDecl(buildRuntimeDecl(spec, cfg, layers, slots, logSlot,
		httpCfg, grpcCfg, layersCleanup, faces, onConfigChange, beforeStart))
	// logger 的恢复由 App 收尾执行（Run 退出的最后一刻），见 App.closeLogger：
	// 它是唯一「关掉之后什么都记不下」的资源，必须晚于所有收尾日志。
	a.logSlot = logSlot
	// 变体基线住 App（纯数据声明不再携带运行期状态）：热更重算经
	// compilePlan(…, a.variantBase) 走「补丁重放、组件只装一次」分支。
	a.variantBase = ap.base
	// 静态链所依据的段（见 contract_segments.go）：启动同步与热更据此拒绝「后加载
	// 的层改写了链已经读过的那两个段」——否则配置里写着限流、进程里没有链。
	a.consumedContractSegments = consumedSegments
	// 热更启动闸门的补跑闭包注入（接线审计 2026-11-29 F3）：cfg/spec/logSlot
	// 是本作用域局部量，Run 无法自行构造；a 须已构造。
	a.hotReload.replay = func(m map[string]any) {
		hotReload(a, cfg, ap.decl, logSrc, logSlot, m)
	}

	// 计划快照 + 节点协调器（含域协调键）已收拢到 bootstrap_assemble.go：
	// a 此时已构造完成，按值传入的仍是同一指针；闭包读 domainPlan /
	// domainReconcileKeys 发生在 Run 期，故末期两个回填仍留在本体。
	fullPlan, reconcileKeys, err := finalizeAssembly(a, spec, cfg, ap, slots)
	if err != nil {
		return nil, err
	}
	domainPlan = fullPlan
	domainReconcileKeys = reconcileKeys
	return a, nil
}

// registerDomainReconcilers 为声明域的 ReloadReconcile 节点注册协调适配器：
// 把 NodeReconciler(ctx, next) 转成 Domain.Reconcile(ctx, app, node)——node 取
// next 里该 Key 的期望节点（缺省回退装配期节点）。返回待落账的节点键，供
// 域 Wire 成功后记为已应用。
func registerDomainReconcilers(a *App, plan *providerPlan, fullPlan *api.Plan) []api.ResourceKey {
	keys := make([]api.ResourceKey, 0, len(plan.domainNodes))
	for _, n := range fullPlan.Nodes {
		dom, ok := plan.domainNodes[n.Key]
		if !ok || n.Reload != api.ReloadReconcile || dom.Reconcile == nil {
			continue
		}
		key, hook, want := n.Key, dom.Reconcile, n
		a.plan.nodeReconcilers[key] = func(ctx context.Context, next *api.Plan) error {
			node := want
			if cur := lookupPlanNode(next, key); cur != nil {
				node = *cur
			}
			return hook(ctx, a, node)
		}
		keys = append(keys, n.Key)
	}
	return keys
}

// lookupPlanNode 按 Key 取计划节点（nil 计划返回 nil）。
func lookupPlanNode(p *api.Plan, key api.ResourceKey) *api.Node {
	if p == nil {
		return nil
	}
	for i := range p.Nodes {
		if p.Nodes[i].Key == key {
			return &p.Nodes[i]
		}
	}
	return nil
}

// cleanupSlots 是停机清理槽位集：节点 Key → cleanup（Build 成功后填充）。
// 停机序在计划期已由 teardownOrder 推出（I5），Effect 按该序逆序注册。
type cleanupSlots struct {
	cleanups  map[api.ResourceKey]*api.Cleanup
	order     []api.ResourceKey          // 停机序（先执行者在前）
	name      map[api.ResourceKey]string // 节点 Effect 名
	loggerKey api.ResourceKey            // 停机序里 logger 的位置；恢复动作由 App 收尾执行
}

// storeProduct 把阶段 B Provider 的产物落进 App 的资源面，并把 cleanup 填入
// 对应槽位。产物条目键由 Provider 显式登记（api.Put），本函数校验键与段族
// 一致（不符 = 装配错误 fail-fast，替代旧「map 自动展开」的隐式拼接）。
func storeProduct(a *App, r buildResult, slots *cleanupSlots) error {
	return storeProductWith(a, r, func(key api.ResourceKey, c api.Cleanup) { slots.fill(key, c) })
}

// storeProductReplacing 是配置协调路径的落账：新产物替换旧产物，旧 cleanup
// 在替换后同步兑现（连接池/暴露端不因热替换泄漏）。
func storeProductReplacing(ctx context.Context, a *App, r buildResult, slots *cleanupSlots) error {
	return storeProductWith(a, r, func(key api.ResourceKey, c api.Cleanup) { slots.replace(ctx, key, c) })
}

func storeProductWith(a *App, r buildResult, put func(api.ResourceKey, api.Cleanup)) error {
	top := segmentTop(r.node.Segments[0])
	entries := r.products.List()
	switch top {
	case "registry":
		reg, err := singleEntry[registry.Registrar](r, "registry.Registrar")
		if err != nil {
			return err
		}
		a.SetRegistrar(reg)
		a.setResources(top, reg)
	case "database", "cache", "storage", "workflow", "broker":
		if err := a.storeDomainProducts(top, entries); err != nil {
			return err
		}
	case "audit":
		aud, err := singleEntry[audit.Auditor](r, "audit.Auditor")
		if err != nil {
			return err
		}
		// 契约产物作 appkit 自身审计事件的兜底 sink（显式 Auditor Option 优先，
		// 不覆盖；先前契约产物可被协调替换），并照常落资源面供业务显式注入
		// bundle/中间件。
		a.installContractAuditor(aud)
		a.setResources(top, aud)
	case "tracer":
		// 产物不落资源面（tracer shutdown 由 Provider 自持，cleanup 槽位承担
		// 停机回收）。
	case "metrics":
		// 产物为可关闭的暴露端（MetricsProvider 契约：Put 一条
		// MetricsExposure，nil = 无暴露面）。停机序「先停暴露端再 flush」
		// 由引擎在此合成进 cleanup 槽位。
		var exp api.MetricsExposure
		for _, e := range entries {
			ex, ok := api.ProductValue(e).(api.MetricsExposure)
			if !ok {
				return fmt.Errorf("appkit: metrics provider %v returned %T, want MetricsExposure (nil = no exposure)", r.node.Segments, api.ProductValue(e))
			}
			if exp != nil {
				return fmt.Errorf("appkit: metrics provider %v returned multiple exposures; the segment has one exposure end", r.node.Segments)
			}
			exp = ex
		}
		flush := r.cleanup
		var slot api.Cleanup
		if exp != nil || flush != nil {
			slot = func(ctx context.Context) error {
				if exp != nil {
					if err := exp.Stop(ctx); err != nil {
						log.Error(ctx, "appkit metrics exposure stop failed", "error", err.Error())
					}
				}
				if flush != nil {
					return flush(ctx)
				}
				return nil
			}
		}
		put(r.node.Key, slot)
		a.markAppliedByKey(r.node.Key)
		return nil
	default:
		// 表外段：cleanup 照常入账，产物按显式键落资源面。
		for _, e := range entries {
			key := api.ProductKey(e)
			if key == "" || (string(key) != top && !strings.HasPrefix(string(key), top+".")) {
				return fmt.Errorf("appkit: provider %v put product under key %q outside its segment %q", r.node.Segments, key, top)
			}
			a.setResourceAt(key, api.ProductValue(e))
		}
	}
	put(r.node.Key, r.cleanup)
	a.markAppliedByKey(r.node.Key)
	return nil
}

// storeDomainProducts 落资源域段（database/cache/storage/workflow/broker）的
// 显式产物：每条键必须落在本段族之下（"<top>.<子段>"，与 Key[T] 句柄的取用
// 口径一致——旧 map 自动展开由引擎拼键，Products 改为写侧显式 + 读侧校验）。
func (a *App) storeDomainProducts(top string, entries []api.Product) error {
	for _, e := range entries {
		key := api.ProductKey(e)
		if !strings.HasPrefix(string(key), top+".") {
			return fmt.Errorf("appkit: provider product key %q must start with its segment family %q.", key, top+".")
		}
		a.setResourceAt(key, api.ProductValue(e))
	}
	return nil
}

// singleEntry 取唯一产物条目并断言类型（registry/audit 等整产物段）。
func singleEntry[T any](r buildResult, want string) (T, error) {
	var zero T
	if len(r.products.List()) != 1 {
		return zero, fmt.Errorf("appkit: provider %v returned %d products, want exactly one (%s)", r.node.Segments, r.products.Entries(), want)
	}
	v, ok := api.ProductValue(r.products.List()[0]).(T)
	if !ok {
		return zero, fmt.Errorf("appkit: %s provider %v returned %T, want %s", segmentTop(r.node.Segments[0]), r.node.Segments, api.ProductValue(r.products.List()[0]), want)
	}
	return v, nil
}

// setResourceAt 按显式键落一条资源（resourcesMu 保护；阶段 B 与配置协调
// 两个写入点共用）。
func (a *App) setResourceAt(key api.ResourceKey, v any) {
	if v == nil {
		return
	}
	a.resourcesMu.Lock()
	defer a.resourcesMu.Unlock()
	a.resources[string(key)] = v
	a.indexResourceLocked(string(key), v)
}

// setResources 把段产物落进统一资源面：map[string]any 产物按
// "<top>.<子段>" 逐键展开（与域产物的段路径约定同构，nil 值跳过），
// 其余产物整体落 "<top>"。写入点有两处：BeforeStart（阶段 B）与运行期
// 配置协调（storeProductReplacing），因此以 resourcesMu 保护。
func (a *App) setResources(top string, product any) {
	if product == nil {
		return
	}
	a.resourcesMu.Lock()
	defer a.resourcesMu.Unlock()
	if m, ok := product.(map[string]any); ok {
		for child, v := range m {
			if v == nil {
				continue
			}
			key := top + "." + child
			a.resources[key] = v
			a.indexResourceLocked(key, v)
		}
		return
	}
	a.resources[top] = product
	a.indexResourceLocked(top, product)
}

// storeServerProduct 落迟后阶段（server 段）产物：Products 条目里的
// []transport.Server / transport.Server 追加进服务器列表，cleanup 经
// addDeferredEffect 入账（构造即入账，停机先 drain 服务器）。
func storeServerProduct(a *App, r buildResult) error {
	var servers []transport.Server
	for _, e := range r.products.List() {
		switch v := api.ProductValue(e).(type) {
		case []transport.Server:
			servers = append(servers, v...)
		case transport.Server:
			servers = append(servers, v)
		default:
			return fmt.Errorf("appkit: server provider %v returned %T, want transport.Server(s)", r.node.Segments, api.ProductValue(e))
		}
	}
	a.servers = append(a.servers, servers...)
	if r.cleanup != nil {
		c := r.cleanup
		// AR-1 分层：server 段 Provider 的资源回收属阶段 5（Dispose 之后），
		// 不进阶段 0 的全局撤销层——否则第三方 server Provider 的 cleanup
		// 会在排空前关闭共享客户端（AR-1 残余类）。
		a.addDeferredEffect("appkit:servers", func(ctx context.Context) error { return c(ctx) })
	}
	return nil
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func orDuration(d, def time.Duration) time.Duration {
	if d <= 0 {
		return def
	}
	return d
}
