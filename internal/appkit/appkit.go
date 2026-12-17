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
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/kalandramo/bald/api"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/registry"
	"github.com/kalandramo/bald/requestmetrics"
	"github.com/kalandramo/bald/transport"
)

// ErrAlreadyRunning 在重复调用 Run 时返回。
var ErrAlreadyRunning = errors.New("appkit: Run already in progress")

// App 自研应用编排层。
//
// 结构分层：顶层保留身份、服务器、钩子、资源面与运行态信号；七个正交运行期子系统
// （配置、效应账本、键监听、热更闸门、协调器、计划/漂移、组件、审计器）各自以值组合
// 封装状态与互斥锁，实现位于对应同名文件（effect.go/keywatch.go/hotreload.go/
// reconcile.go/drift.go/component.go/mount.go）。
type App struct {
	id           string
	name         string
	version      string
	cfgNamespace string        // 配置命名空间（Serve 派生自契约 app.name，NewApp 回退 Name）
	stopTimeout  time.Duration // 优雅停机总预算；各阶段预算由 phaseBudgetFor 派生

	// registrar 可由 SetRegistrar/契约 registry 段在运行期写入，由 registrarMu 保护。
	registrarMu sync.RWMutex
	registrar   registry.Registrar
	servers     []transport.Server
	httpHandler http.Handler // WithHTTP 声明的业务 handler（声明期值，运行期只读）

	// resources 是段驱动 Provider 的统一资源面（键=段路径），由 resourcesMu 同步。
	resources     map[string]any
	resourceIndex map[string]map[string]any // 顶层段 → 子段资源，按写入失效
	resourcesMu   sync.RWMutex

	// 生命周期钩子（可选）。
	beforeStart []func(context.Context) error
	afterStart  []func(context.Context) error
	beforeStop  []func(context.Context) error
	afterStop   []func(context.Context) error

	// S1 能力声明（Resolve 校验，见 capability.go）与审计身份端口（见 mount.go）。
	provides []string
	requires []requirement
	identity api.IdentityFunc

	// args 是入口 argv 快照（newFromDecl 拷贝；空则 loadConfig 回退 os.Args[1:]，
	// A-6 的单一读取点约定）。
	args []string

	// 正交运行期子系统（各子系统自持互斥锁与状态不变量）。
	cfg        appConfig
	effects    effectLedger   // T1 效应账本（effect.go）
	keyWatch   keyWatchState  // R1 key 级配置订阅（keywatch.go）
	hotReload  hotReloadGate  // 启动期热更闸门（hotreload.go）
	reconcile  reconcileState // R1-2 期望态协调器（reconcile.go）
	plan       planState      // 计划快照、已应用摘要与节点协调器（drift.go）
	components componentState // C1/A1 进程内组件生命周期与热插拔（component.go/mount.go）
	auditor    auditorSlot    // 运行期审计器槽位（mount.go）

	// App 作用域运行时依赖（ADR-0004 一期）：codecs 是显式配置的实例（nil =
	// 回退 encoding.DefaultRegistry）；metricsRec 构造期创建、运行期只读。
	// Logger / Auditor 不另立字段——分别走 logger 槽与 auditor 槽（见 runtime_deps.go）。
	codecs     *encoding.Registry
	metricsRec requestmetrics.Recorder
	// variantBase 是变体效果的首次应用基线（从 Decl 搬入 App——纯数据声明
	// 不携带运行期状态，见 variant.go）；热更重算据此走「补丁重放、组件只装
	// 一次」分支。装配期写入，运行期只读。
	variantBase *variantState
	// consumedContractSegments 是契约钩子求值时**实际读到**的那一面（或两面）
	// middleware 段（深拷贝，见 contract_segments.go）：链按它构造，此后不再重造。
	// 启动同步与热更据此核对后加载的层没把它改掉——否则配置里写着限流、进程里没有链。
	// 未声明契约钩子时为 nil（没有静态链，也就没有「已消费」）；只声明了一面的钩子时
	// 只记那一面（另一面的 middleware 由面自己的迟后构造读终值）。
	consumedContractSegments *chainSegmentSnapshot

	// logSlot 是装配期装入的全局 logger 槽位；run 收尾时由 closeLogger 恢复
	// （NewApp 构造路径不装 logger，保持 nil——此时没有可恢复的东西）。
	logSlot *loggerSlot

	// 运行态可观察性信号。
	running     atomic.Bool
	done        chan struct{}
	doneOnce    sync.Once
	startedCh   chan struct{}
	startedOnce sync.Once
	runErr      atomic.Value // error
}

// optionFunc 把 func(*Decl) 适配为 Option（包内构造器的统一载体；
// mech 等包外实现者自持类型实现 Apply，不经此适配）。
type optionFunc func(*api.Decl)

func (f optionFunc) Apply(d *api.Decl) { f(d) }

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
func newDecl(opts ...api.Option) *api.Decl {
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
func NewApp(opts ...api.Option) *App {
	d := newDecl(opts...)
	// 配置命名空间回退（声明口已删，回退即唯一来源）：取 d.Name——
	// 本路径下由调用方源码提供，代码层稳定值，无自指。
	if !d.ConfigNamespace.IsSet() {
		d.ConfigNamespace.Fill(d.Name)
	}
	return newFromDecl(*d)
}

// Done 返回应用结束信号通道，便于测试与嵌入。
func (a *App) Done() <-chan struct{} { return a.done }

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
	// closeLogger 最先注册 = 最后执行（defer LIFO）：它是唯一「关掉之后什么都
	// 记不下」的资源，必须晚于本函数剩下的每一条 defer 与收尾日志。
	defer a.closeLogger()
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
	// 框架内部读侧（ADR-0004 一期第 2 步）：把本 App 作为日志后端来源挂到生命
	// 周期 ctx 上——此后框架所有 `log.Info(ctx, ...)` 都跟着本 App 走，调用点
	// 零改动。挂来源而非实例：logger 段与热更会换芯，实例会冻进旧 ctx。
	ctx = log.WithLoggerSource(ctx, a)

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
		a.stopAll(a.lifecycleCtx())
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
		a.stopAll(a.lifecycleCtx())
		if abort := a.abortStartup(callerCtx, g, err); abort != nil {
			log.Error(ctx, "appkit wait for endpoints failed", "error", abort)
			return abort
		}
		return nil
	}

	// 服务注册（使用 Endpoint 解析后的真实地址，支持 :0 动态端口）。
	if err := a.register(gctx); err != nil {
		cancel()
		a.stopAll(a.lifecycleCtx())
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
			a.stopAll(a.lifecycleCtx())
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
	a.stopAll(a.lifecycleCtx())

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
// closeLogger 恢复装配前的全局 Logger 并兑现当前后端的 cleanup（幂等）。
//
// 为什么由 App 收尾而不是当普通停机 Effect 回放：logger 是唯一「关闭后所有
// 日志都消失」的资源。它一旦先于收尾日志回放，`appkit stopped` 与排在它之后
// 的清理失败日志（audit 用 TeardownAfter ["*"] 就排在最后）就全部落进恢复后
// 的静默 logger——2026-12-06 的消费者端到端判据实测到的正是这个形状。
// 现在顺序是：资源回收 → 收尾日志 → 关 logger。
func (a *App) closeLogger() {
	if a == nil || a.logSlot == nil {
		return
	}
	a.logSlot.restore()
}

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
	// logger 恢复不在此阶段：它在 Run 退出的最后一刻由 closeLogger 执行，
	// 从而让本阶段（含 TeardownAfter ["*"] 的 audit）与收尾日志都还看得到
	// 配置后端。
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
		if !a.effects.timeoutSet {
			a.effects.timeout = budget
		}
		if !a.components.timeoutSet {
			a.components.timeout = budget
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
