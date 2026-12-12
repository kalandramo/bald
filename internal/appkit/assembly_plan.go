package appkit

// assembly_plan.go 把装配切成三步，边界只有一条：
//
//	取得快照 → 推导计划 → 按计划构建
//
// **无副作用的是「从快照推导计划」，不是「取得快照」**。读配置文件、连配置源、
// 挂 env 层都发生在快照形成之前（Serve 的 preloadContract / 运行期 loadConfig）；
// 快照一旦形成，planInputs 就是推导的唯一输入——推导阶段不再读文件、不连服务、
// 不执行构造型钩子，也不把运行期产物写回调用方的声明。两次独立运行若读到不同
// 配置而得到不同计划，那是正确行为，不是不一致。
//
// 为什么要这样切：预检（--plan / doctor / Compile）与启动此前各推一遍计划，
// 预检靠「声明视图」、启动靠「钩子求值后的声明」——同一个域的 Declare 在两条
// 路径上看到的声明不同，节点就可能不同。让构建**消费本轮推导出的那份计划**
// 之后，「预检展示的就是要执行的」不再是巧合，而是构造上成立。
//
// 快照本身也是输入，**推导**不得改写它：变体补丁是用反射原地写契约字段的，所以
// derivePlan 先把 cfg 复制成本轮**有效配置**（补丁只落在副本上），再把有效配置
// 与 providers / plan 一起交给构建。「计划用了补丁、构建没用补丁」这种分叉从此
// 在类型上无法构造，而推导在成功与失败两条路径上都不碰调用方的对象。
//
// 活契约（调用方那个 cfg 对象）仍由构建阶段显式装载：它是 flag 绑定与 Provider
// ApplyScope 共同持有的那一份，热更新也往里落盘——所以「装回有效配置」是构建
// （有副作用的那一步）的动作，一次、可见、在推导之后。预检路径不构建，也就
// 永不改写快照。
//
// 构建阶段的两条纪律：不重新推导计划（节点增删只发生在 derivePlan），不重新
// 发现配置（配置已进 in.cfg 快照）。构建只做「按 ap.providers 逐节点执行 + 把
// 钩子产物装进运行时视图」。
//
// L3 段覆盖检查（checkSegmentCoverage）**不**在推导里做：它历史上只在两条路径
// 跑——预检（Compile）与「Provider 构建之后」（assemble 的 beforeStart）。把它
// 提前到装配期会改变错误出现时机（配置段无人消费的运行期失败变成装配期失败），
// 那不是本次重构要动的边界，故保持原位。

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/kalandramo/bald/api"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/errcode"
)

// planInputs 是计划推导的全部显式输入。
//
// decl 是调用方的**原始声明**：推导只读它（内部做副本），绝不写回——变体增量、
// 健康字段映射、钩子产物都落在副本上。cfg 是调用方的**原始快照**：同样只读——
// 推导内部先深拷贝一份再叠变体补丁，绝不写回它（否则同一份快照推第二次已不是
// 同一份输入，失败时还会留下半应用补丁的配置）。settings 与 cfg 一样是本轮快照：
// 取得它们可以读文件（发生在构造本结构之前），但进入本结构之后不再有任何 IO。
type planInputs struct {
	decl        *api.Decl
	cfg         *bootstrapv1.BootstrapConfig
	settings    map[string]any
	variantBase *variantState // 热更重算时复用；首次装配为 nil
}

// assemblyPlan 是本轮推导产物，也是构建阶段唯一的计划输入。
type assemblyPlan struct {
	// decl 是有效声明（变体已并入的拷贝）：构建视图以它为底，再叠加钩子产物。
	decl *api.Decl
	// cfg 是本轮**有效配置**（原始快照的深拷贝 + 变体补丁）：构建、启动同步与热
	// 更新都消费这一份。它与 providers / plan 一起产出，是为了让「计划与配置分叉」
	// 无法被拼出来——取计划就必须取它对应的那份配置。
	cfg *bootstrapv1.BootstrapConfig
	// providers 是节点序与停机序的唯一来源（阶段内拓扑 + (Priority, Key)）。
	providers *providerPlan
	// plan 是可检视投影：节点、依赖、路由与摘要。构建装进 App 的就是这一份，
	// 不再由 planFrom 重推。
	plan *api.Plan
	// variant 是本轮变体投影（组件/路由/包装函数/补丁）。
	variant *variantPlan
	// base 是「效果已并入」的基线，交给 App 供热更重算复用。
	base *variantState
}

// derivePlan 从「声明 + 快照」推导计划。纯函数：不执行构造型钩子、不调用
// Provider.Build、不读文件、不写回 in.decl 与 in.cfg。
//
// 产物里的 cfg 是本轮有效配置（= in.cfg 的深拷贝 + 变体补丁）：后续所有阶段都
// 消费它，不再回到 in.cfg。成本是一次 proto.Clone——配置消息的量级远轻于同一段
// 里本来就要做的拓扑排序，换来的是「同一份快照可安全反复推导」可被断言。
func derivePlan(ctx context.Context, in planInputs) (*assemblyPlan, error) {
	if in.cfg == nil {
		return nil, errors.New("appkit: assemble: bootstrap config is nil")
	}
	// 角色作用域的接线若在角色声明之前被应用，包内选项已经丢了（OnRole 按
	// 注册序求值）。这是声明本身的缺陷，与配置无关，故放在推导最前——预检与
	// 启动都在同一处 fail-fast，不会出现「--plan 红、启动静默少一块面」。
	if len(in.decl.RoleScopedDropped) > 0 {
		return nil, errcode.Wrap(errcode.CodePlanCompile, fmt.Errorf(
			"appkit: OnRole(%q, ...) was applied before the role was declared, so the options inside it were dropped; "+
				"declare WithRole(%q) before OnRole, or drop OnRole for single-role apps (declared role is %q)",
			in.decl.RoleScopedDropped[0], in.decl.RoleScopedDropped[0], in.decl.Role))
	}
	// 声明视图：整个推导只读副本。
	d := *in.decl
	// 域 Services 并入 gRPC 注册回调（与真实装配同源；只改副本）。
	composeDomainServices(&d)

	// 配置视图：变体补丁按反射路径原地写契约字段（applyVariantPatches 的 m.Set），
	// 所以这里就地把快照复制成引擎拥有的有效配置。此后本函数只读/只写 eff。
	eff := proto.Clone(in.cfg).(*bootstrapv1.BootstrapConfig)

	// 钩子读的是 middleware 段，而变体补丁在钩子求值之后重放段值——补丁改了
	// middleware 却不改变链是静默失效。快照必须在变体之前取，校验在变体之后做。
	var before *patchSnapshot
	if d.HTTPContract != nil || len(d.GRPCOptionContractFns) > 0 {
		srv := eff.GetServer()
		before = &patchSnapshot{
			http: proto.Clone(srv.GetHttp().GetMiddleware()),
			grpc: proto.Clone(srv.GetGrpc().GetMiddleware()),
		}
	}

	// 构建期变体（Q7）：命中变体的增量并入声明副本/契约——必须在 Provider 计划
	// 与能力校验之前（补丁可能改 server.http.driver 等段值）。
	vp, vbase, err := applyVariantEffects(&d, eff, in.variantBase)
	if err != nil {
		return nil, err
	}
	if before != nil {
		if err := before.verify(eff); err != nil {
			return nil, err
		}
	}

	// 段驱动装配计划：路径末者胜 → Provider.Plan → 节点冲突裁决 + 统一排序
	//（机制见 provider.go）。这是节点增删的**唯一**发生地。
	pp, err := newProviderPlan(ctx, &d, eff, in.settings)
	if err != nil {
		return nil, err
	}
	// 域声明解析（机制见 domain.go）：装配期校验 fail-fast。
	if err := validateDomains(&d, pp, eff.GetServer().GetGrpc() != nil); err != nil {
		return nil, err
	}
	// 契约 app 段的健康字段填进业务未表态的位——必须在能力校验之前：校验判的
	// 是映射后的路径（写的是副本）。
	applyContractHealth(&d, eff)
	if err := validateCapabilities(&d, eff, pp); err != nil {
		return nil, err
	}
	p, err := planFrom(ctx, &d, eff, in.settings, pp, vp)
	if err != nil {
		return nil, err
	}
	return &assemblyPlan{decl: &d, cfg: eff, providers: pp, plan: p, variant: vp, base: vbase}, nil
}
