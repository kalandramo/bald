// Package api 是装配的**声明词汇**：Option/Decl/Provider/Node/ApplyScope/Key/
// Products——「声明装配」这一语言的全部名词。它是引擎（pkg/appkit）与适配器
// （各 */contract）共同依赖的最底层，自身不依赖引擎：
//
//   - 适配器只 import 本包即可实现并导出 Provider（装配词汇整包在 api，
//     不必认识引擎的 Run/停机/协调编排）；
//   - 引擎 import 本包做装配编排；运行期 App 以 [Runtime] 接口把资源面/
//     注册中心/配置快照暴露给声明侧闭包（Domain.Wire、AuditProvider 等）。
//
// 分层判据（.arch.json 的 api 层）：本包只允许依赖 bconf、bootstrap/config
// （Layer/RemoteSource 类型）、稳定 SPI 根包（transport/registry/health）、
// pkg/audit 等 kit 通用件与 stdlib/grpc/pflag；不得 import pkg/appkit
// 或任何适配器实现包（api_guard_test 机器核验）。
//
// 词汇的稳定性优先于表达力：这里是框架对外的「名词表」，加字段前先问
// 「这是声明，还是引擎的临时状态」——临时状态属于 [Runtime] 的提供方
// （引擎），不属于 Decl。
package api

import (
	"context"
	"net/http"
	"time"

	"github.com/spf13/pflag"
	"google.golang.org/grpc"

	"github.com/kalandramo/bald/audit"
	"github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/health"
	"github.com/kalandramo/bald/registry"
	"github.com/kalandramo/bald/transport"
)

// Decl 汇集全部装配期声明（纯数据、全导出字段）。两条构造路径共用：
// NewApp 路径由 Option.Apply 逐项写入；Serve 路径由 With* 写入后，引擎
// （assemble）再按契约补齐其余字段。
//
// Decl 不含运行期状态：效应账本的运行期追加、配置装载结果、变体基线等
// 归引擎 App 私有字段，构造期从 Decl 拷贝。标了「框架派生」的字段由引擎
// 在装配期写入，声明方不要直接设置（保留它们是为了两条装配路径共用
// 同一份载体，见各字段注释）。
type Decl struct {
	// ---- 服务身份（ID/Name/Version Option；app 段回填） ----
	ID      string
	Name    string
	Version string
	// Role 应用角色（WithRole；多角色部署时区分同名 app 的各角色装配）。
	// 进 Plan.Role / PlanScope.Role 与计划缓存键 (Role, InputHash)；空 =
	// 单角色应用。
	Role string
	// RoleScopedDropped **引擎记录位**（没有公开声明口）：OnRole 被应用时
	// d.Role 还是空——包在里面的选项已被丢弃（Option 按注册序应用，先
	// OnRole 后 WithRole 就是这种写法）。compilePlan 据此 fail-fast：静默
	// 丢弃「某角色下的一块接线」正是最难查的那类装配缺陷（服务起得来、
	// 那个角色少了面）。
	//
	// 元素是被丢弃那次的角色名，只用于报错文案。
	RoleScopedDropped []string
	// Env 运行环境（Env Option；契约 app.env）。
	Env string

	// ---- 配置源（ConfigFile/RemoteConfig/ConfigLayers/Env/WatchConfigFile/
	// StrictContract/OnConfigChange/Bind Option） ----
	// ConfigNamespace 配置命名空间（env 前缀 / 多环境文件名来源）——**框架派生
	// 位**：Serve 路径由契约 app.name 两遍合并派生（Fill），NewApp 路径回退
	// Name。没有公开声明口。
	ConfigNamespace Setting[string]
	ConfigFile      string
	WatchConfigFile bool
	RemoteConfig    config.RemoteSource
	// ConfigLayers 契约源层（ConfigLayers Option；约定装配由 config 段
	// Provider 产出后追加）。
	ConfigLayers []config.Layer
	// StrictContract 与 BusinessSections 成对：开关 + 应用自持配置路径白名单
	// （支持未声明顶层段与契约段内点路径；StrictContract 可多次调用追加白名单）。
	StrictContract   bool
	BusinessSections []string
	// OnConfigChange 热更新全量回调（单槽，后写覆盖——与原写入路径一致）。
	OnConfigChange func(map[string]any)
	// Args 是入口 argv（os.Args[1:] 快照）——A-6：框架 CLI 面只在 Serve 读一次、
	// 随声明传递，装载与预扫共用同一份；零值时引擎回退 os.Args[1:]（NewApp
	// 路径与测试装置）。
	Args []string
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

	// ---- 机制层（导出构造面在 pkg/appkit/mech：mech.Effect/Provides/Components/
	// Requires/Reconcile 经 Apply 直写 Decl；引擎构造期透传见各字段注释） ----
	Effects       []EffectDecl
	EffectTimeout time.Duration
	Provides      []string
	Requires      []RequireDecl
	Components    []Component
	// ComponentTimeout 组件 Start/Dispose 的独立超时（单槽；0=未声明，由
	// 引擎从 stopTimeout 派生）。
	ComponentTimeout time.Duration
	KeyWatches       []KeyWatchDecl
	Reconciles       []ReconcileDecl

	// ---- 审计与身份 ----
	// Auditor 运行期 appkit 自身审计事件 sink（mech.WithAuditor 写入）。
	Auditor audit.Auditor
	// Identity 是 appkit 对业务身份的最小端口：nil = 空身份。适配（如
	// authn claims）由应用侧 1 行 lambda 提供。
	Identity IdentityFunc
	// Codecs 是本 App 的编解码器注册表实例（[WithCodecs] 写入；nil = 未配置，
	// 引擎回退 encoding.DefaultRegistry——「未配置」与「旧口径用全局表」等价）。
	//
	// 用途是**隔离**：并行测试、一进程多 App 各自一套 codec。写侧仍可用包级
	// encoding.MustRegister（写默认表），本字段不改变它。
	Codecs *encoding.Registry

	// ---- 业务域（Domain.Apply 追加；每域包导出一个 Domain 值，变参直传
	// MustServe——引擎只接受域声明值，域清单的承载者是生成文件
	// （domains.gen.go）。引擎消费见引擎 domain.go。NewApp 路径不消费
	// 本字段（非第二条装配路径）。 ----
	Domains []Domain

	// ---- 段驱动 Provider（Providers/WithUnimplementedSegments 声明；
	// std.Standard() 与第三方 Provider 经 Apply 追加） ----
	// Providers 是段驱动装配的全部 Provider（含 std.Standard() 打包的框架
	// 自有后端）。同段多声明默认编译报错，例外见 SegmentOverrides。NewApp 路径不消费
	// 本字段（段驱动装配只有 Serve 一条路径，同 Domains）。
	Providers []Provider
	// UnimplementedSegments 是 L3 覆盖检查的白名单（WithUnimplementedSegments
	// 追加）：契约已声明、框架尚无消费者的段，显式豁免启动期报错。
	UnimplementedSegments []string
	// SegmentOverrides 是**显式覆盖授权**（OverrideSegment 追加）：同一段路径
	// 被多个 Provider 声明时，只有登记过的路径才允许接管，未登记即编译报错。
	//
	// 接管者仍是该路径的**末位声明者**——本字段不改变装配顺序，只把「靠顺序
	// 静默生效」变成「有人写了理由的显式决定」。理由为空、同路径登记两次、
	// 登记了却无人声明，都在编译期报错。
	SegmentOverrides []SegmentOverride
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
	// PlanCache 是计划缓存文件路径（WithPlanCache 写入；空 = 不落盘）。启动期
	// 记录计划基线，doctor 只读对比；缓存不是执行依据。
	PlanCache string

	// ---- 协议面（WithHTTP/WithHTTPContract/WithGRPC/WithGRPCOptions/
	// WithGRPCOptionsContract 声明；能力声明在代码，契约 server 段驱动装配。
	// 转码面不走这里：由 transport/gateway/contract 的 HTTPProvider 接管
	// server.http 段表达） ----
	HTTPHandler http.Handler
	// HTTPContract 是 HTTP 面的契约钩子（WithHTTPContract）：与 HTTPHandler
	// 二选一——handler 在契约装载后求值，故能按 server.http.middleware 段配链。
	// 声明恒保留（计划投影据此认面），求值结果落进 HTTPHandler。
	HTTPContract HTTPContractFunc
	// GRPCRegister gRPC service 注册回调。GRPCOptionFuncs 是服务端选项工厂
	// （拦截器链等），按登记顺序在 server 构造点求值——链序 = 登记顺序。
	// GRPCOptionContractFns 是同一条队列的契约钩子形态（装配期求值后并入
	// GRPCOptionFuncs 的末尾，故与无参工厂混用时顺序 = 先无参、后契约）。
	GRPCRegister          func(*grpc.Server)
	GRPCOptionFuncs       []func() []grpc.ServerOption
	GRPCOptionContractFns []GRPCOptionsContractFunc

	// ---- 健康检查（WithHealth/WithProbePaths/WithHealthPollInterval 声明） ----
	Health *health.Health
	// ProbeLive/ProbeReady 探针路径：Setting 表达「业务显式表态 vs 默认/契约
	// 填充」三态（A-8）。WithHealth 写默认值走 Fill（契约可覆写），
	// WithProbePaths 走 Set（契约不可覆写）。
	ProbeLive  Setting[string]
	ProbeReady Setting[string]
	// HealthPoll gRPC 侧就绪状态同步间隔（未表态 = 用 transport/grpc 默认）。
	HealthPoll Setting[time.Duration]
}

// EffectDecl 是一条可逆效应声明（mech.Effect 的写入面；
// 引擎运行期账本条目与之同构，构造期拷贝）。
type EffectDecl struct {
	Name string
	Undo func(context.Context) error
	// Deferred 标记分层（AR-1）：false = 全局写入撤销（停机阶段 0，先于
	// BeforeStop）；true = 资源回收类（停机阶段 5，Dispose 之后——server
	// 排空与钩子期间组件依赖的资源必须仍然可用）。
	Deferred bool
}

// SegmentOverride 是一条显式覆盖授权：Path 是契约段路径，Reason 是人读理由
// （强制非空——「为什么允许被覆盖」是这个机制唯一的信息量）。
type SegmentOverride struct {
	Path   SegmentPath
	Reason string
}

// RequireDecl 是组件能力依赖声明（mech.Requires 的写入面；
// 引擎内部 requirement 与之同构，构造期拷贝）。
type RequireDecl struct {
	Component string
	Caps      []string
}

// KeyWatchDecl 是 key 级配置订阅声明（mech.OnKeyChange 的写入面；
// 引擎运行期 watcher 在其上携带基线状态）。
type KeyWatchDecl struct {
	Key string
	Fn  func(old, new string)
}

// ReconcileDecl 是期望态协调器声明（mech.Reconcile 的写入面；
// 引擎以自身协调上下文实现 [Reconciler] 后调用 Fn）。
type ReconcileDecl struct {
	Name string
	Fn   ReconcileFunc
}

// BindDecl 是一条业务配置对象的 flag 绑定声明（Bind 的写入面；
// proto.Message 走 bconf.BindFlags，[PlainBinder] 走 AddFlags，见引擎 bindFlags）。
type BindDecl struct {
	Prefix string
	Opt    any
}

// PlainBinder 是自行注册 flag 的配置对象（Bind 的第二形态）：opt 自带键前缀
// （如 log.Options 固定注册 --log.*），此时 Bind 的 prefix 必须传空。
// 归词汇层而非引擎：与 Bind 的 prefix 规则配套，实现方（能力包）只依赖 pflag。
type PlainBinder interface {
	AddFlags(fs *pflag.FlagSet)
}

// HasHTTPFace 报告声明里有没有 HTTP 面（WithHTTP 或 WithHTTPContract 任一）。
//
// 域在 Declare 阶段判「要不要声明路由节点」必须走本方法，不能直接读
// HTTPHandler 字段：契约钩子形态在计划期只有声明、还没有 handler，直读会让
// --plan 漏掉路由节点而真实启动装上它（计划与执行必须同源）。
func (d *Decl) HasHTTPFace() bool { return d.HTTPHandler != nil || d.HTTPContract != nil }
