// codecs_wiring_test.go 钉住「作用域表接上 contract」（ADR-0004 一期）：
// WithCodecs 写进 providerConfig；asynq 的 codec 决策在 Provider 闭包里
// （段名 > 解析器 > 默认 json），因此这里验的是「表被带上了」。
package contract

import (
	"testing"

	"github.com/kalandramo/bald/encoding"
)

func TestWithCodecs_RecordsRegistry(t *testing.T) {
	reg := encoding.NewRegistry()
	c := &providerConfig{}
	WithCodecs(reg)(c)
	if c.codecs != reg {
		t.Fatalf("providerConfig.codecs = %p, want %p", c.codecs, reg)
	}
	// nil 表语义：不配置时与旧行为一致（回退包级默认表）。
	c2 := &providerConfig{}
	WithCodecs(nil)(c2)
	if c2.codecs != nil {
		t.Fatalf("codecs = %p, want nil for explicit nil registry", c2.codecs)
	}
}
