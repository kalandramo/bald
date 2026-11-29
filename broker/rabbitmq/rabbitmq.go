package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/kalandramo/bald/broker"
)

// ErrNotConnected 表示 broker 没有可用的底层 AMQP 连接：可能是从未 Connect，
// 也可能是 Connect 拨号失败后残留的半连接态（b.conn wrapper 已建但底层
// amqp.Connection 为 nil）。发布/订阅入口据此 fail-fast，避免对 nil 底层连接
// 解引用而 panic。调用方可用标准库 errors.Is 匹配该哨兵。
var ErrNotConnected = errors.New("not connected: no usable AMQP connection")

type rabbitBroker struct {
	mtx sync.Mutex
	wg  sync.WaitGroup

	conn    *rabbitConnection
	options broker.Options

	subscribers *broker.SubscriberSyncMap
}

func NewBroker(opts ...broker.Option) broker.Broker {
	options := broker.NewOptionsAndApply(opts...)

	b := &rabbitBroker{
		options:     options,
		subscribers: broker.NewSubscriberSyncMap(),
	}

	return b
}

func (b *rabbitBroker) Name() string {
	return "rabbitmq"
}

func (b *rabbitBroker) Options() broker.Options {
	return b.options
}

func (b *rabbitBroker) Address() string {
	if len(b.options.Addrs) > 0 {
		return b.options.Addrs[0]
	}
	return ""
}

func (b *rabbitBroker) Init(opts ...broker.Option) error {
	b.options.Apply(opts...)

	var addrs []string
	for _, addr := range b.options.Addrs {
		if len(addr) == 0 {
			continue
		}
		if !hasUrlPrefix(addr) {
			addr = "amqp://" + addr
		}
		addrs = append(addrs, addr)
	}
	if len(addrs) == 0 {
		addrs = []string{DefaultRabbitURL}
	}
	b.options.Addrs = addrs

	return nil
}

// 编译期钉住：rabbitBroker 天然满足 Meta 小接口（胖接口拆分的加法面）。
var _ broker.Meta = (*rabbitBroker)(nil)

func (b *rabbitBroker) Connect() error {
	if b.conn == nil {
		b.conn = newRabbitMQConnection(b.options)
	}

	conf := DefaultAmqpConfig

	if auth, ok := broker.FamilySetting[ExternalAuthentication](b.options, externalAuthKey{}); ok {
		conf.SASL = []amqp.Authentication{&auth}
	}

	conf.TLSClientConfig = b.options.TLSConfig

	return b.conn.Connect(b.options.Secure, &conf)
}

func (b *rabbitBroker) Disconnect() error {
	if b.conn == nil {
		return errors.New("connection is nil")
	}

	b.subscribers.Clear()

	ret := b.conn.Close()
	b.wg.Wait()

	return ret
}

func (b *rabbitBroker) Publish(ctx context.Context, routingKey string, msg *broker.Message, opts ...broker.PublishOption) error {
	var finalTask = b.internalPublish

	if len(b.options.PublishMiddlewares) > 0 {
		finalTask = broker.ChainPublishMiddleware(finalTask, b.options.PublishMiddlewares)
	}

	return finalTask(ctx, routingKey, msg, opts...)
}

func (b *rabbitBroker) internalPublish(ctx context.Context, topic string, msg *broker.Message, opts ...broker.PublishOption) error {
	buf, err := broker.Marshal(b.options.Codec, msg.Body)
	if err != nil {
		return err
	}

	sendMsg := msg.Clone()
	sendMsg.Body = buf

	return b.publish(ctx, topic, sendMsg, opts...)
}

func (b *rabbitBroker) publish(ctx context.Context, routingKey string, msg *broker.Message, opts ...broker.PublishOption) error {
	if b.conn == nil {
		return errors.New("connection is nil")
	}

	options := broker.PublishOptions{
		Context: ctx,
	}
	for _, o := range opts {
		o(&options)
	}

	rMsg := amqp.Publishing{
		Body:    msg.BodyBytes(),
		Headers: amqp.Table{},
	}

	for k, v := range msg.Headers {
		rMsg.Headers[k] = v
	}

	if value, ok := broker.PublishFamilySetting[uint8](options, deliveryModeKey{}); ok {
		rMsg.DeliveryMode = value
	}

	if value, ok := broker.PublishFamilySetting[uint8](options, priorityKey{}); ok {
		rMsg.Priority = value
	}

	if value, ok := broker.PublishFamilySetting[string](options, contentTypeKey{}); ok {
		rMsg.ContentType = value
	}

	if value, ok := broker.PublishFamilySetting[string](options, contentEncodingKey{}); ok {
		rMsg.ContentEncoding = value
	}

	if value, ok := broker.PublishFamilySetting[string](options, correlationIDKey{}); ok {
		rMsg.CorrelationId = value
	}

	if value, ok := broker.PublishFamilySetting[string](options, replyToKey{}); ok {
		rMsg.ReplyTo = value
	}

	if value, ok := broker.PublishFamilySetting[string](options, expirationKey{}); ok {
		rMsg.Expiration = value
	}

	if value, ok := broker.PublishFamilySetting[string](options, messageIDKey{}); ok {
		rMsg.MessageId = value
	}

	if value, ok := broker.PublishFamilySetting[time.Time](options, timestampKey{}); ok {
		rMsg.Timestamp = value
	}

	if value, ok := broker.PublishFamilySetting[string](options, messageTypeKey{}); ok {
		rMsg.Type = value
	}

	if value, ok := broker.PublishFamilySetting[string](options, userIDKey{}); ok {
		rMsg.UserId = value
	}

	if value, ok := broker.PublishFamilySetting[string](options, appIDKey{}); ok {
		rMsg.AppId = value
	}

	if headers, ok := broker.PublishFamilySetting[map[string]any](options, publishHeadersKey{}); ok {
		for k, v := range headers {
			rMsg.Headers[k] = v
		}
	}

	// determine target exchange
	var exchangeName string
	if val, ok := broker.PublishFamilySetting[string](options, publishExchangeKey{}); ok && val != "" {
		exchangeName = val
	} else {
		exchangeName = b.conn.defaultExchangeName
	}

	if val, ok := broker.PublishFamilySetting[*DeclarePublishQueueInfo](options, publishDeclareQueueKey{}); ok {
		if val.Durable {
			val.AutoDelete = false
		}
		if err := b.conn.DeclarePublishQueue(exchangeName, val.Queue, routingKey, val.BindArguments, val.QueueArguments, val.Durable, val.AutoDelete); err != nil {
			return err
		}
	}

	var mandatory bool
	if val, ok := broker.PublishFamilySetting[bool](options, mandatoryKey{}); ok {
		mandatory = val
	}

	return b.conn.Publish(ctx, exchangeName, routingKey, mandatory, rMsg)
}

func (b *rabbitBroker) Subscribe(routingKey string, handler broker.Handler, binder broker.Binder, opts ...broker.SubscribeOption) (broker.Subscriber, error) {
	if b.conn == nil {
		return nil, ErrNotConnected
	}

	if routingKey == "" {
		if val, ok := broker.FamilySetting[string](b.options, defaultQueueKey{}); ok {
			routingKey = val
		}
	}
	if routingKey == "" {
		return nil, errors.New("routing key (queue) is empty")
	}

	options := broker.SubscribeOptions{
		Context: context.Background(),
		AutoAck: true,
	}
	for _, o := range opts {
		o(&options)
	}

	// 中间件链：broker 级 + 订阅级（WithSubscribeMiddlewares）都生效——此前
	// 订阅级注册后无处消费，声明面悬空。
	if len(b.options.SubscriberMiddlewares) > 0 || len(options.Middlewares) > 0 {
		mws := make([]broker.SubscriberMiddleware, 0, len(b.options.SubscriberMiddlewares)+len(options.Middlewares))
		mws = append(mws, b.options.SubscriberMiddlewares...)
		mws = append(mws, options.Middlewares...)
		handler = broker.ChainSubscriberMiddleware(handler, mws)
	}

	requeueOnError := DefaultRequeueOnError
	if val, ok := broker.SubscribeFamilySetting[bool](options, requeueOnErrorKey{}); ok {
		requeueOnError = val
	}

	var ackSuccess = false
	if val, ok := broker.SubscribeFamilySetting[bool](options, ackSuccessKey{}); ok && val {
		options.AutoAck = false
		ackSuccess = true
	}

	fn := func(msg amqp.Delivery) {
		m := &broker.Message{
			Headers: rabbitHeaderToMap(msg.Headers),
			Body:    nil,
		}

		ctx := options.Context

		p := &publication{d: msg, message: m, topic: msg.RoutingKey}

		if binder != nil {
			m.Body = binder()

			// AR-21：解码失败不调 handler（对齐 kafka 侧口径）——零值载荷
			// 交给业务 handler 是毒消息静默吞掉，且 AutoAck=false 时还会被
			// ack。记错误后 nack/requeue，由重试/死信策略接管。
			if p.err = broker.Unmarshal(b.options.Codec, msg.Body, &m.Body); p.err != nil {
				logErrorf("unmarshal message failed: %v", p.err)
				if !options.AutoAck {
					_ = msg.Nack(false, requeueOnError)
				}
				return
			}
		} else {
			m.Body = msg.Body
		}

		p.err = handler(ctx, p)
		if p.err == nil && ackSuccess && !options.AutoAck {
			_ = msg.Ack(false)
		} else if p.err != nil && !options.AutoAck {
			_ = msg.Nack(false, requeueOnError)
		}
	}

	// determine target exchange for subscription
	var subscribeExchangeName string
	if val, ok := broker.SubscribeFamilySetting[string](options, subscribeExchangeKey{}); ok && val != "" {
		subscribeExchangeName = val
	} else {
		subscribeExchangeName = b.conn.defaultExchangeName
	}

	sub := &subscriber{
		topic:        routingKey,
		options:      options,
		r:            b,
		exchangeName: subscribeExchangeName,
		durableQueue: true,
		autoDelete:   false,
		fn:           fn,
		headers:      nil,
		queueArgs:    nil,
	}

	if val, ok := broker.SubscribeFamilySetting[bool](options, durableQueueKey{}); ok {
		sub.durableQueue = val
		sub.autoDelete = false
	}

	if val, ok := broker.SubscribeFamilySetting[bool](options, autoDeleteQueueKey{}); ok {
		sub.autoDelete = val
		sub.durableQueue = false
	}

	if val, ok := broker.SubscribeFamilySetting[map[string]any](options, subscribeBindArgsKey{}); ok {
		sub.headers = val
	}

	if val, ok := broker.SubscribeFamilySetting[map[string]any](options, subscribeQueueArgsKey{}); ok {
		sub.queueArgs = val
	}

	// 同 topic 且旧订阅者仍存活时拒绝重复 Subscribe：Add 会静默覆盖旧条目，
	// 旧消费 goroutine 仍在消费却失去 Unsubscribe 入口（双消费 + 泄漏）。
	// 死条目放行覆盖（与 kafka 同口径）。
	if old := b.subscribers.Get(routingKey); old != nil {
		if alive, ok := old.(interface{ IsClosed() bool }); !ok || !alive.IsClosed() {
			return nil, fmt.Errorf("rabbitmq: subscription for topic %q already exists (unsubscribe first or use a distinct routing key)", routingKey)
		}
	}
	b.subscribers.Add(routingKey, sub)

	go sub.resubscribe()

	return sub, nil
}
