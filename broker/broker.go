package broker

import (
	"context"
	"fmt"
)

// Broker defines the message broker interface
type Broker interface {
	// Name returns the broker name。元信息已拆到 Meta 小接口——只需要
	// Name/Options/Address 的消费方（诊断、doctor、装配计划）经 type assertion
	// 取 Meta，不必依赖完整 Broker；胖接口收敛时这三个 getter 随旧接口一并退役。
	Name() string

	// Options returns the broker options（元信息面走 Meta，见 Name）
	Options() Options

	// Address returns the broker address（元信息面走 Meta，见 Name）
	Address() string

	// Init initializes the broker with options
	Init(...Option) error

	// Connect connects to the broker。无 ctx 的阻塞拨号不可取消——可取消场景用
	// CtxConnector（broker.WithCtx 适配，或迁移完成后实现自身的 ctx 版生命周期）。
	Connect() error

	// Disconnect disconnects from the broker（可取消场景见 Connect——CtxConnector）
	Disconnect() error

	// Publish publishes a message to a topic
	Publish(ctx context.Context, topic string, msg *Message, opts ...PublishOption) error

	// Subscribe subscribes to a topic with a handler and binder
	Subscribe(topic string, handler Handler, binder Binder, opts ...SubscribeOption) (Subscriber, error)
}

// Meta 是 broker 的元信息面：Name/Options/Address 三个 getter 独立成小接口，
// 让只需要元信息的消费方（诊断、doctor、装配计划）不必依赖完整 Broker。
// kafka/rabbitmq 现有实现天然满足，加法引入、不破坏旧契约。
type Meta interface {
	// Name returns the broker name
	Name() string

	// Options returns the broker options
	Options() Options

	// Address returns the broker address
	Address() string
}

// CtxConnector 是生命周期带 ctx 的 broker 面：Connect/Disconnect 的等待侧可取消。
// kafka-go/amqp091 的拨号 API 均不接 ctx，底层连接自灭靠各自拨号超时；实现自身
// 的原生 ctx 生命周期在旧 Broker 接口退役后接入。
type CtxConnector interface {
	// Connect connects to the broker with a cancellable context
	Connect(ctx context.Context) error

	// Disconnect disconnects from the broker with a context
	Disconnect(ctx context.Context) error
}

// WithCtx 把任意已装配 broker 适配成 CtxConnector：取消在等待侧 select 兑现，
// 底层拨号/断开随各自超时自灭（与 CreateTopic 同一模式）。
func WithCtx(b Broker) CtxConnector { return ctxBroker{Broker: b} }

type ctxBroker struct{ Broker }

func (c ctxBroker) Connect(ctx context.Context) error    { return waitCtx(ctx, c.Broker.Connect) }
func (c ctxBroker) Disconnect(ctx context.Context) error { return waitCtx(ctx, c.Broker.Disconnect) }

// waitCtx 阻塞等待 fn 完成，ctx 先到即取消等待（fn 自行收尾，后台随自身超时自灭）。
// fn 必须自带超时/返回上界——无超时的实现被取消后，后台 goroutine 会滞留至其
// 自然返回（WithCtx 不放大底层实现的挂起能力，只把「等多久」交给调用方 ctx）。
func waitCtx(ctx context.Context, fn func() error) error {
	errCh := make(chan error, 1)
	go func() { errCh <- fn() }()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Subscribe is a helper function to subscribe to a topic with a typed handler
func Subscribe[T any](broker Broker, topic string, handler TypedHandler[T], opts ...SubscribeOption) (Subscriber, error) {
	return broker.Subscribe(
		topic,
		func(ctx context.Context, event Event) error {
			if event == nil || event.Message() == nil || event.Message().Body == nil {
				return fmt.Errorf("event or message body is nil")
			}

			// construct expected type string (pointer to T is expected by handler)
			var zero T
			expectedType := fmt.Sprintf("%T", &zero)

			switch v := event.Message().Body.(type) {
			case *T:
				// already the expected pointer type
				if err := handler(ctx, event.Topic(), event.Message().Headers, v); err != nil {
					return err
				}
			case T:
				// value type: take address of the copy
				if err := handler(ctx, event.Topic(), event.Message().Headers, &v); err != nil {
					return err
				}
			default:
				return fmt.Errorf("unsupported type: expected %s, got %T", expectedType, event.Message().Body)
			}
			return nil
		},
		func() any {
			var t T
			return &t
		},
		opts...,
	)
}
