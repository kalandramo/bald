package appkit

// 本文件收拢 assemble（bootstrap.go）里可独立成函数的装配逻辑：阶段 A Logger、
// 构造期 config 层、运行期 Decl 的合成（buildRuntimeDecl）与装配末期收尾。
// 拆分纪律：只搬「输入/输出闭合」的阶段；前向捕获变量（a / domainPlan /
// domainReconcileKeys）与「注册序即执行序」的 BeforeStart 核心序列仍留在
// assemble 本体。每块都刻意保留原错误文案与回滚动作，避免把「失败时恢复
// 全局 Logger」「Hook 资源释放」这类顺序敏感副作用悄悄改掉。

import (
	"context"
	"fmt"
	"time"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	baldbootstrap "github.com/kalandramo/bald/bootstrap"
	baldconfig "github.com/kalandramo/bald/bootstrap/config"
	log "github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/transport"
)

// installBootLogger 装配阶段 A：装默认 Logger 并打印计划期诊断。
//
// 调用方必须在失败路径沿用本函数已做的「不切全局 Logger」语义；反过来，
// 成功路径的旧 Logger 恢复由 App 在 Run 退出的最后一刻完成（`App.closeLogger`，
// 它是唯一「关掉之后什么都记不下」的资源，必须晚于所有收尾日志）——
// `cleanupSlots.effectDecls` 因此显式跳过 logger 位置，不制造「已回放过」的错觉。
// 这里不再注册任何回滚（否则会双重释放）。
func installBootLogger(logSrc loggerSource, warnings []api.Diagnostic) (*loggerSlot, error) {
	bootLogger, cleanup, err := logSrc.bootstrapLogger(context.Background())
	if err != nil {
		return nil, fmt.Errorf("appkit: bootstrap logger: %w", err)
	}
	slot := &loggerSlot{}
	slot.install(bootLogger, cleanup)
	// 计划期诊断在引导 logger 就绪后可见——与 --plan 输出同源（I10）。
	for _, w := range warnings {
		log.Warn(context.Background(), "appkit: provider plan warning",
			"code", w.Code, "subject", w.Subject, "message", w.Message)
	}
	return slot, nil
}

// buildConfigLayers 构造期阶段：config 段 Provider 产出配置层。
//
// scope.App 传 nil——此时 App 尚未构造。失败回滚（rollbackBuilds + logSlot.restore）
// 刻意留在函数内部：调用方只负责在成功后把 layersCleanup 登记为 Effect，
// 不重复兑现，否则会二次释放。
func buildConfigLayers(cfg *bootstrapv1.BootstrapConfig, spec *api.Decl, entries []providerEntry,
	logSlot *loggerSlot) (layers []baldconfig.Layer, layersCleanup func(), err error) {
	if len(entries) > 0 {
		built, err := runProviderNodes(context.Background(), entries,
			api.ApplyScope{Config: cfg, Decl: spec, Role: spec.Role}, nil)
		if err != nil {
			logSlot.restore()
			return nil, nil, fmt.Errorf("appkit: config layers: %w", err)
		}
		for _, r := range built {
			for _, e := range r.products.List() {
				ls, ok := api.ProductValue(e).([]baldconfig.Layer)
				if !ok {
					rollbackBuilds(built, context.Background())
					logSlot.restore()
					return nil, nil, fmt.Errorf("appkit: config provider %v returned %T, want []config.Layer", r.node.Segments, api.ProductValue(e))
				}
				layers = append(layers, ls...)
			}
			if c := noopCleanupFn(r.cleanup); c != nil {
				prev := layersCleanup
				layersCleanup = func() {
					if prev != nil {
						prev()
					}
					c()
				}
			}
		}
	}
	// 显式 ConfigLayers 与契约源层合流：契约层居首（权威来源），显式层追加
	// 在后（同列表内首元素最高，见 ConfigLayers）。不合并即 Serve 静默丢声明。
	layers = append(layers, spec.ConfigLayers...)
	return layers, layersCleanup, nil
}

// buildRuntimeDecl 基于业务声明 *spec 直接拼装运行期 Decl（供 newFromDecl 实例化 App）。
//
// 直接在 Decl 结构体上合成，消除原先「spec → kitOpts([]Option) → 第二份 Decl → App」
// 的往返重序列化：业务声明的普通字段（AfterStart/BeforeStop/AfterStop/超时/审计/
// 身份/协调器/键监听/能力/组件/注册中心/配置源等）通过值拷贝自动透传，不再存在
// 「新增字段忘在尾部透传函数补一行即静默丢失」的隐患。
//
// 仅对需要与框架项合流且顺序敏感的切片字段显式拼新切片（不修改 spec 原切片）：
//   - Binds：框架 --log.* / server.http / server.grpc 绑定在前，业务 spec.Binds 在后；
//   - Effects：框架停机槽位（Deferred，逆停机序）→ config-layers → middleware-chain → 业务 spec.Effects；
//   - BeforeStart：由 assemble 按「阶段 B → 业务 → 域 → server Provider → 额外服务器」排定传入。
func buildRuntimeDecl(
	spec *api.Decl,
	cfg *bootstrapv1.BootstrapConfig,
	layers []baldconfig.Layer,
	slots *cleanupSlots,
	logSlot *loggerSlot,
	httpCfg *bootstrapv1.Server_Http,
	grpcCfg *bootstrapv1.Server_Grpc,
	layersCleanup func(),
	faces contractFaces,
	onConfigChange func(map[string]any),
	beforeStart []func(context.Context) error,
) api.Decl {
	d := *spec
	d.ID = cfg.GetApp().GetId()
	d.Name = orDefault(cfg.GetApp().GetName(), "bald-app")
	if !d.ConfigNamespace.IsSet() {
		d.ConfigNamespace.Fill(d.Name)
	}
	d.Version = orDefault(cfg.GetApp().GetVersion(), "v0.0.0")
	d.Env = cfg.GetApp().GetEnv()
	d.StopTimeout = orDuration(cfg.GetApp().GetStopTimeout().AsDuration(), 30*time.Second)
	d.ConfigLayers = layers
	d.Servers = append([]transport.Server(nil), spec.Servers...)
	d.OnConfigChange = onConfigChange
	d.BeforeStart = beforeStart
	if !d.StrictContract {
		d.BusinessSections = nil
	}

	// --log.* flag 定义不进合并树（顶层键 log 不是契约路径，§7.39），终值由
	// syncBootstrap / hotReload 在校验后按 Changed 写进契约 logger 段。
	binds := make([]api.BindDecl, 0, 3+len(spec.Binds))
	binds = append(binds, api.BindDecl{Prefix: "", Opt: baldbootstrap.LogOptions(nil)})
	if httpCfg != nil {
		binds = append(binds, api.BindDecl{Prefix: "server.http", Opt: httpCfg})
	}
	if grpcCfg != nil {
		binds = append(binds, api.BindDecl{Prefix: "server.grpc", Opt: grpcCfg})
	}
	binds = append(binds, spec.Binds...)
	d.Binds = binds

	// 框架停机 Effect 按停机序逆序注册（I5）：slots.effectDecls → config-layers →
	// middleware-chain → 业务 spec.Effects（回放时业务先收、框架后收）。
	effects := slots.effectDecls()
	if layersCleanup != nil {
		effects = append(effects, api.EffectDecl{
			Name: "appkit:config-layers",
			Undo: func(context.Context) error {
				layersCleanup()
				return nil
			},
		})
	}
	if faces.close != nil {
		effects = append(effects, api.EffectDecl{
			Name: "appkit:middleware-chain",
			Undo: func(context.Context) error {
				return faces.close()
			},
		})
	}
	effects = append(effects, spec.Effects...)
	d.Effects = effects

	return d
}

// finalizeAssembly 装配末期：计划快照、节点协调器与域协调键。
//
// a 在此刻已由 NewApp 构造完成（非前向捕获），故可安全按值传入；其闭包
// 捕获的是同一个 *App 指针。planFrom 失败时不回滚全局 Logger——这是既有
// 行为，重构不得「顺手修」（错误路径的契约钩子释放仍由 assemble 的 defer
// 承担）。
func finalizeAssembly(a *App, spec *api.Decl, cfg *bootstrapv1.BootstrapConfig, settings map[string]any,
	plan *providerPlan, vp *variantPlan, slots *cleanupSlots) (fullPlan *api.Plan, reconcileKeys []api.ResourceKey, err error) {
	fullPlan, err = planFrom(context.Background(), spec, cfg, settings, plan, vp)
	if err != nil {
		return nil, nil, err
	}
	a.installPlan(fullPlan)
	for _, e := range plan.stageB {
		if e.node.Reload != api.ReloadReconcile {
			continue
		}
		prov, node := e.prov, e.node
		a.plan.nodeReconcilers[node.Key] = func(ctx context.Context, _ *api.Plan) error {
			product, cleanup, err := prov.Build(ctx, api.ApplyScope{Config: cfg, Decl: spec, Role: spec.Role, App: a}, node)
			if err != nil {
				return fmt.Errorf("appkit: reconcile provider %v: %w", node.Segments, err)
			}
			return storeProductReplacing(ctx, a, buildResult{prov: prov, node: node, products: product, cleanup: cleanup}, slots)
		}
	}
	// 声明域的可协调节点：协调钩子归域自持（Domain.Reconcile），与 Provider
	// 节点共用同一 NodeReconciler 面——配置变更按同一 Key diff 分发。
	reconcileKeys = registerDomainReconcilers(a, plan, fullPlan)
	return fullPlan, reconcileKeys, nil
}
