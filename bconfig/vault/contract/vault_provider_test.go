package contract

import (
	"context"
	stdjson "encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// cfgWith 帮助函数：构造只含配置源子配置的契约。
func cfgWith(c *bootstrapv1.Config) *bootstrapv1.BootstrapConfig {
	return &bootstrapv1.BootstrapConfig{Config: c}
}

func TestVaultProvider_Unconfigured(t *testing.T) {
	l, closer, err := Provider()(context.Background(), cfgWith(&bootstrapv1.Config{}))
	if err != nil || l != nil || closer != nil {
		t.Fatalf("VaultProvider(unconfigured) = (layer=%v, closer!=nil: %t, err=%v), want all nil", l, closer != nil, err)
	}
}

// TestVaultProvider_ParameterFail 缺 path 报错。

func TestVaultProvider_ParameterFail(t *testing.T) {
	cfg := cfgWith(&bootstrapv1.Config{
		Vault: &bootstrapv1.Config_Vault{Address: "http://127.0.0.1:1"},
	})
	if _, _, err := Provider()(context.Background(), cfg); err == nil {
		t.Fatal("VaultProvider(no path) = nil error, want error")
	}
}

// TestVaultProvider_EndToEnd httptest 端到端：契约 → provider → Load 全链路。

func TestVaultProvider_EndToEnd(t *testing.T) {
	var content atomic.Pointer[[]byte]
	v := []byte("log:\n  level: debug")
	content.Store(&v)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		b, _ := stdjson.Marshal(string(*content.Load()))
		_, _ = w.Write([]byte(`{"data":{"data":{"content":` + string(b) + `},"metadata":{}}}`))
	}))
	defer srv.Close()

	cfg := cfgWith(&bootstrapv1.Config{
		Vault: &bootstrapv1.Config_Vault{
			Address:      srv.URL,
			Token:        "root",
			Path:         "secret/data/app",
			DataKey:      "content",
			PollInterval: 500,
		},
	})
	l, _, err := Provider()(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Provider() = %v", err)
	}

	data, err := l.Reader.Load(context.Background(), "")
	if err != nil || string(data) != "log:\n  level: debug" {
		t.Fatalf("Load() = (%q, %v)", data, err)
	}
	if !l.Watch {
		t.Fatal("layer Watch = false, want true (polling)")
	}
}
