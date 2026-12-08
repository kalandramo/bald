// Package contract 提供 rabbitmq 后端的契约装配：bootstrapv1.Broker 的 rabbitmq
// 段 → broker.Option 映射 + 构造 func（供段驱动 Provider 的 Build 复用）。
//
// 单独成包的原因：rabbitmq 实现保持零契约依赖（纯 SDK 封装），
// 只有本包 import bconf——业务按需 import，依赖图全程可见。
package contract

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"

	"github.com/kalandramo/bald/broker"
	"github.com/kalandramo/bald/broker/rabbitmq"
	"github.com/kalandramo/bald/encoding"
)

// Type 是契约 broker 段中 rabbitmq 后端的段名。
const Type = "rabbitmq"

// Provider 按契约 broker.rabbitmq 段构造 RabbitMQ Broker 并建立连接。
// 返回的 cleanup 断开连接并清理订阅者。供自定义 Provider 的 Build 直接调用。
//
// 字段消费：url=连接地址（缺 amqp:// 前缀自动补）、username/password=凭证
// （URL 无 userinfo 时注入）、exchange=默认 exchange、queue=默认订阅队列。
func Provider(ctx context.Context, cfg *bootstrapv1.Broker) (any, func(), error) {
	return providerWithRegistry(ctx, cfg, nil)
}

// ProviderWithRegistry 是 [Provider] 的「按 App 作用域注册表解析 codec」变体
// （ADR-0004 一期收口）：r 为 nil 时与 Provider 完全等价（回退包级默认表）。
func ProviderWithRegistry(r *encoding.Registry) func(context.Context, *bootstrapv1.Broker) (any, func(), error) {
	return func(ctx context.Context, cfg *bootstrapv1.Broker) (any, func(), error) {
		return providerWithRegistry(ctx, cfg, r)
	}
}

func providerWithRegistry(ctx context.Context, cfg *bootstrapv1.Broker, r *encoding.Registry) (any, func(), error) {
	sec := cfg.GetRabbitmq()
	if sec == nil {
		return nil, nil, fmt.Errorf("broker: type=%q but rabbitmq section is missing", Type)
	}

	rawURL := sec.GetUrl()
	if rawURL == "" {
		return nil, nil, fmt.Errorf("broker.rabbitmq: url is required")
	}

	addr, err := injectCredentials(rawURL, sec.GetUsername(), sec.GetPassword())
	if err != nil {
		return nil, nil, fmt.Errorf("broker.rabbitmq: invalid url: %w", err)
	}

	var opts []broker.Option
	// codec：契约段无该字段，按 App 作用域表解析默认名，nil 表回退包级默认表。
	opts = append(opts, broker.WithCodecResolved(r))
	opts = append(opts, broker.WithAddress(addr))

	if exchange := sec.GetExchange(); exchange != "" {
		opts = append(opts, rabbitmq.WithDefaultExchange(exchange))
	}
	if queue := sec.GetQueue(); queue != "" {
		opts = append(opts, rabbitmq.WithDefaultQueue(queue))
	}

	b := rabbitmq.NewBroker(opts...)
	if err := b.Init(); err != nil {
		// rabbit Init 恒返回 nil（只规整 addrs，无错误路径），此分支对任何输入都不可达。
		return nil, nil, fmt.Errorf("broker.rabbitmq: init: %w", err) //cov:excl Init 无错误路径
	}
	if err := b.Connect(); err != nil {
		return nil, nil, fmt.Errorf("broker.rabbitmq: connect: %w", err)
	}
	return b, func() { _ = b.Disconnect() }, nil
}

// injectCredentials 在 URL 无 userinfo 时注入契约凭证。
func injectCredentials(rawURL, username, password string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", fmt.Errorf("empty url")
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	if u.User != nil && u.User.String() != "" {
		return rawURL, nil
	}
	if username == "" && password == "" {
		return rawURL, nil
	}

	u.User = url.UserPassword(username, password)
	return u.String(), nil
}

// 类型守卫：Provider 保持构造 func 形状（供 Provider.Build 复用）。
var _ func(context.Context, *bootstrapv1.Broker) (any, func(), error) = Provider
