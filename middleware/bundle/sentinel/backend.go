// Package sentinel provides the optional Sentinel circuit breaker integration
// for the lightweight bundle.
package sentinel

import (
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/circuitbreaker"
	backend "github.com/kalandramo/bald/circuitbreaker/sentinel"
	standard "github.com/kalandramo/bald/middleware/bundle/standard"
)

// Factory constructs one independent Sentinel breaker for a contract setting.
func Factory(cfg standard.CircuitBreakerSettings) (circuitbreaker.CircuitBreaker, error) {
	return backend.NewConfigured(backend.Config{ErrorThreshold: cfg.ErrorThreshold, MinRequests: cfg.MinRequests,
		OpenDurationMs: cfg.OpenDurationMs, WindowMs: cfg.WindowMs})
}

// FromMiddleware translates an HTTP middleware contract and creates its
// configured Sentinel breaker. The caller must invoke the returned cleanup.
func FromMiddleware(mw *bootstrapv1.Server_Http_Middleware) ([]standard.Option, func() error, error) {
	return standard.FromMiddlewareWithCircuitBreakerFactory(mw, Factory)
}

// FromGRPCMiddleware translates a gRPC middleware contract and creates its
// configured Sentinel breaker. The caller must invoke the returned cleanup.
func FromGRPCMiddleware(mw *bootstrapv1.Server_Grpc_Middleware) ([]standard.Option, func() error, error) {
	return standard.FromGRPCMiddlewareWithCircuitBreakerFactory(mw, Factory)
}
