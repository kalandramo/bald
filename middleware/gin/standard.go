// Package gin retains the existing Gin middleware API, including Sentinel
// circuit breaker construction. Common HTTP middleware delegates to standard
// so assembly can consume those handlers without importing a breaker backend.
package gin

import (
	"github.com/gin-gonic/gin"

	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/middleware/gin/standard"
)

// CORSConfig configures the shared HTTP CORS middleware.
type CORSConfig = standard.CORSConfig

// RecoveryConfig configures HTTP panic recovery.
type RecoveryConfig = standard.RecoveryConfig

// RequestIDConfig configures the request ID header.
type RequestIDConfig = standard.RequestIDConfig

// TimeoutConfig configures the shared buffered HTTP timeout middleware.
type TimeoutConfig = standard.TimeoutConfig

// TraceInjectionMode selects the response trace header format.
type TraceInjectionMode = standard.TraceInjectionMode

// ObservabilityOptions configures HTTP tracing and request logs.
type ObservabilityOptions = standard.ObservabilityOptions

// Option configures Observability.
type Option = standard.Option

// Existing header names, trace modes and timeout defaults retain their values.
const (
	TraceParentHeaderKey = standard.TraceParentHeaderKey
	TraceIDHeaderKey     = standard.TraceIDHeaderKey
	RequestIDHeaderKey   = standard.RequestIDHeaderKey
	TraceStateHeaderKey  = standard.TraceStateHeaderKey

	InjectW3CTraceContext = standard.InjectW3CTraceContext
	InjectTraceIDOnly     = standard.InjectTraceIDOnly
	InjectBoth            = standard.InjectBoth
	InjectNone            = standard.InjectNone

	DefaultTimeoutStatusCode = standard.DefaultTimeoutStatusCode
	DefaultMaxBufferBytes    = standard.DefaultMaxBufferBytes
)

// DefaultCORS returns the existing wildcard-origin defaults.
func DefaultCORS() *CORSConfig { return standard.DefaultCORS() }

// CORS handles allowed origins and OPTIONS preflight requests.
func CORS(config *CORSConfig) gin.HandlerFunc { return standard.CORS(config) }

// Recovery recovers handler panics and renders the configured HTTP response.
func Recovery(cfg ...RecoveryConfig) gin.HandlerFunc { return standard.Recovery(cfg...) }

// RequestIDMiddleware reads or creates the configured request ID.
func RequestIDMiddleware(cfg ...RequestIDConfig) gin.HandlerFunc {
	return standard.RequestIDMiddleware(cfg...)
}

// Secure sets the existing HTTP security headers.
func Secure() gin.HandlerFunc { return standard.Secure() }

// Timeout applies the shared buffering, streaming and deadline behavior.
func Timeout(cfg TimeoutConfig) gin.HandlerFunc { return standard.Timeout(cfg) }

// Tracing attaches trace identity without writing request logs.
func Tracing() gin.HandlerFunc { return standard.Tracing() }

// WithLogger supplies an explicit request logger.
func WithLogger(logger log.Logger) Option { return standard.WithLogger(logger) }

// WithSkipMetrics skips the existing health and metrics endpoint patterns.
func WithSkipMetrics() Option { return standard.WithSkipMetrics() }

// WithSkipPaths appends request-log exclusion patterns.
func WithSkipPaths(paths ...string) Option { return standard.WithSkipPaths(paths...) }

// Observability attaches HTTP trace identity and request logging.
func Observability(opts ...Option) gin.HandlerFunc { return standard.Observability(opts...) }
