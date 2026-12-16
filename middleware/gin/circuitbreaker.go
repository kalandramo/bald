package gin

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/kalandramo/bald/circuitbreaker"
	"github.com/kalandramo/bald/circuitbreaker/sentinel"
)

// CircuitBreakerConfig 配置服务端入口熔断层，对应契约
// server.http.middleware.circuit_breaker（gRPC 面同段去掉 status_code，
// 见 pkg/middleware/bundle 的 GRPCCircuitBreaker）。
//
// 0 的读法与契约一致：字段为 0 表示「未设置」，由本构造面取默认（阈值 0.5、
// 样本量 20、开窗 5s、滑窗 10s、状态码 503——见下方 default* 常量）。proto3
// 里没有字段存在性，「显式写 0」与「没写」不可区分，所以这里不能把 0 当配置
// 错误——那会让「只想改一个字段」的配置必须写满五个。负值与超界值才是错误。
//
// 底层算法是 `circuitbreaker/sentinel`（sentinel-golang 错误比例策略）：契约四
// 字段与策略参数一一映射——error_threshold→Threshold、min_requests→
// MinRequestAmount、window_ms→StatIntervalMs、open_duration_ms→
// RetryTimeoutMs；半开单探针语义相同（ProbeNum 留 0 即单探针）。sentinel 的
// 熔断器按**资源名**注册在进程级规则表里，本构造面为每个实例派生唯一资源名
// （bald.middleware.circuit_breaker.<n>）：HTTP/gRPC 两面各持独立实例、各判各
// 的失败率——与旧 hystrix 的「每实例独立滑窗」语义一致，不同配置的实例也不会
// 互相覆盖规则。
type CircuitBreakerConfig struct {
	// ErrorThreshold 是开窗的失败率阈值，取值 (0,1]。0 → 默认 0.5。
	// 契约字段 circuit_breaker.error_threshold。
	ErrorThreshold float64

	// MinRequests 是参与判定的最小样本量（滑窗内请求数低于它不开窗）。
	// 0 → 默认 20。契约字段 circuit_breaker.min_requests。
	MinRequests int

	// OpenDurationMs 是开窗时长（毫秒），到期后半开、只放一个探针。
	// 0 → 默认 5000。契约字段 circuit_breaker.open_duration_ms。
	OpenDurationMs int64

	// WindowMs 是失败率统计滑窗长度（毫秒）。0 → 默认 10000。
	// 契约字段 circuit_breaker.window_ms。
	WindowMs int64

	// StatusCode 是开态（含半开被拒）返回的 HTTP 状态码。0 → 默认 503；
	// 非 0 时必须是 5xx。契约字段 circuit_breaker.status_code。
	StatusCode int
}

// DefaultCircuitBreakerStatusCode 是契约注释声明的开态默认状态码（503）。
const DefaultCircuitBreakerStatusCode = http.StatusServiceUnavailable

// Validate 检查显式给出的字段是否合法。0 一律合法（按未处理，见类型注释），
// 非法值返回错误 —— 调用方在启动期 fail-fast。
func (c CircuitBreakerConfig) Validate() error {
	if err := c.backendConfig().Validate(); err != nil {
		return fmt.Errorf("gin: %w", err)
	}
	if c.StatusCode != 0 && (c.StatusCode < 500 || c.StatusCode > 599) {
		return fmt.Errorf("gin: circuit_breaker.status_code must be 5xx or 0, got %d", c.StatusCode)
	}
	return nil
}

// CircuitBreaker 持有中间件与其底层熔断器。
//
// 生命周期纪律：sentinel 的熔断器与规则表是进程级状态、无实例级资源需要
// 释放——Close 是幂等 no-op（不像旧 hystrix 那样把实例打成永久拒绝）。规则
// 在构造期经 LoadRules 注册进全局规则表，进程存活期一直生效；调用方停机时
// 调 Close 只是把「熔断器不再使用」这件事走一遍形式。
// CircuitBreaker 是服务端入口熔断的**构造面**：持有底层 sentinel 熔断器实例
// 与配置归一后的开态状态码。装配面在统一件（middleware.CircuitBreaker 经
// bundle 的面段/统一段注入）——本类型不再自带 gin 中间件（J2 重复税裁撤，
// 方案 S 收官后统一熔断件是唯一实现）。
type CircuitBreaker struct {
	breaker circuitbreaker.CircuitBreaker

	// statusCode 是开态（含半开被拒）的 HTTP 状态码（cfg.StatusCode 经默认值
	// 归一后的结果）。面段熔断换统一件后，本字段经 StatusCode() 逆映射成
	// 统一件的 openCode 语义（HTTPToCode），契约 status_code 字段语义在此保真。
	statusCode int

	closeOnce sync.Once
	closeErr  error
}

// StatusCode 返回开态 HTTP 状态码（默认 503；供统一件 openCode 逆映射）。
func (c *CircuitBreaker) StatusCode() int { return c.statusCode }

// NewCircuitBreaker 按配置构建熔断中间件（含底层 sentinel 熔断器与规则）。
func NewCircuitBreaker(cfg CircuitBreakerConfig) (*CircuitBreaker, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	breaker, err := sentinel.NewConfigured(cfg.backendConfig())
	if err != nil {
		return nil, fmt.Errorf("gin: %w", err)
	}

	status := cfg.StatusCode
	if status == 0 {
		status = DefaultCircuitBreakerStatusCode
	}
	return &CircuitBreaker{
		breaker:    breaker,
		statusCode: status,
	}, nil
}

// Breaker 暴露底层熔断器（供 gRPC 面复用、观测与测试）。
func (c *CircuitBreaker) Breaker() circuitbreaker.CircuitBreaker { return c.breaker }

// Close 关闭底层熔断器（sentinel 下是幂等 no-op，见类型注释的生命周期纪律）。
// 多次调用只走一次，返回同一结果。
func (c *CircuitBreaker) Close() error {
	c.closeOnce.Do(func() {
		if c.breaker != nil {
			c.closeErr = c.breaker.Close()
		}
	})
	return c.closeErr
}

func (c CircuitBreakerConfig) backendConfig() sentinel.Config {
	return sentinel.Config{
		ErrorThreshold: c.ErrorThreshold,
		MinRequests:    c.MinRequests,
		OpenDurationMs: c.OpenDurationMs,
		WindowMs:       c.WindowMs,
	}
}
