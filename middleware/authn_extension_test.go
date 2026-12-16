package middleware_test

import (
	"context"
	"errors"
	"testing"

	"github.com/kalandramo/bald-crud/viewer"
	"github.com/kalandramo/bald/authn"
	"github.com/kalandramo/bald/contextx"
	crudmw "github.com/kalandramo/bald/crudbridge/middleware"
	mw "github.com/kalandramo/bald/middleware"
	"google.golang.org/grpc/metadata"
)

type extensionAuthenticator struct{}
type extensionContextKey struct{}

func (extensionAuthenticator) Authenticate(context.Context) (*authn.AuthClaims, error) {
	return &authn.AuthClaims{
		Subject: "user-7", TenantID: "tenant-9", Name: "Ada",
		Scopes: []string{"invoice:read"}, Roles: []string{"billing"},
	}, nil
}

func (extensionAuthenticator) AuthenticateToken(string) (*authn.AuthClaims, error) {
	return nil, errors.New("unused")
}

func authnContext() context.Context {
	tr := mw.NewTransporter(mw.KindGRPC, "/test.Service/Call", "",
		mw.NewMetadataHeader(metadata.Pairs("authorization", "Bearer valid")),
		mw.NewMetadataHeader(metadata.MD{}))
	return mw.NewServerContext(context.Background(), tr)
}

func TestAuthnViewerIsExplicitOptIn(t *testing.T) {
	for _, tc := range []struct {
		name       string
		opts       []mw.AuthnOption
		wantViewer bool
	}{
		{name: "legacy bundle default", wantViewer: true},
		{name: "viewer adapter", opts: []mw.AuthnOption{crudmw.AuthnWithViewer()}, wantViewer: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got context.Context
			handler := mw.Authn(extensionAuthenticator{}, tc.opts...)(func(ctx context.Context, _ interface{}) (interface{}, error) {
				got = ctx
				return nil, nil
			})
			if _, err := handler(authnContext(), nil); err != nil {
				t.Fatal(err)
			}
			if contextx.TenantIDFromContext(got) != "tenant-9" {
				t.Fatalf("core tenant identity = %q", contextx.TenantIDFromContext(got))
			}
			_, hasViewer := viewer.FromContext(got)
			if hasViewer != tc.wantViewer {
				t.Fatalf("viewer present = %t, want %t", hasViewer, tc.wantViewer)
			}
		})
	}
}

func TestAuthnWithContextEnricherRunsAfterCoreIdentity(t *testing.T) {
	called := false
	opt := mw.AuthnWithContextEnricher(func(ctx context.Context, claims *authn.AuthClaims) context.Context {
		called = true
		if claims.Subject != "user-7" || contextx.TenantIDFromContext(ctx) != "tenant-9" {
			t.Fatal("enricher ran before core identity was installed")
		}
		return context.WithValue(ctx, extensionContextKey{}, "extended")
	})
	handler := mw.Authn(extensionAuthenticator{}, opt)(func(ctx context.Context, _ interface{}) (interface{}, error) {
		if ctx.Value(extensionContextKey{}) != "extended" {
			t.Fatal("enriched context was not passed downstream")
		}
		return nil, nil
	})
	if _, err := handler(authnContext(), nil); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("enricher was not called")
	}
}
