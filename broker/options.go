package broker

import (
	"context"
	"crypto/tls"

	"github.com/kalandramo/bald/encoding"
)

// defaultCodecName 是 broker 的默认编解码器名。
//
// 查表刻意是**惰性**的（在 [NewOptions] 调用时，而非包初始化时）：encoding
// 注册表要求显式注册（[encoding.MustRegister]），包初始化期必然为空，
// 包级 var 求值只会得到一个恒 nil 的假默认值。未注册时 [encoding.GetCodec]
// 返回 nil，[Marshal]/[Unmarshal] 随即 fail-fast 并给出注册指引。
const defaultCodecName = "json"

///////////////////////////////////////////////////////////////////////////////

// Options broker options
type Options struct {
	// Addrs is a Broker addresses
	Addrs []string

	// Codec is a Broker codec
	Codec encoding.Codec

	// ErrorHandler is a Broker error handler
	ErrorHandler Handler

	// Secure enable secure connection
	Secure bool
	// TLSConfig is tls config for secure connection
	TLSConfig *tls.Config

	// Context is broker option context（只承载取消/超时等运行期语义；配置走 Family）
	Context context.Context

	// Family 承载家族专属选项的类型化载体：键为家族包定义的键类型，值为该键的
	// 设置值。家族选项经 Options.Family 而非 Options.Context 传递（2026-11 收口
	// context.WithValue 配置字典通道——类型不安全且与取消语义混载）。
	// 构造/Init 期写入（Option 应用单线程），运行期只读——并发写未同步，勿在
	// 服务运行期改选项。
	Family map[any]any

	// SubscriberMiddlewares applies to subscribe handlers
	SubscriberMiddlewares []SubscriberMiddleware

	// PublishMiddlewares applies to publish handlers
	PublishMiddlewares []PublishMiddleware
}

// Option defines a function which sets some option.
type Option func(*Options)

// Apply applies all options to the Options.
func (o *Options) Apply(opts ...Option) {
	if o == nil {
		return
	}
	for _, opt := range opts {
		opt(o)
	}
}

// NewOptions creates default Options.
//
// Codec 在此处（而非包初始化期）惰性查表，使「main 里先 MustRegister 再构造」
// 的用法能拿到真实 codec；未注册时为 nil，由 [Marshal]/[Unmarshal] fail-fast。
func NewOptions() Options {
	opt := Options{
		Addrs: []string{},
		Codec: encoding.GetCodec(defaultCodecName),

		ErrorHandler: nil,

		Secure:    false,
		TLSConfig: nil,

		Context: context.Background(),
	}

	return opt
}

// NewOptionsAndApply creates Options and applies given Option functions.
func NewOptionsAndApply(opts ...Option) Options {
	opt := NewOptions()
	opt.Apply(opts...)
	return opt
}

// WithOptionContext sets the broker option context
func WithOptionContext(ctx context.Context) Option {
	return func(o *Options) {
		if o == nil {
			return
		}
		o.Context = ctx
	}
}

// FamilyValue 取出（或确认存在）挂在 Options.Family 上的家族设置（值接收：map
// 共享，读侧拿 Options 拷贝同样可见写入）。
func (o Options) FamilyValue(key any) (any, bool) {
	if o.Family == nil {
		return nil, false
	}
	v, ok := o.Family[key]
	return v, ok
}

func (o *Options) setFamily(key, value any) {
	if o == nil {
		return
	}
	if o.Family == nil {
		o.Family = make(map[any]any, 8)
	}
	o.Family[key] = value
}

// OptionFamilyValue 返回把家族设置写进 Options.Family 的 Option——家族专属选项的
// 类型化承载点（2026-11 收口 OptionFamilyValue 旧通道：context.WithValue
// 把配置字典混进取消语义，键 any 类型不可发现）。
func OptionFamilyValue(k, v any) Option {
	return func(o *Options) { o.setFamily(k, v) }
}

// FamilySetting 按类型取出家族设置；断言失败按缺省处理（与旧 Context.Value 同语义）。
func FamilySetting[T any](o Options, key any) (T, bool) {
	var zero T
	raw, ok := o.FamilyValue(key)
	if !ok {
		return zero, false
	}
	t, ok := raw.(T)
	if !ok {
		return zero, false
	}
	return t, true
}

// WithAddress set broker address
func WithAddress(addressList ...string) Option {
	addrsCopy := append([]string(nil), addressList...)
	return func(o *Options) {
		if o == nil {
			return
		}
		o.Addrs = addrsCopy
	}
}

// WithCodec set codec, support: json, proto.
//
// 名称查表失败（未注册）时 Codec 保持 nil，随后 [Marshal]/[Unmarshal] 会
// fail-fast 并给出注册指引——不再静默回落到 gob。
//
// **空名 = 不表态**（保留当前 Codec），与 transport 三族的同名 Option 一致：
// 此前空名会被无条件查表、把 Codec 清成 nil——同一语义在 broker 族是「清空」、
// 在 sse/websocket/asynq 是「忽略」，而「清空编解码器」不是有意义的操作（没有
// codec 就无法编解码），只会把配置层的空值变成运行期故障。
func WithCodec(name string) Option {
	return func(o *Options) {
		if o == nil {
			return
		}
		if name == "" {
			return
		}
		o.Codec = encoding.GetCodec(name)
	}
}

// CodecFromRegistry 按名称从给定注册表解析 codec：r 为 nil 时回退包级默认表。
//
// 实现就是 [encoding.Resolve]（单点语义收在最底层）：本函数只是 broker 包里的
// 稳定别名，避免调用方为了解析一个 codec 去 import encoding 的其它细节。
// r 与包级表都未注册该名时返回 nil——与 [WithCodec] 同语义（随后 fail-fast）。
func CodecFromRegistry(r *encoding.Registry, name string) encoding.Codec {
	return encoding.Resolve(name, r)
}

// WithCodecResolved 按 broker 的默认编解码器名，从给定注册表解析并设置 codec
// （r 为 nil 回退包级默认表，等价于缺省行为）。
//
// 给「契约段没有 codec 字段的族」用（broker.kafka / broker.rabbitmq 都是如此：
// codec 是代码级决定，不由配置驱动）。它让 App 作用域的 WithCodecs 对这些族
// 真实生效，而不是只在 Runtime.Codecs() 读取口上生效。
func WithCodecResolved(r *encoding.Registry) Option {
	return func(o *Options) {
		if o == nil {
			return
		}
		o.Codec = CodecFromRegistry(r, defaultCodecName)
	}
}

// WithErrorHandler sets error handler
func WithErrorHandler(handler Handler) Option {
	return func(o *Options) {
		if o == nil {
			return
		}
		o.ErrorHandler = handler
	}
}

// WithEnableSecure sets enable secure connection
func WithEnableSecure(enable bool) Option {
	return func(o *Options) {
		if o == nil {
			return
		}
		o.Secure = enable
	}
}

// WithTLSConfig sets tls config for secure connection
func WithTLSConfig(config *tls.Config) Option {
	return func(o *Options) {
		if o == nil {
			return
		}

		o.TLSConfig = config
		if o.TLSConfig != nil {
			o.Secure = true
		}
	}
}

// WithSubscriberMiddlewares sets subscriber middlewares
func WithSubscriberMiddlewares(mws ...SubscriberMiddleware) Option {
	m := append([]SubscriberMiddleware(nil), mws...)
	return func(o *Options) {
		if o == nil {
			return
		}
		o.SubscriberMiddlewares = m
	}
}

// WithPublishMiddlewares sets publish middlewares
func WithPublishMiddlewares(mws ...PublishMiddleware) Option {
	m := append([]PublishMiddleware(nil), mws...)
	return func(o *Options) {
		if o == nil {
			return
		}
		o.PublishMiddlewares = m
	}
}
