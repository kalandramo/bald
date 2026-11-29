package broker

import (
	"context"
	"time"
)

// SubscribeOptions subscribe options
type SubscribeOptions struct {
	// Context is subscribed option context（只承载订阅运行期的取消/超时语义；配置走 Family）
	Context context.Context

	// Family 承载家族专属订阅选项：键为家族包定义的键类型（2026-11 收口
	// SubscribeContextWithValue 的 context.WithValue 配置字典通道）。
	// 构造/Init 期写入（Option 应用单线程），运行期只读——并发写未同步，勿在
	// 服务运行期改选项。
	Family map[any]any

	// AutoAck indicates whether to automatically acknowledge messages
	AutoAck bool

	// Queue is the name of the queue to subscribe to
	Queue string

	// Concurrency is the number of concurrent handlers
	Concurrency int

	// MaxRetries is the maximum number of retries for message processing
	MaxRetries int

	// RetryDelay is the delay between retries
	RetryDelay time.Duration

	// Middlewares are subscriber middlewares
	Middlewares []SubscriberMiddleware
}

// SubscribeOption defines a function which sets some subscribe option.
type SubscribeOption func(*SubscribeOptions)

// Apply applies all options to the SubscribeOptions.
func (o *SubscribeOptions) Apply(opts ...SubscribeOption) {
	if o == nil {
		return
	}
	for _, opt := range opts {
		opt(o)
	}
}

// NewSubscribeOptions creates default SubscribeOptions.
func NewSubscribeOptions(opts ...SubscribeOption) SubscribeOptions {
	opt := SubscribeOptions{
		Context:     context.Background(),
		AutoAck:     true,
		Queue:       "",
		Concurrency: 1,
		MaxRetries:  0,
	}

	opt.Apply(opts...)

	return opt
}

// SubscribeFamilyValue 取出（或确认存在）挂在 SubscribeOptions.Family 上的家族设置
// （值接收：map 共享，读侧拿 SubscribeOptions 拷贝同样可见写入）。
func (o SubscribeOptions) SubscribeFamilyValue(key any) (any, bool) {
	if o.Family == nil {
		return nil, false
	}
	v, ok := o.Family[key]
	return v, ok
}

func (o *SubscribeOptions) setSubscribeFamily(key, value any) {
	if o == nil {
		return
	}
	if o.Family == nil {
		o.Family = make(map[any]any, 8)
	}
	o.Family[key] = value
}

// SubscribeFamilyValue 是 SubscribeOption 版的家族设置写入（与 OptionFamilyValue
// 同一族：配置走 Family，Context 只留运行期取消/超时语义）。
func SubscribeFamilyValue(k, v any) SubscribeOption {
	return func(o *SubscribeOptions) { o.setSubscribeFamily(k, v) }
}

// SubscribeFamilySetting 按类型取出家族订阅设置；断言失败按缺省处理。
func SubscribeFamilySetting[T any](o SubscribeOptions, key any) (T, bool) {
	var zero T
	raw, ok := o.SubscribeFamilyValue(key)
	if !ok {
		return zero, false
	}
	t, ok := raw.(T)
	if !ok {
		return zero, false
	}
	return t, true
}

// DisableAutoAck sets AutoAck to false
func DisableAutoAck() SubscribeOption {
	return func(o *SubscribeOptions) {
		if o == nil {
			return
		}
		o.AutoAck = false
	}
}

// WithSubscribeAutoAck sets AutoAck to the given value
func WithSubscribeAutoAck(b bool) SubscribeOption {
	return func(o *SubscribeOptions) {
		if o == nil {
			return
		}
		o.AutoAck = b
	}
}

// WithSubscribeQueueName sets the queue name for the subscription
func WithSubscribeQueueName(name string) SubscribeOption {
	return func(o *SubscribeOptions) {
		if o == nil {
			return
		}
		o.Queue = name
	}
}

// WithSubscribeGroupID sets the group ID for the subscription (alias for WithQueueName) for kafka compatibility
func WithSubscribeGroupID(id string) SubscribeOption {
	return WithSubscribeQueueName(id)
}

// WithSubscribeContext sets the context for the subscription
func WithSubscribeContext(ctx context.Context) SubscribeOption {
	return func(o *SubscribeOptions) {
		if o == nil {
			return
		}
		o.Context = ctx
	}
}

// WithSubscribeConcurrency sets the number of concurrent handlers
func WithSubscribeConcurrency(n int) SubscribeOption {
	return func(o *SubscribeOptions) {
		o.Concurrency = n
	}
}

// WithSubscribeRetry sets the maximum number of retries and delay between retries
func WithSubscribeRetry(maxRetries int, delay time.Duration) SubscribeOption {
	return func(o *SubscribeOptions) {
		o.MaxRetries = maxRetries
		o.RetryDelay = delay
	}
}

// WithSubscribeMiddlewares sets subscriber middlewares
func WithSubscribeMiddlewares(mws ...SubscriberMiddleware) SubscribeOption {
	return func(o *SubscribeOptions) {
		o.Middlewares = append(o.Middlewares, mws...)
	}
}
