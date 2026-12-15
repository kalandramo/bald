package bundle

import (
	"fmt"
	"math"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/circuitbreaker"
)

// CircuitBreakerConfig is the backend-neutral configuration read from a server
// middleware contract. Zero values retain the documented framework defaults;
// StatusCode applies to HTTP and is ignored by gRPC. Factories must honor these
// defaults and must not retain the configuration after construction.
type CircuitBreakerConfig struct {
	ErrorThreshold float64
	MinRequests    int
	OpenDurationMs int64
	WindowMs       int64
	StatusCode     int
}

// Validate checks values that are independent of the selected backend.
func (c CircuitBreakerConfig) Validate() error {
	if c.ErrorThreshold < 0 || c.ErrorThreshold > 1 {
		return fmt.Errorf("error_threshold must be in (0,1], got %v", c.ErrorThreshold)
	}
	if c.MinRequests < 0 {
		return fmt.Errorf("min_requests must be >= 0, got %d", c.MinRequests)
	}
	if c.OpenDurationMs < 0 || c.OpenDurationMs > math.MaxUint32 {
		return fmt.Errorf("open_duration_ms must fit uint32 and be >= 0, got %d", c.OpenDurationMs)
	}
	if c.WindowMs < 0 || c.WindowMs > math.MaxUint32 {
		return fmt.Errorf("window_ms must fit uint32 and be >= 0, got %d", c.WindowMs)
	}
	if c.StatusCode != 0 && (c.StatusCode < 500 || c.StatusCode > 599) {
		return fmt.Errorf("status_code must be 5xx or 0, got %d", c.StatusCode)
	}
	return nil
}

// CircuitBreakerBackend is the result required by the shared HTTP and gRPC
// chain. Backend construction stays outside bundle so consumers that do not
// enable circuit breaking do not import a concrete implementation.
type CircuitBreakerBackend interface {
	Breaker() circuitbreaker.CircuitBreaker
	StatusCode() int
	Close() error
}

// CircuitBreakerFactory creates a configured backend. Implementations must
// preserve the contract fields' semantics, be safe for concurrent use after
// construction, and return a backend that is closed by the bridge on shutdown.
type CircuitBreakerFactory interface {
	NewCircuitBreaker(CircuitBreakerConfig) (CircuitBreakerBackend, error)
}

// CircuitBreakerFactoryFunc adapts a function to CircuitBreakerFactory.
type CircuitBreakerFactoryFunc func(CircuitBreakerConfig) (CircuitBreakerBackend, error)

// NewCircuitBreaker implements CircuitBreakerFactory.
func (f CircuitBreakerFactoryFunc) NewCircuitBreaker(c CircuitBreakerConfig) (CircuitBreakerBackend, error) {
	return f(c)
}

// CircuitBreakerFromMiddleware constructs an application-level breaker from
// the HTTP contract. A declared circuit breaker requires an explicit factory;
// omitting the optional integration is a startup error instead of a silent
// no-op. A nil middleware or missing segment returns (nil, nil).
func CircuitBreakerFromMiddleware(mw *bootstrapv1.Server_Http_Middleware, factories ...CircuitBreakerFactory) (CircuitBreakerBackend, error) {
	c := mw.GetCircuitBreaker()
	if c == nil {
		return nil, nil
	}
	cfg := CircuitBreakerConfig{
		ErrorThreshold: c.GetErrorThreshold(),
		MinRequests:    int(c.GetMinRequests()),
		OpenDurationMs: c.GetOpenDurationMs(),
		WindowMs:       c.GetWindowMs(),
		StatusCode:     int(c.GetStatusCode()),
	}
	return newCircuitBreaker(cfg, factories)
}

// GRPCCircuitBreakerFromMiddleware constructs a breaker for gRPC unary calls.
// Its HTTP-only status code is unset; open circuits are rendered as UNAVAILABLE.
func GRPCCircuitBreakerFromMiddleware(mw *bootstrapv1.Server_Grpc_Middleware, factories ...CircuitBreakerFactory) (CircuitBreakerBackend, error) {
	c := mw.GetCircuitBreaker()
	if c == nil {
		return nil, nil
	}
	cfg := CircuitBreakerConfig{
		ErrorThreshold: c.GetErrorThreshold(),
		MinRequests:    int(c.GetMinRequests()),
		OpenDurationMs: c.GetOpenDurationMs(),
		WindowMs:       c.GetWindowMs(),
	}
	return newCircuitBreaker(cfg, factories)
}

func newCircuitBreaker(cfg CircuitBreakerConfig, factories []CircuitBreakerFactory) (CircuitBreakerBackend, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if len(factories) != 1 || factories[0] == nil {
		return nil, fmt.Errorf("circuit breaker is configured but no backend factory was supplied; pass a CircuitBreakerFactory")
	}
	backend, err := factories[0].NewCircuitBreaker(cfg)
	if err != nil {
		return nil, err
	}
	if backend == nil {
		return nil, fmt.Errorf("circuit breaker factory returned a nil backend")
	}
	if backend.Breaker() == nil {
		_ = backend.Close()
		return nil, fmt.Errorf("circuit breaker factory returned a backend with a nil breaker")
	}
	return backend, nil
}
