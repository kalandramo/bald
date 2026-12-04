// provider.go —— 段驱动装配的加法式 Provider 导出（生态接入，
// 范本 contrib/store-gorm 的 AppProvider）。既有构造逻辑（Provider 注册
// func，region 必填 + fail-closed 拦截构造失败）保留不动；本文件只**新增**
// 对 pkg/appkit 段驱动装配的接入面：AppProvider() 消费契约 storage.s3 段，
// 复用 Provider 的构造逻辑，产物落引擎 storage 资源面。
//
// 放置说明（与 store-gorm 的结构差异）：本模块的契约映射逻辑在 contract
// 包（s3 包保持零契约依赖），root 包反向 import 本包——段驱动导出只能
// 落在这里，复用既有 Provider 而非复制映射。
package contract

import (
	"context"
	"fmt"

	s3 "github.com/kalandramo/bald/oss/s3"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
)

// S3 是 storage.s3 资源的类型化句柄（消费侧经 S3.Resource(app) 取 *s3.Storage）。
var S3 = api.NewKey[*s3.Storage]("storage.s3")

// AppProvider 返回消费契约 storage.s3 段的 api.Provider（段路径
// "storage.s3"；段缺失即被引擎跳过，合法）。
//
// 命名说明（store-gorm 同例）：本包既有 Provider（契约段构造 func）占用
// Provider 标识符且保留不动，故段驱动装配的导出名取 AppProvider。
//
// Build 语义：storage.s3 段在 → 经既有 Provider 构造（region 必填、SDK
// 构造失败 fail-closed）→ 产物 map[string]any{"s3": storage} 落引擎
// storage 资源面。cleanup 为 nil：aws-sdk 客户端无显式 Close 语义（与旧
// 12 段流一致）。
func AppProvider() api.Provider {
	return segment.New("storage.s3", func(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		storageSec := s.Config.GetStorage()
		if storageSec == nil {
			return api.Products{}, nil, fmt.Errorf("oss/s3: storage section is missing " +
				"(provider matched by segment path; report this as a bug)")
		}
		st, cleanup, err := Provider(ctx, storageSec)
		if err != nil {
			return api.Products{}, nil, err
		}
		return api.NewProducts(api.Put[any](api.NewKey[any]("storage.s3"), st)), api.CleanupFrom(cleanup), nil
	})
}
