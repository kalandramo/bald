// Package bundle 是横切关注点门面（见 docs/devel/zh-CN/Bald 中间件设计.md）。
//
// 解决的问题：双传输的横切件若散装手挂，正确链序（Error 最外、Authn→Audit→Authz）
// 只活在文档与纪律里，是最大的「隐性知识税」。Bundle 一次构造、双传输产出、
// 链序由框架固化：
//
//	b := bundle.New(
//	    bundle.Authn(authenticator),   // 依赖实例经构造器注入（全局 audit 兜底已删除）
//	    bundle.Authz(authorizer),
//	    bundle.Audit(auditor),
//	    bundle.Metrics(recorder),
//	)
//	router.Use(b.Gin()...)
//	grpcSrv := server.NewGRPCServerWithRegister(grpcCfg, b.GRPCChain(), register)
//
// 零破坏：散装手挂路径完整保留，Bundle 只是预组装。
//
// 认证姿态（三选一，[Bundle.Verify] 强制决定，未决定则产出链时告警）：
//
//	bundle.Authn(a)                认证在本链上（最常见）
//	bundle.Public()                本服务有意公开（无认证，且这是决定）
//	bundle.AuthnExternal("认证在域路由组的 AuthedGroup 内")
//	                               认证存在但不在本链——域/路由组自持
//
// 授权姿态同理（只接了 Authn 却不表态授权 = 所有已认证主体全开，此前完全安静）：
//
//	bundle.Authz(a)                 授权在本链上
//	bundle.Public()                 公开服务（无认证亦无授权）
//	bundle.AuthnExternal("…")       认证与授权都在域内
//	bundle.AuthzExternal("…")       认证在链上，授权在域内 / 本服务只认证不鉴权
//
// 第三种是给「认证挂在域注册的路由组上」的工程准备的（交叉路由级认证很常见）。
// 没有它时，这类工程的链里确实没有认证层，告警会说「服务等同公开」——字面
// 正确、语义误导（业务路由实际返回 401）。**它不降低安全性**：链里真没有认证层，
// 只是把「那层在哪」显式化；空理由与 Authn/Public 同给都会被 Verify 拒绝。
//
// 链序契约（由测试固化，见 bundle_test.go）：
//   - gin（注册序即外→内）：Recovery → RequestID → Logging → CORS → Secure →
//     Authn → Audit → Authz → RateLimit → CircuitBreaker → Timeout
//   - gRPC（slice 序即外→内）：Error → Recovery → RequestID → Observability →
//     Authn → Audit → Authz → RateLimit → CircuitBreaker → Timeout
//
// 件来源（方案 S 批次 4 物理移除后，面段不再有第二份协议耦合实现）：
//   - **统一件**（middleware.Recovery/RequestID/Timeout/Authn/Audit/Authz/
//     RateLimit/Observability——一份实现经两座桥同时服务双协议）：RequestID、
//     Authn/Audit/Authz、RateLimit、gRPC 面的 Recovery/Timeout、限流。
//   - **HTTP 专属语义件**（留守 ginmw，统一链刻意不收——语义只对 HTTP 有意义，
//     见 transport 卡 r05）：Recovery（响应体带栈）、Timeout（goroutine 硬切断
//   - 503，与统一件的 ctx-deadline 语义不同，绝不静默合并）、Tracing（span-only）、
//     CORS/Secure（浏览器面）。Observability 壳是统一件经桥的 Option 翻译层。
//   - **gRPC 留守**：Error 拦截器（业务 handler 的 *berrors.Error → status 收口
//     ——统一桥只收口统一链自己的错误，业务 handler 在桥外）、CircuitBreaker
//     （统一链无对应件，入站熔断待评估）。
//
// 两条链的 RateLimit/CircuitBreaker/Timeout 由同一组 Option 驱动（零开销省略），
// 面不对称已经收口；gRPC 面另有 GRPCRateLimit/GRPCCircuitBreaker/GRPCTimeout
// 三个只作用于自己的 Option，对应契约 server.grpc.middleware 的同名段（给了它们，
// gRPC 换用自己的桶/熔断器/预算，gin 面照旧用 RateLimit/CircuitBreaker/Timeout——
// 见这几个 Option 的注释）。
//
// 为什么 Audit 夹在 Authn 与 Authz 之间：
//   - 在 Authn 内侧（注册序靠后）才能从 ctx 读到 Authn 注入的 subject/tenant；
//   - 在 Authz 外侧（注册序靠前）才能在 c.Next()/handler 返回后捕获 deny 的
//     最终 result。
//
// 为什么 Error 必须 gRPC 最外层：handler/内层拦截器返回的 *berrors.Error 若不经
// grpcerr.ToStatus 收口，会被 status.Convert 兜底成空 Unknown（见
// pkg/middleware/grpc/error.go 注释）。
package bundle

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	"github.com/kalandramo/bald/audit"
	"github.com/kalandramo/bald/authn"
	"github.com/kalandramo/bald/authz"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	berrorshttperr "github.com/kalandramo/bald/berrors/httperr"
	"github.com/kalandramo/bald/circuitbreaker"
	"github.com/kalandramo/bald/log"
	ginmw "github.com/kalandramo/bald/middleware/gin/standard"
	grpcmw "github.com/kalandramo/bald/middleware/grpc"
	"github.com/kalandramo/bald/middleware/internal/core"
	mwmatcher "github.com/kalandramo/bald/middleware/matcher"
	"github.com/kalandramo/bald/ratelimit"
	"github.com/kalandramo/bald/requestmetrics"
)

// Bundle 是双传输横切关注点门面。构造后只读，可安全共享。
type Bundle struct {
	authenticator authn.Authenticator
	authnOptions  []middleware.AuthnOption
	authorizer    authz.Authorizer
	auditor       audit.Auditor
	recorder      requestmetrics.Recorder

	// normalized 开启传输中立归一化：HTTP 侧接 authz.DefaultHTTPObject/
	// DefaultHTTPAction，gRPC 侧接 authz.DefaultGRPCObject/DefaultGRPCAction，
	// 使 REST 与 gRPC 在同一份 RBAC 策略/审计语义下工作。
	normalized bool

	// public 显式声明「有意不做认证」（见 Public）。与 authenticator==nil 一起
	// 决定认证姿态：两者都没给 = 未决定的公开服务，[Bundle.Verify] 报错。
	public bool

	// authnExternal 显式声明「认证存在，但在本链之外」（见 [AuthnExternal]）。
	// 典型形态：认证由域的路由组自持（AuthedGroup 里挂 authn），bundle 只产
	// 装配层的横切链，天然看不到域内部挂了什么。
	//
	// 与 public 的区别是安全含义相反：public = 本服务有意公开；authnExternal =
	// 服务需要认证，只是那层不在本链上。混用会让「姿态」失去信息量，所以
	// [Bundle.Verify] 对两者同时出现报冲突。
	authnExternal       bool
	authnExternalReason string

	// authzExternal 显式声明「授权不在本链」（见 [AuthzExternal]）。
	// 与 authnExternal 分开是因为两者可独立：认证在装配层而授权在域内（少见但
	// 合理），或只认证不鉴权（内部服务）。
	authzExternal       bool
	authzExternalReason string

	// gin 专属（gRPC 无对应语义）。
	corsCfg *ginmw.CORSConfig
	secure  bool

	// 契约中间件段的配置化覆盖（零值 = 用既有默认，见 Gin()）。Recovery/Timeout
	// 是 HTTP 专属语义件留守 ginmw；RequestID/Logging 已换统一件（方案 S 批次 4
	// 物理移除——gin 面第二份协议耦合实现退场）。
	recoveryCfg ginmw.RecoveryConfig
	requestID   middleware.RequestIDConfig
	loggingSkip []string
	timeoutCfg  *ginmw.TimeoutConfig

	// tracing 为 true 时挂 span-only 追踪层（契约 tracing 段存在即启用）。
	tracing bool

	// rateLimiter 是配置驱动的限流层（统一件形态：limiter + wait 二元组），gin
	// 与 gRPC 共用同一份。契约 server.http.middleware.rate_limit 经
	// RateLimitFromMiddleware 构造后由 RateLimit 注入；nil 表示两条链都不启用。
	rateLimiter *rateLimiterEntry

	// grpcRateLimiter / grpcTimeout 只作用于 gRPC 两面（契约
	// server.grpc.middleware 的同名段经 FromGRPCMiddleware 注入）。非 nil /
	// >0 时**替换** gRPC 面上 rateLimiter / timeoutCfg 的位置，gin 面不受影响。
	// 见 [Bundle.grpcLimiter] / [Bundle.grpcBudget]。
	grpcRateLimiter *rateLimiterEntry
	grpcTimeout     time.Duration

	// circuitBreaker 是配置驱动的熔断层。与 rateLimiter 同款「一面给全部」：
	// 不另给 [GRPCCircuitBreaker] 时 gRPC unary 复用同一个熔断器实例（同一份
	// 滑窗）。契约 server.http.middleware.circuit_breaker 经
	// [CircuitBreakerFromMiddleware] 构造后由本 Option 注入；nil = 两面都不挂。
	circuitBreaker       circuitbreaker.CircuitBreaker
	circuitBreakerStatus int
	breakerFactory       CircuitBreakerFactory
	authClaimsEnricher   func(context.Context, *authn.AuthClaims) context.Context

	// grpcCircuitBreaker 只作用于 gRPC unary（契约 server.grpc.middleware
	// .circuit_breaker）。非 nil 时**替换** gRPC 面上 circuitBreaker 的位置，
	// gin 面不受影响。见 [Bundle.grpcBreaker]。
	grpcCircuitBreaker circuitbreaker.CircuitBreaker

	// logging 控制请求日志/可观测中间件（默认开启）。
	logging bool

	// unifiedCfg 是契约统一中间件段（server.unified_middleware，方案 S）：
	// 经 WithUnifiedMiddleware 注入，三座链头预置统一链。nil = 段缺省，不挂。
	unifiedCfg *bootstrapv1.Server_UnifiedMiddleware
	// unifiedOnce/unifiedCompiled 缓存统一段的编译结果。统一链包含限流桶、
	// 熔断器等有状态中间件，三座链头必须共享同一个实例；重复编译会把状态
	// 拆成 Gin、gRPC unary、gRPC stream 三份。
	unifiedOnce      sync.Once
	unifiedCompiled  *mwmatcher.Matcher
	unifiedErr       error
	unifiedClosers   []func() error
	unifiedCloseOnce sync.Once
	unifiedCloseErr  error

	// unifiedValidator 是统一段 validate 策略的校验回调（代码依赖，实例注入）。
	unifiedValidator middleware.MessageValidator
}

// Option 配置 Bundle。
type Option func(*Bundle)

// rateLimiterEntry 是统一件形态的限流层（limiter + wait 二元组）——统一件
// middleware.RateLimit(l, wait) 吃两个独立参数，bundle 以此结构携带。
type rateLimiterEntry struct {
	limiter ratelimit.Limiter
	wait    bool
}

// Authn 注入认证器（Authenticator）。不设置则 gin/gRPC 链中无认证层（等同公开服务）。
func Authn(a authn.Authenticator) Option { return AuthnWithOptions(a) }

// AuthnWithOptions injects authentication and explicit post-auth identity integrations.
func AuthnWithOptions(a authn.Authenticator, opts ...middleware.AuthnOption) Option {
	return func(b *Bundle) { b.authenticator = a; b.authnOptions = append([]middleware.AuthnOption(nil), opts...) }
}

// WithAuthClaimsEnricher adds an explicit identity bridge after authentication.
// The default bundle leaves optional identity integrations out of its imports.
func WithAuthClaimsEnricher(enricher func(context.Context, *authn.AuthClaims) context.Context) Option {
	return func(b *Bundle) { b.authClaimsEnricher = enricher }
}

// Authz 注入授权器（Authorizer）。不设置则无授权层。
func Authz(a authz.Authorizer) Option { return func(b *Bundle) { b.authorizer = a } }

// Audit 注入审计后端（Auditor）。与 Metrics 至少设一项才会挂审计层。
func Audit(a audit.Auditor) Option { return func(b *Bundle) { b.auditor = a } }

// Metrics 注入指标记录器（Recorder）。与 Audit 至少设一项才会挂审计层
// （审计中间件是指标埋点的载体，两者同源 emit）。
func Metrics(r requestmetrics.Recorder) Option { return func(b *Bundle) { b.recorder = r } }

// Public 声明「本服务有意不做认证」。
//
// 为什么需要它：未注入 Authn 时链里就没有认证层（零开销设计的代价），
// 「忘了配」与「有意公开」在链上完全同形，出一个无认证服务器不需要任何
// 决定。声明 Public 把后者变成显式表态，Verify 也因此能区分两者（见 [Bundle.Verify]）。
func Public() Option { return func(b *Bundle) { b.public = true } }

// AuthnExternal 声明「认证在本链之外，由路由级/域自持」，reason 说明认证在哪。
//
// 为什么需要它（2026-12-10 真实消费者实测得出）：bundle 只产出装配层的横切链，
// 而「认证挂在域注册的路由组上」（AuthedGroup 里传 authn）是常见形态。此时链里
// 确实没有认证层，Verify 报 AUTHN_UNDECLARED 并告警「服务等同公开」——**字面
// 正确、语义误导**：服务并不公开（实测业务路由返回 401），运维看到这句话会当
// 安全事件处理。
//
// 与 [Public] 的边界是这个 Option 存在的全部理由：
//
//	bundle.Public()             本服务有意公开（无认证，且这是决定）
//	bundle.AuthnExternal("...") 本服务需要认证，那层在域/路由组里（不在本链）
//
// 理由必填：空理由让 Verify 报错——这条声明是安全姿态，必须能回答「认证在哪」，
// 不能靠一个空字符串把告警按掉。与 [Authn] / [Public] 同时给同样报冲突。
//
// 它也覆盖授权：认证既然在域内，授权（AuthedGroup 里的 authz）通常同处，所以
// 声明它之后不再单独要求 [AuthzExternal]。若授权另在第三处，两者都声明亦可。
func AuthnExternal(reason string) Option {
	return func(b *Bundle) {
		b.authnExternal = true
		b.authnExternalReason = strings.TrimSpace(reason)
	}
}

// AuthzExternal 声明「授权不在本链」，reason 说明授权在哪（或为何不需要）。
//
// 与 [AuthnExternal] 对称，但解决的是另一处静默：只注入 [Authn] 而不注入
// [Authz] 时，链里**没有授权层**且没有任何提示——所有已认证用户可以对任意已挂
// 路由做任意操作。认证回答「你是谁」，授权回答「你能做什么」；两者只做前一半是
// 经典越权形态，而它此前完全安静（[Authn] 有姿态检查，[Authz] 没有）。
//
// 两种合理用法：
//
//	bundle.AuthzExternal("授权由域路由组的 AuthedGroup 自持")
//	bundle.AuthzExternal("内部服务：所有已认证主体均可访问，不做细粒度鉴权")
//
// 理由必填；与 [Authz] / [Public] 同给报冲突（姿态不能自相矛盾）。
func AuthzExternal(reason string) Option {
	return func(b *Bundle) {
		b.authzExternal = true
		b.authzExternalReason = strings.TrimSpace(reason)
	}
}

// Raw 关闭归一化，回到原始语义（HTTP object=path、gRPC object=FullMethod），
// 供依赖该语义的存量部署 opt-out（配套）。
func Raw() Option { return func(b *Bundle) { b.normalized = false } }

// CORS 附加 gin 跨域中间件（gRPC 链无对应层）。传 nil 等同不设置。
func CORS(cfg *ginmw.CORSConfig) Option { return func(b *Bundle) { b.corsCfg = cfg } }

// Secure 附加 gin 安全响应头中间件（gRPC 链无对应层）。
func Secure() Option { return func(b *Bundle) { b.secure = true } }

// RateLimit 附加配置驱动的限流层（统一件形态，gin 与 gRPC 共用同一份）。l 通常
// 来自 [RateLimitFromMiddleware]（契约 server.http.middleware.rate_limit → 中间件）。
// l 为 nil 等同不设置（与 CORS 惯例一致：缺省不装配）。
//
// 链序：限流挂在业务 handler 之前、认证/授权之后（见 Gin 的链序说明）——
// 先认证再限流，避免匿名流量耗尽配额拖垮已认证用户。gRPC 链同序。
//
// 生命周期：Bundle 不持有 l 的关闭职责（与 CORS 同）——调用方在停机时
// 调 l.Close()（Limiter.Close 幂等）。
//
// 与 [GRPCRateLimit] 的关系：本 Option 是「一面给全部」——不另给 GRPCRateLimit
// 时，gRPC 的 unary 与 stream 都从同一个桶扣配额。
func RateLimit(l ratelimit.Limiter, wait bool) Option {
	return func(b *Bundle) {
		if l == nil {
			return
		}
		b.rateLimiter = &rateLimiterEntry{limiter: l, wait: wait}
	}
}

// GRPCRateLimit 附加**只作用于 gRPC**（unary + stream 两面）的限流层。l 通常
// 来自 [GRPCRateLimitFromMiddleware]（契约 server.grpc.middleware.rate_limit）。
// l 为 nil 等同不设置。
//
// 为什么要有它：契约的 rate_limit 段原本只有 server.http 下有，「给 gRPC 配
// 限流」只能靠代码注入，而 gRPC 与 HTTP 的流量形状本就不同（一条长流 vs 一次
// 短请求），共用一个桶时无法各自设容量。
//
// 覆盖关系（这是本 Option 的全部意义，务必看清）：
//   - 只给 [RateLimit]：gin 与 gRPC 共用那个 limiter（既有行为，不变）。
//   - 只给 GRPCRateLimit：gRPC 两面用它，**gin 面没有限流**——各面独立，
//     不互相兜底。
//   - 两个都给：gRPC 用 GRPCRateLimit（更具体的段管更具体的面），gin 用
//     RateLimit，两个桶互不影响。不存在「后写的 Option 静默盖掉前一个」。
//
// stream 面的计费口径（每条流建立扣一个令牌）见 [Bundle.GRPCStreamInterceptors]。
func GRPCRateLimit(l ratelimit.Limiter, wait bool) Option {
	return func(b *Bundle) {
		if l == nil {
			return
		}
		b.grpcRateLimiter = &rateLimiterEntry{limiter: l, wait: wait}
	}
}

// CircuitBreaker 附加配置驱动的熔断层（gin 与 gRPC unary 共用同一个熔断器）。
// cb 通常来自 [CircuitBreakerFromMiddleware]（契约
// server.http.middleware.circuit_breaker → 中间件）。传 nil 等同不设置。
//
// 它与限流的分工：限流判「这个主体还有没有配额」，熔断判「这个服务现在值不
// 值得真做」——后者只在下游真的在坏的时候开窗，所以两层的拒绝码不同（429/
// RESOURCE_EXHAUSTED vs 503/UNAVAILABLE）。
//
// 链序：授权之后、限流之内、超时之外（见 [Bundle.Gin] 的链序说明）。三条判据
// 少一条都会让这一层失真：
//   - 更外（认证之前）：匿名流量就能把失败率打满、替所有人开窗；
//   - 更内（限流之前）：被限流拒掉的请求会先进熔断，两层的拒绝互相喂养；
//   - 更内（超时之内）：内层 Timeout 写出的 503 就在这一层之下，熔断只会看到
//     「handler 都成功返回」——而「handler 总是超时」正是熔断该抓的形状。
//
// 生命周期：Bundle 不持有 cb 的关闭职责（与 [RateLimit] 同）——调用方在停机时
// 调 cb.Close()（幂等）。sentinel 的 Close 是幂等 no-op，调用时机不再有行为
// 后果（旧 hystrix 的「Close 即永久拒绝」纪律随底层换掉而消解）。
//
// 与 [GRPCCircuitBreaker] 的关系同 [RateLimit]：不给后者时，gRPC unary 从同一个
// 熔断器进出（HTTP 面的 5xx 与 gRPC 面的服务侧错误一起计入那份滑窗）。
func CircuitBreaker(cb circuitbreaker.CircuitBreaker, statusCode int) Option {
	return func(b *Bundle) {
		b.circuitBreaker = cb
		b.circuitBreakerStatus = statusCode
	}
}

// GRPCCircuitBreaker 附加**只作用于 gRPC unary** 的熔断层。cb 通常来自
// [GRPCCircuitBreakerFromMiddleware]（契约 server.grpc.middleware.circuit_breaker）。
// 传 nil 等同不设置。
//
// 为什么要有它、覆盖关系是什么，与 [GRPCRateLimit] 逐条相同：只给 [CircuitBreaker]
// → 两面共用一个熔断器；只给它 → gin 面没有熔断；两个都给 → 各用自己的实例、
// 各判各的失败率，不存在「后写的 Option 静默盖掉前一个」。
//
// **stream 面不挂熔断**，且不是漏掉：一条流的「失败」没有一致答案（按建流算则
// 开窗与真实退化无关，按流终态算则一条长流会长期占住半开探针、把其它流全拒）。
// 见 [Bundle.GRPCStreamInterceptors] 与 grpcmw.CircuitBreakerInterceptor。
func GRPCCircuitBreaker(cb circuitbreaker.CircuitBreaker) Option {
	if cb == nil {
		return grpcCircuitBreakerWithBackend(nil)
	}
	return grpcCircuitBreakerWithBackend(cb)
}

func grpcCircuitBreakerWithBackend(cb circuitbreaker.CircuitBreaker) Option {
	return func(b *Bundle) { b.grpcCircuitBreaker = cb }
}

// WithCircuitBreakerFactory opts into constructing breakers from contract
// declarations. The default lightweight bundle has no backend.
func WithCircuitBreakerFactory(factory CircuitBreakerFactory) Option {
	return func(b *Bundle) { b.breakerFactory = factory }
}

// Recovery 配置 panic 恢复层（契约 middleware.recovery 段）。
// 不设时保留既有默认（同款恢复行为、不含栈）。
func Recovery(cfg ginmw.RecoveryConfig) Option {
	return func(b *Bundle) { b.recoveryCfg = cfg }
}

// RequestID 配置请求 ID 层（契约 middleware.request_id 段；统一件形态，双协议
// 共用同一实现）。不设时用默认头名 X-Request-ID。
func RequestID(cfg middleware.RequestIDConfig) Option {
	return func(b *Bundle) { b.requestID = cfg }
}

// Logging 配置请求日志层（契约 middleware.logging 段，追加跳过路径，支持通配
// 如 "/health/*"）。不设时仅内置跳过表。跳过匹配经 ginmw.Observability 壳
// （统一件经桥的 Option 翻译层）。
func Logging(skipPaths []string) Option {
	return func(b *Bundle) {
		b.loggingSkip = skipPaths
		// 显式给 Logging 就是「我要请求日志」：不置 true 的话，先 NoLogging()
		// 再 Logging(...) 会得到 logging=false + 一份永远读不到的 skipPaths——
		// 后写覆盖前写的直觉失效，且完全静默。
		b.logging = true
	}
}

// Timeout 附加请求超时层（契约 middleware.timeout 段；段本身在 server.http 下，
// 未另给 [GRPCTimeout] 时 gRPC unary 同样吃这份配置里的 default_timeout_ms，其
// status_code 字段是 HTTP 专属、gRPC 无对应落点）。传 nil 等同两条链都不挂。
// 链序：挂在最内层（业务 handler 之前）——超时应覆盖业务处理本身。
//
// DefaultTimeoutMs <= 0 时两面的既有语义不同，这里都不去动它：gin 侧照旧挂上
// 一个「立即超时」的层（配置写了段却没给时长在 HTTP 面就是 503，属既定行为），
// gRPC 侧省略该层。要两面对齐得先决定是否给 TimeoutConfig 加 Validate，那是
// 独立的 API 决策。
func Timeout(cfg *ginmw.TimeoutConfig) Option {
	return func(b *Bundle) { b.timeoutCfg = cfg }
}

// GRPCTimeout 附加**只作用于 gRPC unary** 的服务端默认超时。d <= 0 等同不设置。
// 通常来自 FromGRPCMiddleware（契约 server.grpc.middleware.timeout）。
//
// 为什么参数是 time.Duration 而不是 *ginmw.TimeoutConfig：TimeoutConfig 里的
// status_code 在 gRPC 上没有落点，把它端给 gRPC 配置只会多一个「写了不生效」
// 的字段（见 [Timeout]）。
//
// 语义与 gin 侧不同，别当同一个东西：本层只给 handler 一个会到期的 ctx，
// 不缩短调用方已带的 deadline，也不硬性提前返回响应（见 grpcmw.
// TimeoutInterceptor）。**stream 面不挂超时**——流的生命周期就是整条流，
// 把请求级预算套上去会静默变成「流的最大存活时长」，长订阅到点被砍且没有
// 可区分的错误（见 [Bundle.GRPCStreamInterceptors]）。
//
// 与 [Timeout] 的覆盖关系同 GRPCRateLimit：两个都给时 gRPC 用本 Option 的值，
// gin 用 Timeout 的值；只给本 Option 时 gin 面没有超时层。
func GRPCTimeout(d time.Duration) Option {
	return func(b *Bundle) { b.grpcTimeout = d }
}

// Tracing 附加 span-only 追踪层（契约 middleware.tracing 段，空 message、存在即
// 启用）。与 Logging 的区别：只起 span/写 trace_id，不写请求日志。二者可并存
// （tracing 在外层，见 Gin 的链序）。
func Tracing() Option { return func(b *Bundle) { b.tracing = true } }

// NoLogging 关闭请求日志/可观测中间件（默认开启）。
func NoLogging() Option { return func(b *Bundle) { b.logging = false } }

// New 构造 Bundle。归一化默认开启——REST/gRPC 共用同一份 RBAC 语义是
// 默认正确行为；需旧原始语义时显式 Raw() opt-out。
//
// 认证姿态不在这里 fail-fast：链是构造期产物、也是零开销省略的载体，构造即
// panic 会让「先起链、再决定」的用法无处安放。姿态由 [Bundle.Verify] 判定，
// [Bundle.Gin]/[Bundle.GRPCInterceptors] 在产出链时对未决定的姿态告警一次。
func New(opts ...Option) *Bundle {
	b := &Bundle{logging: true, normalized: true}
	for _, o := range opts {
		o(b)
	}
	return b
}

// errUndeclaredAuthn 是「认证姿态未决定」的错误（风险 6.1）。
//
// 用 errors.New 而非 berrors：这是给接手者的接线错误，不面向最终用户，也不经
// 传输收口；berrors.Error 的 Error() 刻意不含文案（见 berrors/errors.go），
// 而这里要的正是日志与返回值里都能读出两条出路。
var errUndeclaredAuthn = errors.New("bundle: AUTHN_UNDECLARED —— 未注入 Authn 也未声明 Public：" +
	"链中无认证层，服务等同公开。要么 bundle.Authn(<authenticator>) 接认证，" +
	"要么 bundle.Public() 显式声明有意公开")

// errAuthnExternalNoReason 是 AuthnExternal 给了空理由。
//
// 单独成错而不是并进 errUndeclaredAuthn：修法完全不同——前者是「补一句认证在
// 哪」，后者是「决定认证姿态」。混成一句会让人去加 Authn，反而接出第二层认证。
var errAuthnExternalNoReason = errors.New("bundle: AUTHN_EXTERNAL_NO_REASON —— AuthnExternal 需要一句理由：" +
	"说明认证挂在哪（如「域路由组的 AuthedGroup 内」），空理由等于没声明")

// errAuthnPostureConflict 是姿态自相矛盾（Authn/Public 与 AuthnExternal 同时给）。
// errAuthzUndeclared 是「认证接了、授权没接」——链里没有授权层。
//
// 单列一条而不并进 errUndeclaredAuthn 之外的沉默：认证与授权是两个决定，
// 前者决定后服务仍可能在「谁能做什么」上全开。修法同理两条路（接 Authz，
// 或声明授权在哪）。
var errAuthzUndeclared = errors.New("bundle: AUTHZ_UNDECLARED —— 已注入 Authn 但未注入 Authz：" +
	"链中没有授权层，所有已认证主体可对任意已挂路由执行任意操作。" +
	"要么 bundle.Authz(<authorizer>) 接授权，要么 bundle.AuthzExternal(\"授权在哪/为何不需要\") 显式声明")

// errAuthzExternalNoReason 是 AuthzExternal 给了空理由。
var errAuthzExternalNoReason = errors.New("bundle: AUTHZ_EXTERNAL_NO_REASON —— AuthzExternal 需要一句理由：" +
	"说明授权挂在哪（如「域路由组的 AuthedGroup 内」）或为何不需要（如「内部服务不做细粒度鉴权」）")

// errAuthzPostureConflict 是授权姿态自相矛盾（Authz/Public 与 AuthzExternal 同时给）。
var errAuthzPostureConflict = errors.New("bundle: AUTHZ_POSTURE_CONFLICT —— AuthzExternal 与 Authz/Public 互斥：" +
	"「授权在本链」与「授权在别处」只能选一个；Public 是「无认证无授权」的公开声明，不能与「有授权」并存")

var errAuthnPostureConflict = errors.New("bundle: AUTHN_POSTURE_CONFLICT —— AuthnExternal 与 Authn/Public 互斥：" +
	"「认证在本链」（Authn）与「认证在别处」（AuthnExternal）只能选一个；" +
	"Public 更是相反语义（有意公开），不能与「需要认证」并存")

// Verify 检查认证姿态是否已被决定：注入了 Authn（有认证层）、显式声明了
// Public（有意公开）、或统一段声明了 authn 规则（路由级认证——依赖注入由
// unifiedMatcher fail-fast 保证）三者之一。都没给 → 返回错误——此时链里
// 静默地没有认证层，等于一个无认证服务器。
//
// 调用点：业务在 main/装配期调它并 fail-fast（推荐），或交给 Gin/
// GRPCInterceptors 产出链时告警（见 warnIfUndeclaredPosture）。
func (b *Bundle) Verify() error {
	if err := b.verifyAuthn(); err != nil {
		return err
	}
	return b.verifyAuthz()
}

// verifyAuthn 判定认证姿态。
func (b *Bundle) verifyAuthn() error {
	if b.authnExternal {
		// 姿态冲突优先报：同时声明「认证在本链」与「认证在别处」不是更安全，
		// 而是让姿态失去信息量（读代码的人无法判断哪一条是真的）。
		if b.authenticator != nil || b.public {
			return errAuthnPostureConflict
		}
		if b.authnExternalReason == "" {
			return errAuthnExternalNoReason
		}
		return nil
	}
	if b.authenticator != nil || b.public || b.unifiedAuthnDeclared() {
		return nil
	}
	return errUndeclaredAuthn
}

// verifyAuthz 判定授权姿态。
//
// 只在「认证已经在本链」（authenticator != nil）时要求授权也表态：公开服务
// （public）本就没有授权可言，认证在域内（authnExternal）时授权通常也在那里。
// 反过来，只注入 Authz 不注入 Authn 是另一种奇怪组合——授权层拿不到 auth
// claims，让它自己 fail 或在装配期由 Authz 的使用方暴露，不在本判据收口。
func (b *Bundle) verifyAuthz() error {
	if b.authzExternal {
		if b.authorizer != nil || b.public {
			return errAuthzPostureConflict
		}
		if b.authzExternalReason == "" {
			return errAuthzExternalNoReason
		}
		return nil
	}
	if b.authenticator == nil || b.authorizer != nil || b.public || b.authnExternal {
		return nil
	}
	return errAuthzUndeclared
}

// unifiedAuthnDeclared 报告统一段是否声明了 authn 规则（路由级认证姿态）。
func (b *Bundle) unifiedAuthnDeclared() bool {
	for _, rule := range b.unifiedCfg.GetRules() {
		if rule.GetAuthn() != nil {
			return true
		}
	}
	return false
}

// warnIfUndeclaredPosture 在产出链时对未决定的安全姿态（认证 / 授权）告警一次。
func (b *Bundle) warnIfUndeclaredPosture() {
	if err := b.Verify(); err != nil {
		log.Warn(context.Background(), err.Error())
	}
}

// Gin 返回链序固化的 gin 中间件链（外→内）：
//
//	Recovery → RequestID → Logging → CORS → Secure → Authn → Audit → Authz
//
// 未注入的依赖对应层直接省略（零开销），如未设 Authn 则链中无认证层——但
// 前提是该姿态已被决定（Authn 或 Public，见 [Bundle.Verify]），否则这里先告警。
//
// 面段件来源（方案 S 批次 4 物理移除后）：RequestID/Authn/Audit/Authz/RateLimit
// 是统一件经 GinHandler 桥（一份实现双协议共用）；Recovery/Tracing/CORS/Secure/
// CircuitBreaker/Timeout 是 HTTP 专属语义件留守 ginmw（响应体带栈、span-only、
// 浏览器面、goroutine 硬切断——统一链刻意不收，见 transport 卡 r05）。
func (b *Bundle) Gin() []gin.HandlerFunc {
	b.warnIfUndeclaredPosture()
	// 统一段（方案 S）：双面链头预置统一链（opt-in，段缺省不挂）。规则错误
	// fail-fast——声明了却静默不生效是最坏结果。
	matcher, err := b.unifiedMatcher()
	if err != nil {
		panic(err)
	}
	chain, err := prependUnifiedGin(nil, matcher)
	if err != nil {
		panic(err)
	}
	// 契约段的 chain 位置（外→内）：
	//   [统一段规则] → Recovery → RequestID → Tracing → Logging → CORS → Secure
	//   → Authn → Audit → Authz → RateLimit → CircuitBreaker → Timeout
	// Tracing 在 Logging 之外：若二者并存，logging 起的 span 成为 tracing span 的
	// child（外层先起的 span 是父）；只追踪不打日志时就只挂 Tracing。
	chain = append(chain, ginmw.Recovery(b.recoveryCfg))
	chain = append(chain, middleware.GinHandler(middleware.RequestID(b.requestID)))
	if b.tracing {
		chain = append(chain, ginmw.Tracing())
	}
	if b.logging {
		// 请求日志走统一 Observability（ginmw.Observability 壳 = 统一件经桥的
		// gin Option 翻译层，含内置健康端点跳过表与通配路径匹配）。
		chain = append(chain, ginmw.Observability(
			ginmw.WithSkipMetrics(), ginmw.WithSkipPaths(b.loggingSkip...)))
	}
	if b.corsCfg != nil {
		chain = append(chain, ginmw.CORS(b.corsCfg))
	}
	if b.secure {
		chain = append(chain, ginmw.Secure())
	}
	// Authn → Audit → Authz → RateLimit 四件统一件组成一段 Chain，经一座桥注入
	// gin 链（桥复用逻辑保证 Transporter 全链只创建一次）。限流在授权之后、超时
	// 之前：目标是对「业务操作」限流，且天然可见认证后的 subject（为将来按用户
	// 限流留位）。代价是它不保护认证/授权层自身——若需在认证前限流以保护认证层，
	// 业务可自行把统一 RateLimit 挂到链首。
	if face := b.ginFace(); len(face) > 0 {
		chain = append(chain, middleware.GinHandler(middleware.Chain(face[0], face[1:]...)))
	}
	// 熔断已随面段进统一件桥（ginFace 内，限流之后——方案 S 收官换血），
	// 不再单独挂留守 Handler，避免两层共享同一熔断器实例、失败双重计数。
	if b.timeoutCfg != nil {
		// 超时在最内层（业务 handler 之前）：只计业务处理耗时，不把上层中间件
		// 的开销算进超时预算。
		chain = append(chain, ginmw.Timeout(*b.timeoutCfg))
	}
	return chain
}

// ginFace 组装 gin 面的统一件段（Authn→Audit→Authz→RateLimit，外→内）。注入了
// 对应依赖的件才进链（零开销省略）；四件全空返回 nil。
func (b *Bundle) ginFace() []middleware.Middleware {
	var face []middleware.Middleware
	if b.authenticator != nil {
		var opts []middleware.AuthnOption
		if b.auditor != nil {
			opts = append(opts, middleware.AuthnWithAuditor(b.auditor))
		}
		face = append(face, b.authnMiddleware(opts...))
	}
	if b.auditor != nil || b.recorder != nil {
		face = append(face, b.unifiedAudit(authz.DefaultHTTPObjectFromOperation, authz.DefaultHTTPActionFromOperation))
	}
	if b.authorizer != nil {
		var opts []middleware.AuthzOption
		if b.normalized {
			opts = append(opts,
				middleware.WithObjectResolver(authz.DefaultHTTPObjectFromOperation),
				middleware.WithActionResolver(authz.DefaultHTTPActionFromOperation),
			)
		}
		face = append(face, middleware.Authz(b.authorizer, opts...))
	}
	if b.rateLimiter != nil {
		face = append(face, middleware.RateLimit(b.rateLimiter.limiter, b.rateLimiter.wait))
	}
	if b.circuitBreaker != nil {
		// 熔断在授权之后、限流之内、超时之外（三个判据见 GRPCCircuitBreaker
		// 的注释）。方案 S 收官：面段熔断也是统一件——失败口径统一为语义码
		// 集合（gin 面 5xx 经桥哨兵到达），拒绝码由配置的 status_code 逆映射。
		face = append(face, b.unifiedBreaker(b.circuitBreaker, b.circuitBreakerStatus))
	}
	return face
}

func (b *Bundle) authnMiddleware(opts ...middleware.AuthnOption) middleware.Middleware {
	opts = append(append([]middleware.AuthnOption(nil), b.authnOptions...), opts...)
	base := middleware.Authn(b.authenticator, opts...)
	if b.authClaimsEnricher == nil {
		return base
	}
	return func(next middleware.Handler) middleware.Handler {
		return base(func(ctx context.Context, req any) (any, error) {
			if claims := authn.AuthClaimsFromContext(ctx); claims != nil {
				ctx = b.authClaimsEnricher(ctx, claims)
			}
			return next(ctx, req)
		})
	}
}

// unifiedBreaker 从留守构造产物组装统一熔断件：底层 sentinel 熔断器经 Breaker()
// 复用，配置的 status_code（HTTP 专属字段）经 HTTPToCode 逆映射成统一件
// openCode（503→Unavailable、500→Internal 等价保真），契约字段语义不变。
func (b *Bundle) unifiedBreaker(cb circuitbreaker.CircuitBreaker, statusCode int) middleware.Middleware {
	var opts []middleware.CircuitBreakerOption
	if statusCode > 0 {
		opts = append(opts, middleware.WithOpenCode(uint32(berrorshttperr.HTTPToCode(statusCode))))
	}
	return middleware.CircuitBreaker(cb, opts...)
}

// grpcLimiter 返回 gRPC 两面实际使用的限流层：[GRPCRateLimit] 优先，否则回落到
// [RateLimit]（那时与 gin 同桶）。两者都没给返回 nil = 不挂层。
func (b *Bundle) grpcLimiter() *rateLimiterEntry {
	if b.grpcRateLimiter != nil {
		return b.grpcRateLimiter
	}
	return b.rateLimiter
}

// grpcBudget 返回 gRPC unary 实际使用的超时预算：[GRPCTimeout] 优先（<=0 视为
// 未设置，回落），否则取 [Timeout] 的 default_timeout_ms。返回 0 = 不挂层。
// gin 侧非正值仍挂「立即 503」的层，那是 [Timeout] 记下的既有差异，本函数不管。
func (b *Bundle) grpcBudget() time.Duration {
	if b.grpcTimeout > 0 {
		return b.grpcTimeout
	}
	if b.timeoutCfg == nil || b.timeoutCfg.DefaultTimeoutMs <= 0 {
		return 0
	}
	return time.Duration(b.timeoutCfg.DefaultTimeoutMs) * time.Millisecond
}

// GRPCInterceptors 返回链序固化的 unary 拦截器链（slice 序即外→内）：
//
//	Error → Recovery → RequestID → Observability → Authn → Audit → Authz
//	→ RateLimit → CircuitBreaker → Timeout
//
// 面段件来源（方案 S 批次 4 物理移除后）：Recovery/RequestID/Observability 之外
// 的 Authn/Audit/Authz/RateLimit/Timeout 是统一件经 UnaryServerInterceptor 桥
// （一份实现双协议共用）；Error（业务 handler 的 *berrors.Error → status 收口）
// 与 CircuitBreaker（统一链无对应件）留守 grpcmw。
//
// Recovery 面段第一件（经桥后第二外层）：handler/内层拦截器 panic 被捕获并转为
// *berrors.Internal，由最外层 Error 收口为 gRPC status（与 gin 链首道 Recovery
// 对称——gin 面的 Recovery 是 HTTP 专属语义件留守，gRPC 面统一件语义等价）。
//
// RateLimit/CircuitBreaker/Timeout 与 gin 侧同序：都只在对应 Option 给了之后才挂
// （零开销省略），限流在授权之后、超时在最内层，熔断夹在两者之间。默认两面同源
// （同一个 limiter、同一个熔断器、同一份 default_timeout_ms），给了
// GRPCRateLimit/GRPCCircuitBreaker/GRPCTimeout 则 gRPC 用自己的那份。
// 两面的语义差别：gin 的 Timeout 会硬性提前返回 503（HTTP 专属语义件留守），
// gRPC 的统一 Timeout 只给 handler 一个会到期的 ctx；gin 的拒绝是 429 / 503，
// gRPC 的是 RESOURCE_EXHAUSTED / UNAVAILABLE；gin 的熔断按响应码 >=500 判失败，
// gRPC 的按 status code 集合判——单一来源是熔断契约 circuitbreaker.IsFailureCode
// （circuitbreaker/failure.go，节点熔断装饰与之同源）。
//
// 需自行组装 *grpc.Server 时用：
//
//	grpc.NewServer(grpc.ChainUnaryInterceptor(b.GRPCInterceptors()...))
//
// 与 Gin 一样：认证姿态未决定（既无 Authn 也未 Public）时先告警再出链。
func (b *Bundle) GRPCInterceptors() []grpc.UnaryServerInterceptor {
	b.warnIfUndeclaredPosture()
	// 统一段（方案 S）：双面链头预置统一链（opt-in，段缺省不挂）。
	matcher, err := b.unifiedMatcher()
	if err != nil {
		panic(err)
	}
	chain, err := prependUnifiedUnary(nil, matcher)
	if err != nil {
		panic(err)
	}
	chain = append(chain, grpcmw.ErrorInterceptor()) // 必须最外层
	// 面段统一件（Recovery→RequestID→Observability→Authn→Audit→Authz→RateLimit）
	// 组成一段 Chain，经一座桥注入（Transporter 复用：桥只在链头创建）。
	face := b.grpcFace()
	// 熔断已随面段进统一件桥（grpcFace 内，限流之后——方案 S 收官换血），
	// 不再单独挂留守拦截器，避免双层熔断互相喂养。
	chain = append(chain, middleware.UnaryServerInterceptor(middleware.Chain(face[0], face[1:]...)))
	if d := b.grpcBudget(); d > 0 {
		// 最内层。统一 Timeout 只约束 handler 可见的 ctx（不硬中断响应），
		// 与 gin 的 Timeout（HTTP 专属语义件）语义差别见包注释。
		chain = append(chain, middleware.UnaryServerInterceptor(middleware.Timeout(d)))
	}
	return chain
}

// grpcFace 组装 gRPC unary 面的统一件段（Recovery→RequestID→Observability→
// Authn→Audit→Authz→RateLimit，外→内）。Recovery/RequestID 无条件挂（既有默认
// 链序），其余按注入的依赖零开销省略。
func (b *Bundle) grpcFace() []middleware.Middleware {
	face := []middleware.Middleware{
		middleware.Recovery(),
		middleware.RequestID(b.requestID),
	}
	if b.logging {
		face = append(face, b.grpcObservability())
	}
	if b.authenticator != nil {
		var opts []middleware.AuthnOption
		if b.auditor != nil {
			opts = append(opts, middleware.AuthnWithAuditor(b.auditor))
		}
		face = append(face, b.authnMiddleware(opts...))
	}
	if b.auditor != nil || b.recorder != nil {
		face = append(face, b.unifiedAudit(authz.DefaultGRPCObject, authz.DefaultGRPCAction))
	}
	if b.authorizer != nil {
		var opts []middleware.AuthzOption
		if b.normalized {
			opts = append(opts,
				middleware.WithObjectResolver(authz.DefaultGRPCObject),
				middleware.WithActionResolver(authz.DefaultGRPCAction),
			)
		}
		face = append(face, middleware.Authz(b.authorizer, opts...))
	}
	if rl := b.grpcLimiter(); rl != nil {
		// 与 gin 同序：授权之后、超时之前。默认与 gin 共用同一份限流层，
		// 给了 GRPCRateLimit 才换成 gRPC 自己的桶。
		face = append(face, middleware.RateLimit(rl.limiter, rl.wait))
	}
	if br := b.grpcBreaker(); br != nil {
		// 与 gin 同序：限流之后、超时之前（统一 Timeout 在链外的单独桥）。
		// 统一件拒绝码缺省 Unavailable——与面段熔断拦截器的既有口径一致。
		face = append(face, middleware.CircuitBreaker(br))
	}
	return face
}

// grpcBreaker 返回 gRPC unary 实际使用的熔断器：[GRPCCircuitBreaker] 优先，
// 否则回落到 [CircuitBreaker]（那时与 gin 同一个实例、同一份滑窗）。两者都没给
// 返回 nil = 不挂层。与 [Bundle.grpcLimiter] 同款回落，两面不会出现在 HTTP 已
// 开窗、gRPC 还裸奔的半边漏风形状。
//
// stream 面不经本函数取熔断器——理由写在 [Bundle.GRPCStreamInterceptors] 与
// grpcmw.CircuitBreakerInterceptor 的注释里（一条流的失败没有一致答案）。
func (b *Bundle) grpcBreaker() circuitbreaker.CircuitBreaker {
	if b.grpcCircuitBreaker != nil {
		return b.grpcCircuitBreaker
	}
	if b.circuitBreaker != nil {
		return b.circuitBreaker
	}
	return nil
}

// GRPCStreamInterceptors 返回 stream 面的拦截器链（外→内），与
// [Bundle.GRPCInterceptors] 共用同一份依赖：
//
//	Recovery → [统一段(opt-in)] → Error → RateLimit（仅当 gRPC 面有限流器）
//
// Recovery 基线无条件挂链头（AR-5：panic 兜底是流面硬底线，与 unary 面对齐）。
// 其余各层，且这是刻意的口径，三条都得知道：
//   - **Error 在最外层不是可选的**：*berrors.Error 没实现 `GRPCStatus()`，
//     grpc-go 对流返回的 error 做 `status.Convert` 会把 Code/Reason 全丢成
//     `Unknown`。少了它，被限流的调用方看不出自己是「被限流」而不是「服务坏了」。
//   - **限流按「每条流建立一次」计费**，流内后续消息不再消耗令牌。它挡的是
//     建流洪水，挡不了一条流里狂发（见 grpcmw.RateLimitStreamInterceptor）。
//     用的是 [Bundle.grpcLimiter]，与 unary 面同一个桶，所以 gRPC 的配额不会被
//     两条链各扣一份。
//   - **超时不在这里**：stream handler 的生命周期就是整条流，把 unary 式的
//     默认超时套上去会把它静默变成「流的最大存活时长」，长订阅/watch 到点被砍
//     且没有可区分的错误。要这个语义请显式挂
//     grpcmw.TimeoutStreamInterceptor（自己组 grpc.ChainStreamInterceptor）。
//   - 认证/授权/审计**不在 stream 链上**——本包的 Authn/Authz/Audit 只有 unary
//     形态（stream 版拦截器至今不存在）。这是 §6.2 记录下来的既有边界，不是
//     这次引入的：此前 stream 面整条链都是空的，同样没有认证。
//   - **熔断也不在 stream 链上**，且这一条是新决定而非既有边界：契约
//     server.grpc.middleware.circuit_breaker 只作用于 unary。一条流的失败没有
//     一致答案（见 grpcmw.CircuitBreakerInterceptor），而限流按「建流一次」计费
//     至少还有个明确形状。
//
// 返回链恒非空：Recovery 基线（AR-5）无条件在链头——panic 兜底是流面的硬
// 底线，与 unary 面（grpcFace 链头 Recovery）对齐。统一段 opt-in 且规则命中
// 时其内层 recovery 先行恢复，外层基线自然空转，无重复行为。
// [Bundle.GRPCChain] 因此总是附带 ChainStreamInterceptor。
func (b *Bundle) GRPCStreamInterceptors() []grpc.StreamServerInterceptor {
	// 统一段（方案 S）：流面链头也预置统一链（opt-in）——流上的 recovery/
	// request_id 等经 wrapped stream ctx 生效；rate_limit 按「建流一次」计费。
	matcher, err := b.unifiedMatcher()
	if err != nil {
		panic(err)
	}
	chain, err := prependUnifiedStream(nil, matcher)
	if err != nil {
		panic(err)
	}

	rl := b.grpcLimiter()
	if rl != nil {
		chain = append(chain,
			grpcmw.ErrorStreamInterceptor(), // 必须最外层：收口内层产生的 *berrors.Error
			// 限流统一件经 Stream 桥：next 在建流时只调一次，「建流一次」计费
			// 自然成立（批次 4 前是 grpcmw.RateLimitStreamInterceptor 协议耦合实现）。
			middleware.StreamServerInterceptor(middleware.RateLimit(rl.limiter, rl.wait)),
		)
	}

	// AR-5：Recovery 基线插到最外层。统一段/限流/未来新增层都在它内侧，
	// handler 与内层中间件的 panic 一律被兜住转成 Internal status（经 Stream
	// 桥的 grpcerr 收口保全 Code/Reason），不再让进程随 stream handler 崩溃。
	return append([]grpc.StreamServerInterceptor{
		middleware.StreamServerInterceptor(middleware.Recovery()),
	}, chain...)
}

// GRPCChain 返回可直接传给 server.NewGRPCServerWithRegister 的 []grpc.ServerOption
// （内含 ChainUnaryInterceptor 装配的整条 unary 链）。
//
// gRPC 面有限流器（RateLimit 或 GRPCRateLimit）时额外附带一条
// ChainStreamInterceptor（内容见 [Bundle.GRPCStreamInterceptors]）；没有时选项
// 数量与以前完全一致，现有部署不受影响。
func (b *Bundle) GRPCChain() []grpc.ServerOption {
	opts := []grpc.ServerOption{grpc.ChainUnaryInterceptor(b.GRPCInterceptors()...)}
	if stream := b.GRPCStreamInterceptors(); len(stream) > 0 {
		opts = append(opts, grpc.ChainStreamInterceptor(stream...))
	}
	return opts
}

// unifiedAudit 组装统一审计件（双面共用同一构造，对象/动作 resolver 按面传入）。
// auditor 未注入时显式接 NopAuditor（Bundle 语义是完全显式注入，不依赖任何全局
// 审计句柄，避免测试间全局污染）。
func (b *Bundle) unifiedAudit(obj authz.ObjectResolver, act authz.ActionResolver) middleware.Middleware {
	var opts []middleware.AuditOption
	if b.normalized {
		opts = append(opts,
			middleware.AuditWithObjectResolver(obj),
			middleware.AuditWithActionResolver(act),
		)
	}
	if b.auditor != nil {
		opts = append(opts, middleware.AuditWithAuditor(b.auditor))
	} else {
		opts = append(opts, middleware.AuditWithAuditor(audit.NopAuditor()))
	}
	if b.recorder != nil {
		opts = append(opts, middleware.AuditWithMetrics(b.recorder))
	}
	return middleware.Audit(opts...)
}

// grpcObservability 组装 gRPC 面统一 Observability：默认跳过 /metrics（与
// grpcmw 壳的 defaultOptions 一致——壳是统一件的 Option 翻译层，bundle 直挂
// 统一件补上等价 skip；trace 注入默认模式两处同为 InjectTraceIDOnly）。
func (b *Bundle) grpcObservability() middleware.Middleware {
	return middleware.Observability(middleware.ObservabilityWithSkip(func(tr middleware.Transporter) bool {
		return tr.Operation() == "/metrics"
	}))
}
