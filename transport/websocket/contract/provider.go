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
	"github.com/kalandramo/bald/api"
	"github.com/kalandramo/bald/transport/internal/servercontract"
)

// AppProvider 返回消费契约 server.websocket 段的 api.Provider（段路径
// "server.websocket"；段缺失即被引擎跳过，合法）。
//
// Build 语义：server.websocket 段在 → 经既有工厂构造（addr 必填，配段不给地址
// 即 fail-fast；tls 段在则按契约加载证书，Endpoint 随之切成 wss）→ 产物
// transport.Server 落服务器列表 → cleanup 透传（ws 工厂不产停机清理，服务器由
// appkit 的 Stop 阶段回收）。
// scopeOptions 把 App 作用域的 codec 表接到本 Provider 的 Option 链尾部
// （ADR-0004 一期）：App 为 nil（手工 Build / 测试）时原样返回；业务显式给的
// WithCodecs 在 opts 里，会先于这里追加的项生效——即业务覆盖作用域默认值，
// 与既有「后者覆盖前者」约定同向（追加的这份是**兜底**，不是覆盖）。
func scopeOptions(opts []Option, s api.ApplyScope) []Option {
	if s.App == nil {
		return opts
	}
	// 顺序有意义：作用域表是**兜底**（先应用），业务显式给的 WithCodecs 在
	// opts 里、后应用因而能覆盖它。反过来写就成了「框架覆盖业务配置」。
	out := append([]Option{}, WithCodecs(s.App.Codecs()))
	return append(out, opts...)
}

func AppProvider(opts ...Option) api.Provider {
	return servercontract.NewScoped("server.websocket", "transport/websocket", func(s api.ApplyScope) servercontract.Factory {
		return Provider(scopeOptions(opts, s)...)
	})
}
