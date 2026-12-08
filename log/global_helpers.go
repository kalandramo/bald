package log

import "context"

// 本文件提供包级便捷函数，是框架内输出日志的统一入口（appkit/中间件/transport/
// broker/oss 等一律经此调用，不再写 log.GetLogger().Xxx）。
//
// 解析序（ADR-0004 一期第 2 步）：**ctx 上挂的来源**优先（App 在自己的生命周期
// ctx 上挂 LoggerSource，见 ctxsource.go）→ 否则全局表（SetLogger 注入，未注入为
// nop）。调用点因此不需要改一行就跟着 App 走；没有 ctx 语境（如 Enabled/With）
// 仍只看全局表。

// Debug 经由全局 Logger 输出 Debug 级日志。
func Debug(ctx context.Context, msg string, args ...any) {
	FromContext(ctx).Debug(ctx, msg, args...)
}

// Info 经由全局 Logger 输出 Info 级日志。
func Info(ctx context.Context, msg string, args ...any) {
	FromContext(ctx).Info(ctx, msg, args...)
}

// Warn 经由全局 Logger 输出 Warn 级日志。
func Warn(ctx context.Context, msg string, args ...any) {
	FromContext(ctx).Warn(ctx, msg, args...)
}

// Error 经由全局 Logger 输出 Error 级日志。
func Error(ctx context.Context, msg string, args ...any) {
	FromContext(ctx).Error(ctx, msg, args...)
}

// Enabled 报告全局 Logger 是否会输出给定级别，用于守卫昂贵参数构造。
func Enabled(level Level) bool {
	return GetLogger().Enabled(level)
}

// With 返回携带给定 key-value 的全局 Logger 子实例。
func With(args ...any) Logger {
	return GetLogger().With(args...)
}
