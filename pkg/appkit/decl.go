// decl.go 定义 Decl——**全部装配期声明的纯数据载体**。
//
// 背景：Option 是接口 interface{ Apply(*Decl) }（导出方法 + 导出参数类型，
// 包外可实现——mech 等子包据此直写 Decl），Decl 承载全部装配期声明的写入面：
//   - NewApp 路径 Option 的全部写入（ID/Name/Config*/Bind/Servers/钩子/机制…）；
//   - Serve 路径 With* 的全部写入（WithHTTP/WithGRPC/Providers 段驱动
//     声明/WithExtraServerFunc…）。
//
// 字段集由对账得出（逐 Option 逐一归属，见各字段注释），不含任何运行期
// 状态：效应账本的运行期追加（addEffect）、key 订阅的基线快照（last/armed）、
// 配置装载结果（*config.Store）等仍归 App 私有字段，构造期从 Decl 拷贝
// （newFromDecl）。App 不嵌入 Decl——声明（纯数据）与运行态（并发保护、
// 可逆账本、幂等跟踪）生命周期不同，嵌入会把运行态暴露成可外部改写的
// 导出字段；拷贝让引擎（Run/stopAll/UndoEffects/Resolve/协调器/热更）与
// 改造前逐字段同构，行为零变化。
//
// 唯一 Option 类型：With* 构造器返回 Option——写入目标是同一份 Decl。
package appkit

import (
	"context"
	"net/http"
	"time"

	"google.golang.org/grpc"

	"github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/health"
	"github.com/kalandramo/bald/pkg/audit"
	"github.com/kalandramo/bald/registry"
	"github.com/kalandramo/bald/transport"
)

// Decl 汇集全部装配期声明（纯数据、全导出字段）。两条构造路径共用：
// NewApp 路径由 Option.Apply 逐项写入；Serve 路径由 With* 写入后，框架
// （assemble）再按契约补齐其余字段。
type Decl struct {
	// ---- 服务身份（ID/Name/Version Option；app 段回填） ----
	ID      string
	Name    string
	Version string
	// Role 应用角色（WithRole；多角色部署时区分同名 app 的各角色装配）。
	// 进 Plan.Role / PlanScope.Role 与计划缓存键 (Role, InputHash)；空 =
	// 单角色应用。
	Role string
	// Env 运行环境（Env Option；契约 app.env）。
	Env string

	// ---- 配置源（ConfigFile/RemoteConfig/ConfigLayers/Env/WatchConfigFile/
	// StrictContract/OnConfigChange/Bind Option） ----
	// configNamespace 配置命名空间（env 前缀 / 多环境文件名来源）——**内部派生
	// 值**：Serve 路径由契约 app.name 两遍合并派生，
	// NewApp 路径回退 Name。不再有公开声明口。
	configNamespace string
	ConfigFile      string
	WatchConfigFile bool
	RemoteConfig    config.RemoteSource
	// ConfigLayers 契约源层（ConfigLayers Option；约定装配由 config 段
	// Provider 产出后追加）。
	ConfigLayers []config.Layer
	// StrictContract 与 BusinessSections 成对：开关 + 应用自持顶层段白名单
	// （StrictContract 可多次调用追加白名单）。
	StrictContract   bool
	BusinessSections []string
	// OnConfigChange 热更新全量回调（单槽，后写覆盖——与原写入路径一致）。
	OnConfigChange func(map[string]any)
	// Binds 业务配置对象的 flag 绑定（Bind 追加）。
	Binds []BindDecl

	// ---- 注册中心与服务器（Registrar/Servers Option；WithExtraServerFunc
	// 声明运行期工厂） ----
	Registrar registry.Registrar
	// Servers 已构造的服务器实例（Servers 追加）。
	Servers []transport.Server
	// ServersFunc 运行期构造的附加服务器工厂（WithExtraServerFunc 追加；
	// Run 期 beforeStart 链末尾调用，可消费业务运行期资源）。
	ServersFunc []func(context.Context) (transport.Server, error)

	// ---- 生命周期钩子与超时（StopTimeout/BeforeStart/AfterStart/
	// BeforeStop/AfterStop Option） ----
	StopTimeout time.Duration
	BeforeStart []func(context.Context) error
	AfterStart  []func(context.Context) error
	BeforeStop  []func(context.Context) error
	AfterStop   []func(context.Context) error

	// ---- 机制层（导出构造面在 pkg/appkit/mech：mech.Effect/EffectTimeout/
	// Provides/Requires/Components/ComponentTimeout/OnKeyChange/Reconcile
	// 经 Apply 直写；引擎透传见 assemble 的未导出 *Opt 写入面） ----
	Effects []EffectDecl
	// EffectTimeout 效应撤销阶段的独立超时（单槽；0=未声明，从 stopTimeout 派生）。
	EffectTimeout time.Duration
	Provides      []string
	Requires      []RequireDecl
	Components    []Component
	// ComponentTimeout 组件 Start/Dispose 的独立超时（单槽；0=未声明，从
	// stopTimeout 派生）。
	ComponentTimeout time.Duration
	KeyWatches       []KeyWatchDecl
	Reconciles       []ReconcileDecl

	// ---- 审计（auditorOpt 写入；运行期 appkit 自身审计事件 sink） ----
	Auditor audit.Auditor

	// ---- 身份端口（Identity Option；appkit 审计事件 Subject/TenantID 取值） ----
	// IdentityFunc 是 appkit 对业务身份的最小端口：nil = 空身份
	// （与今日 claims 为 nil 的行为一致）。适配（如 authn claims）由应用侧
	// 1 行 lambda 提供。
	Identity IdentityFunc

	// ---- 业务域（Domain.Apply 追加；每域包导出一个 Domain 值，变参直传
	// MustServe——appkit 只接受域声明值，不新增
	// 注册表式 API，域清单的承载者是生成文件（bald gen domain 产出
	// domains.gen.go；_example 的手写 domains.gen.go 是其目标形态）。
	// 引擎消费见 domain.go：Wire 时点 = 业务 BeforeStart 之后、迟后阶段
	// （server 构建）之前，声明序执行、失败 fail-fast。NewApp 路径不消费
	// 本字段（非第二条装配路径）。 ----
	Domains []Domain

	// ---- 段驱动 Provider（Providers/WithUnimplementedSegments 声明；
	// std.Standard() 与第三方 Provider 经 Apply 追加，装配引擎见 provider.go） ----
	// Providers 是段驱动装配的全部 Provider（含 std.Standard() 打包的框架
	// 自有后端；按精确段路径末者胜——后声明覆盖先声明）。NewApp 路径不消费
	// 本字段（段驱动装配只有 Serve 一条路径，同 Domains）。
	Providers []Provider
	// UnimplementedSegments 是 L3 覆盖检查的白名单（WithUnimplementedSegments
	// 追加）：契约已声明、框架尚无消费者的段，显式豁免启动期报错。
	UnimplementedSegments []string
	// OpaqueBudget 是 Opaque 节点数的告警预算（WithOpaqueBudget 写入；
	// 0 = 不设预算）。超预算只产计划警告，不阻断装配——计量恒可见
	// （Plan.OpaqueCount），CI 可自行设门。
	OpaqueBudget int
	// Ambient 是构建环境注入的接线说明（WithAmbient 追加）：build tag 分叉、
	// init() 注册回调等计划看不到、却改变运行形态的事实。每条投影为
	// Plan.Warnings 的 ambient 诊断（I10）。
	Ambient []Ambient
	// Variants 是构建期变体声明（WithVariantDecls 追加；生成物按实际构建
	// 约束求值 Active）——声明恒进计划，命中的声明增量并入装配。
	Variants []VariantDecl
	// VariantImpls 是变体实现（WithVariantImpl 追加；由 //go:build 文件注册）。
	// 声明与实现按变体名对账：实现必须命中、组件集必须与声明一致（I12）。
	VariantImpls []VariantImpl
	// variantState 记录变体效果的首次应用结果（组件/HTTP 包装只能装一次；
	// 补丁在配置热更重算时重放）。
	variantState *variantState
	// PlanCache 是计划缓存文件路径（WithPlanCache 写入；空 = 不落盘）。启动期
	// 记录计划基线，doctor 只读对比；缓存不是执行依据（见 plan_cache.go）。
	PlanCache string

	// ---- 协议面（WithHTTP/WithHTTPContract/WithGRPC/WithGRPCOptions/
	// WithGRPCOptionsContract 声明；能力声明在代码，契约 server 段驱动装配。
	// 转码面不走这里：由 transport/gateway/contract 的 HTTPProvider 接管
	// server.http 段表达） ----
	HTTPHandler http.Handler
	// HTTPContract 是 HTTP 面的契约钩子（WithHTTPContract）：与 HTTPHandler
	// 二选一——handler 在契约装载后构造，故能按 server.http.middleware 段配链。
	// 声明恒保留（计划投影据此认面），求值结果落进 HTTPHandler。
	HTTPContract HTTPContractFunc
	// GRPCRegister gRPC service 注册回调。GRPCOptionFuncs 是服务端选项工厂
	// （拦截器链等），按登记顺序在 server 构造点求值——链序 = 登记顺序。
	// GRPCOptionContractFns 是同一条队列的契约钩子形态（装配期求值后并入
	// GRPCOptionFuncs 的末尾，故与无参工厂混用时顺序 = 先无参、后契约）。
	GRPCRegister          func(*grpc.Server)
	GRPCOptionFuncs       []func() []grpc.ServerOption
	GRPCOptionContractFns []GRPCOptionsContractFunc

	// ---- 健康检查（WithHealth/WithProbePaths/WithHealthPollInterval 声明；
	// 探针路径仅 WithHealth 置默认值，空值 = 未声明） ----
	Health         *health.Health
	ProbeLivePath  string
	ProbeReadyPath string
	// HealthInterval gRPC 侧就绪状态同步间隔（0 = 未覆盖，用默认）。
	HealthInterval time.Duration
	// probeLiveSet/probeReadySet/healthIntervalSet 记录业务 Option 是否显式表态。
	// 契约 app 段的三个健康字段只填未表态的位（业务优先）；WithHealth 写的默认
	// 路径不算表态，否则「只声明 WithHealth」时契约永远改不动路径。
	probeLiveSet      bool
	probeReadySet     bool
	healthIntervalSet bool
}

// EffectDecl 是一条可逆效应声明（mech.Effect 的写入面；
// 运行期账本条目 effectEntry 与之同构，构造期拷贝）。
type EffectDecl struct {
	Name string
	Undo func(context.Context) error
	// Deferred 标记分层（AR-1）：false = 全局写入撤销（stopAll 阶段 0，先于
	// BeforeStop）；true = 资源回收类（stopAll 阶段 5，Dispose 之后——server
	// 排空与钩子期间组件依赖的资源必须仍然可用，logger 恢复收尾）。
	Deferred bool
}

// RequireDecl 是组件能力依赖声明（mech.Requires 的
// 写入面；引擎内部 requirement 与之同构，构造期拷贝）。
type RequireDecl struct {
	Component string
	Caps      []string
}

// KeyWatchDecl 是 key 级配置订阅声明（mech.OnKeyChange 的写入面；
// 运行期 keyWatcher 在其上携带基线状态）。
type KeyWatchDecl struct {
	Key string
	Fn  func(old, new string)
}

// ReconcileDecl 是期望态协调器声明（mech.Reconcile 的写入面；
// 引擎内部 reconciler 与之同构，构造期拷贝）。
type ReconcileDecl struct {
	Name string
	Fn   ReconcileFunc
}

// BindDecl 是一条业务配置对象的 flag 绑定声明（Bind 的写入面；
// proto.Message 走 bconf.BindFlags，PlainBinder 走 AddFlags，见 bindFlags）。
type BindDecl struct {
	Prefix string
	Opt    any
}

// defaultDecl 返回带缺省值的空声明（NewApp 的构造起点；Serve 路径的运行期 Decl
// 由 buildRuntimeDecl 显式合成，不经此缺省）；
// 缺省值与旧 New 的结构体字面量逐字段一致：ID 随机实例后缀，元数据默认值，
// 停机预算默认值。EffectTimeout/ComponentTimeout 刻意留 0=未声明，由
// newFromDecl 从 stopTimeout 派生；探针路径同样不预填——空值即「未声明」，由
// WithHealth 置默认）。
func defaultDecl() Decl {
	return Decl{
		ID:          defaultInstanceID(),
		Name:        "bald-app",
		Version:     "v0.0.0",
		StopTimeout: defaultStopTimeout,
	}
}

// newFromDecl 从声明构造 App（构造期拷贝：引擎消费的运行态字段从 Decl
// 逐字段拷入，运行期追加与并发保护仍归 App 私有字段）。效应账本按声明
// 序入账——运行期 addEffect 在同一账本继续追加，停机按入账逆序回放。
func newFromDecl(d Decl) *App {
	// 阶段预算的单一来源：未显式声明的 EffectTimeout/ComponentTimeout 从
	// stopTimeout 派生（见 phaseBudgetFor）。
	budget := phaseBudgetFor(d.StopTimeout)
	a := &App{
		id:           d.ID,
		name:         d.Name,
		version:      d.Version,
		cfgNamespace: d.configNamespace,
		stopTimeout:  d.StopTimeout,
		registrar:    d.Registrar,
		servers:      d.Servers,
		beforeStart:  d.BeforeStart,
		afterStart:   d.AfterStart,
		beforeStop:   d.BeforeStop,
		afterStop:    d.AfterStop,
		provides:     d.Provides,
		identity:     d.Identity,
		httpHandler:  d.HTTPHandler,
		resources:    make(map[string]any),
		done:         make(chan struct{}),
		startedCh:    make(chan struct{}),
		effects: effectLedger{
			timeout:    orDuration(d.EffectTimeout, budget),
			timeoutSet: d.EffectTimeout > 0,
		},
		components: componentState{
			declared:   d.Components,
			timeout:    orDuration(d.ComponentTimeout, budget),
			timeoutSet: d.ComponentTimeout > 0,
		},
		auditor: auditorSlot{
			sink: d.Auditor,
		},
		reconcile: reconcileState{
			items: make(map[string][]reconItem),
		},
		plan: planState{
			applied:         make(map[ResourceKey]string),
			nodeReconcilers: make(map[ResourceKey]NodeReconciler),
		},
		cfg: appConfig{
			cfgFile:          d.ConfigFile,
			remote:           d.RemoteConfig,
			layers:           d.ConfigLayers,
			env:              d.Env,
			watchFile:        d.WatchConfigFile,
			onChange:         d.OnConfigChange,
			bindings:         d.Binds,
			strictContract:   d.StrictContract,
			businessSections: d.BusinessSections,
		},
	}
	if len(d.Effects) > 0 {
		a.effects.entries = make([]effectEntry, len(d.Effects))
		for i, e := range d.Effects {
			a.effects.entries[i] = effectEntry{name: e.Name, undo: e.Undo, deferred: e.Deferred}
		}
	}
	if len(d.Requires) > 0 {
		a.requires = make([]requirement, len(d.Requires))
		for i, r := range d.Requires {
			a.requires[i] = requirement{component: r.Component, caps: r.Caps}
		}
	}
	if len(d.KeyWatches) > 0 {
		a.keyWatch.watchers = make([]keyWatcher, len(d.KeyWatches))
		for i, w := range d.KeyWatches {
			a.keyWatch.watchers[i] = keyWatcher{key: w.Key, fn: w.Fn}
		}
	}
	if len(d.Reconciles) > 0 {
		a.reconcile.reconcilers = make([]reconciler, len(d.Reconciles))
		for i, r := range d.Reconciles {
			a.reconcile.reconcilers[i] = reconciler{name: r.Name, fn: r.Fn}
		}
	}
	return a
}
