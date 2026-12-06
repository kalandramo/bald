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

// SegmentPath 与 ProviderID 是**语义类型别名**（`=`，不是新命名类型）。
//
// 为什么用别名而不是新类型：OverrideSegment(path string, …) 与 Providers(...) 的签名
// 保持 string，任何既有调用点零改动；而写 Provider 的人可以给变量标注语义
// （`var p assembly.SegmentPath = assembly.SegmentServerHTTP`），读代码时一眼看出这是
// 段路径而不是随便一个字符串。等将来真要收紧成「只收 SegmentPath」时，常量已经在了。
type (
	SegmentPath = string
	ProviderID  = string
)

// 常用契约段路径。用它们而不是裸字符串：段名拼错在编译期就该被发现，而不是等到启动期
// 报「段无消费者」。这里只收**框架自有**的稳定段；业务段（`biz.<path>`）与后端族子段
// （如 `cache.redis`）随能力包演进而变，不适合固定成常量——写裸字符串反而更诚实。
const (
	SegmentServerHTTP SegmentPath = "server.http"
	SegmentServerGRPC SegmentPath = "server.grpc"
	SegmentLogger     SegmentPath = "logger"
	SegmentRegistry   SegmentPath = "registry"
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
func OverrideSegment(path, reason string) Option { return api.OverrideSegment(path, reason) }
