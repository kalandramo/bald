package appkit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"google.golang.org/grpc"

	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/registry"
)

// standardProviders 等价于 std.Standard()，但避免包内测试 import std
// （std import appkit，包内测试再 import std 即环）。
func standardProviders() api.Option {
	return api.Providers(stubStandardHTTPProvider(), stubStandardGRPCProvider(), StandardAuditProvider(), StandardLoggerProvider())
}

// TestStandardProviders_OpaqueBoundary 钉住 std 四 Provider 的逃逸舱边界：
// 契约派生的 logger/audit 节点不是 Opaque（期望态可派生、可 diff），两个
// server 面节点保持 Opaque——注册回调装进去的路由/service 计划不可见（设计
// Q5）。HTTP/gRPC 分成两节点是段路径末者胜的前提（转码面只接管 server.http，
// gRPC 面不受影响）。
func TestStandardProviders_OpaqueBoundary(t *testing.T) {
	cfgPath := writePlanConfig(t, "std-opaque",
		"audit:\n  backends: [\"log\"]\n"+
			"server:\n  http:\n    addr: \"127.0.0.1:0\"\n")
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		standardProviders(), api.WithHTTP(http.NewServeMux()))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	for _, key := range []api.ResourceKey{"logger", "audit"} {
		n := nodeByKey(p, key)
		if n == nil {
			t.Fatalf("node %q missing: %+v", key, p.Nodes)
		}
		if n.Opaque {
			t.Fatalf("contract-derived node %q must not be Opaque", key)
		}
		if n.Reload != api.ReloadReconcile || n.DesiredHash == "" {
			t.Fatalf("node %q must be reconcilable with a desired hash: %+v", key, *n)
		}
	}
	for _, key := range []api.ResourceKey{"server.http", "server.grpc"} {
		n := nodeByKey(p, key)
		if n == nil {
			t.Fatalf("server node %q missing: %+v", key, p.Nodes)
		}
		if !n.Opaque {
			t.Fatalf("server node %q must stay Opaque (registered routes/services are closures)", key)
		}
		if n.Kind != "server" {
			t.Fatalf("server node %q kind = %q, want server", key, n.Kind)
		}
	}
	if p.OpaqueCount != 2 {
		t.Fatalf("opaque count = %d, want 2 (std http + grpc faces)", p.OpaqueCount)
	}
	// 面序即既有的服务器列表序：gRPC 排在 HTTP 前（停机聚合序同源）。
	if nodeByKey(p, "server.grpc").Priority >= nodeByKey(p, "server.http").Priority {
		t.Fatal("server.grpc must be ordered before server.http")
	}
}

// writePlanConfig 落一份最小契约（app.name 必填；其余段由 bconf 预填）。
func writePlanConfig(t *testing.T, name, extra string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := "app:\n  name: \"" + name + "\"\n" + extra
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

// planCountingProvider 记录 Build 是否被调用（I1 的副作用探针）。
type planCountingProvider struct {
	segs  []api.SegmentPath
	calls *int32
}

func (p planCountingProvider) Segments() []api.SegmentPath { return p.segs }
func (p planCountingProvider) Apply(d *api.Decl)  { d.Providers = append(d.Providers, p) }
func (p planCountingProvider) Plan(context.Context, api.PlanScope) ([]api.Node, error) {
	segs := sortedUnique(api.SegmentPathsToStrings(p.segs))
	top := segmentTop(segs[0])
	return []api.Node{{
		Key:      nodeKey(segs),
		Phase:    phaseFor(phaseByTop(top)),
		Priority: testSegmentPriority(top),
	}}, nil
}
func (p planCountingProvider) Build(context.Context, api.ApplyScope, api.Node) (api.Products, api.Cleanup, error) {
	atomic.AddInt32(p.calls, 1)
	return api.Products{}, nil, nil
}

// planLogger 是全局 logger 的哨兵（指针身份可比较；Compile 改它即被抓）。
type planLogger struct{ id int }

func (*planLogger) Debug(context.Context, string, ...any) {}
func (*planLogger) Info(context.Context, string, ...any)  {}
func (*planLogger) Warn(context.Context, string, ...any)  {}
func (*planLogger) Error(context.Context, string, ...any) {}
func (*planLogger) Enabled(log.Level) bool                { return false }
func (l *planLogger) With(...any) log.Logger              { return l }

// planComponent 是组件节点的最小实现。
type planComponent struct{ name string }

func (c planComponent) Name() string                { return c.name }
func (planComponent) Start(context.Context) error   { return nil }
func (planComponent) Dispose(context.Context) error { return nil }

// testRegistrar 是最小 Registrar（计划只关心「程序化接管」这一事实）。
type testRegistrar struct{}

func (testRegistrar) Register(context.Context, *registry.ServiceInstance) error   { return nil }
func (testRegistrar) Deregister(context.Context, *registry.ServiceInstance) error { return nil }

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Name()
	}
	return out
}

// I1：Compile 无副作用——不改全局 logger、不调用 Provider.Build、不跑钩子、
// 不写文件。
func TestPlan_NoSideEffects(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-canary", "database:\n  sql:\n    driver: \"sqlite\"\n    source: \"file::memory:?cache=shared&_fk=1\"\n")

	oldLogger := log.GetLogger()
	sentinel := &planLogger{id: 1}
	log.SetLogger(sentinel)
	defer log.SetLogger(oldLogger)

	var builds, hooks int32
	p, err := Compile(context.Background(),
		api.ConfigFile(cfgPath),
		planCountingProvider{segs: []api.SegmentPath{"database.sql"}, calls: &builds},
		api.WithHTTP(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})),
		api.BeforeStart(func(context.Context) error { atomic.AddInt32(&hooks, 1); return nil }),
		api.AfterStart(func(context.Context) error { atomic.AddInt32(&hooks, 1); return nil }),
	)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if p == nil {
		t.Fatal("Compile returned nil plan")
	}
	if got := log.GetLogger(); got != sentinel {
		t.Fatalf("Compile changed the global logger: got %T", got)
	}
	if n := atomic.LoadInt32(&builds); n != 0 {
		t.Fatalf("Compile called Provider.Build %d time(s)", n)
	}
	if n := atomic.LoadInt32(&hooks); n != 0 {
		t.Fatalf("Compile ran %d lifecycle hook(s)", n)
	}
	// 配置文件所在目录只应包含配置文件本身（无计划落盘、无临时文件）。
	before := dirEntries(t, filepath.Dir(cfgPath))
	if len(before) != 1 || before[0] != "config.yaml" {
		t.Fatalf("unexpected files in config dir: %v", before)
	}
}

// I2：不改变覆盖关系的 Option 置换 → 同一 Plan.Hash（排序键里没有声明下标）。
func TestPlan_OrderInvariant(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-order", "database:\n  sql:\n    driver: \"sqlite\"\n    source: \"file::memory:?cache=shared&_fk=1\"\n")

	var builds int32
	db := planCountingProvider{segs: []api.SegmentPath{"database.sql"}, calls: &builds}
	base := []api.Option{
		standardProviders(),
		db,
		api.ConfigFile(cfgPath),
		api.WatchConfigFile(true),
		api.WithUnimplementedSegments("script"),
		api.Domain{Name: "alpha"},
		api.Domain{Name: "beta"},
		componentsOpt(planComponent{name: "comp.a"}, planComponent{name: "comp.b"}),
	}

	want, err := Compile(context.Background(), base...)
	if err != nil {
		t.Fatalf("baseline Compile: %v", err)
	}
	wantHash := hashOf(want)

	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 100; i++ {
		perm := append([]api.Option(nil), base...)
		rng.Shuffle(len(perm), func(a, b int) { perm[a], perm[b] = perm[b], perm[a] })
		got, err := Compile(context.Background(), perm...)
		if err != nil {
			t.Fatalf("permutation %d: Compile: %v", i, err)
		}
		if hashOf(got) != wantHash {
			t.Fatalf("permutation %d produced a different plan hash:\nwant %s\ngot  %s", i, wantHash, hashOf(got))
		}
	}
}

// I3：每个出现的契约段要么有消费者、要么被白名单显式承认；未覆盖段编译失败；
// 节点依赖不得悬空/成环。
func TestPlan_SegmentCoverage(t *testing.T) {
	t.Run("uncovered segment fails", func(t *testing.T) {
		cfgPath := writePlanConfig(t, "plan-uncovered", "script:\n  options:\n    enabled: true\n")
		if _, err := Compile(context.Background(), api.ConfigFile(cfgPath)); err == nil {
			t.Fatal("Compile succeeded with an uncovered script section; want fail-fast")
		} else if !strings.Contains(err.Error(), "script") {
			t.Fatalf("error does not name the uncovered segment: %v", err)
		}
	})

	t.Run("whitelist is visible", func(t *testing.T) {
		cfgPath := writePlanConfig(t, "plan-whitelist", "script:\n  options:\n    enabled: true\n")
		p, err := Compile(context.Background(), api.ConfigFile(cfgPath), api.WithUnimplementedSegments("script"))
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		su := segmentUseByPath(p, "script")
		if su == nil || !su.Whitelisted {
			t.Fatalf("script segment not shown as whitelisted: %+v", su)
		}
		if !hasWarning(p, "whitelisted", "script") {
			t.Fatalf("whitelisted segment missing from Plan.Warnings: %+v", p.Warnings)
		}
	})

	t.Run("complete and dependencies resolve", func(t *testing.T) {
		cfgPath := writePlanConfig(t, "plan-complete", "database:\n  sql:\n    driver: \"sqlite\"\n    source: \"file::memory:?cache=shared&_fk=1\"\n")
		var builds int32
		p, err := Compile(context.Background(),
			standardProviders(),
			planCountingProvider{segs: []api.SegmentPath{"database.sql"}, calls: &builds},
			api.ConfigFile(cfgPath),
			api.WithHTTP(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})),
			api.Domain{
				Name:     "greet",
				Routes:   func(http.Handler) error { return nil },
				Services: func(*grpc.Server) {},
			},
		)
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		for _, su := range p.Segments {
			if len(su.Consumers) == 0 && !su.Framework && !su.Whitelisted {
				t.Fatalf("segment %q is neither consumed nor whitelisted nor framework-consumed", su.Path)
			}
		}
		for _, path := range []string{"app", "server", "logger", "database"} {
			if segmentUseByPath(p, path) == nil {
				t.Fatalf("present segment %q missing from Plan.Segments", path)
			}
		}
		// 节点依赖必须指向同计划内的节点（拓扑排序已拒绝悬空/成环）。
		byKey := map[api.ResourceKey]bool{}
		for _, n := range p.Nodes {
			byKey[n.Key] = true
		}
		for _, n := range p.Nodes {
			for _, dep := range n.DependsOn {
				if !byKey[dep] {
					t.Fatalf("node %q depends on missing node %q", n.Key, dep)
				}
			}
		}
		if !hasNode(p, "domain.greet.routes") || !hasNode(p, "domain.greet.services") {
			t.Fatalf("domain routing/service nodes missing: %+v", p.Nodes)
		}
	})

	t.Run("json and text formats", func(t *testing.T) {
		cfgPath := writePlanConfig(t, "plan-formats", "")
		p, err := Compile(context.Background(), api.ConfigFile(cfgPath))
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		b, err := p.JSON()
		if err != nil {
			t.Fatalf("JSON: %v", err)
		}
		if !json.Valid(b) {
			t.Fatal("Plan.JSON returned invalid JSON")
		}
		var buf bytes.Buffer
		if err := writePlan(&buf, p, "text"); err != nil {
			t.Fatalf("writePlan(text): %v", err)
		}
		if !strings.Contains(buf.String(), "nodes:") || !strings.Contains(buf.String(), hashT(t, p)) {
			t.Fatalf("text plan missing expected sections:\n%s", buf.String())
		}
		if err := writePlan(&buf, p, "yaml"); err == nil {
			t.Fatal("writePlan accepted an unknown format")
		}
	})
}

func segmentUseByPath(p *api.Plan, path string) *api.SegmentUse {
	for i := range p.Segments {
		if p.Segments[i].Path == path {
			return &p.Segments[i]
		}
	}
	return nil
}

func hasWarning(p *api.Plan, code, subject string) bool {
	for _, w := range p.Warnings {
		if w.Code == code && w.Subject == subject {
			return true
		}
	}
	return false
}

func hasNode(p *api.Plan, key api.ResourceKey) bool {
	for _, n := range p.Nodes {
		if n.Key == key {
			return true
		}
	}
	return false
}

// TestParsePlanFlag 钉住 --plan/--plan-format 的 pflag 容错路径（未知 flag
// 不阻断、默认 text；畸形值 fail-fast 另见 flag_failfast_test.go）。
func TestParsePlanFlag(t *testing.T) {
	out, err := parsePlanFlag([]string{"--plan"})
	if err != nil {
		t.Fatalf("parsePlanFlag --plan: %v", err)
	}
	if !out.enabled || out.format != "text" {
		t.Fatalf("--plan parse = %+v, want enabled text", out)
	}

	out, err = parsePlanFlag([]string{"--plan", "--plan-format=json", "--unknown=1"})
	if err != nil {
		t.Fatalf("parsePlanFlag --plan-format: %v", err)
	}
	if !out.enabled || out.format != "json" {
		t.Fatalf("--plan-format parse = %+v, want enabled json", out)
	}

	out, err = parsePlanFlag(nil)
	if err != nil {
		t.Fatalf("parsePlanFlag no args: %v", err)
	}
	if out.enabled {
		t.Fatalf("--plan parse without flag = %+v, want disabled", out)
	}
}

// TestPlan_RegistrarTakeoverVisible 钉住 I10 的程序化接管可见性：程序化接管产生合成
// registry 节点（Override + Reason）与警告，regmap 段仍列为被该节点读取。
func TestPlan_RegistrarTakeoverVisible(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-registrar", "registry:\n  type: \"nacos\"\n  nacos:\n    server_addrs: [\"127.0.0.1:8848\"]\n")
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath), api.Registrar(testRegistrar{}))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	var found bool
	for _, n := range p.Nodes {
		if n.Key == "registry" {
			found = true
			if !n.Override || !strings.Contains(n.Reason, "programmatic") {
				t.Fatalf("registry node not marked as takeover: %+v", n)
			}
		}
	}
	if !found {
		t.Fatalf("synthetic registry node missing: %+v", p.Nodes)
	}
	if !hasWarning(p, "programmatic-takeover", "registry") {
		t.Fatalf("takeover warning missing: %+v", p.Warnings)
	}
	if !reflect.DeepEqual(segmentUseByPath(p, "registry"), &api.SegmentUse{
		Path: "registry", Consumers: []api.ResourceKey{"registry"},
	}) {
		t.Fatalf("registry segment usage = %+v", segmentUseByPath(p, "registry"))
	}
}

// TestPlan_MultipleRegistryProvidersFailFast 钉住 registry 单选：契约同时
// 声明两个 registry 子段且两个 Provider 都在，计划期即报错——后建者静默
// 覆盖先建者是不可接受的失败模式。
func TestPlan_MultipleRegistryProvidersFailFast(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-registry-multi",
		"registry:\n  type: \"etcd\"\n  etcd:\n    endpoints: [\"127.0.0.1:2379\"]\n"+
			"  nacos:\n    server_addrs: [\"127.0.0.1:8848\"]\n")
	_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		planCountingProvider{segs: []api.SegmentPath{"registry.etcd"}, calls: new(int32)},
		planCountingProvider{segs: []api.SegmentPath{"registry.nacos"}, calls: new(int32)},
	)
	if err == nil || !strings.Contains(err.Error(), "registry is single-select") {
		t.Fatalf("err = %v, want single-select error", err)
	}
}

// globalMeterYAML 同时给出两个「装进程全局 OTel MeterProvider」的段：
// metrics（observability-otlp 的 Setup）与 instrumentation.otlp（metrics/otel
// 的 New）——两处都无条件调 otel.SetMeterProvider，后建者顶掉先建者。
const globalMeterYAML = "metrics:\n  type: \"prometheus\"\n" +
	"instrumentation:\n  otlp:\n    endpoint: \"127.0.0.1:4317\"\n"

// TestPlan_GlobalMeterProviderFailFast 钉住全局 MeterProvider 单选：两个写入段
// 都在契约、两个 Provider 都注册时，计划期即报错，而不是让一侧的指标在运行期
// 静默全丢（§7.31；同 registry 单选的失败模式）。
func TestPlan_GlobalMeterProviderFailFast(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-global-meter", globalMeterYAML)
	_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		planCountingProvider{segs: []api.SegmentPath{"metrics"}, calls: new(int32)},
		planCountingProvider{segs: []api.SegmentPath{"instrumentation.otlp"}, calls: new(int32)},
	)
	if err == nil || !strings.Contains(err.Error(), "global OTel MeterProvider") {
		t.Fatalf("err = %v, want global meter provider error", err)
	}
	for _, want := range []string{"metrics", "instrumentation.otlp"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("err = %v, want it to name segment %q", err, want)
		}
	}
}

// TestPlan_GlobalMeterProviderGatedBySegment 钉住闸门读的是「段是否出现」而不是
// 「Provider 是否注册」：只给一个段、两个 Provider 都在时不报错（段缺失的
// Provider 本就被引擎跳过，不会装第二个 MeterProvider）。
func TestPlan_GlobalMeterProviderGatedBySegment(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-global-meter-one", "metrics:\n  type: \"prometheus\"\n")
	if _, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		planCountingProvider{segs: []api.SegmentPath{"metrics"}, calls: new(int32)},
		planCountingProvider{segs: []api.SegmentPath{"instrumentation.otlp"}, calls: new(int32)},
	); err != nil {
		t.Fatalf("Compile = %v, want nil (single global meter writer)", err)
	}
}

// TestPlan_GlobalMeterProviderIgnoresNonOTelBackends 钉住点名表只含 OTel 写入方：
// instrumentation.prometheus/datadog 用自己的 Registry/statsd，不碰全局位，与
// metrics 段同时出现时必须放行（把这两行也塞进表里会判红，即误伤合法组合）。
func TestPlan_GlobalMeterProviderIgnoresNonOTelBackends(t *testing.T) {
	// datadog 段已随 metrics/datadog 退役（2026-11），只保留 prometheus 一条。
	yamlOf := map[string]string{
		"prometheus": "instrumentation:\n  prometheus:\n    namespace: \"svc\"\n",
	}
	for sub, instrYAML := range yamlOf {
		cfgPath := writePlanConfig(t, "plan-global-meter-"+sub,
			"metrics:\n  type: \"prometheus\"\n"+instrYAML)
		if _, err := Compile(context.Background(), api.ConfigFile(cfgPath),
			planCountingProvider{segs: []api.SegmentPath{"metrics"}, calls: new(int32)},
			planCountingProvider{segs: []api.SegmentPath{api.SegmentPath("instrumentation." + sub)}, calls: new(int32)},
		); err != nil {
			t.Fatalf("instrumentation.%s + metrics: Compile = %v, want nil", sub, err)
		}
	}
}

// TestPlan_GlobalMeterProviderSingleOwnerPerProvider 钉住计数按 Provider 归并：
// 一个 Provider 同时声明两个写入段（自己就是唯一的接管者）时不算竞争，否则
// 把两个段打包给同一个 Provider 的写法会被自己的闸门拦下。
func TestPlan_GlobalMeterProviderSingleOwnerPerProvider(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-global-meter-packed", globalMeterYAML)
	if _, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		planCountingProvider{segs: []api.SegmentPath{"metrics", "instrumentation.otlp"}, calls: new(int32)},
	); err != nil {
		t.Fatalf("Compile = %v, want nil (one provider, one install)", err)
	}
}

// TestPlan_GlobalMeterProviderReadsSegmentsNotProviders 把这条闸门的**粒度上界**
// 钉成判据而不是注释：appkit 只看段路径，看不到 Provider 内部。自写一个装在
// `metrics` 路径上、其实不写全局位的 Provider，与 instrumentation.otlp 同时出现
// 时照样判红——这是刻意的粗粒度（末者胜的接管者无法自证清白），本轮没有为它
// 开配置侧逃生门。给这条组合加判据的用意是：真要放宽时这里必须先红一次。
func TestPlan_GlobalMeterProviderReadsSegmentsNotProviders(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-global-meter-custom-owner", globalMeterYAML)
	_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.OverrideSegment("metrics", "自定义 metrics owner 接管全局 MeterProvider（本用例要判的正是这条粗粒度拒绝）"),
		planCountingProvider{segs: []api.SegmentPath{"metrics"}, calls: new(int32)},
		planCountingProvider{segs: []api.SegmentPath{"metrics"}, calls: new(int32)},
		planCountingProvider{segs: []api.SegmentPath{"instrumentation.otlp"}, calls: new(int32)},
	)
	if err == nil || !strings.Contains(err.Error(), "global OTel MeterProvider") {
		t.Fatalf("err = %v, want coarse segment-level error (custom metrics owner is not excused)", err)
	}
}

// TestPlan_EscapeHatchesReported 钉住 I10：计划可静态观测的逃逸舱都必须
// 出现在 Plan.Warnings——白名单段、节点 override、程序化 Registrar 接管、
// 环境注入（WithAmbient：build tag / init() 接线）。计划看不到的域仍由
// Opaque 计数与预算纳管（见 TestPlan_OpaqueBudget）。
func TestPlan_EscapeHatchesReported(t *testing.T) {
	t.Run("whitelisted segment", func(t *testing.T) {
		cfgPath := writePlanConfig(t, "plan-escape-whitelist", "script:\n  options:\n    enabled: true\n")
		p, err := Compile(context.Background(), api.ConfigFile(cfgPath), api.WithUnimplementedSegments("script"))
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		if !hasWarning(p, "whitelisted", "script") {
			t.Fatalf("whitelist warning missing: %+v", p.Warnings)
		}
	})

	t.Run("node override", func(t *testing.T) {
		cfgPath := writePlanConfig(t, "plan-escape-override",
			"database:\n  sql:\n    driver: \"sqlite\"\n    source: \"file::memory:?cache=shared&_fk=1\"\n"+
				"script:\n  options:\n    enabled: true\n")
		winner := api.Node{Key: "shared", Kind: "script-impl", Phase: api.PhaseBootstrap, Priority: testNodePriority}
		winner.Override, winner.Reason = true, "test override"
		loser := api.Node{Key: "shared", Kind: "database-impl", Phase: api.PhaseBootstrap, Priority: api.PriorityDatabase}
		p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
			fixedNodeProvider([]api.SegmentPath{"script"}, winner),
			fixedNodeProvider([]api.SegmentPath{"database.sql"}, loser),
		)
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		if !hasWarning(p, "override", "shared") {
			t.Fatalf("override warning missing: %+v", p.Warnings)
		}
	})

	t.Run("programmatic takeover", func(t *testing.T) {
		cfgPath := writePlanConfig(t, "plan-escape-takeover",
			"registry:\n  type: \"nacos\"\n  nacos:\n    server_addrs: [\"127.0.0.1:8848\"]\n")
		p, err := Compile(context.Background(), api.ConfigFile(cfgPath), api.Registrar(testRegistrar{}))
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		if !hasWarning(p, "programmatic-takeover", "registry") {
			t.Fatalf("takeover warning missing: %+v", p.Warnings)
		}
	})

	t.Run("ambient injection", func(t *testing.T) {
		cfgPath := writePlanConfig(t, "plan-escape-ambient", "script:\n  options:\n    enabled: true\n")
		notes := []api.Ambient{
			{Name: "build-tag:grpcgw", Detail: "grpc-gateway wiring compiled only under -tags grpcgw"},
			{Name: "build-tag:nacos", Detail: "nacos providers compiled only under -tags nacos"},
		}
		compile := func(t *testing.T, notes ...api.Ambient) *api.Plan {
			t.Helper()
			p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
				api.WithUnimplementedSegments("script"), api.WithAmbient(notes...))
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}
			return p
		}

		p := compile(t, notes...)
		for _, n := range notes {
			if !hasWarning(p, "ambient", n.Name) {
				t.Fatalf("ambient warning for %q missing: %+v", n.Name, p.Warnings)
			}
		}
		// 声明序无关（I2）：倒序声明得到同一计划哈希。
		reversed := compile(t, notes[1], notes[0])
		if hashT(t, p) != hashOf(reversed) {
			t.Fatalf("ambient declaration order changed plan hash: %s vs %s", hashT(t, p), hashOf(reversed))
		}
		// 重复声明去重：同一逃逸舱只产一条诊断。
		dup := compile(t, notes[0], notes[0])
		var ambientCount int
		for _, w := range dup.Warnings {
			if w.Code == "ambient" && w.Subject == notes[0].Name {
				ambientCount++
			}
		}
		if ambientCount != 1 {
			t.Fatalf("duplicate ambient note produced %d warnings, want 1: %+v", ambientCount, dup.Warnings)
		}
	})
}

// TestPlan_AmbientRequiresName 钉住逃逸舱的最小身份约束：无名 Ambient 在
// 计划期报错——诊断无法被引用，等于隐身。
func TestPlan_AmbientRequiresName(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-ambient-noname", "script:\n  options:\n    enabled: true\n")
	_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.WithUnimplementedSegments("script"), api.WithAmbient(api.Ambient{Detail: "unlabeled wiring"}))
	if err == nil || !strings.Contains(err.Error(), "ambient declaration requires a Name") {
		t.Fatalf("Compile err = %v, want ambient Name error", err)
	}
}

// TestPlan_AmbientDuplicateName 钉住重名语义：同一身份、同一 Detail 合并为
// 一条诊断（与声明序无关）；同一身份、不同 Detail 在计划期报错——否则计划
// 会对同一逃逸舱给出两种描述。
func TestPlan_AmbientDuplicateName(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-ambient-dup", "script:\n  options:\n    enabled: true\n")
	base := api.Ambient{Name: "build-tag:grpcgw", Detail: "grpc-gateway wiring compiled only under -tags grpcgw"}
	compile := func(t *testing.T, notes ...api.Ambient) (*api.Plan, error) {
		t.Helper()
		return Compile(context.Background(), api.ConfigFile(cfgPath),
			api.WithUnimplementedSegments("script"), api.WithAmbient(notes...))
	}

	// 同 Detail 的重名（含跨多次 WithAmbient 调用）合并为一条。
	p, err := compile(t, base, base)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	var count int
	for _, w := range p.Warnings {
		if w.Code == "ambient" && w.Subject == base.Name {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("duplicate ambient note produced %d warnings, want 1: %+v", count, p.Warnings)
	}

	// 不同 Detail 的重名：计划期报错，且与声明序无关。
	conflict := api.Ambient{Name: base.Name, Detail: "some other wiring"}
	for _, notes := range [][]api.Ambient{{base, conflict}, {conflict, base}} {
		if _, err := compile(t, notes...); err == nil || !strings.Contains(err.Error(), `ambient "build-tag:grpcgw" declared twice`) {
			t.Fatalf("Compile err = %v, want conflicting-Detail error", err)
		}
	}
}

// TestPlan_OpaqueBudget 钉住逃逸舱的计量出口：OpaqueCount 恒进计划（I10），
// 超预算只产计划警告、不阻断装配；0 = 不设预算，CI 可自行设门。
func TestPlan_OpaqueBudget(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-opaque",
		"database:\n  sql:\n    driver: \"sqlite\"\n    source: \"file::memory:?cache=shared&_fk=1\"\n"+
			"script:\n  options:\n    enabled: true\n")
	// 未声明 Declare 的域整块投影为一个 Opaque 的 domain.<name> 节点，
	// 是计划里最直白的逃逸舱来源（Domain Wire）。
	opaque := []api.Option{
		api.Domain{Name: "legacy-a"},
		api.Domain{Name: "legacy-b"},
	}

	compile := func(t *testing.T, opts ...api.Option) *api.Plan {
		t.Helper()
		all := append([]api.Option{api.ConfigFile(cfgPath)}, opts...)
		all = append(all, opaque...)
		all = append(all, api.WithUnimplementedSegments("database", "script"))
		p, err := Compile(context.Background(), all...)
		if err != nil {
			t.Fatalf("Compile: %v", err)
		}
		return p
	}

	t.Run("count visible without budget", func(t *testing.T) {
		p := compile(t)
		var opaque []api.ResourceKey
		for _, n := range p.Nodes {
			if n.Opaque {
				opaque = append(opaque, n.Key)
			}
		}
		if p.OpaqueCount != len(opaque) {
			t.Fatalf("OpaqueCount = %d, opaque nodes = %v", p.OpaqueCount, opaque)
		}
		if p.OpaqueCount < 2 || !hasNode(p, "domain.legacy-a") || !hasNode(p, "domain.legacy-b") {
			t.Fatalf("opaque nodes missing or not counted: count=%d nodes=%+v", p.OpaqueCount, p.Nodes)
		}
		if hasWarning(p, "opaque-budget", "opaque") {
			t.Fatalf("unmanaged plan emitted an opaque-budget warning: %+v", p.Warnings)
		}
	})

	t.Run("over budget warns", func(t *testing.T) {
		p := compile(t, api.WithOpaqueBudget(1))
		if !hasWarning(p, "opaque-budget", "opaque") {
			t.Fatalf("opaque-budget warning missing: %+v", p.Warnings)
		}
	})

	t.Run("within budget silent", func(t *testing.T) {
		base := compile(t)
		p := compile(t, api.WithOpaqueBudget(base.OpaqueCount))
		if hasWarning(p, "opaque-budget", "opaque") {
			t.Fatalf("warning for a plan within budget: %+v", p.Warnings)
		}
	})

	t.Run("negative budget rejected", func(t *testing.T) {
		_, err := Compile(context.Background(), api.ConfigFile(cfgPath), api.WithOpaqueBudget(-1))
		if err == nil || !strings.Contains(err.Error(), "budget must be >= 0") {
			t.Fatalf("negative budget not rejected: %v", err)
		}
	})

	t.Run("explain prints count", func(t *testing.T) {
		p := compile(t)
		var buf bytes.Buffer
		p.Explain(&buf)
		want := fmt.Sprintf("opaque: %d node(s)", p.OpaqueCount)
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("Explain does not report %q:\n%s", want, buf.String())
		}
	})
}
