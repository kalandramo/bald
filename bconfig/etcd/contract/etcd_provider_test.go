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

func TestEtcdProvider_Unconfigured(t *testing.T) {
	l, closer, err := Provider()(context.Background(), cfgWith(&bootstrapv1.Config{}))
	if err != nil || l != nil || closer != nil {
		t.Fatalf("EtcdProvider(unconfigured) = (layer=%v, closer!=nil: %t, err=%v), want all nil", l, closer != nil, err)
	}
}

// TestEtcdProvider_ParameterFail 缺 endpoints 报错。

func TestEtcdProvider_ParameterFail(t *testing.T) {
	cfg := cfgWith(&bootstrapv1.Config{Etcd: &bootstrapv1.Config_Etcd{Path: "cfg"}})
	if _, _, err := Provider()(context.Background(), cfg); err == nil {
		t.Fatal("EtcdProvider(no endpoints) = nil error, want error")
	}
}

// TestEtcdProvider_ContractMapping 契约字段 → options 映射（构造期不建连），
// 层参与热更新（reader 实现 ValueWatcher）。

func TestEtcdProvider_ContractMapping(t *testing.T) {
	cfg := cfgWith(&bootstrapv1.Config{
		Etcd: &bootstrapv1.Config_Etcd{
			Endpoints: []string{"e1:2379", "e2:2379"},
			Path:      "cfg/app.yaml",
			Username:  "u",
			Password:  "p",
			Prefix:    true,
		},
	})
	l, closer, err := Provider()(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Provider() = %v", err)
	}
	defer closer()

	if _, ok := l.Reader.(bconfig.ValueWatcher); !ok {
		t.Fatal("etcd reader does not implement bconfig.ValueWatcher")
	}
	if !l.Watch {
		t.Fatal("layer Watch = false, want true (etcd native watch)")
	}
}

// TestConsulProvider_Unconfigured 未配置跳过。
