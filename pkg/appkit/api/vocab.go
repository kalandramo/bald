// vocab.go 是其余声明词汇：Component、Ambient、变体数据、审计/可观测接缝、
// 协调契约、身份端口与协议驱动常量。
package api

import (
	"context"
	"net/http"
	"time"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/pkg/audit"
)

// Component 是带生命周期的进程内基础设施（对照 transport.Server 的广义化：
// Server = Component + Endpoint）。实现可为 tracing provider、metrics
// exporter、审计后端连接、缓存池等。
type Component interface {
	// Name 组件名（日志与报错定位），建议 "<domain>.<name>"。
	Name() string
	// Start 建立组件（beforeStart 钩子之后、servers 启动之前，顺序执行——
	// 注册序即依赖建立序）。
	Start(ctx context.Context) error
	// Dispose 释放组件（stopAll 最后一阶段，AfterStop 之后，逆序执行）。
	// 语义与效应账本的 undo 对称：调用后组件对共享环境的影响应完全撤销。
	Dispose(ctx context.Context) error
}

// HealthChecker 是组件可选接口：Replace 候选的健康检查（ADR-0003）。
// 未实现即视为「Start 成功即健康」——组件自证缺省，引擎不替组件猜健康判据。
// 返回错误即候选不健康：引擎不切引用，候选完整 Dispose，旧实例继续服务。
type HealthChecker interface {
	HealthCheck(ctx context.Context) error
}

// HealthCheckTimeouter 是组件可选接口：声明自己的健康检查超时预算。
//
// 未实现即用引擎的 defaultHealthCheckTimeout（5s）。为什么独立于 ctx：
// 协调调用方传入的 ctx 可能是整轮协调的预算（长），健康检查只是其中一步，
// 给它正确的独立上界才能保证「一次失败的候选不拖慢整轮收敛」。
type HealthCheckTimeouter interface {
	HealthCheckTimeout() time.Duration
}

// Ambient 是一条「计划之外、由构建环境注入」的接线说明：build tag 分叉、
// init() 注册回调、外部代码直接改写全局钩子等。它不产生节点——内部对计划
// 不可分析——但必须可见：Compile 把每条 Ambient 投影为 Plan.Warnings 的
// ambient 诊断（I10），--plan 与 doctor 随计划打印。
type Ambient struct {
	// Name 是稳定身份（诊断的 Subject），如 "build-tag:grpcgw"。
	Name string
	// Detail 是人读说明：注入了什么、由什么条件触发。
	Detail string
}

// Reconciler 是协调钩子（[ReconcileFunc]）看到的运行期表面。引擎以自身
// 协调上下文实现（Has/Mount/Unmount 记归属并同步驱动组件生命周期；
// String/StringSlice 读期望态点路径）。
type Reconciler interface {
	// Name 是本协调器的声明名（Reconcile.Name）。
	Name() string
	// Settings 是本次协调统一的期望态快照。
	Settings() map[string]any
	// String 读取期望态中点路径的字符串值（缺失/nil → ""）。
	String(key string) string
	// StringSlice 读取期望态中点路径的字符串列表（支持 []string、[]any 与
	// 逗号分隔字符串；缺失/空值返回 nil）。
	StringSlice(key string) []string
	// Mounted 返回本协调器名下当前挂载的组件名（实际态）。
	Mounted() []string
	// Has 判断本协调器名下是否已挂载 name。
	Has(name string) bool
	// Mount 挂载一个由本协调器管理的组件（语义同运行期组件挂载：
	// Start + 纳入停机序列 + 审计事件）。
	Mount(ctx context.Context, name string, c Component) error
	// Unmount 卸载本协调器名下的组件（移除 + Dispose + 审计事件）。
	Unmount(ctx context.Context, name string) error
	// Replace 换芯一个组件（候选构建 → 健康检查 → 原子切引用 → 停旧 →
	// 更新基线，五步由引擎实现；ADR-0003）。失败时旧实例继续服务。
	Replace(ctx context.Context, name string, c Component) error
}

// ReconcileFunc 是期望态协调钩子（mech.Reconcile 的函数形状；幂等，
// 重复调用朝同一终态收敛）。
type ReconcileFunc func(ctx context.Context, rc Reconciler) error

// IdentityFunc 从 ctx 取审计事件的业务身份（subject/tenant）。返回空串即
// 空身份；实现必须纯函数式（只读 ctx，不得阻塞——审计旁路不阻断业务）。
// authn 到端口的适配由应用以 1 行 lambda 提供（框架不 import authn 类型）。
type IdentityFunc func(ctx context.Context) (subject, tenant string)

// ---- 审计段接缝（audit 契约段的装配词汇） ----

// 契约段 audit.backends 的取值（后端类型常量）。
const (
	// AuditTypeLog 是结构化日志后端（核心 LoggerAuditor，零依赖开箱即用，
	// std 内置无需 Provider 注册）。
	AuditTypeLog = "log"
	// AuditTypeStore 是落库后端（contrib/audit-gorm，业务注入 gorm 连接）。
	AuditTypeStore = "store"
	// AuditTypeStream 是 Redis Stream 异步后端（contrib/audit-stream，
	// 业务注入 redis 客户端）。
	AuditTypeStream = "stream"
)

// AuditProvider 按契约 Audit 段装配审计后端。
//
// res 是**已完成前置装配的运行态**（阶段 B 的 database/cache/storage 等
// 客户端）：审计后端若需 DB/Redis 连接，经类型化句柄取用（如 store 后端取
// storegorm.SQL.Resource(res) 的 *gorm.DB）。返回 (auditor, cleanup)：
// cleanup 承载后端资源释放，由引擎挂 Effect 逆序回放。
type AuditProvider func(ctx context.Context, cfg *bootstrapv1.Audit, res Runtime) (audit.Auditor, func(context.Context) error, error)

// ---- 可观测段接缝（tracer / metrics 契约段的装配词汇） ----

// TracerProvider 按契约 Tracer 段装配全局 trace 后端。
// 返回 shutdown（flush 缓冲 span，进程退出前调用），由引擎挂停机 Effect
// 逆序回放（最后执行，收集全部尾批 span）。未开启远端的实现返回 no-op
// shutdown。
type TracerProvider func(ctx context.Context, cfg *bootstrapv1.Tracer) (func(context.Context) error, error)

// MetricsExposure 是 metrics 暴露端（Prometheus 抓取独立监听面）的可关闭
// 句柄——MetricsProvider 产物契约。实现由能力包 pkg/metricshttp 提供。
// 引擎保证停机序「先 Stop 暴露端、再执行 flush」，尾批指标不因监听面
// 先收而丢失。
type MetricsExposure interface {
	// Stop 停止暴露端：关闭监听、排空在途请求。不 flush 指标——flush 归
	// MetricsProvider 返回的 shutdown。
	Stop(ctx context.Context) error
}

// MetricsProvider 按契约 Metrics 段装配指标后端。
// 返回 (exposure, flush)：exposure 是暴露端（无暴露面的实现返回 nil）；
// flush 关闭直推通道并释放 MeterProvider（引擎保证其在 Stop 暴露端之后执行）。
type MetricsProvider func(ctx context.Context, cfg *bootstrapv1.Metrics) (MetricsExposure, func(context.Context) error, error)

// ---- 协议驱动常量（多接线方共享的契约词汇，单一定义） ----

// DriverGRPCGateway 是契约 server.http.driver 的转码模式值：gateway 侧
// 装配与引擎侧校验/提示共用本常量——旧形态在 appkit 与 gateway 各写一份
// 同值字符串（模块环逼出的对偶），词汇层出现后它们同 import 本包，对偶
// 消失（SEG9-A4 的编译期对账）。
const DriverGRPCGateway = "grpc-gateway"

// ---- 变体声明数据（AppSpec.variants 的运行期投影，Q7） ----

// VariantDecl 是变体声明：无论是否命中都进计划——不带 tag 的构建也能回答
// 「这个应用声明了哪些变体、命中了会加什么」；命中的变体把声明增量
// （Effects）并入真实装配与计划。Active 由引擎按当前二进制的构建约束求值。
type VariantDecl struct {
	Name string `json:"name"`
	// When 是 Go 构建约束表达式（`//go:build` 行语法，如 "grpcgw && !nacos"）；
	// 空 = 无条件（手写声明的「总是命中」形态，生成物必须声明条件——Gate1
	// 拒绝空条件）。
	When string `json:"when,omitempty"`
	// BuildTags 是 When 的迁移糖：各项均须命中，等价于用 && 连接。
	// 与 When 互斥（同时声明在计划期报错），新声明请直接写 When。
	BuildTags []string `json:"buildTags,omitempty"`
	Detail    string   `json:"detail,omitempty"`
	// Effects 是变体命中时的装配增量（纯数据）：未命中也随声明进计划供审计。
	Effects VariantEffect `json:"effects,omitempty"`
	// Active 是命中结果（Compile 计算并写回；输入值被忽略）。
	Active bool `json:"active"`
}

// VariantEffect 是变体的装配增量：普通装配的一份声明式切片——命中时与手写
// 声明同等效力地进入计划与真实装配，带来源（variant:<name>）而非 ambient
// 逃逸舱（I11）。冲突规则（I4 同款）由引擎执行。
type VariantEffect struct {
	Components []VariantComponent `json:"components,omitempty"`
	Routes     []VariantRoute     `json:"routes,omitempty"`
	Patches    []VariantPatch     `json:"patches,omitempty"`
}

// VariantComponent 是变体新增的进程内组件声明：Name 是组件身份（与
// Component.Name() 对账，计划节点键 component.<name>）；Config 是它读取的
// 契约段（如 "biz.telemetry"），进计划的段消费视图。
type VariantComponent struct {
	Name   string `json:"name"`
	Config string `json:"config,omitempty"`
}

// VariantRoute 是变体新增的 REST 路由（计划清单；真实挂载由 VariantImpl 的
// WrapHTTP 提供——声明与实现必须同时存在）。
type VariantRoute struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	RPC    string `json:"rpc,omitempty"`
}

// VariantPatch 是变体对 bootstrap 契约段的改写（点路径 + 字符串值）。路径必须
// 指向契约里已存在的字符串字段；覆盖非空值须给 Reason。
type VariantPatch struct {
	Path   string `json:"path"`
	Value  string `json:"value"`
	Reason string `json:"reason,omitempty"`
}

// VariantImpl 是变体的运行期实现（由 //go:build 文件注册，和声明的 When
// 必须一致——不一致在计划期报错，见引擎 applyVariantEffects 的 I12 对账）：
//   - Components 与声明按 Name 一一对账（少/多都报错）；
//   - WrapHTTP 在声明了 Routes 时必供：挂载声明路由；未声明 Routes 时不得提供；
//   - Opts 是该变体贡献的普通装配声明（能力面/Provider 等）。
type VariantImpl struct {
	Name       string
	Components []Component
	WrapHTTP   func(http.Handler) http.Handler
	Opts       []Option
}
