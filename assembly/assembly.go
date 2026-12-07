// Package assembly 是**适配器作者**的稳定门面：写一个 Provider、读一份计划、
// 登记产物与清理，只需 import 这一个包，不必知道装配引擎的内部包路。
//
// 它只有别名与一行转发，没有独立实现：`Provider` 就是 `pkg/appkit/api.Provider`
// 本身（同一类型，不是同名新类型），所以两边可以互相赋值、共同演进，不会出现
// 「换门面即换接口」的断裂。assembly_test.go 用反射逐个钉住这条性质。
//
//	写 Provider   → import assembly
//	写业务应用     → import github.com/kalandramo/bald/app
//	只写业务代码   → 不 import 任何 bald 装配包
//
// 门面的承诺是「这里的名字不会因为内部重构而改」：`pkg/appkit/api` 仍是真相源，
// 但它跟着引擎走；本包跟着使用者走。旧路径继续可用（删除面 0），迁移是渐进的。
//
// 为什么函数用薄包装而不是 `var Providers = api.Providers`：包级变量可被任何
// 使用者重新赋值，门面就会变成可劫持的全局钩子。转发函数没有这个洞。
package assembly

import (
	"fmt"
	"strings"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// --- 声明与计划 ---

// Provider 消费契约段并构建该段产物。
type Provider = api.Provider

// Option 是一次装配声明（Provider 值本身也是 Option）。
type Option = api.Option

// Plan 是 Compile 的结果：节点按全局拓扑序排好，可打印可比较。
type Plan = api.Plan

// Node 是计划里的一个资源节点。
type Node = api.Node

// Products 是 Provider.Build 的产物集合（键 = 契约包导出的 api.Key）。
type Products = api.Products

// Product 是 Products 里的一条（键值对）。
type Product = api.Product

// Segment 是一个契约段的消费视图（谁在消费它、是否被白名单放行）。
type Segment = api.SegmentUse

// SegmentOverride 是一条显式覆盖授权；配合 OverrideSegment 使用。
type SegmentOverride = api.SegmentOverride

// ReloadPolicy 声明配置变更时该节点的处理方式。
type ReloadPolicy = api.ReloadPolicy

// ReloadPolicy 的三个取值。
const (
	ReloadStatic    = api.ReloadStatic
	ReloadReconcile = api.ReloadReconcile
	ReloadRestart   = api.ReloadRestart
)

// SegmentPath 是契约段路径的类型（ADR-0002 起**新命名类型**，真身在
// `api.SegmentPath`；此处别名转发）。字面量可直接传给 OverrideSegment / Providers，
// string 变量必须显式转换——拼错在编译期显形，不等到启动期报「段无消费者」。
// 序列化边界（`--plan` JSON / doctor / AppSpec）仍是 string。
type SegmentPath = api.SegmentPath

// ProviderID 是 Provider 身份定位符，维持字符串别名：它是对账键不是路径，
// 没有类型收紧的需求。
type ProviderID = string

// 框架自有稳定段常量（真身由 bconf proto 描述符派生生成，见 api 包的
// zsegment.gen.go 与对账测试；此处逐个别名转发，单一事实源在 proto）。
// 业务段（`biz.<path>`）不在这里：走下方 BizSegment 构造器；后端族子段
// （如 `cache.redis`）随能力包演进，不固定成常量——写裸字符串反而更诚实。
const (
	SegmentServerHTTP = api.SegmentServerHTTP
	SegmentServerGRPC = api.SegmentServerGRPC
	SegmentLogger     = api.SegmentLogger
	SegmentRegistry   = api.SegmentRegistry
)

// Phase 是节点所处的装配阶段。
type Phase = api.Phase

// Cleanup 是 Build 返回的释放钩子（可 nil）。
type Cleanup = api.Cleanup

// --- 作用域 ---

// PlanScope 是 Plan 能看到的世界：契约、声明、角色与设置快照。
type PlanScope = api.PlanScope

// ApplyScope 是 Build 能看到的世界：前序段产物已填充。
type ApplyScope = api.ApplyScope

// --- 声明构造器 ---

// Providers 把若干 Provider 打包成一个 Option。
func Providers(ps ...Provider) Option { return api.Providers(ps...) }

// OverrideSegment 显式授权「某条契约段路径可以被接管」，并给出一句理由。
//
// 没有这条授权时，同一条段路径被两个 Provider 声明会让编译直接报错；这正是
// 「覆盖必须显式」的落点（理由非空、每路径一条、登记了就必须有人声明）。
func OverrideSegment(path SegmentPath, reason string) Option { return api.OverrideSegment(path, reason) }

// BizSegment 声明一条业务配置段路径：BizSegment("greet") 即 "biz.greet"。
//
// 业务段的真相源是业务自己的配置，框架不替业务生成常量（ADR-0002 备选 B）；
// 构造器把前缀约定从口口相传变成一处校验。参数收**无前缀**的配置路径（与
// 配置文件里 `biz:` 层级下的写法一致），前缀由这里统一补——这就是本函数的全部
// 价值；已带前缀的输入在调用点当场 panic（与 mech.MustRegister 同款装配期
// 编程错误语义）：重复前缀几乎总是「把完整段路径当参数」的手误，报错文案
// 给出可直接粘的修正。空路径同理。
func BizSegment(path string) SegmentPath {
	if strings.HasPrefix(path, bizSegmentPrefix) {
		panic(fmt.Sprintf("assembly: BizSegment(%q): already carries the %q prefix; write BizSegment(%q) — the parameter is the path under the biz section, not the full segment", path, bizSegmentPrefix, strings.TrimPrefix(path, bizSegmentPrefix)))
	}
	if path == "" {
		panic("assembly: BizSegment(\"\"): empty business config path")
	}
	return SegmentPath(bizSegmentPrefix + path)
}

// bizSegmentPrefix 与引擎的 biz 段约定同源（pkg/appkit/segment_biz.go）。
const bizSegmentPrefix = "biz."
