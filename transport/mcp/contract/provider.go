// provider.go —— 段驱动装配的加法式 Provider 导出：AppProvider() 消费契约
// server.mcp 段，产物为 transport.Server 进服务器列表。
//
// server 段 co-provider：与 std 的 http/grpc 并存（不同段路径并存是引擎的既有
// 语义）；server 段在业务 BeforeStart 钩子之后构建（phaseLate，服务器构造消费
// 业务建好的运行期资源——工具 / 资源注册经 WithAfterBuild 注入）。
//
// 本包的 Option（WithServerOptions / WithAfterBuild）经 AppProvider 的变参透传，
// 业务接线入口不变。
package contract

import (
	"github.com/kalandramo/bald/api"
	"github.com/kalandramo/bald/transport/internal/servercontract"
)

// AppProvider 返回消费契约 server.mcp 段的 api.Provider（段路径 "server.mcp"；
// 段缺失即被引擎跳过，合法）。
//
// Build 语义：server.mcp 段在 → 经既有工厂构造（address 必填，配段不给地址即
// fail-fast；形态按契约固定为 HTTP）→ 产物 transport.Server 落服务器列表 →
// cleanup 透传（mcp 工厂不产停机清理，服务器由 appkit 的 Stop 阶段回收）。
//
// **Start 非阻塞是这一族的特例**：mcp 的 HTTP/SSE 形态在 Start 里同步绑端口后
// 把 Serve 放进后台 goroutine，随即返回 nil（stdio 形态同理后台阻塞）。appkit 的
// 主等待挂在 gctx 上（只有 Start 返错才取消），所以「Start 先返回」不会让进程
// 退出；等待端点那一步读到的是 Start 已填好的真实端口。
func AppProvider(opts ...Option) api.Provider {
	factory := Provider(opts...)
	return servercontract.New("server.mcp", "transport/mcp", factory)
}
