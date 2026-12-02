// Package appkit 是 bald 框架的组合层（App 层）。
//
// 设计要点：
//   - 启动期 Options + 配置注入：--config 由调用方注入/配置装载器装载；
//   - 可插拔生命周期契约：transport.Server 与 registry.Registrar 只要求最小方法集；
//   - App 层编排：自管 errgroup、优雅停机防坑（Stop 传入未取消 ctx）、
//     崩溃级联停止、Run 防重入、可观察通道、Endpoint 动态端口注册。
//
// 用法（单一装配入口，契约驱动的约定装配，见 serve.go）：
//
//	appkit.MustServe(context.Background(),
//	    appkit.WithHTTP(handler),
//	    appkit.WithGRPC(register),
//	)
//
// Serve/MustServe 内部完成 --config 解析 → 契约装载 → 命名空间解析 →
// 约定装配 → Run（信号处理内建于 Run）。测试/e2e 用 NewApp 显式构造。
package appkit

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/pflag"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/proto"

	bconf "github.com/kalandramo/bald/bconf"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/audit"
	"github.com/kalandramo/bald/registry"
	"github.com/kalandramo/bald/transport"
)

// ErrAlreadyRunning 在重复调用 Run 时返回。
var ErrAlreadyRunning = errors.New("appkit: Run already in progress")

// App 自研应用编排层。
type App struct {
	id      string
	name    string
	version string

	// cfgNamespace 是**配置命名空间**——派生 env 前缀（BALD_DEMO_*）与多环境
	// 文件名（bald-demo-prod.yaml）的稳定标识（见 loadConfig 的 config.Options.Name）。
	//
	// 取值（两遍合并）：Serve 路径由契约 app.name 派生
	// （先装载文件/远程层解析 app.name，再按它挂 env 层——自指由两遍顺序消解，
	// env 名不变）；NewApp 路径回退 Name（代码层稳定源，无自指）。
	cfgNamespace string

	// 优雅停机总预算（契约 app.stop_timeout / StopTimeout Option）。其余生命周期
	// 阶段（钩子、效应回放、组件启停、端点等待）的预算由 phaseBudgetFor 从它派生。
	stopTimeout time.Duration

	// registrar 可由 SetRegistrar/契约 registry 段在运行期写入，register/
	// deregister 并发读取，故由 registrarMu 保护。
	registrarMu sync.RWMutex
	registrar   registry.Registrar // 注册中心
	servers     []transport.Server // 服务协议

	// httpHandler 是 WithHTTP 声明的业务 handler（ApplyNode 域挂路由的入口；
	// 网关转码面或未声明时为 nil）。声明期值，运行期只读。
	httpHandler http.Handler

	// resources 是统一资源面：段驱动 Provider 的产物
	// 按契约段路径存取（键=段路径，见 Resource 与 storeProduct）。启动期
	// （阶段 B）与运行期配置协调（storeProductReplacing）都会写入，读方
	// 可能在请求路径上——统一用 resourcesMu 同步，不能假定「写后只读」。
	resources   map[string]any
	resourcesMu sync.RWMutex

	// 钩子（可选）。
	beforeStart []func(context.Context) error
	afterStart  []func(context.Context) error
	beforeStop  []func(context.Context) error
	afterStop   []func(context.Context) error

	// T1 效应账本：全局注册的逆操作登记处，停机/失败回滚时逆序回放（见 effect.go）。
	// 与钩子的边界：钩子是「时机回调」，账本登记的是「逆操作」——见 doc.go
	// 「扩展机制的职责边界」。
	effects       []effectEntry
	effectsMu     sync.Mutex
	effectTimeout time.Duration
	// effectTimeoutSet 记录该预算是否为声明显式给出：派生值必须在
	// stop_timeout 刷新时重算，显式值不被覆盖（S-3，见 refreshIdentityFromContract）。
	effectTimeoutSet bool

	// S1 能力声明：Provides/Requires 装配声明，Run 启动早期 Resolve 校验（见 capability.go）。
	// 与 Server 协议的区别：能力是**依赖声明符号**（校验装配一致性），不建实例、
	// 不关监听——见 doc.go「扩展机制的职责边界」。
	provides []string
	requires []requirement

	// key 级配置订阅：细粒度变更分发（见 keywatch.go）。
	// 与配置仓库的分工：Store 管装载与快照，本字段只存「订阅者」——变更分发
	// 在 wrapKeyWatch 内，见 doc.go「扩展机制的职责边界」。
	keyWatchers []keyWatcher
	keyWatchMu  sync.Mutex

	// 热更启动闸门（接线审计 2026-11-29 F3）：Run 的 beforeStart 全部完成前，
	// watch 初始推送/早到变更折叠为待处理快照，不与 syncBootstrap/计划编译
	// 并发改契约（hotReload 的 Reset+Merge 与装配期读竞争同一契约对象）；
	// 开门后按最新快照补跑，启动窗口内的变更不丢终值。持锁串行所有热更。
	// replay 由装配期注入（契约/spec/cleanup 闭包在 bootstrap 作用域）。
	hotReloadMu      sync.Mutex
	hotReloadOpen    bool
	hotReloadPending map[string]any
	hotReloadReplay  func(m map[string]any)

	// R1-2 期望态协调器：配置声明期望态，框架 diff 实际态后收敛（见 reconcile.go）。
	// 典型场景：审计后端热切换（见 doc.go「扩展机制的职责边界」与 Reconcile 注释）。
	reconcilers []reconciler
	reconItems  map[string][]reconItem // reconciler 名 → 其管理的组件（实际态）
	reconMu     sync.Mutex

	// 计划快照与实际态：当前生效计划（配置变更时整体替换）、可协调节点的
	// 已应用期望态摘要（启动落账、Drift 依据），以及节点级协调器（引擎内置，
	// 如 audit 重建）。
	plan            *Plan
	planMu          sync.RWMutex
	applied         map[ResourceKey]string
	nodeReconcilers map[ResourceKey]NodeReconciler

	// C1 进程内组件：统一生命周期的基础设施（见 component.go）。
	// 与钩子的区别：组件有 name 与 Start/Dispose 对，进入停机序列、可观测、
	// 可运行期热插拔；钩子只是一次性时机回调——见 doc.go「扩展机制的职责边界」。
	components       []Component
	componentTimeout time.Duration
	// componentTimeoutSet 同 effectTimeoutSet：区分显式与派生（S-3）。
	componentTimeoutSet bool
	started             []Component // 已成功 Start 的组件（Dispose 幂等跟踪）
	startedMu           sync.Mutex
	disposed            bool // 组件系统已销毁（置位后拒绝运行期挂载，见 mount.go）

	// 身份端口：appkit 审计事件的 Subject/TenantID 取值函数；
	// nil = 空身份（与今日 claims 为 nil 时一致）。适配由应用侧注入。
	identity IdentityFunc

	// 审计后端：运行期重组/协调审计事件（mount/reconcile）的显式注入点，
	// 契约 audit 段产物在阶段 B 兜底写入（见 storeProduct）。nil 时
	// resolveAuditor 返回 Nop。协调可在运行期替换契约 sink，故由
	// auditorMu 保护（读方含请求路径上的审计事件）。
	auditorMu           sync.RWMutex
	auditor             audit.Auditor
	auditorFromContract bool // 当前 auditor 来自契约 audit 段产物（可被协调替换）

	// 配置对象
	cfg appConfig

	// 可观察性。
	running  atomic.Bool
	done     chan struct{}
	doneOnce sync.Once // 防「成功后重试」double-close（fail-safe，见 Run 内 defer）

	// startedCh 在启动完成（afterStart 与首次协调之后、进入主等待之前）关闭，
	// 供测试与内部协调判断「已进入运行态」——固定短延迟在慢机器上会落在
	// waitForEndpoints 窗口内（真实 gRPC server 在 net.Listen 完成前
	// Endpoint() 为空，慢机器上这个窗口可以到几百毫秒）。
	// 该窗口内的取消按正常停机退出（见 startupOutcome）。本通道未导出：外部
	// 消费者的运行态信号是 AfterStart 钩子（注册已完成、端点已定型，只早于
	// 首次协调一步），不需要再开一个只能靠句柄读取的通道。
	startedCh   chan struct{}
	startedOnce sync.Once

	runErr atomic.Value // error
}

// appConfig 收敛 App 的配置装配输入与加载结果。
// 装配输入：cfgFile / remote / layers（契约源层） / env / watchFile / onChange / bindings；加载结果：store。
type appConfig struct {
	cfgFile   string
	remote    config.RemoteSource
	layers    []config.Layer
	env       string
	watchFile bool
	onChange  func(map[string]any)
	bindings  []BindDecl
	store     *config.Store
	// storeClosed 是 AR-25 的幂等标记：watcher 已停但快照读仍可用（见 closeStore）。
	storeClosed bool
	// strictContract / businessSections 透传到 config.Options（见 StrictContract）。
	strictContract   bool
	businessSections []string
	// flagSet 是 loadConfig 注册并解析过**全部** flag（含 PlainBinder 自带前缀那类）的
	// 集合：不进合并树的 flag 由它提供 Changed 状态与取值（§7.39）。
	flagSet *pflag.FlagSet
}

// closeStore 释放配置仓库的监听资源（fsnotify watcher）；未加载时 no-op。
func (c *appConfig) closeStore() {
	if c.store != nil && !c.storeClosed {
		_ = c.store.Close()
		c.storeClosed = true // 幂等标记：watcher 已停。**不置 nil**——closed Store 的
		// 快照读（Settings/GetString）仍然可用，停机钩子与 Dispose 读到的还是
		// 最终配置快照而不是 nil（AR-25 审阅 A4）。
	}
}

// （原 flagBinding 已由导出的 BindDecl 承载——装配期声明统一进 Decl，
// 见 decl.go；绑定时机与 App 的 FlagSet 构造耦合的归位理由不变，
// 见 Bind 注释。）

// PlainBinder 支持"无前缀"注册 flag 的配置对象，键前缀由实现体内置。
// 例如 log.Options 固定注册 --log.*。
// 归 appkit 而非配置仓库：与 Bind 的 prefix 规则配套（见 Bind 注释）。
type PlainBinder interface {
	AddFlags(fs *pflag.FlagSet)
}

// Bind 把业务配置对象的 flag 注册进 App 的 FlagSet，从而接入配置装载的
// flag 层，使「业务 flag > env > 本地文件 > 远程」这条优先级链完整生效。
//
// 背景：仅调用 AddFlags(pflag.CommandLine, ...) 只把 flag 注册到全局 flagset，
// config.Load 拿不到它们，flag 层实际只有 --config 生效
// （见 docs/devel/zh-CN/Bald 配置系统设计.md §3.6「层优先级 = 注册序」）。Bind
// 正是为补上这条链而存在。
//
// 两种 opt：
//  1. proto.Message（全栈 proto 驱动推荐）：Bind("biz.notify", &notify.Conf)。
//     bconf.BindFlags 会遍历 proto 字段描述符生成带前缀的 flag（--biz.notify.addr 等），
//     与配置键路径（biz.notify.addr）、环境变量（NAME_BIZ_NOTIFY_ADDR）、配置文件一致。
//     契约自带的 server.http / server.grpc 段引擎装配时已代为 Bind（bootstrap_assemble.go），
//     业务无需也不应重复登记这两个段。
//  2. PlainBinder：opt 自行注册无前缀 flag（键前缀由实现体内置，如 log.Options
//     的 --log.*），此时 prefix 必须传空字符串。
//
// prefix 是配置键前缀（不带末尾点，如 "biz.notify"），最终 flag 名为 --biz.notify.addr，
// 配置键为 biz.notify.addr，环境变量为 NAME_BIZ_NOTIFY_ADDR，配置文件为：
//
//	biz:
//	  notify:
//	    addr: ":8080"
//
// 四者键路径一致，这是 flag 能压过文件与远程的前提。
//
// 用法：
//
//	appkit.Bind("biz.notify", &notify.Conf), // 业务配置段接入 flag 优先级链
//	appkit.Bind("", logOpts), // 内置 --log.* 前缀
//
// 注意：用了 Bind 之后不要再自行 AddFlags 到 pflag.CommandLine，否则同一配置
// 有两处注册源（虽然值一致，但语义重复）。
//
// 归 appkit 而非配置仓库：Bind 注册的 flag 进入 **App 的 FlagSet**，由
// loadConfig 交给配置装载器合并——绑定动作与 App 生命周期同序。

// 合并树落点：Bind 注册的 flag 默认全部进合并树，因此**键名必须能在配置树里落到
// 契约段或应用自持的业务段**——否则严格契约校验按未知键终止启动（《设计判据》J9）。
// 唯一的例外由框架自持：`--log.*`（顶层 `log` 不是契约路径，日志旋钮的实际形状是
// `repeated logger.backends[i].slog`，没有等价的标量键名，见风险登记册 §7.39）由
// loadConfig 从合并树摘出，改在校验之后按 Changed 写进契约 logger 段
// （本包的 ApplyLogFlagOverrides，见 log_flags.go）。新增此类「契约外路由」的 flag 必须同时
// 登记框架侧映射与理由，否则严格契约下表现为「一用即终止启动」。
func Bind(prefix string, opt any) Option {
	return optionFunc(func(a *Decl) { a.Binds = append(a.Binds, BindDecl{Prefix: prefix, Opt: opt}) })
}

// bindFlags 把一个 BindDecl 注册进给定 FlagSet（Bind 的落地步骤）。
func bindFlags(fs *pflag.FlagSet, b BindDecl) error {
	switch opt := b.Opt.(type) {
	case proto.Message:
		bconf.BindFlags(fs, opt, b.Prefix)
	case PlainBinder:
		if b.Prefix != "" {
			return fmt.Errorf("appkit: Bind(%q): opt registers its own flag prefix, prefix must be empty", b.Prefix)
		}
		opt.AddFlags(fs)
	case nil:
		return fmt.Errorf("appkit: Bind(%q): opt is nil", b.Prefix)
	default:
		return fmt.Errorf("appkit: Bind(%q): opt %T is neither a proto.Message (BindFlags) nor a PlainBinder (AddFlags)", b.Prefix, b.Opt)
	}
	return nil
}

// validateBindPrefixes 在注册 flag 之前校验非空 prefix 不重复。
//
// pflag 对同名 flag 直接 panic（"flag redefined: <name>"），而重复 prefix 是
// 声明侧的错误——同一配置段被 Bind 两次，两份声明的叶子 flag 必然撞名。
// panic 消息里只有 flag 名，看不出冲突的是哪两条 Bind；这里按 prefix 查重，
// 给出点名到 Bind(...) 的稳定错误。
//
// 只查完全相同的 prefix：父子段重叠（"biz" 与 "biz.notify"）是否真冲突取决于
// 父段消息里有没有对应字段，静态判断会误伤合法声明，留给实际注册暴露。
func validateBindPrefixes(binds []BindDecl) error {
	seen := make(map[string]bool, len(binds))
	for _, b := range binds {
		// 空 prefix 不参与查重：PlainBinder 约定 prefix 为空、各自注册自有
		// flag，多个 PlainBinder 并存是合法用法。
		if b.Prefix == "" {
			continue
		}
		if seen[b.Prefix] {
			return fmt.Errorf("appkit: Bind(%q): 同一配置段被绑定两次——重复 prefix 会让同一 FlagSet 重复定义 flag（pflag 直接 panic）；请合并为一个 Bind 或改用不同段", b.Prefix)
		}
		seen[b.Prefix] = true
	}
	return nil
}

// Option 配置 App 的装配期声明。
//
// Option 为**接口**：type Option interface{ Apply(*Decl) }——方法与参数类型
// 均导出，包外（pkg/appkit/mech、未来 contrib）可实现自己的 Option 值直写
// Decl 导出字段。包内构造器经 optionFunc
// 适配；运行期状态不受影响——Apply 只写纯数据声明，App 在构造期从
// Decl 拷贝（newFromDecl）。
//
// 兼容性：所有既有构造函数（ID/Name/Bind/…）签名
// 不变、语义不变，仅返回值从 func 值变为实现该接口的值；[]Option 切片、
// 变参传递照常编译。变化点是 Option 值不再可直接调用（opt(a) 形态）——
// 全仓检索确认无此用法。
type Option interface {
	// Apply 把声明写入 Decl。实现须只写 Decl 字段（纯数据声明），不得
	// 依赖调用顺序之外的上下文；同一 Option 的重复 Apply 幂等性由写入
	// 语义决定（追加型多次 Apply 累加，与原 func 形态一致）。
	Apply(*Decl)
}

// optionFunc 把 func(*Decl) 适配为 Option（包内构造器的统一载体；
// mech 等包外实现者自持类型实现 Apply，不经此适配）。
type optionFunc func(*Decl)

func (f optionFunc) Apply(d *Decl) { f(d) }

func ID(id string) Option { return optionFunc(func(d *Decl) { d.ID = id }) }
func Name(name string) Option {
	return optionFunc(func(d *Decl) { d.Name = name })
}
func Version(v string) Option {
	return optionFunc(func(d *Decl) { d.Version = v })
}

// WithRole 声明应用角色（单二进制多角色部署时区分同名 app 的各角色装配）。
// 角色进计划（Plan.Role）、Provider 作用域（PlanScope/ApplyScope.Role）与
// 计划缓存键——doctor 的基线对比因此按角色分核。空（缺省）= 单角色应用。
func WithRole(role string) Option {
	return optionFunc(func(d *Decl) { d.Role = role })
}

// OnRole 把一组 Option 限定在指定角色（Decl.Role 一致才应用）。多角色二进制
// 里变体实现按角色落地时用它：同一份 //go:build 实现，只有真正服务该传输面
// 的角色才拿到接线——角色过滤是装配语义，不是 build tag 的替代。
func OnRole(role string, opts ...Option) Option {
	return optionFunc(func(d *Decl) {
		if d.Role != role {
			return
		}
		for _, o := range opts {
			o.Apply(d)
		}
	})
}

// Registrar 注入注册中心实例（如 inmemory.New()）。
// 显式实例优先于契约装配（Serve 路径）：阶段 B 的纯 registry 段 Provider
// 在显式实例非 nil 时被引擎跳过——程序化接管 = 刻意覆盖而非静默失效。
func Registrar(r registry.Registrar) Option {
	return optionFunc(func(d *Decl) { d.Registrar = r })
}

// configNamespaceOpt 写入配置命名空间（命名空间是内部派生值：Serve 由契约
// app.name 派生、NewApp 回退 Name，无公开声明口）。保留为引擎与包内测试的
// 写入面。
func configNamespaceOpt(ns string) Option {
	return optionFunc(func(d *Decl) { d.configNamespace = ns })
}

// SetRegistrar 运行期设置注册中心，供 NewApp 构造路径在配置装载后按契约构造
// （Serve 路径由 registry 段 Provider 的产物赋值，无需此方法）。
// 时序约束：须在 Run 进入 register 之前调用（BeforeStart 是安全窗口）——
// register/deregister 每次都读 a.registrar，不做缓存，赋值即时生效。
// client cleanup 由调用方挂停机 Effect 回放（Deregister 先于 Effect，顺序安全）。
func (a *App) SetRegistrar(r registry.Registrar) {
	a.registrarMu.Lock()
	defer a.registrarMu.Unlock()
	a.registrar = r
}

// Registrar 返回装配好的注册中心实例：显式 `Registrar(...)` Option，或 registry
// 段 Provider 的产物（阶段 B 经 SetRegistrar 写入）。未装配时返回 nil。
//
// 为什么需要公开读取口：段 Provider 的产物只按契约类型（registry.Registrar）
// 存入 App，其实现往往还带另一半能力（registry.Discovery，服务发现）。消费方
// 若拿不到实例，只能对同一个注册中心再连一次——「已装配」与「可用」断开。
// 返回接口本身不扩面；调用方按需要的能力做类型断言，断不出来即不支持。
//
// 时序：registry 段产物在阶段 B 落地，早于 server 段（PhaseServe）Provider 的
// Build，因此 server 段 Provider 在此读到的是已装配实例。并发安全（registrarMu 保护）。
func (a *App) Registrar() registry.Registrar { return a.registrarValue() }

// registrarValue 是注册中心的内部读取口：register/deregister/日志与测试
// 共用，避免绕开 registrarMu 直读字段。
func (a *App) registrarValue() registry.Registrar {
	a.registrarMu.RLock()
	defer a.registrarMu.RUnlock()
	return a.registrar
}

// ConfigFile 指定 --config 配置文件路径。
func ConfigFile(f string) Option {
	return optionFunc(func(d *Decl) { d.ConfigFile = f })
}

// RemoteConfig 接入远程配置中心（etcd/consul/nacos/apollo/firestore 等）。
// 传入实现 config.RemoteSource 的后端，推荐用 config.FromKratosSource 桥接
// kratos contrib 的 config.Source，例如：
//
//	src := config.FromKratosSource(etcdconfig.New(client, etcdconfig.WithPath("/config/demo/prod.yaml")))
//	appkit.NewApp(appkit.RemoteConfig(src))
//
// 语义：远程桥内部被适配为最低优先级的基准层；契约源层推荐用 ConfigLayers
// （调用方按 bootstrap.ConfigProvider 工厂的返回值拼切片，切片序即优先级）。
func RemoteConfig(src config.RemoteSource) Option {
	return optionFunc(func(d *Decl) { d.RemoteConfig = src })
}

// ConfigLayers 接入命名配置源层（契约 Config 段 → bconfig 源，由调用方调
// bootstrap 的 ConfigProvider 工厂产出）。列表首元素优先级最高（切片序即优先级）；
// 整体位于本地文件/env/flag 之下、RemoteConfig 远程桥之上：
//
//	for _, p := range []bootstrap.ConfigProvider{bootstrap.FileProvider()} {
//		l, cleanup, err := p(ctx, bootCfg) // err/cleanup 由调用方接管
//		if l != nil {
//			layers = append(layers, *l)
//		}
//	}
//	appkit.MustServe(ctx, appkit.ConfigLayers(layers...))
//
// 任一层 reader 实现 bconfig.ValueWatcher 即参与热更新（变更 → 全量重合并）。
//
// Serve 路径同样生效：显式层与 config 段 Provider 产出的契约源层合流，
// 契约源层居首（优先级更高），显式层追加在后。
func ConfigLayers(ls ...config.Layer) Option {
	return optionFunc(func(d *Decl) { d.ConfigLayers = append(d.ConfigLayers, ls...) })
}

// Env 设置运行环境（dev/test/prod...）。非空时本地按 Name-Env.yaml 选择默认文件，
// 远程 path 由后端构造时拼接（多环境文件发现见 docs/devel/zh-CN/Bald Bootstrap 设计.md）。
func Env(env string) Option {
	return optionFunc(func(d *Decl) { d.Env = env })
}

// WatchConfigFile 启用本地配置文件热更新（fsnotify）。
func WatchConfigFile(watch bool) Option {
	return optionFunc(func(d *Decl) { d.WatchConfigFile = watch })
}

// StrictContract 启用契约段未知键校验（opt-in）。businessSections 是应用自持的
// 顶层段名，命中者整棵子树放行；其余顶层段内出现契约未声明的键即 fail-fast。
// Serve 路径与 NewApp 路径共用本 Option（双入口同一写入面）。
func StrictContract(businessSections ...string) Option {
	return optionFunc(func(d *Decl) {
		d.StrictContract = true
		d.BusinessSections = append(d.BusinessSections, businessSections...)
	})
}

// OnConfigChange 注册配置热更新回调（本地文件或远程变更均触发）。
// 形参为变更后重新合并的配置快照（map），业务在其中重新 Unmarshal 完成热重载。
// Serve 路径上框架自身的契约热更新先执行（试装载/校验/计划切换/Logger 重建，
// 失败则保留旧契约），随后才调用本回调；之后才分发 mech.OnKeyChange 订阅与
// 期望态协调器。
// 回调应轻量（改状态、切引用、记日志），不要阻塞——它串行阻塞后续变更分发。
func OnConfigChange(fn func(map[string]any)) Option {
	return optionFunc(func(d *Decl) { d.OnConfigChange = fn })
}

func Servers(servers ...transport.Server) Option {
	return optionFunc(func(d *Decl) { d.Servers = append(d.Servers, servers...) })
}

// auditorOpt 注入运行期审计后端（审计器显式注入归应用——经
// bundle.Audit / 中间件 AuditWithAuditor 等构造器注入；appkit 自身审计事件的
// sink 缺省由契约 audit 段产物兜底，见 storeProduct，最终兜底 Nop）。
func auditorOpt(a audit.Auditor) Option {
	return optionFunc(func(d *Decl) { d.Auditor = a })
}

func StopTimeout(d time.Duration) Option {
	return optionFunc(func(decl *Decl) { decl.StopTimeout = d })
}

// BeforeStart / AfterStart / BeforeStop / AfterStop 注册生命周期钩子。
func BeforeStart(fn func(context.Context) error) Option {
	return optionFunc(func(d *Decl) { d.BeforeStart = append(d.BeforeStart, fn) })
}
func AfterStart(fn func(context.Context) error) Option {
	return optionFunc(func(d *Decl) { d.AfterStart = append(d.AfterStart, fn) })
}
func BeforeStop(fn func(context.Context) error) Option {
	return optionFunc(func(d *Decl) { d.BeforeStop = append(d.BeforeStop, fn) })
}
func AfterStop(fn func(context.Context) error) Option {
	return optionFunc(func(d *Decl) { d.AfterStop = append(d.AfterStop, fn) })
}

func hostname() string {
	h, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return h
}

// defaultInstanceID 返回默认实例 ID：hostname + 短随机后缀。
//
// 纯 hostname 会让同机多实例（本地并发多个服务）或同进程多 App 的注册 ID 相同，
// 后注册实例会覆盖前者——服务发现拿到错误端点。随机后缀保证每次启动都是唯一新实例。
// 需要稳定标识（如 K8s 固定 pod 名、跨重启一致）时用 ID() Option 显式注入。
func defaultInstanceID() string {
	return hostname() + "-" + uuid.NewString()[:8]
}

// newDecl 以缺省值初始化 Decl 并逐项 Apply 声明——NewApp 与 Serve 共用的
// 构造起点。nil Option 跳过。
func newDecl(opts ...Option) *Decl {
	d := defaultDecl()
	for _, o := range opts {
		if o != nil {
			o.Apply(&d)
		}
	}
	return &d
}

// NewApp 构造 App：显式 Option 装配的构造器，
// 测试/e2e 复用同一构造逻辑的入口。先以缺省值初始化 Decl，逐项 Apply 声明，
// 再从 Decl 构造（构造期拷贝，见 decl.go）。
//
// 它**不是第二条装配路径**：契约驱动的约定装配只有 Serve 一条（With* 声明 +
// 内部契约装载 + 装配流，见 serve.go/assemble）；NewApp 只把声明的纯数据
// 拷入运行态（newFromDecl），不消费契约段、不派生服务器注册与框架钩子链。
func NewApp(opts ...Option) *App {
	d := newDecl(opts...)
	// 配置命名空间回退（声明口已删，回退即唯一来源）：取 d.Name——
	// 本路径下由调用方源码提供，代码层稳定值，无自指。
	if d.configNamespace == "" {
		d.configNamespace = d.Name
	}
	return newFromDecl(*d)
}

// loadConfig 在启动期加载配置：本地 --config 文件 + 环境变量 + 业务 flag + 可选远程配置中心。
// 结果是 a.cfg.store（*config.Store），调用方经 Settings() 取快照并
// Unmarshal 到业务 options。
func (a *App) loadConfig() error {
	// 先查声明侧冲突，避免 pflag 在注册阶段 panic（S-1）。
	if err := validateBindPrefixes(a.cfg.bindings); err != nil {
		return err
	}
	fs := pflag.NewFlagSet("bald", pflag.ContinueOnError)
	fs.StringVar(&a.cfg.cfgFile, "config", a.cfg.cfgFile,
		"Read configuration from specified FILE (JSON/YAML); "+
			"also supports remote provider if RemoteConfig is set.")
	// 白名单忽略未知 flag，避免未注册的 flag 中断解析。
	fs.ParseErrorsAllowlist.UnknownFlags = true

	// 注册业务 flag：必须进入本 FlagSet（而非仅 pflag.CommandLine），
	// 它才会被 config.Options.Flags 传入装载器落到 flag 层（仅 Changed 的 flag
	// 参与合并），从而压过环境变量、本地文件与远程基准。
	cfgFS := pflag.NewFlagSet("bald-config", pflag.ContinueOnError)
	cfgFS.ParseErrorsAllowlist.UnknownFlags = true
	// pflag 注册后无法摘除，故先注册到 scratch，再按落点白名单过滤进 cfgFS。
	register := pflag.NewFlagSet("bald-config-register", pflag.ContinueOnError)
	for _, b := range a.cfg.bindings {
		if err := bindFlags(fs, b); err != nil {
			return err
		}
		if err := bindFlags(register, b); err != nil {
			return err
		}
	}
	// 框架的日志 CLI 键摘出合并树：顶层 `log` 不是契约路径（repeated
	// logger.backends[i].slog 没有任何等价的标量键名），进树必被严格契约
	// 校验判成未知键（§7.39）。终值改由 syncBootstrap / hotReload 在校验之后
	// 按 Changed 写进契约 logger 段。其余 flag（含业务 PlainBinder）照常进树，
	// flag > 环境变量 > 文件 的优先级不变。
	offTree := make(map[string]struct{}, 8)
	for _, name := range LogFlagNames() {
		offTree[name] = struct{}{}
	}
	register.VisitAll(func(f *pflag.Flag) {
		if _, ok := offTree[f.Name]; !ok {
			cfgFS.AddFlag(f)
		}
	})

	if err := parseTolerantArgs(fs, os.Args[1:]); err != nil {
		return err
	}
	if err := parseTolerantArgs(cfgFS, os.Args[1:]); err != nil {
		return err
	}
	// flagSet 保留**全量**解析结果（含摘出合并树的 log.*）：不进树的 flag
	// 由它提供 Changed 状态与取值，见 ApplyLogFlagOverrides。
	a.cfg.flagSet = fs

	s, err := config.Load(config.Options{
		// Name 是配置命名空间（env 前缀 / 多环境文件名），非服务身份——
		// 二者已在 App 内分字段（见 App.cfgNamespace 注释）。
		Name:           a.cfgNamespace,
		Env:            a.cfg.env,
		ConfigFile:     a.cfg.cfgFile,
		Flags:          cfgFS,
		Layers:         a.cfg.layers,
		Remote:         a.cfg.remote,
		WatchLocalFile: a.cfg.watchFile,
		OnChange:       a.wrapKeyWatch(a.cfg.onChange), // 包装全量回调，追加 key 级分发
		// 严格契约校验（opt-in，见 StrictContract）：业务段经白名单整棵放行，
		// 其余顶层段内的未知键 fail-fast。框架**不认识任何业务段名**——白名单由
		// 应用传入，故此处只做透传，不引入业务概念。
		StrictContract:        a.cfg.strictContract,
		AllowBusinessSections: a.cfg.businessSections,
	})
	if err != nil {
		return err
	}
	a.cfg.store = s
	a.armKeyWatchers() // 以首次加载值为基线
	return nil
}

// Done 返回应用结束信号通道，便于测试与嵌入。
func (a *App) Done() <-chan struct{} { return a.done }

// Settings 返回加载后的配置快照（深拷贝 map），供 bconf.UnmarshalMap /
// baldconfig.Unmarshal 填充契约。仅在 Run 触发配置加载后才有有效内容；
// 未加载时为 nil。热更新不影响已取出的快照（发布语义：快照稳定）。
func (a *App) Settings() map[string]any {
	if a.cfg.store == nil {
		return nil
	}
	return a.cfg.store.Settings()
}

// HTTPHandler 返回 HTTP 面的业务 handler：[WithHTTP] 直接声明的值，或
// [WithHTTPContract] 在契约装载后求值出的 handler（域 ApplyNode 挂路由的
// 入口——路由注册在域窗口内完成，参数即这里返回的 handler）。网关转码面
// 或未声明 HTTP 能力时为 nil。
func (a *App) HTTPHandler() http.Handler { return a.httpHandler }

// Err 返回 Run 的退出错误（Run 返回后有效）。
func (a *App) Err() error {
	if v, ok := a.runErr.Load().(error); ok {
		return v
	}
	return nil
}

// Run 启动应用：并发启停所有服务器，处理信号，注册/反注册。
// 当传入的 ctx 被取消或收到 SIGINT/SIGTERM 信号时触发优雅停机。
//
// 行为：
//   - 防重入：重复调用返回 ErrAlreadyRunning；
//   - 任一服务器 Start 失败 -> 其余服务器都被 Stop（崩溃级联）；
//   - Stop 传入的 ctx 是未取消的新 ctx（带 stopTimeout），stopTimeout 才有效；
//   - 信号（SIGINT/SIGTERM）或 ctx 取消触发优雅停机。
func (a *App) Run(ctx context.Context) error {
	// 先占坑（防重入），再加载配置——顺序重要，不可调换。
	//
	// loadConfig 必须受防重入保护：若放在 CAS 之前，两个并发 Run 会同时执行它，
	// 并发写 a.cfg.cfgFile（pflag 绑定了其地址）与 a.cfg.store（go test -race 可复现）。
	// loadConfig 是 Run 的一部分，理应受防重入保护。
	if !a.running.CompareAndSwap(false, true) {
		return ErrAlreadyRunning
	}

	// 配置加载失败：归还 running 以便重试，但**不** close done。
	// 此时 done 尚未被"认领"（defer close 还没注册），不 close 就不会出现
	// double close，也就守住了原设计想避免的重入窗口。
	if err := a.loadConfig(); err != nil {
		a.running.Store(false)
		a.runErr.Store(err)
		a.UndoEffects(context.Background()) // T1：装配期全局写入须回滚
		return err
	}

	// 以下 defer 必须在 loadConfig 成功之后注册：确保失败路径不 close done。
	defer a.running.Store(false)
	// doneOnce 保证 done channel 只被关闭一次：一次成功 Run 后 running 归还为
	// false，若对同一实例再次 Run（误用），裸 close 会 panic("close of closed
	// channel")——进程级崩溃。Once 把它降级为「无副作用」。
	defer a.doneOnce.Do(func() { close(a.done) })
	defer a.cfg.closeStore() // 释放配置监听资源（fsnotify watcher）

	// callerCtx 保留调用方传进来的 ctx：下一行就用 WithCancel 遮蔽了形参，
	// 而启动失败分支自己会 cancel()——派生 ctx 此后恒为已取消，读不出
	// 「调用方取消」与「框架主动取消」的区别（startupOutcome 的判据要用它）。
	callerCtx := ctx
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// S1：能力解析 fail-fast（装配一致性检查，紧随配置加载；缺失依赖在启动期
	// 报清晰错误，而非运行时 nil panic）。
	if err := a.Resolve(); err != nil {
		a.runErr.Store(err)
		a.UndoEffects(context.Background())
		return err
	}

	log.Info(ctx, "appkit starting",
		"name", a.name, "version", a.version, "servers", len(a.servers))

	// beforeStart 钩子。
	for _, fn := range a.beforeStart {
		if err := fn(ctx); err != nil {
			a.UndoEffects(context.Background()) // T1：未到 stopAll 的失败路径也要回滚账本
			return a.startupOutcome(callerCtx, err)
		}
	}

	// 开热更闸门（接线审计 2026-11-29 F3）：契约装载/校验/计划编译在此定型，
	// 启动窗口内折叠的待处理快照补跑后，热更与装配后语义对齐。
	a.openHotReloadGate(ctx)

	// C1：顺序启动进程内组件（注册序=依赖建立序；servers 之前——组件是
	// 基础设施）。失败经 stopAll 逆序 Dispose 已启动组件。
	if err := a.startComponents(ctx); err != nil {
		cancel()
		a.stopAll(context.Background())
		if outcome := a.startupOutcome(callerCtx, err); outcome != nil {
			log.Error(ctx, "appkit component start failed", "error", outcome)
			return outcome
		}
		return nil
	}

	// 用 errgroup 并发启动所有服务器：任一 Start 返回非 nil 错误会自动取消
	// gctx，从而级联停止其余服务器。
	g, gctx := errgroup.WithContext(ctx)
	for _, s := range a.servers {
		s := s
		g.Go(func() error {
			return s.Start(gctx)
		})
	}

	// 服务注册前，必须等待所有 server 真正完成监听（Endpoint 解析出真实端口），
	// 否则绑定 ":0" 的 server 会把 "xxx://:0" 注册出去，导致服务发现拿到无效地址。
	if err := a.waitForEndpoints(gctx); err != nil {
		cancel()
		a.stopAll(context.Background())
		if abort := a.abortStartup(callerCtx, g, err); abort != nil {
			log.Error(ctx, "appkit wait for endpoints failed", "error", abort)
			return abort
		}
		return nil
	}

	// 服务注册（使用 Endpoint 解析后的真实地址，支持 :0 动态端口）。
	if err := a.register(gctx); err != nil {
		cancel()
		a.stopAll(context.Background())
		if abort := a.abortStartup(callerCtx, g, err); abort != nil {
			log.Error(ctx, "appkit register failed", "error", abort)
			return abort
		}
		return nil
	}
	if a.registrarValue() != nil {
		log.Info(ctx, "appkit registered",
			"name", a.name, "id", a.id, "endpoints", a.buildInstance().Endpoints)
	}

	// afterStart 钩子。
	for _, fn := range a.afterStart {
		if err := fn(gctx); err != nil {
			cancel()
			// deregister 必须有界（AR-2）：注册中心不可达时 etcd Delete 会一直
			// 等到连接就绪，无预算就是永久挂死，stop_timeout 形同虚设。
			deregCtx, cancelDereg := context.WithTimeout(context.Background(), phaseBudgetFor(a.stopTimeout))
			logDeregister(ctx, a.deregister(deregCtx))
			cancelDereg()
			a.stopAll(context.Background())
			if abort := a.abortStartup(callerCtx, g, err); abort != nil {
				log.Error(ctx, "appkit afterStart hook failed", "error", abort)
				return abort
			}
			return nil
		}
	}

	// R1-2：启动后首次协调——让初始配置的期望态立即生效（此后由配置变更触发）。
	// 挂在 afterStart 之后：此时 bridges/组件已就绪，协调可安全调 Start/Dispose。
	a.runReconcilers(gctx)

	log.Info(ctx, "appkit started", "servers", len(a.servers))
	a.startedOnce.Do(func() { close(a.startedCh) })

	// 主等待：任一服务器崩溃（gctx 取消）、外部 ctx 取消、或系统信号。
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sig)

	select {
	case <-gctx.Done(): // 服务器崩溃或外部 ctx 取消
	case s := <-sig:
		log.Info(ctx, "appkit received signal, shutting down", "signal", s.String())
		cancel() // 收到信号，主动取消
	}

	// 先反注册（避免流量打到已停服务），再优雅停机。deregister 有界（AR-2）：
	// 预算沿用停机阶段口径（stopTimeout/2），注册中心不可达时到点放弃，
	// 让停机流程继续走到 stopAll——永久挂死只能等编排系统 SIGKILL。
	if a.registrarValue() != nil {
		log.Info(ctx, "appkit deregistering", "name", a.name, "id", a.id)
	}
	deregCtx, cancelDereg := context.WithTimeout(context.Background(), phaseBudgetFor(a.stopTimeout))
	logDeregister(ctx, a.deregister(deregCtx))
	cancelDereg()

	// 优雅停机：传入未取消的新 ctx（带 stopTimeout），否则取消信号会让停机立即放弃等待。
	a.stopAll(context.Background())

	// 收集启动错误：仅非 ctx 取消的错误视为致命，返回给调用方。
	if err := g.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		a.runErr.Store(err)
		log.Error(ctx, "appkit exited with error", "error", err)
		return err
	}
	log.Info(ctx, "appkit stopped")
	return nil
}

// abortStartup 归类「启动序列（servers 已并发启动之后）某一步失败」的结局，
// 由 Run 的端点等待/服务注册/afterStart 三处失败分支调用；调用方已做完
// cancel 与 stopAll，本函数只负责判据与记账。两条判据按优先级：
//
//  1. servers 里有非取消的启动错误 → 返回它。这是必需的：errgroup 在任一
//     Start 失败时取消 gctx，端点等待/注册/钩子随即报「context canceled」，
//     真实失败（如 bind 端口冲突）会被那句文案整条抹掉。
//  2. 其余交给 startupOutcome（与 beforeStart/组件启动两处窗口同一条判据）。
//
// g.Wait 必须在 stopAll 之后调用：gRPC 的 Start 只在 Server 被 Stop 后才返回，
// 先 Wait 会死等。
func (a *App) abortStartup(callerCtx context.Context, g *errgroup.Group, stepErr error) error {
	if serr := g.Wait(); serr != nil && !errors.Is(serr, context.Canceled) {
		a.runErr.Store(serr)
		return serr
	}
	return a.startupOutcome(callerCtx, stepErr)
}

// startupOutcome 是「启动序列某一步失败」的唯一结局判据，覆盖 Run 的五处启动
// 分支（beforeStart 钩子、组件启动、端点等待、服务注册、afterStart 钩子）：
// 调用方已取消**且这一步的错误就是这条取消本身**才算正常停机（返回 nil），
// 其余一律记账后原样返回。
//
// 为什么两个条件都要：只看取消会把「同窗口内真的装配失败」一起放过（fail-fast
// 是这个框架的既定口径）；只看错误文案会把「SIGTERM 打在仍在启动的进程」判成
// 装配错误——同一信号在主等待一侧是正常停机，差几毫秒就换结局。
//
// 判据读**调用方**的 ctx：各失败分支自己调了 cancel()，被 WithCancel 遮蔽的
// 派生 ctx 此后恒为已取消，读不出区别。
func (a *App) startupOutcome(callerCtx context.Context, stepErr error) error {
	if callerCtx.Err() != nil && errors.Is(stepErr, context.Canceled) {
		return nil
	}
	a.runErr.Store(stepErr)
	return stepErr
}

// stopAll 分六阶段优雅停机：
//  0. 效应账本回放——仅全局写入类（撤销装配期全局写入，先于一切停机钩子；
//     AR-1 分层：provider 资源回收与 logger 恢复移到阶段 5，排空与钩子期间
//     组件依赖的资源必须仍然可用）
//  1. BeforeStop 钩子（独立超时 = 阶段预算，panic 安全不拖垮整机）
//  2. 各 Server.Stop 并发（独立超时 stopTimeout）
//  3. AfterStop 钩子（独立超时 = 阶段预算，panic 安全）
//  4. 组件 Dispose 逆序（AfterStop 之后——钩子期间组件仍可用）
//  5. 资源回收类效应逆序回放（provider cleanup；logger 恢复收尾——此后才是
//     真正的进程尾声，晚于一切要落日志的阶段）
//
// 每个阶段使用各自独立的 WithTimeout ctx，互不影响；parent 取消会级联缩短各阶段。
// 阶段预算 = phaseBudgetFor(stopTimeout)，即停机总预算的一半，随契约
// app.stop_timeout / StopTimeout Option 一起缩放。
// waitForEndpoints / register / afterStart / 组件启动失败路径也经本函数回滚
// （含效应回放与组件 Dispose）。
func (a *App) stopAll(parent context.Context) {
	budget := phaseBudgetFor(a.stopTimeout)

	// AR-25：关店上收到 stopAll 入口——覆盖全部 5 个调用点（主停机、
	// afterStart/组件启动/端点等待/注册失败回滚）。停机窗口内的配置热更会在
	// logger 恢复后重建 logger（新后端泄漏 + 全局 logger 被改写）。Close 语义：
	// 取消 watch ctx 并等 watcher goroutine 退出（在途回调先完成），快照读
	// 仍然可用；末尾 defer closeStore 兜住未到 stopAll 的早期失败路径。
	a.cfg.closeStore()

	// 阶段 0：全局写入类效应逆序回放（幂等，已回放过则无操作）。
	a.undoGlobalEffects(parent)

	// 阶段 1：BeforeStop 钩子。
	for _, fn := range a.beforeStop {
		if err := a.runHook(parent, budget, "beforeStop", fn); err != nil {
			log.Error(parent, "appkit beforeStop hook failed", "error", err)
		}
	}

	// 阶段 2：并发停止所有服务器（各自共享 stopTimeout ctx）。
	stopCtx, cancel := context.WithTimeout(parent, a.stopTimeout)
	defer cancel()
	// 强制上界（R-5）：Stop 收到 stopCtx 但自定义实现可能忽略它。裸 wg.Wait
	// 会让阶段 3/4/5（钩子、Dispose、provider cleanup、logger 恢复）全部
	// 不执行。这里用带缓冲的结果通道计数，超时即停止等待并推进后续阶段。
	// 不额外起 wg.Wait waiter——滞留的只有自定义 server 自身的 goroutine
	// （Go 无法强制回收），测试用 release 通道显式回收。
	stopDone := make(chan struct{}, len(a.servers))
	for _, s := range a.servers {
		go func(s transport.Server) {
			defer func() { stopDone <- struct{}{} }()
			if err := s.Stop(stopCtx); err != nil {
				// 用 parent 记日志：stopCtx 可能已超时，注入的 logger 后端
				// 若按 ctx.Err() 丢弃日志，恰好会丢掉这条错误。
				log.Error(parent, "appkit server stop failed", "error", err)
			}
		}(s)
	}
	for remaining := len(a.servers); remaining > 0; {
		select {
		case <-stopDone:
			remaining--
		case <-stopCtx.Done():
			log.Warn(parent, "appkit server stop exceeded budget; continuing shutdown phases",
				"budget", a.stopTimeout, "reason", stopCtx.Err())
			remaining = 0
		}
	}

	// 阶段 3：AfterStop 钩子。
	for _, fn := range a.afterStop {
		if err := a.runHook(parent, budget, "afterStop", fn); err != nil {
			log.Error(parent, "appkit afterStop hook failed", "error", err)
		}
	}

	// 阶段 4：组件 Dispose（逆序、幂等；AfterStop 之后——钩子期间组件仍可用）。
	a.disposeComponents(parent)

	// 阶段 5：资源回收类效应逆序回放（AR-1）：provider cleanup（DB/缓存/
	// 注册中心等）在一切使用者（请求排空、钩子、Dispose）结束之后兑现。
	// logger 恢复的槽位按 plan.teardown 约束序排在层内（TeardownAfter 机制
	// 未动，audit 等仍排在其后）——排在 logger 恢复之后的条目，其失败日志
	// 落在恢复前的 logger 上（与旧实现层内行为一致）。
	a.undoDeferredEffects(parent)
}

// refreshIdentityFromContract 用最终契约刷新身份与停机预算（AR-12）：
// 预装载契约没有 env/flag/remote 层，assemble 期从预装载值构造的字段会冻结；
// 空值不覆盖（保留显式 Option 的语义，与 assemble 的 orDefault 一致）。
// 调用方必须在 Run 主 goroutine 上（BeforeStart 的首次同步），寄存器/协调器
// 晚于本步骤读取，无并发窗口。
func (a *App) refreshIdentityFromContract(cfg *bootstrapv1.BootstrapConfig) {
	if id := cfg.GetApp().GetId(); id != "" {
		a.id = id
	}
	if v := cfg.GetApp().GetVersion(); v != "" {
		a.version = v
	}
	if st := cfg.GetApp().GetStopTimeout().AsDuration(); st > 0 {
		a.stopTimeout = st
		// 派生预算随停机预算重算（S-3）：effectTimeout/componentTimeout 在
		// newFromDecl 里由 phaseBudgetFor(预装载 stop_timeout) 派生，而预装载
		// 契约没有 env/flag/remote 层——不重算的话，stop_timeout 只经这三层
		// 到达时，Dispose 与效应撤销会用旧预算（J9：取值只有契约一条通道）。
		// 声明显式给出的预算语义不变，不被契约覆盖。
		budget := phaseBudgetFor(st)
		if !a.effectTimeoutSet {
			a.effectTimeout = budget
		}
		if !a.componentTimeoutSet {
			a.componentTimeout = budget
		}
	}
}

// runHook 在独立超时 ctx 中执行生命周期钩子，并 recover 防止单个钩子 panic 拖垮整机。
// 钩子在独立 goroutine 中运行，runHook 用 select 等结果或预算到期——即使钩子
// 完全忽略 ctx，也不会挂住后续停机阶段（R-5）。结果通道带缓冲，超时后钩子
// 最终返回时发送不会阻塞；defer cancel 给滞留钩子一个取消信号。
func (a *App) runHook(parent context.Context, timeout time.Duration, name string, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	type hookResult struct{ err error }
	done := make(chan hookResult, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- hookResult{err: fmt.Errorf("appkit %s hook panicked: %v", name, r)}
			}
		}()
		done <- hookResult{err: fn(ctx)}
	}()
	select {
	case result := <-done:
		return result.err
	case <-ctx.Done():
		// done 与 ctx.Done 同时就绪时 select 是随机选；先非阻塞取一次结果，
		// 避免钩子恰好在 deadline 成功返回却被误报超时。
		select {
		case result := <-done:
			return result.err
		default:
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			// 仅超时强制回收：这是 R-5 的强制上界语义。
			return fmt.Errorf("appkit %s hook timed out after %s: %w", name, timeout, ctx.Err())
		}
		// 父 ctx 取消（启动中止路径）保持旧语义：等钩子自行返回，不把
		// 取消误判成预算耗尽而跳过组件入账/回滚登记。
		result := <-done
		return result.err
	}
}

// buildInstance 聚合所有 Server 的 Endpoint 构造 ServiceInstance。
//
// 只收集**可注册**的 endpoint（有 scheme 且 host 含端口）。
// 进程内组件（如 cron 定时调度器）的 `Endpoint()` 返回描述性字符串
// （`cron://scheduler`）——非空但**无端口**，注册中心 `net.SplitHostPort`
// 会直接报错并致**启动失败**。故「非空」不足以过滤，须收紧为「可注册」。
func (a *App) buildInstance() *registry.ServiceInstance {
	var eps []string
	for _, s := range a.servers {
		if ep := s.Endpoint(); ep != "" && registrableEndpoint(ep) {
			eps = append(eps, ep)
		}
	}
	kind := "mixed"
	if len(a.servers) == 1 {
		kind = "single"
	}
	return &registry.ServiceInstance{
		ID:        a.id,
		Name:      a.name,
		Version:   a.version,
		Kind:      kind,
		Metadata:  map[string]string{"scheme": kind},
		Endpoints: eps,
	}
}

// registrableEndpoint 判断 endpoint 是否为可注册地址（host 含端口）。
//
// 注册中心（nacos/etcd 等）对 endpoint 取 `url.Parse(ep).Host` 后调
// `net.SplitHostPort`——无端口的地址（如 `cron://scheduler`）会返回
// "missing port in address" 并中止注册。此处提前过滤，避免把进程内组件的
// 描述性字符串当作服务地址注册。
func registrableEndpoint(ep string) bool {
	u, err := url.Parse(ep)
	if err != nil || u.Host == "" {
		return false
	}
	_, _, err = net.SplitHostPort(u.Host)
	return err == nil
}

// waitForEndpoints 轮询直到所有 server 的 Endpoint 解析出真实端口（非 ":0"），
// 或 ctx 取消/超时。这避免了把 ":0" 这样的未绑定地址注册到服务发现。
// 对于显式绑定固定端口的 server，Endpoint 一开始就非 ":0"，会立即通过。
//
// 上界：调用方 ctx 带截止期时按它计（框架既不缩短调用方给的预算，也不越过它
// 等待——更早的 ctx.Done 仍会立刻结束轮询）；无截止期时用阶段预算
// （= stopTimeout/2，见 phaseBudgetFor）。
func (a *App) waitForEndpoints(ctx context.Context) error {
	const pollInterval = 10 * time.Millisecond
	timeout := phaseBudgetFor(a.stopTimeout)
	if dl, ok := ctx.Deadline(); ok {
		if remain := time.Until(dl); remain > 0 {
			timeout = remain
		}
	}
	deadline := time.Now().Add(timeout)
	for {
		ready := true
		for _, s := range a.servers {
			ep := s.Endpoint()
			// 未启动的 server 返回 "scheme://:0" 或空，视为未就绪。
			if ep == "" || strings.HasSuffix(ep, ":0") {
				ready = false
				break
			}
		}
		if ready {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("appkit: servers not ready within %s (dynamic port not bound)", timeout)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("appkit: wait for endpoints canceled: %w", ctx.Err())
		case <-time.After(pollInterval):
		}
	}
}

// register 将实例注册到服务发现（若有 Registrar）。
func (a *App) register(ctx context.Context) error {
	r := a.registrarValue()
	if r == nil {
		return nil
	}
	return r.Register(ctx, a.buildInstance())
}

// deregister 从服务发现注销实例（优先调用，避免流量打到已停服务）。
func (a *App) deregister(ctx context.Context) error {
	r := a.registrarValue()
	if r == nil {
		return nil
	}
	return r.Deregister(ctx, a.buildInstance())
}

// logDeregister 记录反注册失败：注册中心留有条目 = 流量继续打到已停实例，
// 这正是反注册想避免的事。停机路径不改返回语义（失败不阻断停机），但必须可见。
func logDeregister(ctx context.Context, err error) {
	if err != nil {
		log.Error(ctx, "appkit deregister failed", "error", err)
	}
}
