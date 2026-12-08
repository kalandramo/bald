// codecs_wiring_test.go 钉住「作用域表接上 contract」（ADR-0004 一期）：
// r 非 nil 时 buildOpts 必须多注入一个 codec 选项；r 为 nil 时与旧行为同形。
package contract

import (
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/encoding"
)

func TestBuildOpts_CarriesScopeCodec(t *testing.T) {
	sec := &bootstrapv1.Server_Websocket{Addr: "127.0.0.1:19821"}
	without, err := buildOpts(sec, nil)
	if err != nil {
		t.Fatalf("buildOpts(nil): %v", err)
	}
	withReg, err := buildOpts(sec, encoding.NewRegistry())
	if err != nil {
		t.Fatalf("buildOpts(registry): %v", err)
	}
	if len(withReg) != len(without)+1 {
		t.Fatalf("len = %d with scope registry, want %d (exactly one codec option added)",
			len(withReg), len(without)+1)
	}
}
