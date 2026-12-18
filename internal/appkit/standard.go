// standard.go 是框架自有后端的内置 Provider 实现（std.Standard() 的成员）。
//
// 分工（SEG9-A4 后）：server 面装配（transport/{http,grpc}/contract 工厂捆绑）
// 住在 pkg/appkit/std——引擎不 import 协议适配器实现；本包只留引擎深度消费的
// 两个内置：logger（阶段 A 引导 + 两阶段热更协议的持有者）与 audit（产物经
// storeProduct 全局注入 sink）。
//
// 成员清单：
//   - StandardAuditProvider：audit.backends 的 "log" 项——核心 LoggerAuditor
//     零依赖开箱即用；
//   - StandardLoggerProvider：logger 段——bslog（标准库 slog）后端，阶段 A
//     引导 logger 的持有者（默认日志分派的唯一内置通道）。
//
// 其余各段（registry/database/.../config/tracer/metrics）没有内置默认接线，
// 不设内置 Provider（段存在而无 Provider = L3 启动期报错）。
package appkit

import (
	"context"
	"fmt"

	baldbootstrap "github.com/kalandramo/bald/bootstrap"
	log "github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/log/bslog"
	"github.com/kalandramo/bald/api"
	"github.com/kalandramo/bald/audit"
)

// StandardAuditProvider 返回框架内置审计 Provider（audit 段 "log" 后端；
// std.Standard() 成员）。第三方 store/stream 后端经用户 audit Provider
// 覆盖（段路径末者胜）。
func StandardAuditProvider() api.Provider { return stdAuditProvider{} }

// StandardLoggerProvider 返回框架内置日志 Provider（logger 段；std.Standard()
// 成员）。这是日志装配的唯一内置通道（App 层不再有第二个日志路径）：
//   - 阶段 A（Config=nil，契约装载前）：产出引导 bslog——框架持有的
//     「引导 logger」，保证启动日志可见；阶段 B 用本 Provider 的契约结果替换；
//   - 阶段 B/热更：按契约 logger.backends 逐项构造（type=slog 直构，多项
//     MultiLogger 合并，出口包 FilterLogger）；非 slog 项 fail-fast
//     教学报错；backends 为空 fail-fast。
//
// deco 是装饰钩子（bslog.Option），在阶段 A 与阶段 B 的每个 slog 构造点统一
// 应用——Attrs 脱敏（bslog.WithFilter）与固定结构化属性等关注点不必再复制
// 整份分派逻辑。装饰只需替换默认 Provider：std.Standard() 后追传本构造器
// 即可（Provider 即 Option，段路径末者胜）。
func StandardLoggerProvider(deco ...bslog.Option) api.Provider { return stdLoggerProvider{deco: deco} }

// stdLoggerProvider 消费 logger 段。
type stdLoggerProvider struct{ deco []bslog.Option }

func (stdLoggerProvider) Segments() []api.SegmentPath { return []api.SegmentPath{api.SegmentLogger} }

// Apply 把自身追加进声明（Provider 即 Option）。
func (p stdLoggerProvider) Apply(d *api.Decl) { d.Providers = append(d.Providers, p) }

// Plan 声明日志节点：阶段 B 引导位（PriorityLogger 先于其它阶段 B 资源）；
// 停机 Effect 名 appkit:bootstrap-logger。
//
// 非 Opaque：期望态完全由 logger 契约段派生（ReloadReconcile + DesiredHash），
// 计划能看到「装配什么」（后端列表/过滤键）——只有后端构造细节是 Provider
// 内部实现，不构成逃逸舱。
func (stdLoggerProvider) Plan(context.Context, api.PlanScope) ([]api.Node, error) {
	return []api.Node{{
		Key:        "logger",
		Kind:       "logger",
		Segments:   []string{"logger"},
		Phase:      api.PhaseBootstrap,
		Priority:   api.PriorityLogger,
		Reload:     api.ReloadReconcile,
		EffectName: "appkit:bootstrap-logger",
		Origin:     api.OriginStd,
	}}, nil
}

// Build 构造日志后端。产物为一条 log.Logger（Put(NewKey[log.Logger]("logger"))，
// 引擎 loggerSource 协议消费；cleanup 交引擎 loggerSlot 原子换槽——
// 文件/轮转句柄的释放与热更重建不泄漏）。
func (p stdLoggerProvider) Build(_ context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
	// l==nil：阶段 A（契约装载前）或契约无 logger 段——回退引导 bslog。
	l := s.Config.GetLogger()
	if l == nil {
		return api.NewProducts(api.Put(loggerHandle, bslog.New(baldbootstrap.LogOptions(nil), p.deco...))), nil, nil
	}
	bs := l.GetBackends()
	if len(bs) == 0 {
		return api.Products{}, nil, fmt.Errorf("appkit: logger.backends is empty (declare at least one backend, e.g. type \"slog\")")
	}
	if len(bs) == 1 && bs[0].GetType() == "slog" {
		lg, cleanup := bslog.NewWithCleanup(baldbootstrap.LogOptions(bs[0]), p.deco...)
		return api.NewProducts(api.Put(loggerHandle, log.NewFilterLogger(lg, l.GetFilterKeys()...))), api.CleanupFrom(cleanup), nil
	}
	loggers := make([]log.Logger, 0, len(bs))
	var cleanups []func()
	for i, b := range bs {
		if b.GetType() == "slog" {
			lg, c := bslog.NewWithCleanup(baldbootstrap.LogOptions(b), p.deco...)
			loggers = append(loggers, lg)
			cleanups = append(cleanups, c)
			continue
		}
		return api.Products{}, nil, fmt.Errorf("appkit: logger.backends[%d] type %q: default path supports only \"slog\";\n"+
			"  remote/custom backends need a logger provider:\n"+
			"    appkit.MustServe(ctx, std.Standard(), myLoggerProvider()) // Segments()=[\"logger\"]", i, b.GetType())
	}
	// 单项直通：不包 MultiLogger 广播层（出口零多余包装）；多项经
	// MultiLogger 合并。
	var out log.Logger = loggers[0]
	if len(loggers) > 1 {
		out = log.NewMultiLogger(loggers...)
	}
	// cleanup 按构造序正放释放各 slog 项的文件/轮转句柄（lumberjack 缓冲
	// 冲刷落盘、热更新重建不泄漏——恒非 nil）。
	merged := func() {
		for _, c := range cleanups {
			c()
		}
	}
	return api.NewProducts(api.Put(loggerHandle, log.NewFilterLogger(out, l.GetFilterKeys()...))), api.CleanupFrom(merged), nil
}

// loggerHandle 是 logger 段产物的显式资源键（providerLoggerSource 取产物
// 的口径，两测同源）。
var loggerHandle = api.NewKey[log.Logger]("logger")

// StdDefault 标记内置后端（api.StdBackend）：L3/覆盖判定据此区分「std 默认」
// 与「用户接管」，Provider 实现跨包仍然成立。
func (stdLoggerProvider) StdDefault() bool { return true }

// ---------------------------------------------------------------------------
// audit Provider：audit.backends 的 "log" 项
// ---------------------------------------------------------------------------

// stdAuditProvider 消费 audit 段。
type stdAuditProvider struct{}

func (stdAuditProvider) Segments() []api.SegmentPath { return []api.SegmentPath{"audit"} }

// Apply 把自身追加进声明（Provider 即 Option）。
func (stdAuditProvider) Apply(d *api.Decl) { d.Providers = append(d.Providers, stdAuditProvider{}) }

// Plan 声明审计节点：阶段 B 构建（audit_wiring_order_test 钉住它依赖
// database/cache 客户端就绪——PriorityAudit 排在二者之后）；TeardownAfter
// ["*"] 使停机回放最后执行：stream 尾批审计事件在指标/span flush 之后收集。
//
// 非 Opaque：后端列表由 audit 契约段派生（ReloadReconcile + DesiredHash），
// 计划能看到装配选择；store/stream 的第三方实现走用户 Provider（段路径末者
// 胜），其是否 Opaque 由那个 Provider 自己声明。
func (stdAuditProvider) Plan(context.Context, api.PlanScope) ([]api.Node, error) {
	return []api.Node{{
		Key:           "audit",
		Kind:          "audit",
		Segments:      []string{"audit"},
		Phase:         api.PhaseBootstrap,
		Priority:      api.PriorityAudit,
		Reload:        api.ReloadReconcile,
		TeardownAfter: []api.ResourceKey{"*"},
		EffectName:    "appkit:audit-restore",
		Origin:        api.OriginStd,
	}}, nil
}

// Build 按契约 audit.backends 列表装配审计后端（多选，列表序即广播序）。
// "log" 内置；其余项 fail-fast 教学报错（std 不含第三方后端——经用户
// audit Provider 接管）。多后端组装、失败逆序回滚收敛在 pkg/audit.Compose。产物为 audit.Auditor，
// 落资源面并作 appkit 自身审计事件的兜底 sink——见 storeProduct。
func (stdAuditProvider) Build(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
	acfg := s.Config.GetAudit()
	if acfg == nil {
		return api.Products{}, nil, nil // 段缺省：不装配（引擎仅在段存在时调用，防御性）
	}
	backends := acfg.GetBackends()
	if len(backends) == 0 {
		return api.Products{}, nil, fmt.Errorf("appkit: audit.backends is required when audit section is present (expect %q, %q or %q)",
			api.AuditTypeLog, api.AuditTypeStore, api.AuditTypeStream)
	}
	backs := make([]audit.NamedBackend, 0, len(backends))
	for _, typ := range backends {
		if typ != api.AuditTypeLog {
			return api.Products{}, nil, fmt.Errorf(
				"appkit: audit backend %q is not available in std (std ships the built-in %q backend only; "+
					"declare an audit Provider consuming the audit segment to assemble store/stream backends)", typ, api.AuditTypeLog)
		}
		backs = append(backs, audit.NamedBackend{Name: typ, New: func(context.Context) (audit.Auditor, func(context.Context) error, error) {
			return audit.NewLoggerAuditor(), nil, nil // 内置：零依赖开箱即用
		}})
	}
	a2, cleanup, err := audit.Compose(ctx, backs...)
	if err != nil {
		return api.Products{}, nil, fmt.Errorf("appkit: build audit: %w", err)
	}
	return api.NewProducts(api.Put(api.NewKey[audit.Auditor]("audit"), a2)), cleanup, nil
}
