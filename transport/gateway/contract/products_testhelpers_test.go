package contract

import (
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/transport"
)

// firstServerAny 取服务器产物：api.Products 摊平首条（单服务器还原为值），
// 其余形态（工厂直出的 transport.Server）原样透传——同一断言口径覆盖两条来源。
func firstServerAny(p any) any {
	if pr, ok := p.(api.Products); ok {
		if pr.Entries() == 0 {
			return nil
		}
		v := api.ProductValue(pr.List()[0])
		if list, ok := v.([]transport.Server); ok && len(list) == 1 {
			return list[0]
		}
		return v
	}
	return p
}
