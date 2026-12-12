// probes.go 是探针包装——HTTP 面的声明期词汇能力：业务 handler 之外挂
// 存活/就绪两条探针路由。放在词汇层的原因：内置 server 装配（std）与引擎
// 手工装配两条路径共用同一份包装语义，而协议实现（transport/*）不注册任何
// 框架路由——包装只能发生在装配侧。
package api

import (
	"net/http"

	"github.com/kalandramo/bald/health"
)

// WithProbes 在业务 handler 外层包一层探针 mux（精确路径给探针，其余交给
// 业务）。live/ready 传空串时用默认路径（/healthz、/readyz）。
//
// 导出给手工装配（NewApp + Servers）与 std 内置 server 装配复用（旧
// appkit.WithProbes 的落点）。
func WithProbes(business http.Handler, h *health.Health, live, ready string) http.Handler {
	if live == "" {
		live = DefaultHealthPath
	}
	if ready == "" {
		ready = DefaultReadyPath
	}
	mux := http.NewServeMux()
	mux.Handle(live, health.NewLivenessHandler())
	mux.Handle(ready, health.NewHandler(h))
	if business != nil {
		mux.Handle("/", business)
	}
	return mux
}
