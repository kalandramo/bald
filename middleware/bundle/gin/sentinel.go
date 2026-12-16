// Package gin provides the optional Sentinel-backed breaker adapter for bundle.
// Importing this package adds Sentinel to the consumer dependency closure.
package gin

import (
	bundle "github.com/kalandramo/bald/middleware/bundle"
	ginmw "github.com/kalandramo/bald/middleware/gin"
)

// SentinelFactory constructs the existing Gin package's Sentinel-backed
// breaker. Call it only when the application enables a circuit_breaker
// contract segment.
func SentinelFactory() bundle.CircuitBreakerFactory {
	return bundle.CircuitBreakerFactoryFunc(func(cfg bundle.CircuitBreakerConfig) (bundle.CircuitBreakerBackend, error) {
		return ginmw.NewCircuitBreaker(ginmw.CircuitBreakerConfig{
			ErrorThreshold: cfg.ErrorThreshold,
			MinRequests:    cfg.MinRequests,
			OpenDurationMs: cfg.OpenDurationMs,
			WindowMs:       cfg.WindowMs,
			StatusCode:     cfg.StatusCode,
		})
	})
}
