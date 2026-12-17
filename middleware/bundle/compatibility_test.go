package bundle_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kalandramo/bald-crud/viewer"
	"github.com/kalandramo/bald/authn"
	legacy "github.com/kalandramo/bald/middleware/bundle"
)

type legacyViewerAuthenticator struct{}

// Keep the original bundle surface checked through its compatibility facade.
func TestLegacyBundleAPISurface(t *testing.T) {
	b := legacy.New(legacy.Public())
	_ = b.Gin()
	_ = b.GRPCChain()
	_ = b.GRPCInterceptors()
	_ = b.GRPCStreamInterceptors()
	if err := b.Verify(); err != nil {
		t.Fatalf("legacy Bundle.Verify: %v", err)
	}
	if err := b.Close(); err != nil {
		t.Fatalf("legacy Bundle.Close: %v", err)
	}
	if err := (legacy.CircuitBreakerConfig{}).Validate(); err != nil {
		t.Fatalf("legacy CircuitBreakerConfig.Validate: %v", err)
	}
}

func (legacyViewerAuthenticator) Authenticate(context.Context) (*authn.AuthClaims, error) {
	return &authn.AuthClaims{Subject: "user-1", TenantID: "tenant-1"}, nil
}

func (legacyViewerAuthenticator) AuthenticateToken(string) (*authn.AuthClaims, error) {
	return &authn.AuthClaims{Subject: "user-1", TenantID: "tenant-1"}, nil
}

func TestLegacyBundleStillInjectsCRUDViewer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(legacy.New(legacy.Authn(legacyViewerAuthenticator{})).Gin()...)
	var present bool
	router.GET("/", func(c *gin.Context) {
		_, present = viewer.FromContext(c.Request.Context())
		c.Status(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token")
	router.ServeHTTP(httptest.NewRecorder(), req)
	if !present {
		t.Fatal("legacy middleware/bundle.New stopped injecting CRUD viewer")
	}
}
