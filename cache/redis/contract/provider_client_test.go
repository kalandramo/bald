package contract

// provider_client_test.go —— 端到端钉子：业务经
// AppProvider 产物（map[string]any{"redis": *rediscache.Cache}）取原生
// go-redis client，且拿到的是 Provider 自建、cleanup 负责关闭的**同一实例**
// ——cleanup 之后经同一句柄操作即报 closed。

import (
	"context"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"

	rediscache "github.com/kalandramo/bald/cache/redis"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

func TestAppProvider_ProductExposesNativeClient(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	scope := api.ApplyScope{Config: &bootstrapv1.BootstrapConfig{
		Cache: &bootstrapv1.Cache{
			Redis: &bootstrapv1.Cache_Redis{Addr: mr.Addr()},
		},
	}}
	product, cleanup, err := AppProvider().Build(context.Background(), scope, api.Node{})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if product.Entries() != 1 {
		t.Fatalf("product entries = %d, want 1", product.Entries())
	}
	e := product.List()[0]
	if api.ProductKey(e) != "cache.redis" {
		t.Fatalf("product key = %q, want cache.redis", api.ProductKey(e))
	}
	rc, ok := api.ProductValue(e).(*rediscache.Cache)
	if !ok {
		t.Fatalf("product value type = %T, want *rediscache.Cache", api.ProductValue(e))
	}

	ctx := context.Background()
	rdb := rc.Client()
	if rdb == nil {
		t.Fatal("Client() = nil, want the provider-built native client")
	}
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Fatalf("Ping via native client: %v", err)
	}

	if err := cleanup(ctx); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if err := rdb.Ping(ctx).Err(); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("after cleanup Ping err = %v, want closed (same instance the cleanup owns)", err)
	}
}

// 注入 client：Provider 不建连、不校验地址，只应用契约 key_prefix；cleanup
// 为空，注入实例仍可用（所有权归调用方）。
func TestAppProvider_WithClient(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	rdb := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	scope := api.ApplyScope{Config: &bootstrapv1.BootstrapConfig{
		Cache: &bootstrapv1.Cache{
			Redis: &bootstrapv1.Cache_Redis{KeyPrefix: "injected:"},
		},
	}}
	product, cleanup, err := AppProvider(WithClient(rdb)).Build(context.Background(), scope, api.Node{})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if cleanup != nil {
		t.Fatal("cleanup should be nil for injected client (caller owns it)")
	}
	if product.Entries() != 1 {
		t.Fatalf("product entries = %d, want 1", product.Entries())
	}
	e := product.List()[0]
	if api.ProductKey(e) != "cache.redis" {
		t.Fatalf("product key = %q, want cache.redis", api.ProductKey(e))
	}
	rc, ok := api.ProductValue(e).(*rediscache.Cache)
	if !ok {
		t.Fatalf("product value type = %T, want *rediscache.Cache", api.ProductValue(e))
	}
	if rc.Client() != rdb {
		t.Fatal("Client() should return the injected instance")
	}
	ctx := context.Background()
	if err := rc.Set(ctx, "k", []byte("v"), 0); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if !mr.Exists("injected:k") {
		t.Fatal("contract key_prefix should apply to the injected client")
	}
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Fatalf("injected client should stay open: %v", err)
	}
}
