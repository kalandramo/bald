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
	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/audit"
	"github.com/kalandramo/bald/pkg/metrics"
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
func (a *App) Metrics() metrics.Recorder { return a.metricsRec }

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
