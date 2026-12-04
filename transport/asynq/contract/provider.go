// provider.go —— 段驱动装配的加法式 Provider 导出（生态接入，
// 范本 contrib/store-gorm 的 AppProvider）。既有构造逻辑（Provider 契约
// 工厂，段字段 → asynq.Option 映射 + handler 挂载）保留不动；本文件只
// **新增**对 pkg/appkit 段驱动装配的接入面：AppProvider() 消费契约
// server.asynq 段，产物为 transport.Server 进服务器列表。
//
// server 段 co-provider：与 std 的 http/grpc 并存（不同段路径并存是引擎
// 的既有语义）；server 段在业务 BeforeStart 钩子之后构建
// （phaseLate，服务器构造消费业务建好的运行期资源）。
//
// 本包的 Option（WithHandlers / WithAddressResolver / WithCodecResolver /
// WithServerOptions / WithCodecRegistration）经 AppProvider 的变参透传，
// 业务接线入口不变。
//
// 放置说明（与 store-gorm 的结构差异）：本模块的契约映射逻辑在 contract
// 包（asynq 包保持零契约依赖），root 包反向 import 本包——段驱动导出只能
// 落在这里，复用既有 Provider 而非复制映射。
package contract

import (
	"context"
	"fmt"

	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
)

// AppProvider 返回消费契约 server.asynq 段的 api.Provider（段路径
// "server.asynq"；段缺失即被引擎跳过，合法）。
//
// 命名说明（store-gorm 同例）：本包既有 Provider（契约驱动的工厂函数）
// 占用 Provider 标识符且保留不动，故段驱动装配的导出名取 AppProvider。
//
// Build 语义：server.asynq 段在 → 经既有工厂构造（redis_address 等字段
// 「未设置即用实现默认」，可选回退经 Option 注入）→ 产物 transport.Server
// 落服务器列表 → cleanup 透传（asynq 工厂当前不产停机清理，nil 合法）。
func AppProvider(opts ...Option) api.Provider {
	factory := Provider(opts...)
	return segment.New("server.asynq", func(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		serverSec := s.Config.GetServer()
		if serverSec == nil {
			return api.Products{}, nil, fmt.Errorf("transport/asynq: server section is missing " +
				"(provider matched by segment path; report this as a bug)")
		}
		srv, cleanup, err := factory(ctx, serverSec)
		if err != nil {
			return api.Products{}, nil, err
		}
		return api.NewProducts(api.ServersProduct(srv)), api.CleanupFrom(cleanup), nil
	})
}
