// ctxsource.go 是「日志后端的上下文来源」——框架内部读侧的单一入口
// （ADR-0004 一期第 2 步）。
//
// 立规的因由：包级 Debug/Info/Warn/Error 直接读全局表，于是「框架日志属于哪个
// App」在结构上不可知：一进程两 App 时两者都写同一后端，并行测试互相污染。
// 把 ctx 变成后端的**来源**之后，App 在自己的生命周期 ctx 上挂一个解析器，
// 框架所有既有调用点（`log.Info(ctx, ...)`）零改动地跟着 App 走。
//
// 为什么挂的是 LoggerSource 而不是 Logger 本体：logger 段与热更新会换芯
// （`loggerSlot.swap`），把一个具体实例冻进 ctx，换芯后旧 ctx 就写到旧后端去
// 了——那正是带缓冲后端最怕的「尾批丢失」形态。挂来源则每次取值都问当前生效
// 的那个。
//
// 边界（写成类型注释而不是藏在实现里）：
//
//   - 只覆盖**框架生命周期**日志（Run 期间派生的一切 ctx 都带着来源）；请求期
//     日志的 ctx 来自 HTTP/gRPC 栈，不带来源，仍走全局表 + ctx attrs。
//   - 未挂来源（含 nil ctx）时回退全局表：`log.Info(nil, ...)` 这类既有调用
//     行为不变。
package log

import "context"

// LoggerSource 提供「此刻生效」的日志后端。App 是它的实现（App.CurrentLogger）。
type LoggerSource interface {
	CurrentLogger() Logger
}

// ctxLoggerKey 是本包私有的上下文键（避免与其它包的 key 相撞）。
type ctxLoggerKey struct{}

// WithLoggerSource 在 ctx 上挂日志后端来源，供框架内部读侧解析。
//
// 允许 nil ctx（调用方在无 ctx 语境里也可能拼装）：返回原 ctx，不做特殊处理。
func WithLoggerSource(ctx context.Context, src LoggerSource) context.Context {
	if ctx == nil || src == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxLoggerKey{}, src)
}

// FromContext 返回 ctx 上挂的后端来源所指向的 Logger；没有来源时回退全局表。
// 恒非 nil（全局表有 nop 兜底）。
func FromContext(ctx context.Context) Logger {
	if ctx != nil {
		if src, ok := ctx.Value(ctxLoggerKey{}).(LoggerSource); ok && src != nil {
			if l := src.CurrentLogger(); l != nil {
				return l
			}
		}
	}
	return GetLogger()
}

// LoggerFromContext 是 [FromContext] 的别名式导出名（供「想显式取本 ctx 的
// 后端」的诊断代码使用；框架内部一律经包级 Debug/Info/Warn/Error 走同一条路）。
func LoggerFromContext(ctx context.Context) Logger { return FromContext(ctx) }