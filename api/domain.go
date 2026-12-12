// domain.go 是业务域的装配期声明值（每域包导出一个 Domain，变参直传
// MustServe）。引擎消费（wireDomains、计划投影、协调登记）住在引擎；
// 本包只有声明形状。
package api

import (
	"context"
	"net/http"

	"google.golang.org/grpc"
)

// Domain 是业务域的装配期声明值。
//
// 三个钩子全部可选（nil = 该域不声明该面）；Name 必填且全应用唯一（装配期
// fail-fast，错误信息按域名定位）。钩子的 app 参数是 [Runtime]：域拿到的是
// 运行态**视图**（取资源/取配置/取注册中心），引擎编排面不可达。
type Domain struct {
	// Name 域名：fail-fast 错误定位与生成物清单（domains.gen.go）对账的标识。
	Name string

	// Declare 是域的计划期声明（纯函数，不构造实例）：返回的节点进入装配
	// 计划（非 Opaque），声明域自有资源、依赖与重载策略。
	// 节点 Phase 必须落在 wire 或其后（configure/bootstrap 归框架 Provider）；
	// Key 必填且全应用唯一，Kind 缺省 domain，Reload 缺省 static。Segments
	// 须是 BootstrapConfig 的真实字段路径，或业务配置路径 biz.<path>（拼错
	// 在计划期报错）；声明 ReloadReconcile 的节点须提供 Domain.Reconcile 且
	// 至少声明一个段。
	//
	// 长期语义（ADR-16 裁决）：Wire/Routes/Services 仍是实际接线点；声明了
	// Declare 时引擎不再逐个合成它们的 Opaque 节点，而是塌缩成一个
	// Key("domain.<name>.wire") 的 Opaque 节点——构造仍不透明，拓扑声明
	// 已可检视。省略 Declare 的域保持既有逐槽位投影。
	Declare func(ctx context.Context, s PlanScope) ([]Node, error)

	// Wire 域自我接线（装配期执行一次）：读自己的配置段（rt.Settings()）、
	// 构造自己的能力、持有自己的端口。执行时资源面已就绪
	// （Key[T].Resource 可取阶段 B 产物），业务 BeforeStart 钩子已跑完
	// （域可消费业务建立的运行期资源）。返回错误 = 启动失败（fail-fast）。
	Wire func(ctx context.Context, rt Runtime) error

	// Routes HTTP 路由注册：参数是 WithHTTP 声明的业务 handler（gin 场景即
	// *gin.Engine，域自行断言路由器类型——框架不 import 路由器）。在 Wire
	// 之后、server 构建之前调用，注册的路由随该 handler 一起挂载。gateway
	// 转码面接管 server.http 段时整体让位（不调用——同端口单面语义）。
	Routes func(h http.Handler) error

	// RouteTable 是 Routes/ApplyNode 实际挂载的 REST 路由清单（计划数据，
	// 不参与执行）：域把「我挂了哪些路由」从闭包副作用变成可检视声明。
	// 它是清单而不是实现：手写 Routes 闭包没有 RouteTable 时计划列不出来
	// （Compile 给 custom-routes 警告）；声明了 RouteTable 就必须有 HTTP 面。
	RouteTable []Route

	// Services gRPC service 注册：并入 server 构建的注册回调（业务注册在前、
	// 域按声明序在后）。与 ApplyNode 共存合法（延迟注册回调不在域窗口执行）；
	// 此时域不得再为服务注册声明 server.grpc 节点（计划期 fail-fast）。
	Services func(s *grpc.Server)

	// ApplyNode 是声明节点的执行点（目标形态）：引擎在域窗口内按**计划序**
	// 逐条调用 Declare 返回的节点，node 是该节点的计划投影。与兼容槽位
	// Wire/Routes 互斥（双写装配期 fail-fast）；失败 fail-fast、无回滚
	// （与 Wire 失败同语义）。声明节点应覆盖 ApplyNode 消费的配置段。
	ApplyNode func(ctx context.Context, rt Runtime, node Node) error

	// Reconcile 是域内可协调节点的协调钩子：Declare 返回 ReloadReconcile
	// 节点的域必须提供它（装配期 fail-fast）。配置热更时引擎按节点 Key 调用，
	// node 是新计划的期望节点，rt 提供资源面与新配置快照。
	// 与引擎 NodeReconciler 同一契约：幂等；返回错误时已应用摘要不更新，
	// Drift 如实报 Stale，下次变更重试。
	Reconcile func(ctx context.Context, rt Runtime, node Node) error
}

// Apply 把自身追加进声明（Provider 即 Option 同款约定：域声明值直接进变参）。
func (d Domain) Apply(decl *Decl) { decl.Domains = append(decl.Domains, d) }
