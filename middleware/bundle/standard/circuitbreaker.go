package bundle

import (
	"fmt"
	"math"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/circuitbreaker"
)

// CircuitBreakerSettings is the protocol-neutral breaker configuration read
// from the bootstrap contract. HTTP response status is kept at the edge.
type CircuitBreakerSettings struct {
	ErrorThreshold float64
	MinRequests    int
	OpenDurationMs int64
	WindowMs       int64
	StatusCode     int
}

// CircuitBreakerFactory constructs an optional breaker backend. Lightweight
// applications leave it unset and pay no backend dependency.
type CircuitBreakerFactory func(CircuitBreakerSettings) (circuitbreaker.CircuitBreaker, error)

func (c CircuitBreakerSettings) Validate() error {
	if c.ErrorThreshold < 0 || c.ErrorThreshold > 1 {
		return fmt.Errorf("circuit_breaker.error_threshold must be in (0,1], got %v", c.ErrorThreshold)
	}
	if c.MinRequests < 0 {
		return fmt.Errorf("circuit_breaker.min_requests must be >= 0, got %d", c.MinRequests)
	}
	if c.OpenDurationMs < 0 || c.OpenDurationMs > math.MaxUint32 {
		return fmt.Errorf("circuit_breaker.open_duration_ms must fit uint32 and be >= 0, got %d", c.OpenDurationMs)
	}
	if c.WindowMs < 0 || c.WindowMs > math.MaxUint32 {
		return fmt.Errorf("circuit_breaker.window_ms must fit uint32 and be >= 0, got %d", c.WindowMs)
	}
	if c.StatusCode != 0 && (c.StatusCode < 500 || c.StatusCode > 599) {
		return fmt.Errorf("circuit_breaker.status_code must be 5xx or 0, got %d", c.StatusCode)
	}
	return nil
}

func CircuitBreakerSettingsFromMiddleware(mw *bootstrapv1.Server_Http_Middleware) (CircuitBreakerSettings, bool, error) {
	if mw == nil || mw.GetCircuitBreaker() == nil {
		return CircuitBreakerSettings{}, false, nil
	}
	c := mw.GetCircuitBreaker()
	settings := CircuitBreakerSettings{ErrorThreshold: c.GetErrorThreshold(), MinRequests: int(c.GetMinRequests()),
		OpenDurationMs: c.GetOpenDurationMs(), WindowMs: c.GetWindowMs(), StatusCode: int(c.GetStatusCode())}
	return settings, true, settings.Validate()
}

func GRPCCircuitBreakerSettingsFromMiddleware(mw *bootstrapv1.Server_Grpc_Middleware) (CircuitBreakerSettings, bool, error) {
	if mw == nil || mw.GetCircuitBreaker() == nil {
		return CircuitBreakerSettings{}, false, nil
	}
	c := mw.GetCircuitBreaker()
	settings := CircuitBreakerSettings{ErrorThreshold: c.GetErrorThreshold(), MinRequests: int(c.GetMinRequests()),
		OpenDurationMs: c.GetOpenDurationMs(), WindowMs: c.GetWindowMs()}
	return settings, true, settings.Validate()
}
