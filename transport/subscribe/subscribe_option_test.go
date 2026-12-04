package subscribe

import (
	"context"
	"testing"

	"github.com/kalandramo/bald/broker"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 本包是 deferred 注册的参数载体（13 行 DTO）：行为级覆盖住在消费方
// transport/internal/brokertype 的 kernel 测试（PartialRegistrationFailure
// /StopLifecycle/覆盖摘除等，见其 brokertype_test.go）。这里钉的是
// kernel 依赖的字段面契约：三字段原样承载、map 是普通 map（零值 nil、
// 键覆盖语义）——deferred 双态分流的载体不变量。

func TestSubscribeOption_CarriesFields(t *testing.T) {
	handler := func(context.Context, broker.Event) error { return nil }
	binder := broker.Binder(func() any { return nil })
	opts := []broker.SubscribeOption{broker.WithSubscribeQueueName("q1")}

	so := &SubscribeOption{Handler: handler, Binder: binder, SubscribeOptions: opts}

	assert.NotNil(t, so.Handler, "Handler 原样承载")
	assert.NotNil(t, so.Binder, "Binder 原样承载")
	require.Len(t, so.SubscribeOptions, 1, "SubscribeOptions 原样承载")
}

func TestSubscribeOptionMap_MapSemantics(t *testing.T) {
	// 零值 nil：消费方（brokertype kernel）构造期 make，此处钉住「未初始化
	// 不可写」的语言事实，防止有人依赖 nil map 写入。
	var m SubscribeOptionMap
	require.Nil(t, m)
	assert.Panics(t, func() { m["x"] = &SubscribeOption{} }, "nil map 写入必须 panic")

	// make 后键覆盖语义：同 key 二次登记覆盖（kernel 的 overwriting 语义
	// 依赖 map 天然覆盖，摘旧订阅是 kernel 自己做的事）。
	m = make(SubscribeOptionMap)
	first := &SubscribeOption{}
	m["topic.a"] = first
	require.Len(t, m, 1)
	second := &SubscribeOption{}
	m["topic.a"] = second
	assert.Len(t, m, 1)
	assert.Same(t, second, m["topic.a"], "同 key 覆盖后读到的是后登记者")
}
