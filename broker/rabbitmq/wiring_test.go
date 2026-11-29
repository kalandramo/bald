package rabbitmq

import (
	"context"
	"testing"

	"github.com/kalandramo/bald/broker"
)

// 本文件钉批 2 接线修复的离线可测面：重复订阅拒绝、匿名队列名复用回退。
// resubscribe 竞态窗口（Consume 在途时 Unsubscribe）与 reconnect 循环互斥
// 需真集群，归 integration；此处钉纯逻辑分支。

func noopRabbitHandler(context.Context, broker.Event) error { return nil }

// TestDuplicateSubscribeRejected 同 topic 二次 Subscribe 必须报错：Add 覆盖
// 旧条目会让旧订阅者失去 Unsubscribe 入口（双消费 + 泄漏）。
func TestDuplicateSubscribeRejected(t *testing.T) {
	b := NewBroker(broker.WithAddress(refusedAddr(t))).(*rabbitBroker)
	b.subscribers.Add("rk.dup", &subscriber{topic: "rk.dup", options: broker.SubscribeOptions{Context: context.Background()}})

	_, err := b.Subscribe("rk.dup", noopRabbitHandler, nil)
	if err == nil {
		t.Fatal("同 topic 重复 Subscribe 应返回错误（此前静默覆盖旧订阅者）")
	}
	if got := b.subscribers.Get("rk.dup"); got == nil {
		t.Fatal("重复 Subscribe 失败后原订阅者不得被摘除")
	}
}

// TestConsumeQueueReuse 匿名队列首订后固定为服务端返回名，重订阅复用；
// 显式 Queue 原样透传。
func TestConsumeQueueReuse(t *testing.T) {
	s := &subscriber{options: broker.SubscribeOptions{Context: context.Background(), Queue: ""}}
	if got := s.consumeQueue(); got != "" {
		t.Fatalf("匿名队列首订前应传空名（服务端命名），got %q", got)
	}
	s.declaredQueue = "amq.gen-first"
	if got := s.consumeQueue(); got != "amq.gen-first" {
		t.Fatalf("匿名队列重订阅应复用首订名，got %q", got)
	}

	named := &subscriber{options: broker.SubscribeOptions{Context: context.Background(), Queue: "explicit.q"}}
	if got := named.consumeQueue(); got != "explicit.q" {
		t.Fatalf("显式 Queue 应原样透传，got %q", got)
	}
	named.declaredQueue = "explicit.q" // 服务端返回名与显式名一致
	if got := named.consumeQueue(); got != "explicit.q" {
		t.Fatalf("显式队列应保持一致，got %q", got)
	}
}
