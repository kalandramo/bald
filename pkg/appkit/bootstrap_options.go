// 传输面 Option 构造器域（ADR-8 第二阶段拆分自 bootstrap.go）：WithHTTP/
// WithGRPC 系是**声明面**（写进 Decl，装配在 assemble）——handler 在装配期
// 即定型、契约钩子在 Run 期求值，各 Option 的时序承诺见各自注释。
package appkit

import (
	"context"
	"fmt"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// loggerSource 统一「默认两阶段日志工厂」与「logger Provider 接管」的调用面：
// 阶段 A（契约未装载）与阶段 B/热更（按契约或候选重建）各一个调用点。
// Provider 路径的 scope.App 恒为 nil——日志装配先于资源容器存在，且热更路径
// 在配置 watch goroutine 上执行，不得触碰 App；Build 须并发安全（阶段 B
// 与热更可能并发进入）。
type loggerSource interface {
	bootstrapLogger(ctx context.Context) (log.Logger, func(), error)
	contractLogger(ctx context.Context, cfg *bootstrapv1.BootstrapConfig) (log.Logger, func(), error)
}

// providerLoggerSource 是 logger Provider 路径（唯一路径：slog 后端经
// StandardLoggerProvider 走同一条 provider 通道进 std）：
// 引擎在三个时点调用 Provider.Build（阶段 A：Config=nil——框架在此保证启动
// 日志可见；阶段 B/热更：Config=完整契约或候选），产物为 log.Logger，cleanup
// 交由引擎的 loggerSlot 原子换槽兑现。
type providerLoggerSource struct {
	prov api.Provider
	node api.Node
	spec *api.Decl
}

func (s providerLoggerSource) build(ctx context.Context, cfg *bootstrapv1.BootstrapConfig) (log.Logger, func(), error) {
	scope := api.ApplyScope{Config: cfg, Decl: s.spec, Role: s.spec.Role, Node: s.node}
	products, cleanup, err := s.prov.Build(ctx, scope, s.node)
	if err != nil {
		return nil, nil, err
	}
	entries := products.List()
	if len(entries) != 1 {
		if c := cleanup; c != nil {
			_ = c(ctx)
		}
		return nil, nil, fmt.Errorf("appkit: logger provider %v returned %d products, want exactly one (Put(NewKey[log.Logger](\"logger\"), lg))", s.prov.Segments(), len(entries))
	}
	lg, ok := api.ProductValue(entries[0]).(log.Logger)
	if !ok {
		if c := cleanup; c != nil {
			_ = c(ctx)
		}
		return nil, nil, fmt.Errorf("appkit: logger provider %v returned %T, want log.Logger", s.prov.Segments(), api.ProductValue(entries[0]))
	}
	var fc func()
	if cleanup != nil {
		fc = func() { _ = cleanup(context.Background()) }
	}
	return lg, fc, nil
}

func (s providerLoggerSource) bootstrapLogger(ctx context.Context) (log.Logger, func(), error) {
	return s.build(ctx, nil)
}

func (s providerLoggerSource) contractLogger(ctx context.Context, cfg *bootstrapv1.BootstrapConfig) (log.Logger, func(), error) {
	return s.build(ctx, cfg)
}

// resolveLoggerSource 解析日志源：logger 段 Provider 即接管（std 内置与
// 第三方同通道，段路径末者胜）；零声明时 plan 已回退内置
// StandardLoggerProvider——「框架持有一个引导 logger」由其阶段 A 分支
// （Config=nil）兑现，阶段 B 用 Provider 结果替换（loggerSource 两阶段协议）。
func resolveLoggerSource(spec *api.Decl, plan *providerPlan) loggerSource {
	return providerLoggerSource{prov: plan.loggerProv, node: plan.loggerNode, spec: spec}
}
