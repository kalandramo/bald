// Package contract 提供 asynq 任务队列的契约装配：bootstrapv1.Server 的
// asynq 段 → asynq.Option 映射 + 构造 func（供 server.asynq 段 Provider 的
// Build 复用）。
//
// 单独成包的原因：transport/asynq 保持零契约依赖（纯 SDK 封装），只有本包
// import bconf——业务按需 import，依赖图全程可见。与 cache/redis/contract、
// broker/kafka/contract 同一模式。
//
// 与 bootstrap 的关系：本包不 import bootstrap。Provider 返回自有函数类型，
// 由应用的 server 段 Provider 在 Build 内调用并交回 []transport.Server
// （接入范本见同包 AppProvider）。
//
// 契约字段 vs 实现 Option 面：契约收「装配必需 + 高频」子集（Redis 连接、
// 并发、队列、codec、优雅关闭等），其余 Option 经 [WithServerOptions]
// 由业务补齐——契约表达声明式常用项，Option 表达完整能力。
package contract

import (
	"context"
	"fmt"
	"strings"
	"time"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/encoding"

	"github.com/kalandramo/bald/transport"
	"github.com/kalandramo/bald/transport/asynq"
)

// Type 是契约 server 段中 asynq 后端的段名。
const Type = "asynq"

// Option 配置本 Provider 的行为（非 asynq 服务器的 Option——那是 asynq.Option）。
//
// 为什么需要它：asynq 的**任务处理器注册**（RegisterSubscriber）是应用逻辑，
// 不属于契约段的声明式配置。契约装配只负责构造 server，业务经 [WithHandlers]
// 在构造后、启动前挂上处理器。
type Option func(*providerConfig)

type providerConfig struct {
	handlers      []func(context.Context, *asynq.Server) error
	extraOpts     []asynq.Option
	codecRegist   func()
	addrResolver  func() string
	codecResolver func() string
	// codecs 是本 App 的编解码器注册表（ADR-0004 一期）：nil = 包级默认表。
	codecs *encoding.Registry
}

// WithHandlers 注册「server 构造后」的处理器挂载回调。
//
// **时序**：回调在 asynq.NewServer 之后、返回 server 之前执行——早于 appkit 的
// Start，满足 asynq「handler 须在 Start 前注册」的硬约束（启动后再注册会被判为
// 无处理器，任务入队后无消费者）。回调返回 error 则装配失败并短路。
//
// ctx 为 provider 收到的启动上下文（Run 期），可透传给 handler 内的日志/初始化。
func WithHandlers(fn func(context.Context, *asynq.Server) error) Option {
	return func(c *providerConfig) { c.handlers = append(c.handlers, fn) }
}

// WithAddressResolver 设置「段 redis_address 为空时」的地址解析回调。
//
// 用途：契约段未显式配 redis_address 时，业务可回退到其它配置源（如
// env / cache.redis）——保持既有部署「配了 cache.redis 即启用 asynq」的兼容。
// 段字段非空时本回调**不**被调用（显式配置优先）。
func WithAddressResolver(fn func() string) Option {
	return func(c *providerConfig) { c.addrResolver = fn }
}

// WithCodecResolver 设置「段 codec 为空时」的编解码器名解析回调。
//
// 对称于 [WithAddressResolver]：契约段未配 codec 时业务可回退（如 env
// BALD_ADMIN_ASYNQ_CODEC）。段字段非空时本回调**不**被调用。
func WithCodecResolver(fn func() string) Option {
	return func(c *providerConfig) { c.codecResolver = fn }
}

// WithCodecs 指定按哪张注册表解析 codec（ADR-0004 一期）。
// nil 等价于不配置（回退包级默认表）。
func WithCodecs(r *encoding.Registry) Option {
	return func(c *providerConfig) { c.codecs = r }
}

// WithServerOptions 追加 asynq.Option——补齐契约段表达不了的能力（约 46 个
// Option 中的其余部分）。追加项在契约字段**之后**应用，故可覆盖契约值。
func WithServerOptions(opts ...asynq.Option) Option {
	return func(c *providerConfig) { c.extraOpts = append(c.extraOpts, opts...) }
}

// WithCodecRegistration 注册 codec 的初始化回调，在构造 server **之前**执行。
//
// 必要原因（实测约束）：codec 名称须在构造前解析为实例。回调必须填充本 Provider
// 实际使用的注册表：Provider(WithCodecs(r)) 应注册到 r；AppProvider 默认使用
// encoding.DefaultRegistry()，App 若配置了 api.WithCodecs(r)，回调也应注册到同一个 r。
// 回调不接收注册表参数，业务可用闭包引用该表。
//
// 不要假设包级 encoding.MustRegister 注册的 codec 对自定义作用域表可见：
// encoding.Resolve 对非 nil 作用域表只查该表。
func WithCodecRegistration(fn func()) Option {
	return func(c *providerConfig) { c.codecRegist = fn }
}

// Provider 返回契约驱动的 asynq 工厂函数。
//
// 返回**未命名函数类型**——调用方在 server.asynq 段 Provider 的 Build 中
// 直接调用，无需显式类型转换，本包也不必 import bootstrap。
//
// 仅当契约 server.asynq 段存在时构造（段缺失返回 nil server，引擎跳过）。
// 段字段按「未设置即用实现默认」语义映射（区别于契约零值——见 proto 中 optional
// 三态与 0 哨兵的说明）。
func Provider(opts ...Option) func(context.Context, *bootstrapv1.Server) (transport.Server, func(), error) {
	c := &providerConfig{}
	for _, o := range opts {
		o(c)
	}
	return func(ctx context.Context, cfg *bootstrapv1.Server) (transport.Server, func(), error) {
		sec := cfg.GetAsynq()
		if sec == nil {
			return nil, nil, nil // 未配置 asynq 段，跳过
		}
		if err := validateQueues(sec.GetQueues()); err != nil {
			return nil, nil, err
		}

		if c.codecRegist != nil {
			c.codecRegist()
		}

		allOpts := buildOpts(sec)
		// 段未配地址时回退到业务解析器（保持既有部署兼容：配 cache.redis 即启用）。
		if sec.GetRedisAddress() == "" && c.addrResolver != nil {
			if addr := c.addrResolver(); addr != "" {
				allOpts = append(allOpts, asynq.WithRedisAddress(addr))
			}
		}
		// codec 决策收成一处（ADR-0004 一期）：段名 > 业务解析器（保 env
		// BALD_ADMIN_ASYNQ_CODEC 兼容）> 实现默认 json；名→实例的解析优先 App
		// 作用域表、回退包级默认表（encoding.Resolve 单点语义）。
		//
		// 放在 extraOpts 之前：契约值与作用域表先应用，业务 WithServerOptions
		// 追加的 codec 仍能覆盖（与既有「后者覆盖前者」约定同向）。
		codecName := sec.GetCodec()
		if codecName == "" && c.codecResolver != nil {
			codecName = c.codecResolver()
		}
		// Only a name supplied by the contract or resolver is a configuration
		// claim that must resolve. The implicit json fallback may remain nil so
		// business WithServerOptions can select raw bytes or another codec.
		requireCodec := codecName != ""
		if codecName == "" {
			codecName = "json"
		}
		codec := encoding.Resolve(codecName, c.codecs)
		if codec == nil && requireCodec {
			return nil, nil, fmt.Errorf("asynq: server.asynq.codec %q is not registered", codecName)
		}
		allOpts = append(allOpts, asynq.WithCodecInstance(codec))
		allOpts = append(allOpts, c.extraOpts...)

		srv := asynq.NewServer(allOpts...)

		for _, fn := range c.handlers {
			if err := fn(ctx, srv); err != nil {
				return nil, nil, fmt.Errorf("asynq: register handlers: %w", err)
			}
		}
		return srv, nil, nil
	}
}

// buildOpts 把契约 asynq 段映射为 asynq.Option 序列。
//
// 「未设置」语义：optional bool 为 nil 时**不**调对应 Option（用实现默认）；
// 数值 0 视为未设置（0 非合法配置值，作哨兵）。这避免了「空段覆盖实现默认」
// 的反向陷阱（如 scheduler 默认启用，若恒传 WithSchedulerEnabled(false) 会关掉它）。
func buildOpts(sec *bootstrapv1.Server_Asynq) []asynq.Option {
	var opts []asynq.Option

	if addr := sec.GetRedisAddress(); addr != "" {
		opts = append(opts, asynq.WithRedisAddress(addr))
	}
	if pwd := sec.GetRedisPassword(); pwd != "" {
		opts = append(opts, asynq.WithRedisPassword(pwd))
	}
	if db := sec.GetRedisDb(); db != 0 {
		opts = append(opts, asynq.WithRedisDB(db))
	}
	if n := sec.GetConcurrency(); n > 0 {
		opts = append(opts, asynq.WithConcurrency(n))
	}
	if qs := sec.GetQueues(); len(qs) > 0 {
		opts = append(opts, asynq.WithQueues(queueWeights(qs)))
	}
	// codec 不在这里：它需要「段名 > 解析器 > 默认」的优先序与作用域表解析，
	// 统一在 Provider 的构造里决策一次（见那里注释），避免两处各判一半。
	if v := sec.StrictPriority; v != nil {
		opts = append(opts, asynq.WithStrictPriority(*v))
	}
	if ms := sec.GetShutdownTimeoutMs(); ms > 0 {
		opts = append(opts, asynq.WithShutdownTimeout(time.Duration(ms)*time.Millisecond))
	}
	if v := sec.GracefullyShutdown; v != nil {
		opts = append(opts, asynq.WithGracefullyShutdown(*v))
	}
	if v := sec.SchedulerEnabled; v != nil {
		opts = append(opts, asynq.WithSchedulerEnabled(*v))
	}
	return opts
}

// validateQueues rejects declarations that cannot be represented faithfully by
// the ordered-list to weight-map conversion or that Asynq silently ignores.
func validateQueues(queues []string) error {
	seen := make(map[string]int, len(queues))
	for i, name := range queues {
		path := fmt.Sprintf("server.asynq.queues[%d]", i)
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("asynq: %s must contain a non-whitespace queue name", path)
		}
		if previous, ok := seen[name]; ok {
			return fmt.Errorf("asynq: %s duplicates server.asynq.queues[%d] (%q)", path, previous, name)
		}
		seen[name] = i
	}
	return nil
}

// queueWeights 把契约的「优先级从高到低队列名列表」映射为 asynq 的权重表。
//
// 契约是 ordered list（第 0 项优先级最高），实现收 map[string]int 权重。映射为
// 递减权重（首项 = len，末项 = 1）——保证相对优先级与契约声明一致。等权（全 1）
// 会让 asynq 退化为轮询，丢失契约表达的优先级信息。
func queueWeights(queues []string) map[string]int32 {
	w := make(map[string]int32, len(queues))
	for i, name := range queues {
		w[name] = int32(len(queues) - i)
	}
	return w
}

// 类型守卫：Provider 保持构造 func 形状（供 server.asynq 段 Provider 的 Build
// 调用；不在本包 import bootstrap——避免 transport/asynq → bootstrap 的依赖）。
var _ func(context.Context, *bootstrapv1.Server) (transport.Server, func(), error) = Provider()
