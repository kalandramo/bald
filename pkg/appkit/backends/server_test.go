package backends

import (
	"context"
	"net/http"
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/transport"
)

// TestServerProviders_SkipWithoutCapability 钉两个内置面 Provider 的零能力
// 声明语义：WithHTTP/WithGRPC 缺席时 Build 产零产物（合法跳过）。
func TestServerProviders_SkipWithoutCapability(t *testing.T) {
	scope := api.ApplyScope{
		Config: &bootstrapv1.BootstrapConfig{Server: &bootstrapv1.Server{}},
		Decl:   &api.Decl{},
	}
	if p, _, err := StandardHTTPProvider().Build(context.Background(), scope, api.Node{}); err != nil || p.Entries() != 0 {
		t.Fatalf("http without capability: (%+v, %v), want empty", p, err)
	}
	if p, _, err := StandardGRPCProvider().Build(context.Background(), scope, api.Node{}); err != nil || p.Entries() != 0 {
		t.Fatalf("grpc without capability: (%+v, %v), want empty", p, err)
	}
}

// TestServerProviders_BuildWithCapability 构造面：产物一条服务器条目且
// StdDefault 标记成立（引擎段归属判据依赖它）。
func TestServerProviders_BuildWithCapability(t *testing.T) {
	cfg := &bootstrapv1.BootstrapConfig{
		Server: &bootstrapv1.Server{Http: &bootstrapv1.Server_Http{Addr: "127.0.0.1:0"}},
	}
	d := &api.Decl{HTTPHandler: http.NewServeMux()}
	p, _, err := StandardHTTPProvider().Build(context.Background(), api.ApplyScope{Config: cfg, Decl: d}, api.Node{})
	if err != nil {
		t.Fatalf("http build: %v", err)
	}
	if p.Entries() != 1 {
		t.Fatalf("entries = %d, want 1", p.Entries())
	}
	// 值是 []transport.Server（引擎 storeServerProduct 的输入形状）；
	// 监听面资源归 server 自身 Stop，cleanup 允许为 nil。
	if _, ok := api.ProductValue(p.List()[0]).([]transport.Server); !ok {
		t.Fatalf("product value type = %T, want []transport.Server", api.ProductValue(p.List()[0]))
	}
	if _, isStd := StandardHTTPProvider().(api.StdBackend); !isStd {
		t.Fatal("StandardHTTPProvider must carry api.StdBackend")
	}
	if _, isStd := StandardGRPCProvider().(api.StdBackend); !isStd {
		t.Fatal("StandardGRPCProvider must carry api.StdBackend")
	}
}
