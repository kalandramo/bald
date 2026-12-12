// assembly_plan_test.go 钉住 PR2 的边界：**预检所展示的就是运行时要执行的计划**。
//
// 三条验收（对应评审的三行）：
//
//	TestPreflight_BuildsNothing        只做预检：已声明节点进计划；构造钩子与
//	                                   Provider.Build 调用次数均为 0
//	TestAssembly_ConsumesDerivedPlan   同一份输入启动：构建阶段**装进 App 的**就是
//	                                   推导产出的那一份（同一指针），节点/依赖/路由
//	                                   与预检一致——不是两次预检互相比较
//	TestAssembly_VariantReflectedInBothPaths
//	                                   变体改变计划：两条路径都反映；且预检与构建
//	                                   都不把 handler 等运行时产物写回原始声明
//
// 边界（写进测试而不是只写注释）：**无副作用的是「从快照推导计划」，不是「取得
// 快照」**。读配置文件、连配置源发生在快照形成之前（Serve 的预装载）；快照一旦
// 形成（planInputs），推导阶段不再读文件、不连服务、不执行构造钩子。所以两次
// 独立运行若读到不同配置而得到不同计划，那是正确行为。
package appkit

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"

	"google.golang.org/grpc"

	"github.com/kalandramo/bald/api"
	bconf "github.com/kalandramo/bald/bconf"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	log "github.com/kalandramo/bald/log"
)

// countingSegProvider 是 Plan 与 Build 都计数的测试 Provider（segProvider 的包装）。
type countingSegProvider struct {
	inner segProvider
	plan  int32
	build int32
}

// StdDefault 让测试装置被认作「框架内置后端」（api.StdBackend）：server.http 段
// 只允许 std 身份声明，否则与业务 HTTP 面冲突（见 httpFaceTakenByProvider）。
// 测试里镜像这一身份，断言的是**计划行为**，不是 std 实现细节。
func (p *countingSegProvider) StdDefault() bool { return true }

func (p *countingSegProvider) Segments() []api.SegmentPath { return p.inner.segs }
func (p *countingSegProvider) Apply(d *api.Decl)           { d.Providers = append(d.Providers, p) }
func (p *countingSegProvider) Plan(ctx context.Context, s api.PlanScope) ([]api.Node, error) {
	atomic.AddInt32(&p.plan, 1)
	return p.inner.Plan(ctx, s)
}
func (p *countingSegProvider) Build(ctx context.Context, s api.ApplyScope, n api.Node) (api.Products, api.Cleanup, error) {
	atomic.AddInt32(&p.build, 1)
	return p.inner.Build(ctx, s, n)
}

// emptyBuild 是不要产物、不要清理的 Build 主体。
func emptyBuild(context.Context, api.ApplyScope) (api.Products, api.Cleanup, error) {
	return api.Products{}, nil, nil
}

// planSnapshot 取 App 当前计划——installPlan 装进去的那一份（构建阶段的输入）。
func planSnapshot(a *App) *api.Plan {
	a.plan.mu.RLock()
	defer a.plan.mu.RUnlock()
	return a.plan.current
}

// TestPreflight_BuildsNothing 场景 1：只做预检。
//
// 已声明的 HTTP / gRPC 节点出现在计划里；契约钩子（构造型）与 Provider.Build
// 一次都不执行——预检不得先造资源再报告。
func TestPreflight_BuildsNothing(t *testing.T) {
	cfgPath := writePlanConfig(t, "preflight-nothing",
		"server:\n  http: { addr: \"127.0.0.1:0\" }\n  grpc: { addr: \"127.0.0.1:0\" }\n")
	provHTTP := &countingSegProvider{inner: segProvider{segs: []api.SegmentPath{api.SegmentServerHTTP}, build: emptyBuild}}
	provGRPC := &countingSegProvider{inner: segProvider{segs: []api.SegmentPath{api.SegmentServerGRPC}, build: emptyBuild}}

	var httpHook, grpcHook int32
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			atomic.AddInt32(&httpHook, 1)
			return http.NotFoundHandler(), nil, nil
		}),
		api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
			atomic.AddInt32(&grpcHook, 1)
			return nil, nil, nil
		}),
		provHTTP, provGRPC,
	)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	for _, key := range []api.ResourceKey{nodeKey([]string{"server.http"}), nodeKey([]string{"server.grpc"})} {
		if !hasNode(p, key) {
			t.Fatalf("预检计划缺已声明节点 %q：%+v", key, p.Nodes)
		}
	}
	if got := atomic.LoadInt32(&httpHook); got != 0 {
		t.Fatalf("预检不得执行 HTTP 契约钩子，实际调用 %d 次", got)
	}
	if got := atomic.LoadInt32(&grpcHook); got != 0 {
		t.Fatalf("预检不得执行 gRPC 契约钩子，实际调用 %d 次", got)
	}
	if got := atomic.LoadInt32(&provHTTP.build); got != 0 {
		t.Fatalf("预检不得调用 Provider.Build（http），实际 %d 次", got)
	}
	if got := atomic.LoadInt32(&provGRPC.build); got != 0 {
		t.Fatalf("预检不得调用 Provider.Build（grpc），实际 %d 次", got)
	}
	// 反向：Plan 必须被调用，否则上面的「节点存在」是巧合。
	if got := atomic.LoadInt32(&provHTTP.plan); got < 1 {
		t.Fatalf("预检应调用 Provider.Plan，实际 %d 次", got)
	}
}

// TestAssembly_ConsumesDerivedPlan 场景 2：用同一份输入启动。
//
// 断言的是「构建阶段**实际收到的**计划」：derivePlan 的产物原样交给 buildFromPlan，
// 构建把它装进 App——所以比较的是 App 里那一份，而不是再来一次预检的打印结果。
// 指针相等是最强的形态：一旦构建阶段重新推导，指针必然不同。
func TestAssembly_ConsumesDerivedPlan(t *testing.T) {
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })

	cfg := bconf.NewBootstrap()
	provHTTP := &countingSegProvider{inner: segProvider{segs: []api.SegmentPath{api.SegmentServerHTTP}, build: emptyBuild}}
	provAfter := &countingSegProvider{inner: segProvider{
		segs:  []api.SegmentPath{api.SegmentServerGRPC},
		build: emptyBuild,
		plan: func(context.Context, api.PlanScope) ([]api.Node, error) {
			// 依赖非空，用于核对「dependsOn 也一致」。
			return []api.Node{{
				Key:       nodeKey([]string{"server.grpc"}),
				Phase:     api.PhaseServe,
				Priority:  testSegmentPriority("server"),
				Segments:  []string{"server.grpc"},
				DependsOn: []api.ResourceKey{nodeKey([]string{"server.http"})},
			}}, nil
		},
	}}

	var hookCalls int32
	d := newDecl(
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			atomic.AddInt32(&hookCalls, 1)
			return http.NotFoundHandler(), nil, nil
		}),
		provHTTP, provAfter,
	)

	in := planInputs{decl: d, cfg: cfg}
	pre, err := derivePlan(context.Background(), in)
	if err != nil {
		t.Fatalf("derivePlan: %v", err)
	}

	a, err := buildFromPlan(context.Background(), in, pre)
	if err != nil {
		t.Fatalf("buildFromPlan: %v", err)
	}

	got := planSnapshot(a)
	if got == nil {
		t.Fatal("构建后 App 里没有计划")
	}
	// 最强判据：装进去的就是推导产出那一份，不是重推的等价物。
	if got != pre.plan {
		t.Fatalf("构建阶段装进 App 的计划与推导产物不是同一份（指针不同）——构建路径重新推导了计划")
	}
	// 节点、依赖、路由逐项核对（即便同指针，也钉住「核对的是这些字段」）。
	if len(got.Nodes) != len(pre.plan.Nodes) {
		t.Fatalf("节点数不一致：构建 %d / 预检 %d", len(got.Nodes), len(pre.plan.Nodes))
	}
	for _, n := range pre.plan.Nodes {
		g := nodeByKey(got, n.Key)
		if g == nil {
			t.Fatalf("构建计划缺节点 %q", n.Key)
		}
		if !sameKeys(g.DependsOn, n.DependsOn) {
			t.Fatalf("节点 %q 的 dependsOn 不一致：构建 %v / 预检 %v", n.Key, g.DependsOn, n.DependsOn)
		}
	}
	if len(got.Routes) != len(pre.plan.Routes) {
		t.Fatalf("路由数不一致：构建 %d / 预检 %d", len(got.Routes), len(pre.plan.Routes))
	}
	// 构建阶段确实求值了钩子（证明「没重推计划」不是因为跳过了构建）。
	if atomic.LoadInt32(&hookCalls) != 1 {
		t.Fatalf("构建阶段应恰好执行一次 HTTP 契约钩子，实际 %d 次", atomic.LoadInt32(&hookCalls))
	}
	// Provider.Build 不在装配期执行：它在 Run 的 BeforeStart 链里按 a.plan 逐节点跑
	// （见 bootstrap.go 的 stageB）。本测试断言的是「装配装进去的计划就是推导的
	// 那一份」，Build 的真实执行由 stop_order / wiring 等既有判据覆盖。
}

// TestAssembly_VariantReflectedInBothPaths 场景 3：变体改变计划。
//
// 用一个新增组件的变体：预检与构建的计划都必须含该组件节点；并且两阶段都不得把
// 运行期产物写回**原始声明**（钩子产出的 handler、变体的组件增量都只落在副本上）。
func TestAssembly_VariantReflectedInBothPaths(t *testing.T) {
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })

	cfg := bconf.NewBootstrap()
	var hookCalls int32
	d := newDecl(
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			atomic.AddInt32(&hookCalls, 1)
			return http.NotFoundHandler(), nil, nil
		}),
		api.WithVariantDecls(api.VariantDecl{
			Name: "extra",
			Effects: api.VariantEffect{
				Components: []api.VariantComponent{{Name: "variant.comp"}},
			},
		}),
		api.WithVariantImpl(api.VariantImpl{
			Name:       "extra",
			Components: []api.Component{planComponent{name: "variant.comp"}},
		}),
	)

	const key = api.ResourceKey("component.variant.comp")

	in := planInputs{decl: d, cfg: cfg}
	pre, err := derivePlan(context.Background(), in)
	if err != nil {
		t.Fatalf("derivePlan: %v", err)
	}
	if !hasNode(pre.plan, key) {
		t.Fatalf("预检计划缺变体组件节点 %q：%+v", key, pre.plan.Nodes)
	}
	// 预检不改原始声明：组件增量落在推导副本上。
	if len(d.Components) != 0 {
		t.Fatalf("预检把变体组件写回了原始声明：%v", d.Components)
	}
	if d.HTTPHandler != nil {
		t.Fatal("预检把 handler 写回了原始声明")
	}

	a, err := buildFromPlan(context.Background(), in, pre)
	if err != nil {
		t.Fatalf("buildFromPlan: %v", err)
	}
	got := planSnapshot(a)
	if !hasNode(got, key) {
		t.Fatalf("构建计划缺变体组件节点 %q——两条路径对变体的反映不一致", key)
	}
	// 构建后原始声明仍不被写回（handler 只在运行时视图里）。
	if d.HTTPHandler != nil {
		t.Fatal("构建阶段把契约钩子产出的 handler 写回了原始声明")
	}
	if len(d.Components) != 0 {
		t.Fatalf("构建阶段把变体组件写回了原始声明：%v", d.Components)
	}
	if len(d.GRPCOptionFuncs) != 0 {
		t.Fatalf("构建阶段往原始声明追加了 gRPC 选项链：%d", len(d.GRPCOptionFuncs))
	}
	if atomic.LoadInt32(&hookCalls) != 1 {
		t.Fatalf("构建阶段应恰好执行一次钩子，实际 %d 次", atomic.LoadInt32(&hookCalls))
	}
}

// sameKeys 比较两个 ResourceKey 切片（顺序敏感：依赖序是声明语义）。
func sameKeys(a, b []api.ResourceKey) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
