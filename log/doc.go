// Package log 是 bald 日志体系的契约层：仅声明 Logger 接口、级别枚举、
// 全局句柄（SetLogger/GetLogger）、上下文属性流（ContextWithAttrs/ContextAttrs）
// 与通用装饰器（MultiLogger），不携带任何具体日志后端——
// 后端实现见子包 bslog（对齐 transport：顶层契约 + 子包实现），
// 契约驱动的装配见 pkg/appkit（logger 段 Provider：内置 StandardLoggerProvider 或
// log/<backend>/contract 的后端 Provider）。
//
// 默认后端为 nop（静默零成本），由进程入口在装配期显式注入：
//
//	// logger 段 Provider 的 Build 产物即已调用 log.SetLogger 的实例
//	appkit.MustServe(ctx, std.Standard(), myLoggerProvider())
//
// 框架代码一律用包级 Debug/Info/Warn/Error 输出：它们按「ctx 上的来源 → 全局表」
// 解析后端（ADR-0004 一期第 2 步）。App 在自己的生命周期 ctx 上挂 LoggerSource，
// 于是框架日志跟着 App 走；没有来源的 ctx 与 Enabled/With 仍只看全局表。
//
// 设计为三层架构的契约层（接口 + 全局表 + nop 默认），
// 依赖反转：全部框架代码只 import 本包，具体后端（slog/zap/...）经适配器注入。
package log
