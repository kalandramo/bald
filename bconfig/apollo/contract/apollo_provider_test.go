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

func TestApolloProvider_Unconfigured(t *testing.T) {
	l, closer, err := Provider()(context.Background(), cfgWith(&bootstrapv1.Config{}))
	if err != nil || l != nil || closer != nil {
		t.Fatalf("ApolloProvider(unconfigured) = (layer=%v, closer!=nil: %t, err=%v), want all nil", l, closer != nil, err)
	}
}

// TestApolloProvider_ParameterFail 缺 appid 报错（不触网）。

func TestApolloProvider_ParameterFail(t *testing.T) {
	cfg := cfgWith(&bootstrapv1.Config{
		Apollo: &bootstrapv1.Config_Apollo{Endpoint: "http://apollo:8080", Namespace: "app"},
	})
	if _, _, err := Provider()(context.Background(), cfg); err == nil {
		t.Fatal("ApolloProvider(no appid) = nil error, want error")
	}
}

// TestHttpProvider_Unconfigured 未配置跳过。
