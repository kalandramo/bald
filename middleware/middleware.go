// Package middleware exposes the stable cross-transport middleware API.
//
// Implementations live in internal/core so the optional integrations in this
// compatibility package do not become dependencies of the lightweight bundle.
package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kalandramo/bald/audit"
	"github.com/kalandramo/bald/authn"
	"github.com/kalandramo/bald/authz"
	"github.com/kalandramo/bald/circuitbreaker"
	"github.com/kalandramo/bald/contextx"
	"github.com/kalandramo/bald/crudbridge"
	"github.com/kalandramo/bald/log"
	mwcore "github.com/kalandramo/bald/middleware/internal/core"
	"github.com/kalandramo/bald/ratelimit"
	"github.com/kalandramo/bald/requestmetrics"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	TraceParentHeaderKey = mwcore.TraceParentHeaderKey
	TraceIDHeaderKey     = mwcore.TraceIDHeaderKey
	RequestIDHeaderKey   = mwcore.RequestIDHeaderKey
	TraceStateHeaderKey  = mwcore.TraceStateHeaderKey
	ReasonRateLimited    = mwcore.ReasonRateLimited
)

type (
	AuditOption          = mwcore.AuditOption
	AuthnOption          = mwcore.AuthnOption
	AuthzOption          = mwcore.AuthzOption
	CircuitBreakerOption = mwcore.CircuitBreakerOption
	Handler              = mwcore.Handler
	Header               = mwcore.Header
	Kind                 = mwcore.Kind
	MessageValidator     = mwcore.MessageValidator
	Middleware           = mwcore.Middleware
	ObservabilityOption  = mwcore.ObservabilityOption
	RequestDefaulter     = mwcore.RequestDefaulter
	RequestIDConfig      = mwcore.RequestIDConfig
	TraceInjectionMode   = mwcore.TraceInjectionMode
	TransportOption      = mwcore.TransportOption
	Transporter          = mwcore.Transporter
)

const (
	KindHTTP              = mwcore.KindHTTP
	KindGRPC              = mwcore.KindGRPC
	InjectW3CTraceContext = mwcore.InjectW3CTraceContext
	InjectTraceIDOnly     = mwcore.InjectTraceIDOnly
	InjectBoth            = mwcore.InjectBoth
	InjectNone            = mwcore.InjectNone
)

func AuditWithActionResolver(fn authz.ActionResolver) AuditOption {
	return mwcore.AuditWithActionResolver(fn)
}
func AuditWithAuditor(a audit.Auditor) AuditOption             { return mwcore.AuditWithAuditor(a) }
func AuditWithMetrics(rec requestmetrics.Recorder) AuditOption { return mwcore.AuditWithMetrics(rec) }
func AuditWithObjectResolver(fn authz.ObjectResolver) AuditOption {
	return mwcore.AuditWithObjectResolver(fn)
}
func AuditWithSubjectResolver(fn func(context.Context, string) string) AuditOption {
	return mwcore.AuditWithSubjectResolver(fn)
}
func AuthnWithAuditor(a audit.Auditor) AuthnOption { return mwcore.AuthnWithAuditor(a) }
func AuthnWithContextEnricher(fn func(context.Context, *authn.AuthClaims) context.Context) AuthnOption {
	return mwcore.AuthnWithContextEnricher(fn)
}
func WithActionResolver(fn authz.ActionResolver) AuthzOption { return mwcore.WithActionResolver(fn) }
func WithObjectResolver(fn authz.ObjectResolver) AuthzOption { return mwcore.WithObjectResolver(fn) }
func WithSubjectResolver(fn func(context.Context, string) string) AuthzOption {
	return mwcore.WithSubjectResolver(fn)
}
func WithOpenCode(code uint32) CircuitBreakerOption { return mwcore.WithOpenCode(code) }

func GinHandler(m Middleware) gin.HandlerFunc { return mwcore.GinHandler(m) }
func InjectTrace(mode TraceInjectionMode, customTraceHeader string, spanCtx trace.SpanContext, set func(string, string)) {
	mwcore.InjectTrace(mode, customTraceHeader, spanCtx, set)
}
func IsFailureCode(code uint32) bool                   { return mwcore.IsFailureCode(code) }
func LogTraceIDs(ctx context.Context) (string, string) { return mwcore.LogTraceIDs(ctx) }
func MatchWildcard(text, pattern string) bool          { return mwcore.MatchWildcard(text, pattern) }
func NewServerContext(ctx context.Context, tr Transporter) context.Context {
	return mwcore.NewServerContext(ctx, tr)
}
func ReleaseTransporter(t Transporter) { mwcore.ReleaseTransporter(t) }
func StreamServerInterceptor(m Middleware) grpc.StreamServerInterceptor {
	return mwcore.StreamServerInterceptor(m)
}
func UnaryServerInterceptor(m Middleware) grpc.UnaryServerInterceptor {
	return mwcore.UnaryServerInterceptor(m)
}
func FromGin(h gin.HandlerFunc) Handler                         { return mwcore.FromGin(h) }
func NewHTTPHeader(h http.Header) Header                        { return mwcore.NewHTTPHeader(h) }
func NewMetadataHeader(md metadata.MD) Header                   { return mwcore.NewMetadataHeader(md) }
func FromServerContext(ctx context.Context) (Transporter, bool) { return mwcore.FromServerContext(ctx) }
func NewTransporter(kind Kind, operation, endpoint string, reqHeader, replyHeader Header, opts ...TransportOption) Transporter {
	return mwcore.NewTransporter(kind, operation, endpoint, reqHeader, replyHeader, opts...)
}
func WithHTTPRequest(method, route, path, protocol string) TransportOption {
	return mwcore.WithHTTPRequest(method, route, path, protocol)
}

func Audit(opts ...AuditOption) Middleware                     { return mwcore.Audit(opts...) }
func Authz(a authz.Authorizer, opts ...AuthzOption) Middleware { return mwcore.Authz(a, opts...) }
func CircuitBreaker(cb circuitbreaker.CircuitBreaker, opts ...CircuitBreakerOption) Middleware {
	return mwcore.CircuitBreaker(cb, opts...)
}
func Chain(outer Middleware, others ...Middleware) Middleware { return mwcore.Chain(outer, others...) }
func Defaulter() Middleware                                   { return mwcore.Defaulter() }
func Observability(opts ...ObservabilityOption) Middleware    { return mwcore.Observability(opts...) }
func Passthrough() Middleware                                 { return mwcore.Passthrough() }
func RateLimit(l ratelimit.Limiter, wait bool) Middleware     { return mwcore.RateLimit(l, wait) }
func Recovery() Middleware                                    { return mwcore.Recovery() }
func RequestID(cfg ...RequestIDConfig) Middleware             { return mwcore.RequestID(cfg...) }
func Timeout(d time.Duration) Middleware                      { return mwcore.Timeout(d) }
func Validator(validate MessageValidator) Middleware          { return mwcore.Validator(validate) }
func ObservabilityWithDisableBodyLog(disable bool) ObservabilityOption {
	return mwcore.ObservabilityWithDisableBodyLog(disable)
}
func ObservabilityWithLogger(l log.Logger) ObservabilityOption {
	return mwcore.ObservabilityWithLogger(l)
}
func ObservabilityWithSkip(fn func(Transporter) bool) ObservabilityOption {
	return mwcore.ObservabilityWithSkip(fn)
}
func ObservabilityWithStream() ObservabilityOption { return mwcore.ObservabilityWithStream() }
func ObservabilityWithTraceInjection(mode TraceInjectionMode, customHeader string) ObservabilityOption {
	return mwcore.ObservabilityWithTraceInjection(mode, customHeader)
}
func ObservabilityWithTracer(t trace.Tracer) ObservabilityOption {
	return mwcore.ObservabilityWithTracer(t)
}

// Authn preserves the historical identity-to-viewer bridge. New lightweight
// assembly can use internal/mwcore.Authn without linking the optional CRUD module.
func Authn(a authn.Authenticator, opts ...AuthnOption) Middleware {
	base := mwcore.Authn(a, opts...)
	return func(next Handler) Handler {
		return base(func(ctx context.Context, req any) (any, error) {
			if claims := authn.AuthClaimsFromContext(ctx); claims != nil {
				ctx = crudbridge.InjectViewerFromIdentity(ctx, claims.Subject, claims.TenantID,
					contextx.TraceIDFromContext(ctx), claims.Scopes, claims.Roles, claims.Platform)
			}
			return next(ctx, req)
		})
	}
}
