// provider.go —— 契约 instrumentation.otlp 子段的段驱动装配。
//
// 接入形态：
//
//	api.MustServe(ctx,
//	    std.Standard(),
//	    otelcontract.AppProvider(),          // instrumentation.otlp → 资源面
//	    ...)
//	// 消费侧：m, _ := otelcontract.Otlp.Resource(app)
package contract

import (
	"context"

	otelmetrics "github.com/kalandramo/bald/metrics/otel"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
)

// Otlp 是 instrumentation.otlp 资源的类型化句柄（具体类型，同时满足
// metrics.Metrics 与 metrics.Closer）。
var Otlp = api.NewKey[*otelmetrics.Provider]("instrumentation.otlp")

// AppProvider 返回消费 instrumentation.otlp 段的 api.Provider：段缺失即被
// 引擎跳过，段存在即构造并落资源面；cleanup 冲刷并关闭 exporter。
// service_name/service_version 留空时回落到 app.name/app.version，口径见 contract.go。
func AppProvider() api.Provider {
	return segment.New("instrumentation.otlp", func(_ context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		sec := s.Config.GetInstrumentation().GetOtlp()
		p, cleanup, err := Provider(sec, s.Config.GetApp().GetName(), s.Config.GetApp().GetVersion())
		if err != nil {
			return api.Products{}, nil, err
		}
		return api.NewProducts(api.Put(Otlp, p)), api.CleanupFrom(cleanup), nil
	})
}
