// runtime_deps.go 把 App 实现成 api.Runtime 的四个依赖取值方法（ADR-0004 一期）。
//
// 这一批只做**读取口**：框架与域可以从 App 取到「这个 App 用哪一套依赖」，
// 但写侧仍然是既有的包级入口（logger 段 Provider 调 log.SetLogger、应用调
// encoding.MustRegister）。框架内部读侧迁移（步 2）与 Effect 账本降级（二期）
// 是后续切片——所以本文件刻意不改变任何现有调用点的行为。
//
// 默认值的方向单一：
//
//	Codecs  → 显式 WithCodecs → 否则 encoding.DefaultRegistry()（即旧全局表）
//	Logger  → 本 App 的 logger 槽 → 否则 log.GetLogger()（即旧全局表）
//	Auditor → auditor 槽 → 契约 audit 段产物 → Nop（既有 resolveAuditor 解析序）
//	Metrics → 构造期创建的 recorder（otel 惰性解析，创建顺序无关）
package appkit

import (
	"context"

	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/audit"
	"github.com/kalandramo/bald/requestmetrics"
)

// 编译期断言：App 仍是 api.Runtime 的唯一实现（扩方法时这条先红）。
var _ api.Runtime = (*App)(nil)

// Logger 取本 App 的日志后端：装了 logger 槽就是槽里当前生效的那个，否则回退
// 全局表。两条路都不返回 nil（全局表恒有 nop 兜底）。
func (a *App) Logger() log.Logger {
	if a.logSlot != nil {
		if lg := a.logSlot.current(); lg != nil {
			return lg
		}
	}
	return log.GetLogger()
}

// CurrentLogger 让本 App 满足 log.LoggerSource：框架内部读侧经 ctx 取后端时，
// 解析到这里（见 log/ctxsource.go）。它恒等于 Logger()，不做缓存——换芯后旧
// ctx 必须读到新后端。
func (a *App) CurrentLogger() log.Logger { return a.Logger() }

// Codecs 取本 App 的编码注册表实例：显式 WithCodecs 优先，否则默认表。
func (a *App) Codecs() *encoding.Registry {
	if a.codecs != nil {
		return a.codecs
	}
	return encoding.DefaultRegistry()
}

// Auditor 取本 App 的审计接收后端（解析序同 resolveAuditor，恒非 nil）。
func (a *App) Auditor() audit.Auditor { return a.resolveAuditor() }

// Metrics 取本 App 的指标记录器（构造期创建；otel 全局 provider 在其首次
// Record 时惰性解析，所以与本 App 拿到 provider 的先后无关）。
func (a *App) Metrics() requestmetrics.Recorder { return a.metricsRec }

// lifecycleCtx 返回一个**未取消**、但携带本 App 日志来源的 context，供停机等
// 生命周期阶段使用：`context.Background()` 本身既不可取消也不带来源，会让停机期
// 的框架日志落回全局表——单 App 时看不出差别，多 App 时就是「日志记到了别人家」。
// 不传 Run 的 ctx 是既有裁决（停机必须不被信号取消打断），这里只补来源。
func (a *App) lifecycleCtx() context.Context {
	return log.WithLoggerSource(context.Background(), a)
}

// deps 返回一份容器快照。用途是让「一次性读取四个依赖」的地方（未来的
// BuildScope 注入）不必逐条调用，也让 ADR 里的 RuntimeDeps 类型有真实生产者。
// 快照是按值拷贝：容器字段各自是不可变接口值，拷贝不引入共享可变状态。
func (a *App) deps() api.RuntimeDeps {
	return api.RuntimeDeps{
		Logger:  a.Logger(),
		Codecs:  a.Codecs(),
		Auditor: a.resolveAuditor(),
		Metrics: a.metricsRec,
	}
}
// meterNameFor 给本 App 的指标记录器一个稳定 meter 名：otel 里 meter 名是
// 指标归属的标签，用 App 名让多实例的指标可区分；空名（NewApp 未声明 Name 时
// 不会发生——defaultDecl 恒给 "bald-app"）兜底成固定串，避免出现空 meter。
func meterNameFor(appName string) string {
	if appName == "" {
		return "bald/app"
	}
	return "bald/" + appName
}
