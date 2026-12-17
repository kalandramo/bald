package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kalandramo/bald-crud/viewer"
	"github.com/kalandramo/bald/authn"
)

type compatibilityAuthenticator struct{}

func (compatibilityAuthenticator) Authenticate(context.Context) (*authn.AuthClaims, error) {
	return &authn.AuthClaims{Subject: "user-1", TenantID: "tenant-1"}, nil
}

func (compatibilityAuthenticator) AuthenticateToken(string) (*authn.AuthClaims, error) {
	return &authn.AuthClaims{Subject: "user-1", TenantID: "tenant-1"}, nil
}

func TestLegacyAuthnStillInjectsCRUDViewer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(GinHandler(Authn(compatibilityAuthenticator{})))
	var present bool
	router.GET("/", func(c *gin.Context) {
		_, present = viewer.FromContext(c.Request.Context())
		c.Status(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token")
	router.ServeHTTP(httptest.NewRecorder(), req)
	if !present {
		t.Fatal("legacy middleware.Authn stopped injecting CRUD viewer")
	}
}

func TestLegacyTraceAPIStillAvailable(t *testing.T) {
	if KindGRPC.String() != "gRPC" || KindHTTP.String() != "HTTP" {
		t.Fatalf("legacy Kind.String API changed: %q / %q", KindGRPC.String(), KindHTTP.String())
	}
	if TraceIDHeaderKey != "X-Trace-Id" || RequestIDHeaderKey != "X-Request-Id" || TraceStateHeaderKey != "tracestate" {
		t.Fatalf("legacy trace header API changed: %q / %q / %q", TraceIDHeaderKey, RequestIDHeaderKey, TraceStateHeaderKey)
	}
}
