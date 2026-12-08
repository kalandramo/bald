// codecs_wiring_test.go 钉住「作用域表接上 contract」（ADR-0004 一期）。
package contract

import (
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/encoding"
)

func TestBuildOpts_CarriesScopeCodec(t *testing.T) {
	sec := &bootstrapv1.Server_Sse{Addr: "127.0.0.1:19822"}
	without := len(buildOpts(sec, nil))
	withReg := len(buildOpts(sec, encoding.NewRegistry()))
	if withReg != without+1 {
		t.Fatalf("len = %d with scope registry, want %d (exactly one codec option added)", withReg, without)
	}
}
