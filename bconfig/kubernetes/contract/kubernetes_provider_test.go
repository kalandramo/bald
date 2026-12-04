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

func TestKubernetesProvider_Unconfigured(t *testing.T) {
	l, closer, err := Provider()(context.Background(), cfgWith(&bootstrapv1.Config{}))
	if err != nil || l != nil || closer != nil {
		t.Fatalf("KubernetesProvider(unconfigured) = (layer=%v, closer!=nil: %t, err=%v), want all nil", l, closer != nil, err)
	}
}

// TestKubernetesProvider_ContractMapping 契约字段映射（惰性建连，构造不触网）。

func TestKubernetesProvider_ContractMapping(t *testing.T) {
	cfg := cfgWith(&bootstrapv1.Config{
		Kubernetes: &bootstrapv1.Config_Kubernetes{
			Namespace:     "ns1",
			ConfigMapName: "app-cm",
			Key:           "app.yaml",
		},
	})
	l, _, err := Provider()(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Provider() = %v", err)
	}
	if _, ok := l.Reader.(bconfig.ValueWatcher); !ok {
		t.Fatal("kubernetes reader does not implement bconfig.ValueWatcher")
	}
	if !l.Watch {
		t.Fatal("layer Watch = false, want true (configmap watch)")
	}
}

// TestVaultProvider_Unconfigured 未配置跳过。
