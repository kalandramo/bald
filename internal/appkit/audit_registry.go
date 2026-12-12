// audit_registry.go 提供审计后端（audit 契约段）的装配接缝类型。
//
// audit 段经**段驱动 Provider** 装配：框架自有的 "log" 后端
// 内置于 std.Standard()（核心 LoggerAuditor 零依赖开箱即用）；store/stream
// 等第三方后端的实现方（contrib/audit-gorm、contrib/audit-stream）经
// AuditProvider 函数值接入——用户声明自己的 audit 段 Provider，在其 Build
// 内把 backends 项映射为后端构造器并经 pkg/audit.Compose 组装（多后端
// 列表分发、构造失败逆序回滚的语义收敛在 Compose）。
//
// 与 tracer/metrics 的既有差异保持：backends 含 "log" 零注册即得——
// LoggerAuditor 在核心包零依赖。store/stream 走 contract 构造（连接实例由
// 业务代码注入，「配置驱动参数，代码声明能力」分工：契约段声明类型与参数，
// DB/Redis 连接不进契约）。
//
// 产物落资源面 + appkit 自身事件兜底 sink（见 storeProduct）；请求级审计
// 由应用把产物显式注入 bundle/中间件，不经全局句柄。
//
// 段缺省语义：不装配（appkit 自身审计事件走显式注入/契约产物兜底/Nop，
// 见 storeProduct 与 resolveAuditor）。
//
// 生命周期约定（用户 Provider 遵守）：阶段 B（BeforeStart，契约装载校验后）
// Build，产物落 App 资源面（Resource("audit")）并作 appkit 自身审计事件的
// 兜底 sink；build 序在 database/cache 客户端之后——store 后端需 *gorm.DB、
// stream 后端需 redis 客户端，资源必须先就绪（scope.App 经 Resource 取用）。
// 停机 Effect（appkit:audit-restore）逆序回放最后执行：cleanup（stream flush
// 尾批审计事件）。audit 段不支持热更新；运行期热切走协调器，热切换后的
// sink 由应用自持并显式注入。
//
// 用法（Serve 路径，第三方 audit Provider 覆盖 std 默认——段路径末者胜）：
//
//	appkit.MustServe(ctx, std.Standard(), myAuditProvider(storeProvider), ...)
package appkit
