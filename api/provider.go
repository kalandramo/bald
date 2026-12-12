// provider.go 定义段驱动的装配抽象（v2：Plan/Build 分离）与产物词汇。
//
// 核心抽象：
//
//	type Provider interface {
//	    Option                            // Provider 值可直接作为 Option 传入 MustServe/NewApp
//	    Segments() []SegmentPath           // 声明消费/归属的契约段路径
//	    Plan(ctx, PlanScope) ([]Node, error)              // 纯函数：阶段/优先级/依赖/停机约束
//	    Build(ctx, ApplyScope, Node) (Products, Cleanup, error) // 唯一允许副作用的入口
//	}
//
// Build 返回 [Products]（类型化产物清单）而不是 any：产物键由契约包自己
// 导出的 [Key] 登记，写侧不存在「字符串拼错静默落错资源」的形状（v2 起；
// 旧的 map[string]any 约定已废除）。引擎按计划序执行 Build、把 Products
// 逐项入库、cleanup 挂节点停机槽位——编排语义住在引擎（pkg/appkit），
// 本包只有形状。
package api

import (
	"context"
	"fmt"
	"net/http"
	"reflect"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/audit"
	"github.com/kalandramo/bald/requestmetrics"
	"github.com/kalandramo/bald/registry"
)

// Option 配置 Decl 的装配期声明。
//
// Option 为**接口**：type Option interface{ Apply(*Decl) }——方法与参数类型
// 全公开，包外（contract/mech）可自持类型实现。重复 Apply 的幂等性由写入
// 语义决定（追加型累加）。
type Option interface {
	Apply(*Decl)
}

// optionFunc 把 func(*Decl) 适配为 Option（本包构造器的统一载体；
// 包外实现者自持类型实现 Apply，不经此适配）。
type optionFunc func(*Decl)

func (f optionFunc) Apply(d *Decl) { f(d) }

// Cleanup 是 Provider 产物的停机释放钩子（引擎 Effect 回放执行；nil 表示无资源）。
// 两种既有清理形状（无参 func() 与 func(context.Context) error）统一为带 ctx
// 形态——与 Effect 账本的 undo 签名同构，回放路径零适配。
type Cleanup func(context.Context) error

// CleanupFrom 把无参清理闭包适配为 Cleanup（nil 透传：无资源）。contract
// 包的既有工厂多为 func() 清理形态——这是它们接入段驱动装配的标准桥，
// 各 contract 包不再各自维护适配副本（J2）。
func CleanupFrom(cleanup func()) Cleanup {
	if cleanup == nil {
		return nil
	}
	return func(context.Context) error { cleanup(); return nil }
}

// PlanScope 是 Plan 的输入（纯数据；Provider 不得改写 Decl）。
type PlanScope struct {
	// Config 已定形的契约（只读）。阶段 A 的 logger Plan 可为 nil。
	Config *bootstrapv1.BootstrapConfig
	// Decl 全部装配期声明（只读）。
	Decl *Decl
	// Role 应用角色（WithRole 声明；单角色应用为空）。
	Role string
	// Settings 是合并后的配置快照（只读，含业务段）——`biz.<path>` 段的
	// 期望态摘要取自这里。Compile/--plan 为文件 + env 基线；真实启动与热更为
	// 完整合并（含 flag）。计划期不得据此做 I/O。
	Settings map[string]any
}

// Runtime 是声明侧闭包（[Domain] 钩子、[AuditProvider]、[ApplyScope].App）
// 看到的装配运行态表面。引擎 *appkit.App 是其唯一实现；接口只收窄到词汇
// 需要的能力——声明不该能驱动 Run/停机这类编排动作（服务定位器面由此
// 编译期封顶）。
type Runtime interface {
	// LookupResource 按稳定键取已装配产物（[Key].Resource 的管道面）。
	// 业务代码请经类型化句柄取值，不直接调本方法（assembly-r03）。
	LookupResource(key ResourceKey) (any, bool)
	// Registrar 取已装配注册中心（未装配为 nil）。
	Registrar() registry.Registrar
	// Settings 取合并后的配置快照（含业务段；store 未装载时为 nil）。
	Settings() map[string]any
	// HTTPHandler 取业务 HTTP handler（WithHTTP/契约钩子求值后的形态；
	// 未声明 HTTP 面为 nil）。
	HTTPHandler() http.Handler

	// ---- App 作用域运行时依赖（ADR-0004 一期） ----
	//
	// 四个取值方法让声明侧（Domain 钩子、Provider.Build）不必读写包级全局表：
	// 未显式配置时各自回退默认值（见 [RuntimeDeps] 的包注释），所以「不配置」
	// 与「按旧口径用全局」行为一致。恒不返回 nil。

	// Logger 取本 App 的日志后端。
	Logger() log.Logger
	// Codecs 取本 App 的编解码器注册表实例。
	Codecs() *encoding.Registry
	// Auditor 取本 App 的审计接收后端（解析序同引擎的 resolveAuditor）。
	Auditor() audit.Auditor
	// Metrics 取本 App 的指标记录器。
	Metrics() requestmetrics.Recorder
}

// ApplyScope 是 Build 的输入（PlanScope + 资源容器与当前节点）。
type ApplyScope struct {
	Config *bootstrapv1.BootstrapConfig
	Decl   *Decl
	Role   string
	// App 运行态表面：阶段 B 起非 nil，且前序节点产物已填充。
	App Runtime
	// Node 正在应用的节点（Plan 返回的那一个）。
	Node Node
}

// Discovery 取出已装配注册中心的发现半边（服务发现的消费口）。
//
// 先读 App：registry 段的产物只落在 App 上（阶段 B 的 SetRegistrar），
// Decl.Registrar 只承载显式实例那条路；Decl 作回退供无 App 的调用面
// （手工 Build 的测试/编排器）使用。
//
// 消费方（出站客户端、gateway）要排在 registry 节点之后构建——否则取到的
// 是「那一刻还没有」而不是配置错误。
func (s ApplyScope) Discovery() (registry.Discovery, error) {
	var r registry.Registrar
	if rt, ok := asLive(s.App); ok {
		r = rt.Registrar()
	}
	if r == nil && s.Decl != nil {
		r = s.Decl.Registrar
	}
	if r == nil {
		return nil, fmt.Errorf("no registry is assembled (declare the registry segment or pass Registrar(...))")
	}
	d, ok := r.(registry.Discovery)
	if !ok {
		return nil, fmt.Errorf("assembled registrar %T does not implement registry.Discovery", r)
	}
	return d, nil
}

// asLive 把 Runtime 表面解包为非 nil 实例：接口字段装 typed-nil 指针时
// `!= nil` 为真但方法调用 panic，这里统一判掉（reflect 判 nil 指针）。
func asLive(rt Runtime) (Runtime, bool) {
	if rt == nil {
		return nil, false
	}
	rv := reflect.ValueOf(rt)
	if rv.Kind() == reflect.Pointer && rv.IsNil() {
		return nil, false
	}
	return rt, true
}

// Provider 消费契约段并构建该段产物（v2）。
//
// Segments 声明**契约段路径**：顶层段名（"database"、"audit"）或子段路径
// （"database.sql"、"server.http"）。不同路径并存；同一路径被多个 Provider
// 声明时**默认编译报错**（v0.64.0 起，ADR-0001）——唯一例外是 [OverrideSegment]
// 登记过的路径，此时末位声明者接管（覆盖 std 默认后端）。
//
// Plan 必须是纯函数：不写文件、不发网络、不改全局、不构造实例。返回的节点
// 必须包含 Key 与 Phase；Segments 缺省取 Segments()；Kind/Origin/Reload 缺省
// 由引擎填充。每个 Provider 恰好一个节点。
//
// Build 仅在「至少一条声明路径实际出现于契约」时被调用（段缺失 = 跳过，
// 合法语义）；config 段无条件构建。Build 失败 = fail-fast，启动中止。
// （方法名沿用 v1 的 Build：Option 已占用 Apply(*Decl)，Go 无方法重载。）
//
// 产物形状按 [Products] 逐项显式登记（键 = 契约包导出的 [Key]）；无产物
// 返回零值 Products。
//
// Provider 嵌入 Option（Apply 把自身追加进声明）——Provider 值可直接作为
// MustServe/NewApp 的变参项，与 std.Standard()、业务域 Option 并列。
type Provider interface {
	Option
	// Segments 声明本 Provider 消费的契约段路径（非空；空路径装配期报错）。
	// 返回类型是 [SegmentPath]（ADR-0002）：字面量可直接写，string 变量需显式转换。
	Segments() []SegmentPath
	// Plan 返回本 Provider 的资源节点（恰好一个）。
	Plan(ctx context.Context, s PlanScope) ([]Node, error)
	// Build 构建节点产物（逐项类型化，见 [Products]）。
	Build(ctx context.Context, s ApplyScope, n Node) (Products, Cleanup, error)
}

// StdBackend 标记「框架内置后端 Provider」（计划 Origin=OriginStd 的身份对偶）。
// 引擎判定段归属时用它区分「内置默认」与「用户接管」——例如 server.http 被
// 非内置 Provider 接管即转码面形态（L3 覆盖与 handler 让位判据）。内置件在
// std 组合包实现本接口；第三方 Provider 不实现。
//
// 取代旧形态「引擎对具体 std Provider 类型做类型断言」：Provider 实现搬家
// （standard.go → std 包）后断言会静默失效，接口标记则跨包成立。
type StdBackend interface {
	StdDefault() bool
}

// Providers 把多个 Provider 打包为一个 Option（单个 Provider 本身也是
// Option，二者按可读性选用）。
func Providers(ps ...Provider) Option {
	return optionFunc(func(d *Decl) {
		for _, p := range ps {
			if p != nil {
				d.Providers = append(d.Providers, p)
			}
		}
	})
}

// 优先级常量：同阶段 ready 集合的显式排序键（越小越先）。数值是 Provider
// 声明的一部分（不再是引擎手工表）；第三方可自选任意值，默认 0。
const (
	PriorityLogger   = 10 // 阶段 A/B 日志引导（先于其它阶段 B 资源）
	PriorityRegistry = 20
	// PriorityClient 紧跟 registry：出站客户端的 discovery 目标要在 Build 期
	// 取注册中心的发现半边（registry 段产物先落 App），排在它之后才拿得到。
	PriorityClient   = 25
	PriorityTracer   = 30
	PriorityMetrics  = 40
	PriorityDatabase = 50
	PriorityCache    = 60
	PriorityStorage  = 70
	PriorityAudit    = 80 // 审计依赖 database/cache/storage 客户端就绪
	PriorityWorkflow = 100
	PriorityBroker   = 110
)
