// Package standard provides Gin HTTP middleware without selecting a circuit
// breaker backend. It owns the common HTTP implementations used by assembly
// and the source-compatible middleware/gin entry points.
//
// Configuration types are shared through aliases in the legacy package, so
// callers can pass existing configurations without conversion. Circuit breaker
// construction remains in middleware/gin until its assembly path is isolated.
package standard
