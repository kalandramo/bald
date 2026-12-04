package contract

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// cfgWith 帮助函数：构造只含配置源子配置的契约。
func cfgWith(c *bootstrapv1.Config) *bootstrapv1.BootstrapConfig {
	return &bootstrapv1.BootstrapConfig{Config: c}
}

func TestHttpProvider_Unconfigured(t *testing.T) {
	l, closer, err := Provider()(context.Background(), cfgWith(&bootstrapv1.Config{}))
	if err != nil || l != nil || closer != nil {
		t.Fatalf("HttpProvider(unconfigured) = (layer=%v, closer!=nil: %t, err=%v), want all nil", l, closer != nil, err)
	}
}

// TestHttpProvider_EndToEnd httptest 端到端：字段映射 + 真实拉取 + cleanup。

func TestHttpProvider_EndToEnd(t *testing.T) {
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Token")
		_, _ = w.Write([]byte("log:\n  level: debug"))
	}))
	defer srv.Close()

	cfg := cfgWith(&bootstrapv1.Config{
		Http: &bootstrapv1.Config_Http{
			Url:          srv.URL,
			Headers:      map[string]string{"X-Token": "t1"},
			Format:       "yaml",
			PollInterval: 500,
		},
	})
	l, closer, err := Provider()(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Provider() = %v", err)
	}
	defer closer()

	if l.Format != "yaml" {
		t.Errorf("layer Format = %q, want yaml", l.Format)
	}
	if !l.Watch {
		t.Fatal("layer Watch = false, want true (etag polling)")
	}

	data, err := l.Reader.Load(context.Background(), "")
	if err != nil || string(data) != "log:\n  level: debug" {
		t.Fatalf("Load() = (%q, %v)", data, err)
	}
	if gotHeader != "t1" {
		t.Errorf("X-Token = %q", gotHeader)
	}
}

// TestNacosProvider_Unconfigured 未配置跳过。
