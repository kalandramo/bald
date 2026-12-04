// provider.go —— 段驱动装配的加法式 Provider 导出：AppProvider() 消费契约
// server.websocket 段，产物为 transport.Server 进服务器列表。
//
// server 段 co-provider：与 std 的 http/grpc 并存（不同段路径并存是引擎的既有
// 语义）；server 段在业务 BeforeStart 钩子之后构建（phaseLate，服务器构造消费
// 业务建好的运行期资源——消息处理器 / 中间件经 WithServerOptions /
// WithAfterBuild 注入）。
//
// 本包的 Option（WithServerOptions / WithAfterBuild）经 AppProvider 的变参透传，
// 业务接线入口不变。
package contract

import (
	"context"
	"fmt"

	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
)

// AppProvider 返回消费契约 server.websocket 段的 api.Provider（段路径
// "server.websocket"；段缺失即被引擎跳过，合法）。
//
// Build 语义：server.websocket 段在 → 经既有工厂构造（addr 必填，配段不给地址
// 即 fail-fast；tls 段在则按契约加载证书，Endpoint 随之切成 wss）→ 产物
// transport.Server 落服务器列表 → cleanup 透传（ws 工厂不产停机清理，服务器由
// appkit 的 Stop 阶段回收）。
func AppProvider(opts ...Option) api.Provider {
	factory := Provider(opts...)
	return segment.New("server.websocket", func(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		serverSec := s.Config.GetServer()
		if serverSec == nil {
			return api.Products{}, nil, fmt.Errorf("transport/websocket: server section is missing " +
				"(provider matched by segment path; report this as a bug)")
		}
		srv, cleanup, err := factory(ctx, serverSec)
		if err != nil {
			return api.Products{}, nil, err
		}
		return api.NewProducts(api.ServersProduct(srv)), api.CleanupFrom(cleanup), nil
	})
}
