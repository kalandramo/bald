// doctor_test.go 钉住 §4.9 doctor 报告的验收面：Opaque 计数与清单、白名单段、
// 被覆盖节点、段状态分组与 build tag 行都必须出现；报告与 Compile 同源
// （同一 InputHash/Plan.Hash），且不引入额外副作用。
package appkit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

func TestDoctor_ReportsPlanFacts(t *testing.T) {
	cfgPath := writePlanConfig(t, "doctor-app",
		"database:\n  sql:\n    driver: \"sqlite\"\n    source: \"file::memory:?cache=shared&_fk=1\"\n"+
			"script:\n  options:\n    enabled: true\n"+
			"broker:\n  type: \"kafka\"\n")

	winner := api.Node{Key: "shared", Kind: "script-impl", Phase: api.PhaseBootstrap, Priority: testNodePriority}
	winner.Override, winner.Reason = true, "doctor test override"
	// 逃逸舱清单需要至少一个 Opaque 节点；fixedNodeProvider 模拟 legacy
	// 投影（std logger/audit 已由契约派生，不再贡献逃逸舱）。
	winner.Opaque = true
	loser := api.Node{Key: "shared", Kind: "database-impl", Phase: api.PhaseBootstrap, Priority: api.PriorityDatabase}
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.WithUnimplementedSegments("broker"), // broker 段无 Provider 消费者，显式豁免
		fixedNodeProvider([]api.SegmentPath{"script"}, winner),
		fixedNodeProvider([]api.SegmentPath{"database.sql"}, loser),
	)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var buf bytes.Buffer
	writeDoctor(&buf, p, []string{"v1", "v2"}, nil, domainReport{})
	out := buf.String()

	for _, want := range []string{
		"bald doctor",
		"app: doctor-app ",
		"plan:  " + hashT(t, p),
		"input: " + p.InputHash,
		"opaque " + strconv.Itoa(p.OpaqueCount),
		"opaque: shared",
		"whitelisted: broker",
		"override: shared (doctor test override)",
		"build tags: v1,v2",
		"warnings:",
		"bald gen app --check",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("doctor output missing %q:\n%s", want, out)
		}
	}
}

// §4.6 的量化口径：doctor 报告声明式域与 legacy 域的数量与名单。
func TestDoctor_ReportsDomainMigration(t *testing.T) {
	cfgPath := writePlanConfig(t, "doctor-domains", "")
	declared := api.Domain{Name: "greet", Declare: func(context.Context, api.PlanScope) ([]api.Node, error) { return nil, nil }}
	legacy := api.Domain{Name: "user", Wire: func(_ context.Context, rt api.Runtime) error { return nil }}
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath), declared, legacy)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	var buf bytes.Buffer
	writeDoctor(&buf, p, nil, nil, newDomainReport([]api.Domain{declared, legacy}))
	out := buf.String()
	for _, want := range []string{
		"domains: 2 (declared 1, legacy 1)",
		"declared: greet",
		"legacy: user",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("doctor output missing %q:\n%s", want, out)
		}
	}
}

func TestDoctor_BuildTagsLineWhenUnset(t *testing.T) {
	cfgPath := writePlanConfig(t, "doctor-tags", "")
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	var buf bytes.Buffer
	writeDoctor(&buf, p, nil, nil, domainReport{})
	if !strings.Contains(buf.String(), "build tags: (none)") {
		t.Fatalf("doctor output missing empty build tag marker:\n%s", buf.String())
	}
}

// ---- doctor --json（DX-17 下半条）----

// TestDoctor_JSONReport 用真实 Compile 的计划产 JSON：真实产出必须过严格解码
// （DisallowUnknownFields），字段与文本形态同源，planHash 与 p.Hash() 一致。
func TestDoctor_JSONReport(t *testing.T) {
	cfgPath := writePlanConfig(t, "doctor-json-app",
		"database:\n  sql:\n    driver: \"sqlite\"\n    source: \"file::memory:?cache=shared&_fk=1\"\n"+
			"script:\n  options:\n    enabled: true\n"+
			"broker:\n  type: \"kafka\"\n")

	winner := api.Node{Key: "shared", Kind: "script-impl", Phase: api.PhaseBootstrap, Priority: testNodePriority}
	winner.Override, winner.Reason = true, "json report override"
	winner.Opaque = true
	loser := api.Node{Key: "shared", Kind: "database-impl", Phase: api.PhaseBootstrap, Priority: api.PriorityDatabase}
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.WithUnimplementedSegments("broker"),
		fixedNodeProvider([]api.SegmentPath{"script"}, winner),
		fixedNodeProvider([]api.SegmentPath{"database.sql"}, loser),
	)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	var buf bytes.Buffer
	if err := writeDoctorJSON(&buf, p, []string{"v1"}, nil, domainReport{}); err != nil {
		t.Fatalf("writeDoctorJSON: %v", err)
	}
	raw := buf.String()

	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	var rep doctorJSONReport
	if err := dec.Decode(&rep); err != nil {
		t.Fatalf("真实产出必须过严格解码: %v\n%s", err, raw)
	}
	if _, err := dec.Token(); err != io.EOF {
		t.Fatalf("JSON 之后不应有尾随内容: %v", err)
	}

	if rep.PlanHash != hashT(t, p) {
		t.Errorf("planHash %q ≠ p.Hash() %q", rep.PlanHash, hashT(t, p))
	}
	if rep.InputHash != p.InputHash {
		t.Errorf("inputHash 不一致: %q ≠ %q", rep.InputHash, p.InputHash)
	}
	if rep.App.Name != "doctor-json-app" {
		t.Errorf("app.name = %q", rep.App.Name)
	}
	if rep.Nodes.Total != len(p.Nodes) || rep.Nodes.Opaque != p.OpaqueCount {
		t.Errorf("nodes 计数不一致: %+v vs plan %d/%d", rep.Nodes, len(p.Nodes), p.OpaqueCount)
	}
	if rep.Nodes.Phases == nil || rep.Nodes.Phases[api.PhaseBootstrap.String()] == 0 {
		t.Errorf("phases 应含 bootstrap 相位: %+v", rep.Nodes.Phases)
	}
	if len(rep.Opaque) != 1 || rep.Opaque[0] != "shared" {
		t.Errorf("opaque 清单应含 shared: %v", rep.Opaque)
	}
	if len(rep.Overrides) != 1 || rep.Overrides[0].Key != "shared" || rep.Overrides[0].Reason != "json report override" {
		t.Errorf("override 投影不对: %+v", rep.Overrides)
	}
	// 段四态：broker 白名单；顶层段有消费者即 consumed（子段并进顶层计数，
	// 不单独立条目）；app 由框架节点消费。
	got := map[string]segmentStatus{}
	for _, s := range rep.Segments {
		got[s.Path] = s.Status
	}
	if got["broker"] != statusWhitelisted {
		t.Errorf("broker 应为 whitelisted，实得 %q", got["broker"])
	}
	for _, path := range []string{"app", "script"} {
		if got[path] != statusConsumed {
			t.Errorf("%s 应为 consumed，实得 %q", path, got[path])
		}
	}
	if len(rep.Warnings) == 0 {
		t.Fatal("override 装配应产出至少一条诊断")
	}
	for _, warn := range rep.Warnings {
		if warn.Level != api.DiagWarn {
			t.Errorf("诊断级别只允许 warn（DiagnosticLevel 闭集），实得 %q", warn.Level)
		}
	}
	if !strings.HasSuffix(raw, "\n") {
		t.Error("JSON 输出应以换行结尾（与文本形态同款 stdout 纪律）")
	}
}

// TestDoctor_JSONOmitsEmptySections：无缓存声明与无业务域时字段缺省；
// 空数组是 [] 而非 null（严格解码的消费方不该见 null）。
func TestDoctor_JSONOmitsEmptySections(t *testing.T) {
	cfgPath := writePlanConfig(t, "doctor-json-empty", "")
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	var buf bytes.Buffer
	if err := writeDoctorJSON(&buf, p, nil, nil, domainReport{}); err != nil {
		t.Fatalf("writeDoctorJSON: %v", err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &top); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, buf.String())
	}
	for _, key := range []string{"cache", "domains", "role"} {
		if _, ok := top[key]; ok {
			t.Errorf("无缓存/无域/无角色时 %q 字段应缺省，实得 %s", key, top[key])
		}
	}
	for _, key := range []string{"opaque", "overrides", "imperative", "routes", "variants", "segments", "buildTags", "warnings"} {
		v, ok := top[key]
		if !ok {
			t.Errorf("数组字段 %q 恒存在（不产 null）", key)
			continue
		}
		s := strings.TrimSpace(string(v))
		if s == "null" || s == "" {
			t.Errorf("数组字段 %q 为空时应是 []，实得 %s", key, s)
		}
	}
}

// TestDoctor_JSONCacheStates：缓存四态映射与 guide §4 的四种缓存行一一对账。
func TestDoctor_JSONCacheStates(t *testing.T) {
	if c := doctorJSONCacheFrom(nil); c != nil {
		t.Fatalf("未声明缓存时应返回 nil，实得 %+v", c)
	}
	c := doctorJSONCacheFrom(&planCacheBaseline{Path: ".bald/plan-cache.json", Err: errors.New("perm denied")})
	if c.State != cacheUnavailable || c.Error == "" || c.BaselinePlanHash != "" {
		t.Errorf("不可读态投影不对: %+v", c)
	}
	c = doctorJSONCacheFrom(&planCacheBaseline{Path: ".bald/plan-cache.json"})
	if c.State != cacheNoBaseline || c.BaselinePlanHash != "" {
		t.Errorf("无基线态投影不对: %+v", c)
	}
	base := &planCacheBaseline{
		Path:  ".bald/plan-cache.json",
		Entry: &planCacheEntry{PlanHash: "ba88603d903f", RecordedAt: "2026-10-28T18:38:41Z"},
	}
	c = doctorJSONCacheFrom(base)
	if c.State != cacheUnchanged || c.BaselinePlanHash != "ba88603d903f" || c.RecordedAt != "2026-10-28T18:38:41Z" {
		t.Errorf("未变化态投影不对: %+v", c)
	}
	if c.InputChanged {
		t.Error("inputChanged 缺省应为 false")
	}
	// 整份计划哈希变化即 changed（节点对比为空也如此：属性级变化不谎报 unchanged）。
	changed := *base
	changed.PlanChanged = true
	if c := doctorJSONCacheFrom(&changed); c.State != cacheChanged {
		t.Errorf("PlanChanged 应投影为 changed，实得 %q", c.State)
	}
	// 只有诊断差异也算 changed（与文本形态「diagnostics changed」段同语义）。
	diagOnly := *base
	diagOnly.Diagnostics = []DiagnosticChange{{Level: api.DiagWarn, Code: "ambient", Message: "x", Added: true}}
	if c := doctorJSONCacheFrom(&diagOnly); c.State != cacheChanged {
		t.Errorf("诊断差异应投影为 changed，实得 %q", c.State)
	}
}

// TestSegmentStatusOf_Precedence：四态优先级只有一个实现点（classifySegments
// 与 JSON 形态共用 segmentStatusOf）。
func TestSegmentStatusOf_Precedence(t *testing.T) {
	other := api.ResourceKey("n")
	cases := []struct {
		name string
		use  api.SegmentUse
		want segmentStatus
	}{{
		name: "有消费者优先",
		use:  api.SegmentUse{Consumers: []api.ResourceKey{other}, Whitelisted: true, Framework: true},
		want: statusConsumed,
	}, {
		name: "白名单次之",
		use:  api.SegmentUse{Whitelisted: true, Framework: true},
		want: statusWhitelisted,
	}, {
		name: "框架自持再次",
		use:  api.SegmentUse{Framework: true},
		want: statusFramework,
	}, {
		name: "其余未消费",
		use:  api.SegmentUse{},
		want: statusUnconsumed,
	}}
	for _, tc := range cases {
		if got := segmentStatusOf(tc.use); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestParseDoctorJSONFlag：未知 flag 容忍、--json 可辨、畸形值 fail-fast（W-4）。
func TestParseDoctorJSONFlag(t *testing.T) {
	on, err := parseDoctorJSONFlag([]string{"doctor", "--json", "--config", "x.yaml"})
	if err != nil || !on {
		t.Errorf("--json 应被识别: on=%v err=%v", on, err)
	}
	off, err := parseDoctorJSONFlag([]string{"--config", "x.yaml"})
	if err != nil || off {
		t.Errorf("未传 --json 应为 false: off=%v err=%v", off, err)
	}
	if _, err := parseDoctorJSONFlag([]string{"--json=notabool"}); err == nil {
		t.Error("畸形值应 fail-fast，不应静默当 false")
	}
}

// TestDoctorRun_JsonDispatch：doctorRun 按 --json 分派输出面；文本形态不受
// --config 等未知 flag 影响（与 serve 同款容错）。
func TestDoctorRun_JsonDispatch(t *testing.T) {
	cfgPath := writePlanConfig(t, "doctor-dispatch", "")
	newDecl := func(args ...string) *api.Decl {
		d := newDecl(api.ConfigFile(cfgPath))
		d.Args = args
		return d
	}

	var buf bytes.Buffer
	if err := doctorRun(context.Background(), &buf, newDecl("doctor", "--json")); err != nil {
		t.Fatalf("doctorRun --json: %v", err)
	}
	out := buf.String()
	if !strings.HasPrefix(strings.TrimSpace(out), "{") {
		t.Fatalf("--json 应输出 JSON 形态:\n%s", out)
	}
	dec := json.NewDecoder(strings.NewReader(out))
	dec.DisallowUnknownFields()
	var rep doctorJSONReport
	if err := dec.Decode(&rep); err != nil {
		t.Fatalf("dispatch 产出必须过严格解码: %v\n%s", err, out)
	}

	buf.Reset()
	if err := doctorRun(context.Background(), &buf, newDecl("doctor")); err != nil {
		t.Fatalf("doctorRun: %v", err)
	}
	if !strings.HasPrefix(buf.String(), "bald doctor") {
		t.Fatalf("默认应输出文本形态:\n%s", buf.String())
	}
}
