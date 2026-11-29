package rabbitmq

import (
	"sync"
	"time"

	"github.com/kalandramo/bald/broker"
	amqp "github.com/rabbitmq/amqp091-go"
)

type subscriber struct {
	sync.RWMutex

	r *rabbitBroker

	options broker.SubscribeOptions
	topic   string
	ch      *rabbitChannel

	exchangeName string
	queueArgs    map[string]any
	fn           func(msg amqp.Delivery)
	headers      map[string]any

	// declaredQueue 是服务端确认的队列名：匿名队列（未显式指定 Queue）首次
	// declare 后由 Consume 返回，断线重订阅必须复用同一个队列——否则每次
	// resubscribe 都 declare 新 server-named 队列，旧 durable 队列永久泄漏
	// 且消息分流到无消费者的旧队列。
	declaredQueue string

	durableQueue bool
	autoDelete   bool
	closed       bool
}

func (s *subscriber) Options() broker.SubscribeOptions {
	s.RLock()
	defer s.RUnlock()

	return s.options
}

func (s *subscriber) Topic() string {
	s.RLock()
	defer s.RUnlock()

	return s.topic
}

func (s *subscriber) Unsubscribe(removeFromManager bool) error {
	s.Lock()
	defer s.Unlock()

	s.closed = true

	var err error
	if s.ch != nil {
		err = s.ch.Close()
	}

	if s.r != nil && s.r.subscribers != nil && removeFromManager {
		_ = s.r.subscribers.RemoveOnly(s.topic, s)
	}

	return err
}

// consumeQueue 返回本次 Consume 使用的队列名：显式声明的 Queue 原样透传；
// 匿名队列在首次 declare 后固定为服务端返回名，重订阅不再重新 declare。
func (s *subscriber) consumeQueue() string {
	s.RLock()
	defer s.RUnlock()

	if s.declaredQueue != "" {
		return s.declaredQueue
	}
	return s.options.Queue
}

func (s *subscriber) resubscribe() {
	minResubscribeDelay := defaultMinResubscribeDelay
	maxResubscribeDelay := defaultMaxResubscribeDelay
	expFactor := defaultExpFactor
	reSubscribeDelay := defaultResubscribeDelay

	for {
		closed := s.IsClosed()
		if closed {
			// we are unsubscribed, showdown routine
			return
		}

		select {
		case <-s.r.conn.close:
			return
		case <-s.r.conn.waitChan():
		}

		s.r.mtx.Lock()
		if !s.r.conn.isConnected() {
			s.r.mtx.Unlock()
			continue
		}

		ch, sub, queueName, err := s.r.conn.Consume(
			s.exchangeName,
			s.consumeQueue(),
			s.topic,
			s.headers,
			s.queueArgs,
			s.options.AutoAck,
			s.durableQueue,
			s.autoDelete,
		)

		s.r.mtx.Unlock()
		switch err {
		case nil:
			reSubscribeDelay = minResubscribeDelay
			s.Lock()
			if s.closed {
				// Unsubscribe 落在 Consume 在途窗口：循环头那次 IsClosed 检查
				// 之后通道已建立。新通道不落字段即关，防止「对外已关闭实则
				// 持续消费」的泄漏；已关队列名不回填。
				s.Unlock()
				_ = ch.Close()
				return
			}
			s.ch = ch
			if queueName != "" {
				s.declaredQueue = queueName
			}
			s.Unlock()
		default:
			if reSubscribeDelay > maxResubscribeDelay {
				reSubscribeDelay = maxResubscribeDelay
			}
			time.Sleep(reSubscribeDelay)
			reSubscribeDelay *= expFactor
			continue
		}
		for d := range sub {
			s.r.wg.Add(1)
			s.fn(d)
			s.r.wg.Done()
		}
	}
}

func (s *subscriber) IsClosed() bool {
	s.RLock()
	defer s.RUnlock()

	return s.closed
}
