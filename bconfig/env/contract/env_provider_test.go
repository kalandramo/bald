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

func TestEnvProvider(t *testing.T) {
	t.Setenv("BOOTSTRAP_TEST_DEFAULT", "from-env")
	cfg := cfgWith(&bootstrapv1.Config{
		Env: &bootstrapv1.Config_Env{
			Prefix: "BOOTSTRAP_TEST_",
			Key:    "DEFAULT",
		},
	})

	p := Provider()
	l, closer, err := p(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Provider() = %v, want nil", err)
	}
	if closer != nil {
		t.Fatal("EnvProvider closer != nil, want nil (env holds no resources)")
	}
	if l.Name != "" {
		t.Fatalf("layer Name = %q, want empty (Build fills registered name)", l.Name)
	}

	data, err := l.Reader.Load(context.Background(), "")
	if err != nil || string(data) != "from-env" {
		t.Fatalf("Load() = (%q, %v), want (%q, nil)", data, err, "from-env")
	}
}

func TestEnvProvider_Unconfigured(t *testing.T) {
	p := Provider()
	l, closer, err := p(context.Background(), cfgWith(&bootstrapv1.Config{}))
	if err != nil || l != nil || closer != nil {
		t.Fatalf("EnvProvider(unconfigured) = (layer=%v, closer!=nil: %t, err=%v), want all nil", l, closer != nil, err)
	}
}
