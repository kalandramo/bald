// provider.go —— 段驱动装配的加法式 Provider 导出（生态接入，
// 范本 contrib/store-gorm 的 AppProvider）。既有构造逻辑（契约字段 →
// nacos.Option 映射 + New）保留不动；本文件只**新增**对 pkg/appkit 段驱动
// 装配的接入面：AppProvider() 消费契约 registry.nacos 段，产物为
// registry.Registrar 落引擎注册中心位。
//
// 放置说明（与 store-gorm 的结构差异）：本模块的契约映射逻辑在 contract
// 包（provider 根包保持零契约依赖），root 包反向 import 本包——段驱动导出
// 只能落在这里，复用既有 Provider 而非复制映射。
package contract

import (
	"context"
	"fmt"

	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
	"github.com/kalandramo/bald/registry"
)

// AppProvider 返回消费契约 registry.nacos 段的 api.Provider（段路径
// "registry.nacos"；段缺失即被引擎跳过，合法）。
//
// 命名说明（store-gorm 同例）：本包既有 Provider（契约段构造 func）占用
// Provider 标识符且保留不动，故段驱动装配的导出名取 AppProvider。
//
// Build 语义：registry.nacos 段在 → 经既有 Provider 构造（server addrs
// 必填与格式校验 fail-fast）→ 产物 registry.Registrar 落引擎注册中心位
// （storeProduct 的顶层段约定）→ cleanup 关闭 naming client（Deregister
// 先于它回放，顺序安全）。
//
// 启用的表达是**子段存在性**（registry.<backend> 段在即建），「不启用」即
// 移除对应子段——与 registry.type 字段无关。
func AppProvider() api.Provider {
	return segment.New("registry.nacos", func(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		regSec := s.Config.GetRegistry()
		if regSec == nil {
			return api.Products{}, nil, fmt.Errorf("registry/nacos: registry section is missing " +
				"(provider matched by segment path; report this as a bug)")
		}
		r, cleanup, err := Provider(ctx, regSec)
		if err != nil {
			return api.Products{}, nil, err
		}
		return api.NewProducts(api.Put(api.NewKey[registry.Registrar]("registry"), r)), api.CleanupFrom(cleanup), nil
	})
}
