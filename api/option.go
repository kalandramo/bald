// option.go 是全部声明构造器（Option 的写入面）。传输面钩子（WithHTTP/
// WithGRPC 系）是**声明**——handler 在装配期定型、契约钩子在运行期求值，
// 求值与装配编排住在引擎，本包只写 Decl。
package api

import (
	"context"

	"github.com/kalandramo/bald/encoding"
	"net/http"
	"time"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"google.golang.org/grpc"

	"github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/health"
	"github.com/kalandramo/bald/registry"
	"github.com/kalandramo/bald/transport"
)

// ID 声明实例身份（服务注册的实例键）。缺省为 hostname + 短随机后缀
// （引擎 defaultDecl 填充）；需要稳定标识（K8s 固定 pod 名、跨重启一致）
// 时显式注入。
func ID(id string) Option { return optionFunc(func(d *Decl) { d.ID = id }) }

// Name 声明应用名（注册与日志主体）。
func Name(name string) Option { return optionFunc(func(d *Decl) { d.Name = name }) }

// Version 声明应用版本。
func Version(v string) Option { return optionFunc(func(d *Decl) { d.Version = v }) }

// WithRole 声明应用角色（单二进制多角色部署时区分同名 app 的各角色装配）。
// 角色进计划（Plan.Role）、Provider 作用域（PlanScope/ApplyScope.Role）与
// 计划缓存键——doctor 的基线对比因此按角色分核。空（缺省）= 单角色应用。
func WithRole(role string) Option { return optionFunc(func(d *Decl) { d.Role = role }) }

// OnRole 把一组 Option 限定在指定角色（Decl.Role 一致才应用）。多角色二进制
// 里变体实现按角色落地时用它：同一份 //go:build 实现，只有真正服务该传输面
// 的角色才拿到接线——角色过滤是装配语义，不是 build tag 的替代。
func OnRole(role string, opts ...Option) Option {
	return optionFunc(func(d *Decl) {
		if d.Role != role {
			// 角色还没声明时「不等」与「不是本角色」不可区分，但后果完全不同：
			// 后者是合法跳过，前者是把接线静默丢了（Option 按注册序应用，
			// 先 OnRole 后 WithRole 就会走到这里）。记一笔，由 compilePlan
			// fail-fast 并给出两种修法——不要在这里猜测调用方意图。
			if d.Role == "" {
				d.RoleScopedDropped = append(d.RoleScopedDropped, role)
			}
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
func Registrar(r registry.Registrar) Option { return optionFunc(func(d *Decl) { d.Registrar = r }) }

// ConfigFile 指定 --config 配置文件路径。
func ConfigFile(f string) Option { return optionFunc(func(d *Decl) { d.ConfigFile = f }) }

// RemoteConfig 接入远程配置中心（etcd/consul/nacos/apollo/firestore 等）。
// 传入实现 config.RemoteSource 的后端，推荐用 config.FromKratosSource 桥接
// kratos contrib 的 config.Source。
//
// 语义：远程桥内部被适配为最低优先级的基准层；契约源层推荐用 ConfigLayers
// （切片序即优先级）。
func RemoteConfig(src config.RemoteSource) Option {
	return optionFunc(func(d *Decl) { d.RemoteConfig = src })
}

// ConfigLayers 接入命名配置源层（契约 Config 段 → bconfig 源；Phase 2 起由
// std/compose 的 config 段 Provider 产出，调用方也可显式给层）。列表首元素
// 优先级最高（切片序即优先级）；整体位于本地文件/env/flag 之下、RemoteConfig
// 远程桥之上。任一层 reader 实现 bconfig.ValueWatcher 即参与热更新。
//
// Serve 路径同样生效：显式层与 config 段 Provider 产出的契约源层合流，
// 契约源层居首（优先级更高），显式层追加在后。
func ConfigLayers(ls ...config.Layer) Option {
	return optionFunc(func(d *Decl) { d.ConfigLayers = append(d.ConfigLayers, ls...) })
}

// Env 设置运行环境（dev/test/prod...）。非空时本地按 Name-Env.yaml 选择默认文件，
// 远程 path 由后端构造时拼接。
func Env(env string) Option { return optionFunc(func(d *Decl) { d.Env = env }) }

// WatchConfigFile 启用本地配置文件热更新（fsnotify）。
func WatchConfigFile(watch bool) Option {
	return optionFunc(func(d *Decl) { d.WatchConfigFile = watch })
}

// StrictContract 启用契约段未知键校验（opt-in）。businessSections 接受未被契约声明的
// 顶层段名或契约段内的点路径（例如 "biz"、"workflow.engine"）；命中的业务子树
// 整棵放行，其余键即 fail-fast。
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
// 期望态协调器。回调应轻量，不要阻塞——它串行阻塞后续变更分发。
func OnConfigChange(fn func(map[string]any)) Option {
	return optionFunc(func(d *Decl) { d.OnConfigChange = fn })
}

// Bind 把业务配置对象的 flag 注册进 App 的 FlagSet，从而接入配置装载的
// flag 层。两形态（proto.Message 走 bconf.BindFlags / [PlainBinder] 走
// AddFlags）与 prefix 规则见引擎 bindFlags。
func Bind(prefix string, opt any) Option {
	return optionFunc(func(d *Decl) { d.Binds = append(d.Binds, BindDecl{Prefix: prefix, Opt: opt}) })
}

// Servers 登记已构造的服务器实例（并入停机序列）。运行期构造用
// [WithExtraServerFunc]。
func Servers(servers ...transport.Server) Option {
	return optionFunc(func(d *Decl) { d.Servers = append(d.Servers, servers...) })
}

// StopTimeout 设置优雅停机总预算（各阶段预算从其派生，见引擎 phaseBudgetFor）。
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

// Identity 声明审计事件的业务身份取值端口（见 [IdentityFunc]）。
// 多次声明后写覆盖；nil 函数等价于未声明（空身份）。
func Identity(fn IdentityFunc) Option { return optionFunc(func(d *Decl) { d.Identity = fn }) }

// WithUnimplementedSegments 显式豁免「契约已声明、框架尚无消费者」的段
// （L3 覆盖检查的白名单出口）。
//
// L3 默认 fail-closed：契约里出现的顶层段若无任何 Provider 消费，启动期
// 直接报错。契约先行的工位经本 Option 显式承认「该段暂不生效」，多次调用
// 追加。条目为顶层段名或 server 子段路径，且必须是 BootstrapConfig 的真实
// 字段路径——拼错的豁免静默失效会让 L4 名存实亡，故计划期直接报错。
func WithUnimplementedSegments(names ...string) Option {
	return optionFunc(func(d *Decl) { d.UnimplementedSegments = append(d.UnimplementedSegments, names...) })
}

// WithOpaqueBudget 声明 Opaque 节点数预算：计划期超过预算即产出
// opaque-budget 警告（不阻断装配）。0（缺省）= 不设预算，但
// Plan.OpaqueCount 恒可见——CI 可直接按计数设门。
func WithOpaqueBudget(n int) Option { return optionFunc(func(d *Decl) { d.OpaqueBudget = n }) }

// WithAmbient 声明环境注入的接线（可多次调用，追加；重名去重）。
// 重名且 Detail 一致视为同一逃逸舱，只产一条诊断；重名而 Detail 冲突在
// 计划期报错——同一身份无法同时描述两种注入，静默择一会让计划说谎。
func WithAmbient(notes ...Ambient) Option {
	return optionFunc(func(d *Decl) { d.Ambient = append(d.Ambient, notes...) })
}

// WithPlanCache 声明计划缓存文件路径（空 = 不落盘）。启动期把 (Role,
// InputHash) 记入缓存文件，doctor 读同一文件报告相对基线的节点级差异；
// 缓存不是执行依据。
func WithPlanCache(path string) Option { return optionFunc(func(d *Decl) { d.PlanCache = path }) }

// WithVariantDecls 声明构建期变体（可多次调用，追加；计划期按 Name 去重）。
func WithVariantDecls(vs ...VariantDecl) Option {
	return optionFunc(func(d *Decl) { d.Variants = append(d.Variants, vs...) })
}

// WithVariantImpl 注册变体的运行期实现（可多次调用；同一变体实现重复报错）。
func WithVariantImpl(impl VariantImpl) Option {
	return optionFunc(func(d *Decl) { d.VariantImpls = append(d.VariantImpls, impl) })
}

// WithProbePaths 覆盖 HTTP 探针路径（默认 /healthz /readyz）；空值忽略。
// 作为 WithHealth 的变参项使用。显式表态优先于契约 app.probe_live_path /
// app.probe_ready_path：空值不算表态，那一位仍由契约填。
func WithProbePaths(live, ready string) Option {
	return optionFunc(func(d *Decl) {
		if live != "" {
			d.ProbeLive.Set(live)
		}
		if ready != "" {
			d.ProbeReady.Set(ready)
		}
	})
}

// WithHealthPollInterval 覆盖 gRPC 侧就绪状态同步间隔（默认 2s）。
// 显式表态优先于契约 app.health_poll_interval；非正值忽略。
func WithHealthPollInterval(d time.Duration) Option {
	return optionFunc(func(s *Decl) {
		if d > 0 {
			s.HealthPoll.Set(d)
		}
	})
}

// WithHealth 装配健康检查：HTTP/gateway 双探针 + gRPC 标准健康服务状态联动。
//
// 探针路由由装配层在业务 handler 外层包一层 mux 得到；gRPC 侧由引擎后台
// 轮询 h 并 SetServingStatus。**不声明则不挂任何探针**——业务也可以完全
// 自行组装。三个运行期值都可由契约 app 段表达；本 Option 与变参项的显式值
// 优先于契约。健康源 h 本身只能代码注入。
func WithHealth(h *health.Health, opts ...Option) Option {
	return optionFunc(func(s *Decl) {
		s.Health = h
		// 默认值不是业务表态（Fill 而非 Set），契约才能改路径。
		s.ProbeLive.Fill(DefaultHealthPath)
		s.ProbeReady.Fill(DefaultReadyPath)
		for _, o := range opts {
			if o != nil {
				o.Apply(s)
			}
		}
	})
}

// 框架默认探针路径（可用 WithProbePaths 覆盖）。
const (
	DefaultHealthPath = "/healthz" // 存活探针（进程在即 200）
	DefaultReadyPath  = "/readyz"  // 就绪探针（依赖检查，Down → 503）
)

// ---- 传输面（能力声明在代码，契约 server 段驱动装配；求值在引擎） ----

// HTTPContractFunc 是 HTTP 面的契约钩子：在契约装载后、域接线与 server 构造
// 之前求值一次。入参 mw 是契约 server.http.middleware 段（nil = 未配置该段），
// 可直接喂 bundle.FromMiddleware；返回 (handler, close, err)——close 释放钩子
// 构造的资源（可为 nil，引擎挂成停机 Effect 逆序回放），err 非 nil 即启动失败。
// middleware 段属静态面：热更不重求值本钩子，改配置要重启。
type HTTPContractFunc func(mw *bootstrapv1.Server_Http_Middleware) (handler http.Handler, close func() error, err error)

// GRPCOptionsContractFunc 是 gRPC 服务端选项的契约钩子。入参 mw 是契约
// server.grpc.middleware 段（nil = 未配置该段），其余与 [HTTPContractFunc] 一致。
type GRPCOptionsContractFunc func(mw *bootstrapv1.Server_Grpc_Middleware) (opts []grpc.ServerOption, close func() error, err error)

// WithHTTP 声明启用 HTTP 服务器，业务 handler 必供（探针路径由框架兜底）。
//
// handler 在装配期即定型，因此看不到契约——要按 server.http.middleware 段配
// 横切链用 [WithHTTPContract]。传 nil = 撤掉 HTTP 面（变体让位转码面用这条），
// 同时清掉契约钩子声明，否则钩子会把面装回来。
func WithHTTP(handler http.Handler) Option {
	return optionFunc(func(d *Decl) {
		d.HTTPHandler = handler
		if handler == nil {
			d.HTTPContract = nil
		}
	})
}

// WithHTTPContract 声明启用 HTTP 服务器，并把 handler 的构造延到契约装载之后。
// 这是契约 server.http.middleware 段的正式消费口。与 [WithHTTP] 二选一：
// 两条口同时给 = 启动报错（不是末者胜，避免「配了链却被另一条覆盖」）。
func WithHTTPContract(fn HTTPContractFunc) Option {
	return optionFunc(func(d *Decl) { d.HTTPContract = fn })
}

// WithGRPC 声明启用 gRPC 服务器并注册业务 service（单值，末者胜）。
// 服务端选项一律经 [WithGRPCOptions]/[WithGRPCOptionsContract] 登记；
// TLS 由引擎从契约 server.grpc.tls 段构造。
func WithGRPC(register func(*grpc.Server)) Option {
	return optionFunc(func(d *Decl) { d.GRPCRegister = register })
}

// WithGRPCOptions 登记一个 gRPC 服务端选项工厂，在 Run 期 server 构造点求值。
// 用途：选项构造依赖 beforeStart 建立的运行期资源时，值切片拿到的会是 nil，
// 工厂函数则看到就绪后的依赖。多次登记按登记顺序累加。
func WithGRPCOptions(fn func() []grpc.ServerOption) Option {
	return optionFunc(func(d *Decl) {
		if fn != nil {
			d.GRPCOptionFuncs = append(d.GRPCOptionFuncs, fn)
		}
	})
}

// WithGRPCOptionsContract 登记一个按契约 server.grpc.middleware 段构造的
// gRPC 服务端选项工厂（多次登记按登记顺序累加，与 [WithGRPCOptions] 同队列）。
// 与 [WithGRPCOptions] 的差别只有一个入参：本钩子拿到契约段。两条口混用时
// 链序 = 先全部无参工厂、后全部契约工厂；要精确交错，只用一条。
func WithGRPCOptionsContract(fn GRPCOptionsContractFunc) Option {
	return optionFunc(func(d *Decl) {
		if fn != nil {
			d.GRPCOptionContractFns = append(d.GRPCOptionContractFns, fn)
		}
	})
}

// WithExtraServerFunc 注册**运行期构造**的附加服务器。
//
// 与 Servers 的差别：后者收已构造实例；本 Option 收工厂函数，在 Run 期
// beforeStart 链末尾（业务钩子之后）调用——可消费业务建立的运行期资源。
// 构造出的 server 并入停机序列（无需业务登记 Effect）。工厂返回 nil 表示
// 本次不装配（降级）；返回错误则启动失败并回滚。本钩子独立于 http/grpc
// 是否声明——只声明额外服务器（无主协议面）时同样生效。
func WithExtraServerFunc(fn func(context.Context) (transport.Server, error)) Option {
	return optionFunc(func(d *Decl) { d.ServersFunc = append(d.ServersFunc, fn) })
}

// WithCodecs 指定本 App 的编解码器注册表实例（缺省用 encoding.DefaultRegistry）。
//
// 场景是隔离：并行测试各持一张表、或一个进程跑两个 App 各自一套格式。表由调用方
// 持有并自行注册（`r := encoding.NewRegistry(); r.MustRegister(json.New())`）——
// 框架不替它注册任何格式，也不把这张表写回全局（显式配置不污染默认表）。
//
// **生效范围（ADR-0004 一期，如实列出，别当成「全框架生效」）**：
//   - `api.Runtime.Codecs()` / `App.Codecs()`：恒返回本表（域钩子、Provider.Build
//     自取自用）；
//   - broker 族的段驱动 Provider（`brokerkafka.AppProvider()`、
//     `brokerrabbitmq.AppProvider()`）：构造 broker 时按本表解析 codec；
//   - transport 族的段驱动 Provider（websocket / sse / asynq 的 `AppProvider()`）：
//     构造该服务器时按本表解析 codec；业务显式给的 `WithServerOptions(...WithCodecs)`
//     覆盖这里的兜底；
//   - 其余未走段驱动的直接函数式接线（自己 `NewServer(...WithCodec(name))`）仍读
//     包级默认表——那不是 App 的接线面，作用域表无从介入。
func WithCodecs(r *encoding.Registry) Option {
	return optionFunc(func(d *Decl) { d.Codecs = r })
}

// OverrideSegment 显式授权「某条契约段路径可以被接管」，并给出一句理由。
//
// 没有这条授权时，同一条段路径被两个 Provider 声明会让 Compile 直接报错
// （v0.64.0 起；此前是静默末者胜）。接管者仍是该路径的**末位声明者**——本
// Option 不改变装配顺序，它把「靠顺序静默生效」变成「有人写了理由的显式决定」。
//
// 典型用法（AppSpec 声明了某面、又在 customOptions 里追加带装饰的同段
// Provider）：保留生成的裸接线不动，追加：
//
//	api.OverrideSegment(api.SegmentServerHTTP, "接入自研 HTTP 栈，替换 std 默认后端")
//
// 路径参数是 [SegmentPath]：字面量直接传（编译期隐式转换）；string 变量必须
// 显式转换，拼错在编译期显形而不是等到启动期报「段无消费者」（ADR-0002）。
//
// 理由必须非空；同一路径登记两次、或登记了却没有任何 Provider 声明该路径，
// 都在编译期报错（后者通常是路径写错）。
func OverrideSegment(path SegmentPath, reason string) Option {
	return optionFunc(func(d *Decl) {
		d.SegmentOverrides = append(d.SegmentOverrides, SegmentOverride{Path: path, Reason: reason})
	})
}
