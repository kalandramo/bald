package rabbitmq

import (
	"context"
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitChannel struct {
	uuid       string
	connection *amqp.Connection
	channel    *amqp.Channel
}

func newRabbitChannel(conn *amqp.Connection, qos Qos) (*rabbitChannel, error) {
	// 所有 newRabbitChannel 调用点（Publish/Consume/lazyInit/tryConnect）
	// 的公共兜底：nil 底层连接上直接 Channel() 会 nil 解引用 panic。
	// 半连接态在此统一 fail-fast，返回调用方可 errors.Is 的连接类错误。
	if conn == nil {
		return nil, fmt.Errorf("%w: cannot open channel on a nil AMQP connection", ErrNotConnected)
	}
	rabbitCh := &rabbitChannel{
		uuid:       generateUUID(),
		connection: conn,
	}
	if err := rabbitCh.Connect(qos.PrefetchCount, qos.PrefetchSize, qos.PrefetchGlobal); err != nil {
		return nil, err
	}
	return rabbitCh, nil
}

func (r *rabbitChannel) Connect(prefetchCount, prefetchSize int, prefetchGlobal bool) error {
	var err error
	r.channel, err = r.connection.Channel()
	if err != nil {
		return err
	}
	err = r.channel.Qos(prefetchCount, prefetchSize, prefetchGlobal)
	if err != nil {
		return err
	}
	return nil
}

func (r *rabbitChannel) Close() error {
	if r.channel == nil {
		return errors.New("channel is nil")
	}
	return r.channel.Close()
}

func (r *rabbitChannel) Publish(ctx context.Context, exchangeName, key string, mandatory bool, message amqp.Publishing) error {
	if r.channel == nil {
		return errors.New("channel is nil")
	}
	return r.channel.PublishWithContext(ctx, exchangeName, key, mandatory, false, message)
}

func (r *rabbitChannel) DeclareExchange(exchangeName, kind string, durable, autoDelete bool) error {
	return r.channel.ExchangeDeclare(
		exchangeName,
		kind,
		durable,
		autoDelete,
		false,
		false,
		nil,
	)
}

// DeclareQueue 声明队列并返回服务端确认的队列名：匿名队列（name=""）时
// 服务端生成 amq.gen-* 名字，消费侧必须记住它供断线重订阅复用——否则每次
// resubscribe 都 declare 新队列，旧 durable 队列永久泄漏且消息分流到无
// 消费者的旧队列。
func (r *rabbitChannel) DeclareQueue(queueName string, args amqp.Table, durable, autoDelete bool) (string, error) {
	q, err := r.channel.QueueDeclare(
		queueName,
		durable,
		autoDelete,
		false,
		false,
		args,
	)
	return q.Name, err
}

func (r *rabbitChannel) ConsumeQueue(queueName string, autoAck bool) (<-chan amqp.Delivery, error) {
	return r.channel.Consume(
		queueName,
		r.uuid,
		autoAck,
		false,
		false,
		false,
		nil,
	)
}

func (r *rabbitChannel) BindQueue(queueName, key, exchange string, args amqp.Table) error {
	return r.channel.QueueBind(
		queueName,
		key,
		exchange,
		false,
		args,
	)
}

// Confirm puts the channel into confirm mode, enabling publisher confirms.
func (r *rabbitChannel) Confirm() error {
	if r.channel == nil {
		return errors.New("channel is nil")
	}
	return r.channel.Confirm(false)
}

// NotifyPublish registers a channel to receive publisher confirmations.
func (r *rabbitChannel) NotifyPublish(confirm chan amqp.Confirmation) chan amqp.Confirmation {
	if r.channel == nil {
		return nil
	}
	return r.channel.NotifyPublish(confirm)
}

// NotifyReturn registers a channel to receive returned messages.
func (r *rabbitChannel) NotifyReturn(c chan amqp.Return) chan amqp.Return {
	if r.channel == nil {
		return nil
	}
	return r.channel.NotifyReturn(c)
}
