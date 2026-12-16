package sentinel

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"

	sentinelapi "github.com/alibaba/sentinel-golang/api"
	scb "github.com/alibaba/sentinel-golang/core/circuitbreaker"
)

// Config configures an independent error-ratio breaker. Zero fields select the
// server middleware defaults; it contains no transport response semantics.
type Config struct {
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
}

// 开态默认值——契约注释声明的那一份。本构造面是它们的唯一来源（旧 hystrix
// 包自持默认值；后端收敛为 sentinel 后，四个契约字段没有「底层默认」可抄，
// 归一到这里的 default* 常量，避免注释与代码各自漂移）。
const (
	defaultErrorThreshold = 0.5
	defaultMinRequests    = 20
	defaultOpenDurationMs = 5000
	defaultWindowMs       = 10000
)

// Validate rejects out-of-range fields before registering any runtime state.
func (c Config) Validate() error {
	if c.ErrorThreshold < 0 || c.ErrorThreshold > 1 {
		return fmt.Errorf("sentinel: circuit_breaker.error_threshold must be in (0,1], got %v", c.ErrorThreshold)
	}
	if c.MinRequests < 0 {
		return fmt.Errorf("sentinel: circuit_breaker.min_requests must be >= 0, got %d", c.MinRequests)
	}
	if c.OpenDurationMs < 0 {
		return fmt.Errorf("sentinel: circuit_breaker.open_duration_ms must be >= 0, got %d", c.OpenDurationMs)
	}
	if c.OpenDurationMs > math.MaxUint32 {
		return fmt.Errorf("sentinel: circuit_breaker.open_duration_ms must fit uint32, got %d", c.OpenDurationMs)
	}
	if c.WindowMs < 0 {
		return fmt.Errorf("sentinel: circuit_breaker.window_ms must be >= 0, got %d", c.WindowMs)
	}
	if c.WindowMs > math.MaxUint32 {
		return fmt.Errorf("sentinel: circuit_breaker.window_ms must fit uint32, got %d", c.WindowMs)
	}
	return nil
}

// cbResourceSeq 是熔断实例资源名的序号源。sentinel 规则表按资源名全局共享，
// 序号派生保证每个构造出的实例独占一个资源（同配置实例也独立——两面的失败
// 率不互相喂养；跨实例共享熔断态属业务级决策，经 bundle.CircuitBreaker 注入
// 同一实例即可）。
var cbResourceSeq atomic.Uint32

// sentinelInitOnce 保证 sentinelapi.InitDefault 只跑一次：initSentinel 没有
// 幂等保护，重复调用会重启 metric 清算等核心后台组件。失败粘滞——环境性
// 失败（日志目录不可写等）重试也不会好，第二次构造直接回同一个错误。
var (
	sentinelInitOnce sync.Once
	sentinelInitErr  error
)

// initSentinelRuntime 幂等地初始化 sentinel 运行时（全局配置、日志、后台
// metric 组件）。只在真的构造熔断器时才调用：没配熔断段的进程不付这份
// 后台组件的成本。
func initSentinelRuntime() error {
	sentinelInitOnce.Do(func() { sentinelInitErr = sentinelapi.InitDefault() })
	return sentinelInitErr
}

// NewConfigured initializes Sentinel once and registers an independent resource.
// It preserves other instances' rules when constructing another breaker.
func NewConfigured(cfg Config) (*Breaker, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := initSentinelRuntime(); err != nil {
		return nil, fmt.Errorf("sentinel: init sentinel runtime: %w", err)
	}

	// 0 值取本文件的 default* 常量——默认值只有一个来源，不会与文档各自漂移。
	threshold := cfg.ErrorThreshold
	if threshold == 0 {
		threshold = defaultErrorThreshold
	}
	minRequests := cfg.MinRequests
	if minRequests == 0 {
		minRequests = defaultMinRequests
	}
	openMs := cfg.OpenDurationMs
	if openMs == 0 {
		openMs = defaultOpenDurationMs
	}
	windowMs := cfg.WindowMs
	if windowMs == 0 {
		windowMs = defaultWindowMs
	}

	resource := fmt.Sprintf("bald.middleware.circuit_breaker.%d", cbResourceSeq.Add(1))
	// LoadRulesOfResource 只替换**本资源**的规则——LoadRules 是整表替换，两个
	// 实例先后构造时后者会把前者的规则清掉（HTTP+gRPC 双段同装即两面静默失效）。
	if _, err := scb.LoadRulesOfResource(resource, []*scb.Rule{{
		Resource:         resource,
		Strategy:         scb.ErrorRatio,
		Threshold:        threshold,
		MinRequestAmount: uint64(minRequests),
		StatIntervalMs:   uint32(windowMs),
		RetryTimeoutMs:   uint32(openMs),
		// 10 桶对齐旧 hystrix 的滑窗精度；window_ms 不是 10 的整数倍时
		// sentinel 自己回落为单桶（只损精度、不损语义），这里不做二次校验。
		StatSlidingWindowBucketCount: 10,
	}}); err != nil {
		return nil, fmt.Errorf("sentinel: load circuit breaker rule for %s: %w", resource, err)
	}

	return New(resource), nil
}
