package appkit

import (
	"testing"

	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

func mustOneProduct(t *testing.T, p api.Products) any {
	t.Helper()
	if len(p.List()) != 1 {
		t.Fatalf("products: want exactly 1 entry, got %d", p.Entries())
	}
	return api.ProductValue(p.List()[0])
}

// loggerTestHandle 与生产 std logger 产物键同源口径（测试 fake 用）。
var loggerTestHandle = api.NewKey[log.Logger]("logger")

// wrapLogger wraps a Logger as single-entry Products.
func wrapLogger(lg log.Logger) api.Products { return api.NewProducts(api.Put(loggerTestHandle, lg)) }

// hashT 取计划摘要（测试口径：失败即 fatal——A-7 修复后 Hash 可判别）。
func hashT(t *testing.T, p *api.Plan) string {
	t.Helper()
	h, err := p.Hash()
	if err != nil {
		t.Fatalf("plan hash: %v", err)
	}
	return h
}

// hashOf 非测试态取摘要（比较用；失败 panic——测试装置内 fail-fast）。
func hashOf(p *api.Plan) string {
	h, err := p.Hash()
	if err != nil {
		panic(err)
	}
	return h
}
