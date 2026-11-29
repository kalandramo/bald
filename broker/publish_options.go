package broker

import (
	"context"
	"time"
)

// PublishOptions publish options
type PublishOptions struct {
	// Context is published option context（只承载发布运行期的取消/超时语义；配置走 Family）
	Context context.Context

	// Family 承载家族专属发布选项：键为家族包定义的键类型（2026-11 收口
	// PublishContextWithValue 的 context.WithValue 配置字典通道）。
	// 构造/Init 期写入（PublishOptions 每次调用独立构造、Option 应用单线程），
	// 运行期只读——并发写未同步，勿在服务运行期改选项。
	Family map[any]any

	// Timeout is the publishing timeout
	Timeout time.Duration

	// Retries is the number of retries for publishing
	Retries int

	// Async indicates whether to publish asynchronously
	Async bool

	// Callback is the callback function for asynchronous publishing
	Callback func(err error)

	// RequiredAcks indicates the number of required acknowledgments
	RequiredAcks int

	// BodyCodec is the codec used for the message body (e.g., "json", "proto")
	BodyCodec string
}

// PublishOption defines a function which sets some publish option.
type PublishOption func(*PublishOptions)

// Apply applies all options to the PublishOptions.
func (o *PublishOptions) Apply(opts ...PublishOption) {
	if o == nil {
		return
	}
	for _, opt := range opts {
		opt(o)
	}
}

// NewPublishOptions creates default PublishOptions.
func NewPublishOptions(opts ...PublishOption) PublishOptions {
	opt := PublishOptions{
		Context: context.Background(),
	}

	opt.Apply(opts...)

	return opt
}

// PublishFamilyValue 取出（或确认存在）挂在 PublishOptions.Family 上的家族设置
// （值接收：map 共享，读侧拿 PublishOptions 拷贝同样可见写入）。
func (o PublishOptions) PublishFamilyValue(key any) (any, bool) {
	if o.Family == nil {
		return nil, false
	}
	v, ok := o.Family[key]
	return v, ok
}

func (o *PublishOptions) setPublishFamily(key, value any) {
	if o == nil {
		return
	}
	if o.Family == nil {
		o.Family = make(map[any]any, 8)
	}
	o.Family[key] = value
}

// PublishFamilyValue 是 PublishOption 版的家族设置写入（与 OptionFamilyValue
// 同一族：配置走 Family，Context 只留运行期取消/超时语义）。
func PublishFamilyValue(k, v any) PublishOption {
	return func(o *PublishOptions) { o.setPublishFamily(k, v) }
}

// PublishFamilySetting 按类型取出家族发布设置；断言失败按缺省处理。
func PublishFamilySetting[T any](o PublishOptions, key any) (T, bool) {
	var zero T
	raw, ok := o.PublishFamilyValue(key)
	if !ok {
		return zero, false
	}
	t, ok := raw.(T)
	if !ok {
		return zero, false
	}
	return t, true
}

// WithPublishContext sets the context for publishing
func WithPublishContext(ctx context.Context) PublishOption {
	return func(o *PublishOptions) {
		if o == nil {
			return
		}
		o.Context = ctx
	}
}

// WithPublishTimeout sets the publishing timeout
func WithPublishTimeout(d time.Duration) PublishOption {
	return func(o *PublishOptions) {
		o.Timeout = d
	}
}

// WithPublishAsync sets the publishing to be asynchronous with a callback
func WithPublishAsync(callback func(error)) PublishOption {
	return func(o *PublishOptions) {
		o.Async = true
		o.Callback = callback
	}
}

// WithPublishRetries sets the number of retries for publishing
func WithPublishRetries(n int) PublishOption {
	return func(o *PublishOptions) {
		o.Retries = n
	}
}

// WithPublishRequiredAcks sets the number of required acknowledgments for publishing
func WithPublishRequiredAcks(acks int) PublishOption {
	return func(o *PublishOptions) {
		o.RequiredAcks = acks
	}
}

// WithPublishBodyCodec sets the body codec for publishing
func WithPublishBodyCodec(codec string) PublishOption {
	return func(o *PublishOptions) {
		o.BodyCodec = codec
	}
}
