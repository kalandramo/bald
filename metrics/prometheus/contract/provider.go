// provider.go —— 契约 instrumentation.prometheus 子段的段驱动装配。
//
// 接入形态：
//
//	api.MustServe(ctx,
//	    std.Standard(),
//	    promcontract.AppProvider(),          // instrumentation.prometheus → 资源面
//	    ...)
//	// 消费侧：m, _ := promcontract.Prometheus.Resource(app)
//	// 注入埋点口：tcpserver.WithMetrics(m)
package contract

import (
	"context"

	prom "github.com/kalandramo/bald/metrics/prometheus"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
)

// Prometheus 是 instrumentation.prometheus 资源的类型化句柄。产物是具体类型
// （非 metrics.Metrics 接口）以便消费侧直接取 Registry() 挂暴露端；该类型恒
// 满足 metrics.Metrics，需要通用埋点口时按接口接收即可。
var Prometheus = api.NewKey[*prom.Provider]("instrumentation.prometheus")

// AppProvider 返回消费 instrumentation.prometheus 段的 api.Provider：段
// 缺失即被引擎跳过，段存在即构造并落资源面。
func AppProvider() api.Provider {
	return segment.New("instrumentation.prometheus", func(_ context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		sec := s.Config.GetInstrumentation().GetPrometheus()
		p, cleanup, err := Provider(sec)
		if err != nil {
			return api.Products{}, nil, err
		}
		return api.NewProducts(api.Put(Prometheus, p)), api.CleanupFrom(cleanup), nil
	})
}
