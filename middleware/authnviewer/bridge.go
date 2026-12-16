// Package authnviewer connects authenticated claims to bald-crud's optional
// viewer context. Import it only when that integration is used.
package authnviewer

import (
	"context"

	"github.com/kalandramo/bald/authn"
	"github.com/kalandramo/bald/contextx"
	"github.com/kalandramo/bald/crudbridge"
	standardbundle "github.com/kalandramo/bald/middleware/bundle/standard"
)

// BundleOption enables the historical claims-to-viewer bridge in the
// lightweight bundle. The standard bundle does not add viewer by default.
func BundleOption() standardbundle.Option {
	return standardbundle.WithAuthClaimsEnricher(func(ctx context.Context, claims *authn.AuthClaims) context.Context {
		return crudbridge.InjectViewerFromIdentity(ctx, claims.Subject, claims.TenantID,
			contextx.TraceIDFromContext(ctx), claims.Scopes, claims.Roles, claims.Platform)
	})
}
