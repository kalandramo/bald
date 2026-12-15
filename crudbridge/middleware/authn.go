// Package middleware adapts authenticated claims to the optional CRUD viewer
// context. Import this package only when handlers consume bald-crud/viewer.
package middleware

import (
	"context"

	"github.com/kalandramo/bald/authn"
	"github.com/kalandramo/bald/contextx"
	"github.com/kalandramo/bald/crudbridge"
	mw "github.com/kalandramo/bald/middleware"
)

// AuthnWithViewer returns an authentication option that projects validated
// claims into bald-crud/viewer. The default middleware does not add viewer to
// the consumer dependency closure.
func AuthnWithViewer() mw.AuthnOption {
	return mw.AuthnWithContextEnricher(func(ctx context.Context, claims *authn.AuthClaims) context.Context {
		return crudbridge.InjectViewerFromIdentity(ctx,
			claims.Subject, claims.TenantID,
			contextx.TraceIDFromContext(ctx), claims.Scopes, claims.Roles, claims.Platform)
	})
}
