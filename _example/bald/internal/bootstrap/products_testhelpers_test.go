package bootstrap

import (
	"testing"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

func hashPlanT(t *testing.T, p *api.Plan) string {
	t.Helper()
	h, err := p.Hash()
	if err != nil {
		t.Fatalf("plan hash: %v", err)
	}
	return h
}
