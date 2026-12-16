package bundle_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kalandramo/bald-crud/viewer"
	"github.com/kalandramo/bald/authn"
	"github.com/kalandramo/bald/middleware/authnviewer"
	standard "github.com/kalandramo/bald/middleware/bundle/standard"
)

type viewerTestAuthenticator struct{}

func (viewerTestAuthenticator) Authenticate(context.Context) (*authn.AuthClaims, error) {
	return &authn.AuthClaims{Subject: "user-1", TenantID: "tenant-1"}, nil
}

func (viewerTestAuthenticator) AuthenticateToken(string) (*authn.AuthClaims, error) {
	return &authn.AuthClaims{Subject: "user-1", TenantID: "tenant-1"}, nil
}

func requestHasViewer(t *testing.T, opts ...standard.Option) bool {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(standard.New(append([]standard.Option{standard.Authn(viewerTestAuthenticator{})}, opts...)...).Gin()...)
	var present bool
	router.GET("/", func(c *gin.Context) {
		_, present = viewer.FromContext(c.Request.Context())
		c.Status(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token")
	router.ServeHTTP(httptest.NewRecorder(), req)
	return present
}

func TestViewerBridgeIsOptInOnStandardBundle(t *testing.T) {
	if requestHasViewer(t) {
		t.Fatal("standard bundle injected CRUD viewer without explicit option")
	}
	if !requestHasViewer(t, authnviewer.BundleOption()) {
		t.Fatal("explicit viewer option did not inject CRUD viewer")
	}
}
