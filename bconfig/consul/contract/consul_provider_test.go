package contract

import (
	"context"
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// cfgWith 帮助函数：构造只含配置源子配置的契约。
func cfgWith(c *bootstrapv1.Config) *bootstrapv1.BootstrapConfig {
	return &bootstrapv1.BootstrapConfig{Config: c}
}

func TestConsulProvider_Unconfigured(t *testing.T) {
	l, closer, err := Provider()(context.Background(), cfgWith(&bootstrapv1.Config{}))
	if err != nil || l != nil || closer != nil {
		t.Fatalf("ConsulProvider(unconfigured) = (layer=%v, closer!=nil: %t, err=%v), want all nil", l, closer != nil, err)
	}
}

// TestConsulProvider_Build 自建构造成功（懒连接）+ Watch 语义。

func TestConsulProvider_Build(t *testing.T) {
	cfg := cfgWith(&bootstrapv1.Config{
		Consul: &bootstrapv1.Config_Consul{
			Address: "127.0.0.1:1",
			Path:    "cfg/app.yaml",
			Token:   "tok",
			Scheme:  "http",
		},
	})
	l, _, err := Provider()(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Provider() = %v", err)
	}
	if !l.Watch {
		t.Fatal("layer Watch = false, want true (consul watch plan)")
	}
}

// TestApolloProvider_Unconfigured 未配置跳过。
