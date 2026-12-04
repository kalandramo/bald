package contract

import (
	"context"
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/bconfig"
)

// cfgWith 帮助函数：构造只含配置源子配置的契约。
func cfgWith(c *bootstrapv1.Config) *bootstrapv1.BootstrapConfig {
	return &bootstrapv1.BootstrapConfig{Config: c}
}

func TestNacosProvider_Unconfigured(t *testing.T) {
	l, closer, err := Provider()(context.Background(), cfgWith(&bootstrapv1.Config{}))
	if err != nil || l != nil || closer != nil {
		t.Fatalf("NacosProvider(unconfigured) = (layer=%v, closer!=nil: %t, err=%v), want all nil", l, closer != nil, err)
	}
}

// TestNacosProvider_ParameterFail 缺 server_addrs 报错（惰性建连，构造不触网）。

func TestNacosProvider_ParameterFail(t *testing.T) {
	cfg := cfgWith(&bootstrapv1.Config{
		Nacos: &bootstrapv1.Config_Nacos{DataId: "bootstrap.yaml", Group: "g"},
	})
	if _, _, err := Provider()(context.Background(), cfg); err == nil {
		t.Fatal("NacosProvider(no server addrs) = nil error, want error")
	}
}

// TestNacosProvider_ContractMapping 契约字段 → options 映射 + Format 透传。

func TestNacosProvider_ContractMapping(t *testing.T) {
	cfg := cfgWith(&bootstrapv1.Config{
		Nacos: &bootstrapv1.Config_Nacos{
			ServerAddrs: []string{"nacos:8848"},
			Namespace:   "ns1",
			Group:       "g1",
			DataId:      "app.yaml",
			Format:      "yaml",
		},
	})
	l, _, err := Provider()(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Provider() = %v", err)
	}
	if l.Format != "yaml" {
		t.Errorf("layer Format = %q, want yaml", l.Format)
	}
	if _, ok := l.Reader.(bconfig.ValueWatcher); !ok {
		t.Fatal("nacos reader does not implement bconfig.ValueWatcher")
	}
	if !l.Watch {
		t.Fatal("layer Watch = false, want true (nacos ListenConfig)")
	}
}

// TestKubernetesProvider_Unconfigured 未配置跳过。
