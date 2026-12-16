// Package bundle preserves the original bundle API and its optional default
// integrations. New lightweight applications can import bundle/standard.
package bundle

import (
	"time"

	"github.com/kalandramo/bald/audit"
	"github.com/kalandramo/bald/authn"
	"github.com/kalandramo/bald/authz"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/circuitbreaker"
	"github.com/kalandramo/bald/circuitbreaker/sentinel"
	"github.com/kalandramo/bald/middleware"
	"github.com/kalandramo/bald/middleware/authnviewer"
	standard "github.com/kalandramo/bald/middleware/bundle/standard"
	ginmw "github.com/kalandramo/bald/middleware/gin"
	"github.com/kalandramo/bald/ratelimit"
	"github.com/kalandramo/bald/requestmetrics"
)

type Bundle = standard.Bundle
type Option = standard.Option

func Audit(a audit.Auditor) Option       { return standard.Audit(a) }
func Authn(a authn.Authenticator) Option { return standard.Authn(a) }
func AuthnExternal(reason string) Option { return standard.AuthnExternal(reason) }
func Authz(a authz.Authorizer) Option    { return standard.Authz(a) }
func AuthzExternal(reason string) Option { return standard.AuthzExternal(reason) }
func CORS(cfg *ginmw.CORSConfig) Option  { return standard.CORS(cfg) }
func CircuitBreaker(cb *ginmw.CircuitBreaker) Option {
	if cb == nil {
		return standard.CircuitBreaker(nil, 0)
	}
	return standard.CircuitBreaker(cb.Breaker(), cb.StatusCode())
}
func GRPCCircuitBreaker(cb *ginmw.CircuitBreaker) Option {
	if cb == nil {
		return standard.GRPCCircuitBreaker(nil)
	}
	return standard.GRPCCircuitBreaker(cb.Breaker())
}
func GRPCRateLimit(l ratelimit.Limiter, wait bool) Option { return standard.GRPCRateLimit(l, wait) }
func GRPCTimeout(d time.Duration) Option                  { return standard.GRPCTimeout(d) }
func Logging(skipPaths []string) Option                   { return standard.Logging(skipPaths) }
func Metrics(r requestmetrics.Recorder) Option            { return standard.Metrics(r) }
func NoLogging() Option                                   { return standard.NoLogging() }
func Public() Option                                      { return standard.Public() }
func RateLimit(l ratelimit.Limiter, wait bool) Option     { return standard.RateLimit(l, wait) }
func Raw() Option                                         { return standard.Raw() }
func Recovery(cfg ginmw.RecoveryConfig) Option            { return standard.Recovery(cfg) }
func RequestID(cfg middleware.RequestIDConfig) Option     { return standard.RequestID(cfg) }
func Secure() Option                                      { return standard.Secure() }
func Timeout(cfg *ginmw.TimeoutConfig) Option             { return standard.Timeout(cfg) }
func Tracing() Option                                     { return standard.Tracing() }
func WithUnifiedMiddleware(cfg *bootstrapv1.Server_UnifiedMiddleware) Option {
	return standard.WithUnifiedMiddleware(cfg)
}
func WithUnifiedValidator(v middleware.MessageValidator) Option {
	return standard.WithUnifiedValidator(v)
}

// New retains the historical default backend for old import paths.
func New(opts ...Option) *Bundle {
	all := make([]Option, 0, len(opts)+1)
	all = append(all, standard.WithCircuitBreakerFactory(sentinelFactory), authnviewer.BundleOption())
	all = append(all, opts...)
	return standard.New(all...)
}

func FromMiddleware(mw *bootstrapv1.Server_Http_Middleware) ([]Option, func() error, error) {
	return standard.FromMiddlewareWithCircuitBreakerFactory(mw, sentinelFactory)
}
func FromGRPCMiddleware(mw *bootstrapv1.Server_Grpc_Middleware) ([]Option, func() error, error) {
	return standard.FromGRPCMiddlewareWithCircuitBreakerFactory(mw, sentinelFactory)
}
func RateLimitFromMiddleware(mw *bootstrapv1.Server_Http_Middleware) (ratelimit.Limiter, bool, error) {
	return standard.RateLimitFromMiddleware(mw)
}
func GRPCRateLimitFromMiddleware(mw *bootstrapv1.Server_Grpc_Middleware) (ratelimit.Limiter, bool, error) {
	return standard.GRPCRateLimitFromMiddleware(mw)
}

func CircuitBreakerFromMiddleware(mw *bootstrapv1.Server_Http_Middleware) (*ginmw.CircuitBreaker, error) {
	cfg, present, err := standard.CircuitBreakerSettingsFromMiddleware(mw)
	if err != nil || !present {
		return nil, err
	}
	return ginmw.NewCircuitBreaker(ginmw.CircuitBreakerConfig{
		ErrorThreshold: cfg.ErrorThreshold, MinRequests: cfg.MinRequests,
		OpenDurationMs: cfg.OpenDurationMs, WindowMs: cfg.WindowMs, StatusCode: cfg.StatusCode,
	})
}
func GRPCCircuitBreakerFromMiddleware(mw *bootstrapv1.Server_Grpc_Middleware) (*ginmw.CircuitBreaker, error) {
	cfg, present, err := standard.GRPCCircuitBreakerSettingsFromMiddleware(mw)
	if err != nil || !present {
		return nil, err
	}
	return ginmw.NewCircuitBreaker(ginmw.CircuitBreakerConfig{
		ErrorThreshold: cfg.ErrorThreshold, MinRequests: cfg.MinRequests,
		OpenDurationMs: cfg.OpenDurationMs, WindowMs: cfg.WindowMs,
	})
}

func sentinelFactory(cfg standard.CircuitBreakerSettings) (circuitbreaker.CircuitBreaker, error) {
	return sentinel.NewConfigured(sentinel.Config{ErrorThreshold: cfg.ErrorThreshold, MinRequests: cfg.MinRequests,
		OpenDurationMs: cfg.OpenDurationMs, WindowMs: cfg.WindowMs})
}
