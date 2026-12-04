// app_providers.go 提供开箱的 tracer / metrics 段 Provider：应用不再需要
// 自写 type 分派样板。
//
//	api.MustServe(ctx, std.Standard(), otlpcontract.AppProviders("my-app"), ...)
//
// tracer 与 metrics 是两个独立节点（引擎要求每个 Provider 恰好产出一个节点），
// 故 AppProviders 返回打包两者的 Option。应用仍可按需只取其一，或自写
// Provider 覆盖（段路径末者胜）。
package contract

import (
	"context"
	"fmt"

	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
)

// AppProviders 返回绑定 serviceName 的 tracer / metrics 段 Provider 集合。
//
// Build 内按契约 type 单选分发——tracer.type=otlp 走 NewTracerProvider，
// metrics.type ∈ {prometheus, otlp} 走 NewPrometheusProvider / NewOTLPProvider；
// 未知 type 与端点矛盾声明均 fail-fast（错误语义与函数级构造函数一致）。
// 生命周期与停机序（tracer 在 logger/metrics 之后、metrics 在 logger 之后
// flush）随节点声明交给引擎。
func AppProviders(serviceName string) api.Option {
	tracer := segment.New("tracer", func(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		tc := s.Config.GetTracer()
		if tc == nil {
			return api.Products{}, nil, nil // 段缺省：不装配
		}
		if tc.GetType() != TracerType {
			return api.Products{}, nil, fmt.Errorf("tracer: unknown tracer.type %q (registered: %q)", tc.GetType(), TracerType)
		}
		shutdown, err := NewTracerProvider(serviceName)(ctx, tc)
		if err != nil {
			return api.Products{}, nil, fmt.Errorf("tracer: build otlp backend: %w", err)
		}
		return api.Products{}, func(ctx context.Context) error {
			if shutdown == nil {
				return nil
			}
			return shutdown(ctx)
		}, nil
	}, segment.Kind("tracer"), segment.TeardownAfter("logger", "metrics"))

	metrics := segment.New("metrics", func(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		mc := s.Config.GetMetrics()
		if mc == nil {
			return api.Products{}, nil, nil // 段缺省：不装配
		}
		var build api.MetricsProvider
		switch mc.GetType() {
		case TypePrometheus:
			build = NewPrometheusProvider(serviceName)
		case TypeOTLP:
			build = NewOTLPProvider(serviceName)
		default:
			return api.Products{}, nil, fmt.Errorf("metrics: unknown metrics.type %q (registered: %q, %q)",
				mc.GetType(), TypePrometheus, TypeOTLP)
		}
		exposure, flush, err := build(ctx, mc)
		if err != nil {
			return api.Products{}, nil, fmt.Errorf("metrics: build %s backend: %w", mc.GetType(), err)
		}
		return api.NewProducts(api.Put(api.NewKey[api.MetricsExposure]("metrics"), exposure)), func(ctx context.Context) error {
			if flush == nil {
				return nil
			}
			return flush(ctx)
		}, nil
	}, segment.Kind("metrics"))

	return api.Providers(tracer, metrics)
}
