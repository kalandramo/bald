// domain.go 实现业务域一等概念 appkit.Domain。
//
// 域是「每域包导出一个声明值」的一等 Option：api.Domain 实现 Option（Apply 追加进
// api.Decl.Domains——Provider 同款手法），变参直传 MustServe：
//
//	appkit.MustServe(ctx, std.Standard(), authv1.Domain, dictv1.Domain)
//
// 接缝约定：appkit 只接受「域声明值」，不新增注册
// 表式 API；域清单的承载者是生成文件（Go 无运行期包发现，bald gen
// domain 产出 domains.gen.go 聚合清单；_example 的手写 domains.gen.go 即其
// 目标形态）。init() 自注册禁止（「不做 init() 自注册」哲学）。
//
// 槽位（以 bald-admin 20 域的真实诉求裁剪，YAGNI）：
//   - ApplyNode：声明节点的执行点——引擎在域窗口内按计划序逐条调用，声明
//     从「拓扑」变成「可执行资源」（目标形态，设计 §4.6）；与兼容槽位互斥；
//   - Wire：域在装配期自我接线——读自己的配置段（app.Settings() 快照）、构造
//     自己的能力（限流/熔断/重试等）、持有自己的端口（业务能力策略住域：
//     读业务阈值的构造器归域包，装配层不再出现业务阈值）；
//   - Routes：HTTP 路由注册——接收 api.WithHTTP 声明的业务 handler（gin 场景即
//     *gin.Engine；appkit 不 import 路由器，路由器耦合由域自持），在 server
//     构建前生效；gateway 转码面占用 server.http 端口时让位（同端口单面语义）；
//   - Services：gRPC service 注册——并入 server 构建的注册回调（业务注册在
//     前、域按声明序在后），实现端口由 Wire/ApplyNode 构造；
//   - Reconcile：Declare 声明的 ReloadReconcile 节点的协调钩子——配置热更
//     时重建域自有资源（设计 §4.6 的目标形态补全：声明节点不再只是拓扑）。
//
// 裁剪说明（为何没有迁移/ConfigKeys 槽位）：
//   - 迁移：执行迁移需要存储栈类型（gorm AutoMigrate），appkit 不 import 存储
//     栈——域在 Wire 内经类型化资源句柄取连接自行执行（如
//     storegorm.SQL.Resource(app)；bald-admin audit_wiring.go 的 AutoMigrate
//     即既有先例）；声明式迁移清单由 gen domain 生成物承载。
//   - ConfigKeys：业务配置段只进 Settings 快照、不进契约（bald-admin 的 biz
//     段先例——业务键被契约 Unmarshal 丢弃，与 L3 段覆盖检查无交互）；
//     StrictContract 白名单由应用声明（appkit.StrictContract）。
//
// Wire/ApplyNode 执行时点（域 BeforeStart 钩子；Wire 按注册序执行，ApplyNode
// 按计划序执行声明节点，wiring_order_test 族钉住）：
//
//	框架钩子（契约装载 + 阶段 B Provider 循环 + L3）→ 业务 BeforeStart → 域 →
//	迟后阶段（server Provider）→ 额外服务器工厂
//
// 该窗口由两约束夹出：域需要资源面已就绪（阶段 B 产物经 Key[T].Resource 可取）；
// 域的路由/服务注册须在 server 构建前生效。放在业务钩子之后，域还能消费业务
// 钩子建立的运行期资源（bald-admin 的 authenticator/仓储均建于 BeforeStart）。
// 多域次序 = 声明序（api.Decl.Domains 的 Apply 追加序 = MustServe 变参序）；任一
// 域 Wire/Routes/ApplyNode 失败 fail-fast（错误带域名，经 Run 的 beforeStart
// 失败路径回滚账本）。NewApp 不消费 Domains（非第二条装配路径，见 NewApp
// 注释）。
package appkit

import (
	"context"
	"fmt"
	"strings"

	"github.com/kalandramo/bald/errcode"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"google.golang.org/grpc"
)

// httpFacePresent 报告 server.http 上是否存在可挂路由的面：WithHTTP/
// WithHTTPContract 声明的业务 handler，或第三方 Provider 接管该段（转码面即此
// 形态——端口有面，gin 路由让位）。
// 判据来自已解析的 Provider 计划，与执行同源：`--plan` 预检和真实启动对同一批
// 域声明给出同一个结论。
func httpFacePresent(d *api.Decl, pp *providerPlan) bool {
	return hasHTTPFace(d) || pp.httpFaceTakenByProvider()
}

// validateDomains 装配期校验域声明（构造期 fail-fast，先于阶段 A Logger 等
// 一切副作用）：
//   - Name 必填且唯一（生成期校验「name 唯一」的运行期镜像）；
//   - ApplyNode 需有 Declare 可执行，且不与 Wire/Routes 混用（否则接线跑
//     两遍；Services 是延迟注册回调，不在此列）；
//   - Routes 需有 HTTP 面可挂（WithHTTP 的业务 handler，或转码面 Provider 接管
//     server.http——gateway 面运行期让位语义见 Routes 字段注释）；
//   - Services 需契约 server.grpc 段存在（与 WithGRPC 的既有 fail-fast 同语义）。
func validateDomains(d *api.Decl, pp *providerPlan, grpcPresent bool) error {
	seen := map[string]bool{}
	for i, dom := range d.Domains {
		if dom.Name == "" {
			return fmt.Errorf("appkit: domain[%d] (%T) declares no Name", i, dom)
		}
		if seen[dom.Name] {
			return fmt.Errorf("appkit: duplicate domain name %q (each domain must be declared once)", dom.Name)
		}
		seen[dom.Name] = true
		if dom.ApplyNode != nil {
			if dom.Declare == nil {
				return fmt.Errorf("appkit: domain %q declares ApplyNode but no Declare (nothing to execute)", dom.Name)
			}
			if dom.Wire != nil || dom.Routes != nil {
				return fmt.Errorf("appkit: domain %q mixes ApplyNode with compat hooks Wire/Routes "+
					"(wiring would run twice; move the construction into the declared nodes)", dom.Name)
			}
		}
		if dom.Routes != nil && !httpFacePresent(d, pp) {
			return fmt.Errorf("appkit: domain %q declares Routes but no HTTP face is declared "+
				"(use appkit.WithHTTP, or declare a grpc-gateway provider for server.http)", dom.Name)
		}
		if dom.Services != nil && !grpcPresent {
			return fmt.Errorf("appkit: domain %q declares Services but bootstrap.server.grpc is nil", dom.Name)
		}
		if len(dom.RouteTable) > 0 {
			if !httpFacePresent(d, pp) {
				return fmt.Errorf("appkit: domain %q declares RouteTable but no HTTP face is declared "+
					"(use appkit.WithHTTP, or declare a grpc-gateway provider for server.http)", dom.Name)
			}
			for i, r := range dom.RouteTable {
				method := strings.ToUpper(strings.TrimSpace(r.Method))
				if !httpRoutingMethods[method] {
					return fmt.Errorf("appkit: domain %q route[%d]: unknown HTTP method %q", dom.Name, i, r.Method)
				}
				path := strings.TrimSpace(r.Path)
				if path == "" || !strings.HasPrefix(path, "/") {
					return fmt.Errorf("appkit: domain %q route[%d]: path %q must start with \"/\"", dom.Name, i, r.Path)
				}
			}
		}
	}
	return nil
}

// composeDomainServices 把域 Services 并入声明的 gRPC 注册回调（业务注册在
// 前、域按声明序在后）。业务未声明注册回调而域有 Services 时合成仅有域的
// 回调——std server Provider 据此正常构建 gRPC 面（与 api.WithGRPC 同一通道，
// 拦截器链等选项声明照常生效）。注册回调是闭包：域实现端口由 Wire 构造，
// 本函数在装配期只合成调用点，解引用发生在迟后阶段 server 构建时。
func composeDomainServices(d *api.Decl) {
	if len(d.Domains) == 0 {
		return
	}
	business := d.GRPCRegister
	if business == nil && !hasDomainServices(d.Domains) {
		return
	}
	domains := d.Domains
	d.GRPCRegister = func(s *grpc.Server) {
		if business != nil {
			business(s)
		}
		for _, dom := range domains {
			if dom.Services != nil {
				dom.Services(s)
			}
		}
	}
}

// hasDomainServices 报告是否有域声明 Services。
func hasDomainServices(domains []api.Domain) bool {
	for _, d := range domains {
		if d.Services != nil {
			return true
		}
	}
	return false
}

// declaredDomainNodes 调用 Declare 并规范化返回节点（纯函数投影，不构造实例）。
// 校验：Key 必填；Phase 必须落在 wire/serve/drain/teardown（configure/bootstrap
// 归框架 Provider）；Kind 缺省 domain；来源统一标记为 OriginDomain。
func declaredDomainNodes(ctx context.Context, dom api.Domain, scope api.PlanScope) ([]api.Node, error) {
	raw, err := dom.Declare(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("appkit: domain %q: declare: %w", dom.Name, err)
	}
	out := make([]api.Node, 0, len(raw))
	for i, n := range raw {
		if n.Key == "" {
			return nil, fmt.Errorf("appkit: domain %q: declared node #%d: empty key", dom.Name, i)
		}
		if n.Phase < api.PhaseWire {
			return nil, fmt.Errorf("appkit: domain %q: declared node %q: phase %s is framework-owned "+
				"(declare wire/serve/drain/teardown)", dom.Name, n.Key, n.Phase)
		}
		if n.Phase > api.PhaseTeardown {
			return nil, fmt.Errorf("appkit: domain %q: declared node %q: unknown phase %s", dom.Name, n.Key, n.Phase)
		}
		for _, seg := range n.Segments {
			// 拼错的段只是「消费了一个不存在的路径」：L3 覆盖检查看不到它，
			// 期望态摘要也退化成 Key/Kind 常量（reconcile 节点将永不触发）。
			// `biz.<path>` 指向 Settings 快照的业务段（Q8），其余必须是
			// BootstrapConfig 字段路径。
			if !segmentPathKnown(seg) {
				if _, ok := bizSegmentPath(seg); !ok {
					return nil, fmt.Errorf("appkit: domain %q: declared node %q: unknown segment path %q (want a BootstrapConfig field path like \"server.http\" or a business-config path like \"biz.<section>\")", dom.Name, n.Key, seg)
				}
			}
		}
		if n.Strategy != api.StrategyInPlace && n.Reload != api.ReloadReconcile {
			return nil, errcode.Wrap(errcode.CodeStrategyMixed,
				fmt.Errorf("appkit: domain %q: declared node %q: strategy=%s is only meaningful with reload=reconcile", dom.Name, n.Key, n.Strategy))
		}
		if n.Reload == api.ReloadReconcile {
			// 可协调节点必须可收敛：段缺失时期望态摘要只剩 Key/Kind，配置
			// 变更永远 diff 不出该节点（钩子静默不触发）；钩子缺失时引擎
			// 无法重建域自有状态。两种静默失效都在计划期拦下。
			if dom.Reconcile == nil {
				return nil, fmt.Errorf("appkit: domain %q: declared node %q: reload=reconcile requires Domain.Reconcile", dom.Name, n.Key)
			}
			if dom.Wire == nil && dom.ApplyNode == nil {
				// Wire/ApplyNode 是域资源的唯一构造点；启动后记「已应用」必须有
				// 真实实际态可对应，否则 Drift 从第一天起就在说谎。
				return nil, fmt.Errorf("appkit: domain %q: declared node %q: reload=reconcile requires Domain.Wire or Domain.ApplyNode (the construction point of the reconcilable state)", dom.Name, n.Key)
			}
			if len(n.Segments) == 0 {
				return nil, fmt.Errorf("appkit: domain %q: declared node %q: reload=reconcile requires at least one segment (desired state is derived from segment contents)", dom.Name, n.Key)
			}
		}
		if dom.ApplyNode != nil && n.Opaque {
			// 引擎逐条执行的节点不可能「构造不透明」——这个标记只会让
			// Opaque 计数虚高，掩盖真正未迁移的部分。
			return nil, fmt.Errorf("appkit: domain %q: declared node %q: ApplyNode domain must declare non-opaque nodes", dom.Name, n.Key)
		}
		if dom.ApplyNode != nil && claimsSegment(n.Segments, "server.grpc") {
			// grpc.Server 在 ApplyNode 的窗口（域 BeforeStart）里还不存在；
			// 服务注册只能走 api.Domain.Services（server 构建时的延迟回调）。
			// 声明该节点而执行点无法兑现 = 计划说谎，计划期拦下。
			return nil, fmt.Errorf("appkit: domain %q: declared node %q: server.grpc cannot be applied in the domain window "+
				"(register services with Domain.Services instead)", dom.Name, n.Key)
		}
		if n.Kind == "" {
			n.Kind = "domain"
		}
		n.Origin = api.OriginDomain
		out = append(out, n)
	}
	return out, nil
}

// claimsSegment 报告节点声明的段是否落在 path 之下（含 path 本身）。
func claimsSegment(segments []string, path string) bool {
	for _, seg := range segments {
		if seg == path || strings.HasPrefix(seg, path+".") {
			return true
		}
	}
	return false
}

// domainCompatNode 把声明了 Declare 的域的兼容槽位塌缩成单一 Opaque 节点：
// 构造仍不透明，但只占一个逃逸舱名额（设计 §4.6）。无任何兼容钩子时返回
// false——纯声明域不产生构造节点。
func domainCompatNode(dom api.Domain, spec *api.Decl) (api.Node, bool) {
	if dom.ApplyNode != nil {
		return api.Node{}, false // 节点由引擎逐条执行，构造不再不透明
	}
	var segs []string
	if dom.Routes != nil && hasHTTPFace(spec) {
		segs = append(segs, "server.http") // 与 wireDomains 的调用条件同源
	}
	if dom.Services != nil {
		segs = append(segs, "server.grpc")
	}
	if dom.Wire == nil && len(segs) == 0 {
		return api.Node{}, false
	}
	return api.Node{
		Key:      api.ResourceKey("domain." + dom.Name + ".wire"),
		Kind:     "domain",
		Segments: segs,
		Phase:    api.PhaseWire,
		Reload:   api.ReloadStatic,
		Opaque:   true,
		Origin:   api.OriginDomain,
	}, true
}

// wireDomains 执行域装配（域 BeforeStart 钩子体）：
//   - ApplyNode 域：其声明节点按**计划序**逐条执行（Phase → Priority → Key，
//     跨域依赖由计划保证）；节点是计划的投影，执行失败带域名与节点 Key；
//   - 兼容钩子域：声明序逐域 Wire → Routes（ApplyNode 域没有兼容钩子，
//     见 validateDomains）。
//
// Services 不在此调用——已并入 GRPCRegister，由迟后阶段 server 构建时调用。
func wireDomains(ctx context.Context, a *App, spec *api.Decl, owner map[api.ResourceKey]api.Domain, plan *api.Plan) error {
	if plan != nil {
		for _, n := range plan.Nodes {
			dom, ok := owner[n.Key]
			if !ok || dom.ApplyNode == nil {
				continue
			}
			if err := dom.ApplyNode(ctx, a, n); err != nil {
				return fmt.Errorf("appkit: domain %q: apply %q: %w", dom.Name, n.Key, err)
			}
		}
	}
	for _, dom := range spec.Domains {
		if dom.ApplyNode != nil {
			continue
		}
		if dom.Wire != nil {
			if err := dom.Wire(ctx, a); err != nil {
				return fmt.Errorf("appkit: domain %q: %w", dom.Name, err)
			}
		}
		if dom.Routes != nil && spec.HTTPHandler != nil {
			if err := dom.Routes(spec.HTTPHandler); err != nil {
				return fmt.Errorf("appkit: domain %q routes: %w", dom.Name, err)
			}
		}
	}
	return nil
}
