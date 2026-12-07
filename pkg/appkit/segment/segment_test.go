package segment

import (
	"context"
	"reflect"
	"testing"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// TestFamilyDefaultsMatchPilots 钉住段族表与 contract 包现行手写 Plan 字面量
// 逐字段一致（A4 判据的单元形态：试点迁移后既有集成测试不改一字仍绿）。
func TestFamilyDefaultsMatchPilots(t *testing.T) {
	cases := []struct {
		path string
		want api.Node
	}{
		{"server.cron", api.Node{Key: "server.cron", Segments: []string{"server.cron"}, Phase: api.PhaseServe}},
		{"server.mcp", api.Node{Key: "server.mcp", Segments: []string{"server.mcp"}, Phase: api.PhaseServe}},
		{"cache.redis", api.Node{Key: "cache.redis", Segments: []string{"cache.redis"}, Phase: api.PhaseBootstrap, Priority: api.PriorityCache, Reload: api.ReloadRestart, EffectName: "appkit:cache-clients"}},
		{"registry.etcd", api.Node{Key: "registry.etcd", Segments: []string{"registry.etcd"}, Phase: api.PhaseBootstrap, Priority: api.PriorityRegistry, Reload: api.ReloadRestart, EffectName: "appkit:registrar-client"}},
		{"broker.kafka", api.Node{Key: "broker.kafka", Segments: []string{"broker.kafka"}, Phase: api.PhaseBootstrap, Priority: api.PriorityBroker, Reload: api.ReloadRestart, EffectName: "appkit:broker-clients"}},
		{"instrumentation.otlp", api.Node{Key: "instrumentation.otlp", Segments: []string{"instrumentation.otlp"}, Phase: api.PhaseBootstrap, Priority: api.PriorityMetrics, Reload: api.ReloadRestart, EffectName: "appkit:instrumentation-otlp"}},
		{"instrumentation.prometheus", api.Node{Key: "instrumentation.prometheus", Segments: []string{"instrumentation.prometheus"}, Phase: api.PhaseBootstrap, Priority: api.PriorityMetrics, Reload: api.ReloadRestart, EffectName: "appkit:instrumentation-prometheus"}},
		{"storage.s3", api.Node{Key: "storage.s3", Segments: []string{"storage.s3"}, Phase: api.PhaseBootstrap, Priority: api.PriorityStorage, Reload: api.ReloadRestart, EffectName: "appkit:storage-clients"}},
		{"tracer", api.Node{Key: "tracer", Segments: []string{"tracer"}, Phase: api.PhaseBootstrap, Priority: api.PriorityTracer, Reload: api.ReloadRestart, EffectName: "appkit:tracer-shutdown"}},
		{"client", api.Node{Key: "client", Segments: []string{"client"}, Phase: api.PhaseBootstrap, Priority: api.PriorityClient, Reload: api.ReloadStatic}},
		// S4 补族：值 = stdAuditProvider / admin appBindingProvider 手写字面量
		// （不含 Kind/Origin 身份位——由声明者经 Opt 显式给，见迁移点）。
		{"audit", api.Node{Key: "audit", Segments: []string{"audit"}, Phase: api.PhaseBootstrap, Priority: api.PriorityAudit, Reload: api.ReloadReconcile, TeardownAfter: []api.ResourceKey{"*"}, EffectName: "appkit:audit-restore"}},
		{"app", api.Node{Key: "app", Segments: []string{"app"}, Phase: api.PhaseBootstrap}},
		{"config", api.Node{Key: "config", Segments: []string{"config"}, Phase: api.PhaseConfigure, Reload: api.ReloadRestart}},
		{"database.sql", api.Node{Key: "database.sql", Segments: []string{"database.sql"}, Phase: api.PhaseBootstrap, Priority: api.PriorityDatabase, Reload: api.ReloadRestart, EffectName: "appkit:database-clients"}},
		{"metrics", api.Node{Key: "metrics", Segments: []string{"metrics"}, Phase: api.PhaseBootstrap, Priority: api.PriorityMetrics, Reload: api.ReloadRestart, TeardownAfter: []api.ResourceKey{"logger"}, EffectName: "appkit:metrics-server"}},
		// A-10 补族：workflow 与资源域同口径；logger = stdLoggerProvider 手写字面量。
		{"workflow.argo", api.Node{Key: "workflow.argo", Segments: []string{"workflow.argo"}, Phase: api.PhaseBootstrap, Priority: api.PriorityWorkflow, Reload: api.ReloadRestart, EffectName: "appkit:workflow-clients"}},
		{"logger", api.Node{Key: "logger", Segments: []string{"logger"}, Phase: api.PhaseBootstrap, Priority: api.PriorityLogger, Reload: api.ReloadReconcile, EffectName: "appkit:bootstrap-logger"}},
	}
	nop := func(context.Context, api.ApplyScope, api.Node) (api.Products, api.Cleanup, error) {
		return api.Products{}, nil, nil
	}
	for _, c := range cases {
		got, err := New(api.SegmentPath(c.path), nop).Plan(context.Background(), api.PlanScope{})
		if err != nil {
			t.Fatalf("%s: Plan: %v", c.path, err)
		}
		if len(got) != 1 {
			t.Fatalf("%s: Plan 节点数 = %d, want 1", c.path, len(got))
		}
		if !reflect.DeepEqual(got[0], c.want) {
			t.Errorf("%s: 派生节点与手写字面量不一致\n got = %+v\nwant = %+v", c.path, got[0], c.want)
		}
		if !reflect.DeepEqual(New(api.SegmentPath(c.path), nop).Segments(), []api.SegmentPath{api.SegmentPath(c.path)}) {
			t.Errorf("%s: Segments() 不匹配", c.path)
		}
	}
}

// TestOptsOverride 例外字段逐项覆盖生效。
func TestOptsOverride(t *testing.T) {
	nop := func(context.Context, api.ApplyScope, api.Node) (api.Products, api.Cleanup, error) {
		return api.Products{}, nil, nil
	}
	// TeardownAfter 双向：族缺省（audit ["*"]）可被覆盖清空或替换。
	auditNode, err := New("audit", nop).Plan(context.Background(), api.PlanScope{})
	if err != nil {
		t.Fatalf("audit Plan: %v", err)
	}
	if !reflect.DeepEqual(auditNode[0].TeardownAfter, []api.ResourceKey{"*"}) {
		t.Errorf("audit 族缺省 TeardownAfter = %v, want [*]", auditNode[0].TeardownAfter)
	}
	over, err := New("audit", nop, TeardownAfter("database.sql")).Plan(context.Background(), api.PlanScope{})
	if err != nil {
		t.Fatalf("audit override Plan: %v", err)
	}
	if !reflect.DeepEqual(over[0].TeardownAfter, []api.ResourceKey{"database.sql"}) {
		t.Errorf("TeardownAfter 覆盖 = %v, want [database.sql]", over[0].TeardownAfter)
	}
	p := New("server.gateway", nop,
		Key("gw"), Kind("server"), Segments("server.gateway", "client"),
		At(api.PhaseWire), Priority(7), Reload(api.ReloadReconcile),
		Effect("custom-eff"), Opaque(), DependsOn("cache.redis"),
	)
	d := &api.Decl{}
	p.Apply(d)
	if len(d.Providers) != 1 {
		t.Fatalf("Apply 后 Providers 数 = %d, want 1", len(d.Providers))
	}
	if !reflect.DeepEqual(p.Segments(), []api.SegmentPath{"server.gateway", "client"}) {
		t.Errorf("Segments 覆盖失败: %v", p.Segments())
	}
	nodes, err := d.Providers[0].Plan(context.Background(), api.PlanScope{})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	n := nodes[0]
	want := api.Node{
		Key: "gw", Kind: "server", Segments: []string{"server.gateway", "client"},
		DependsOn: []api.ResourceKey{"cache.redis"},
		Phase:     api.PhaseWire, Priority: 7, Reload: api.ReloadReconcile,
		Opaque: true, EffectName: "custom-eff",
	}
	if !reflect.DeepEqual(n, want) {
		t.Errorf("覆盖后节点 = %+v, want %+v", n, want)
	}
}

// TestBuildDelegates Build 原样委托主体（含 cleanup 透传）。
func TestBuildDelegates(t *testing.T) {
	called := false
	p := New("cache.local", func(context.Context, api.ApplyScope, api.Node) (api.Products, api.Cleanup, error) {
		called = true
		return api.NewProducts(api.Put(api.NewKey[string]("k"), "prod")), func(context.Context) error { return nil }, nil
	})
	out, cleanup, err := p.Build(context.Background(), api.ApplyScope{}, api.Node{})
	if !called || err != nil || out.Entries() != 1 || api.ProductValue(out.List()[0]) != "prod" || cleanup == nil {
		t.Fatalf("Build 委托失真: called=%v out=%v cleanup=%v err=%v", called, out, cleanup, err)
	}
}

// TestNewPanicsOnBadWiring 接线期错误当场炸（未知族 / nil build / 空路径）。
func TestNewPanicsOnBadWiring(t *testing.T) {
	nop := func(context.Context, api.ApplyScope, api.Node) (api.Products, api.Cleanup, error) {
		return api.Products{}, nil, nil
	}
	for _, c := range []struct {
		name string
		run  func()
	}{
		{"未知段族", func() { New("widget.foo", nop) }},
		{"nil build", func() { New("server.x", nil) }},
		{"空路径", func() { New("", nop) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: 应 panic 未 panic", c.name)
				}
			}()
			c.run()
		})
	}
}
