package codegen

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	appspecv1 "github.com/kalandramo/bald/bconf/gen/go/bald/appspec/v1"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// guardFixture 是字段消费机器守卫与三道门测试的参考夹具：字段取值与
// fieldConsumers 的标记一一同构（改这里必须同步改标记，反之亦然——这正是
// 机器守卫要钉住的对账关系）。
func guardFixture() *appspecv1.AppSpec {
	return &appspecv1.AppSpec{
		Meta: &appspecv1.AppMeta{Name: "demoapp", Module: "demo.example/app", Desc: "demo desc"},
		Bootstrap: &bootstrapv1.BootstrapConfig{
			App:    &bootstrapv1.App{Name: "demoapp"},
			Server: &bootstrapv1.Server{Http: &bootstrapv1.Server_Http{Addr: ":18080"}},
			Audit:  &bootstrapv1.Audit{Backends: []string{"log"}},
		},
		Components: []*appspecv1.ComponentSpec{{
			Kind: "heartbeat", Name: "demo.hb", ConfigPrefix: "demo.hb",
			Params: map[string]string{"interval": "30s"},
		}},
		Capability: &appspecv1.CapabilitySpec{
			Provides: []string{"api", "db"},
			Requires: []*appspecv1.Requirement{{Component: "audit.store", Caps: []string{"db"}}},
		},
		Bundle: &appspecv1.BundleSpec{Normalized: true},
		Domains: []*appspecv1.DomainSpec{{
			Name: "greet", ProtoPackage: "greet.v1", Service: "greet.v1.GreetService",
			GoPackage: "demo.example/app/internal/apiserver/greetv1",
		}},
	}
}

// ---------------------------------------------------------------------------
// Gate1 · 生成期 schema 门
// ---------------------------------------------------------------------------

// TestGate1_ValidFixture 全绿基线：参考夹具通过 Gate1。
func TestGate1_ValidFixture(t *testing.T) {
	if errs := validateAppSpec(guardFixture()); len(errs) != 0 {
		t.Fatalf("fixture must pass Gate1, got: %v", errs)
	}
}

// TestGate1_UnknownComponentKind kind 白名单：未实现工厂的 kind 生成期即报
// （含字段名 + 非法值 + 白名单），不再等到运行期 unknown component kind。
func TestGate1_UnknownComponentKind(t *testing.T) {
	as := guardFixture()
	as.Components[0].Kind = "db"
	errs := validateAppSpec(as)
	if len(errs) == 0 {
		t.Fatal("unknown kind must be rejected at generation time")
	}
	msg := joinErrs(errs)
	for _, want := range []string{`components[0].kind "db"`, "heartbeat"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q missing %q", msg, want)
		}
	}
}

// TestGate1_DuplicateComponentName 组件名唯一。
func TestGate1_DuplicateComponentName(t *testing.T) {
	as := guardFixture()
	as.Components = append(as.Components, &appspecv1.ComponentSpec{Kind: "heartbeat", Name: "demo.hb"})
	msg := joinErrs(validateAppSpec(as))
	if !strings.Contains(msg, `components[1].name "demo.hb" duplicates components[0].name`) {
		t.Errorf("duplicate component name not reported: %s", msg)
	}
}

// TestGate1_RequiresSubsetOfProvides requires[].caps ⊆ provides（S1 的生成期镜像）。
func TestGate1_RequiresSubsetOfProvides(t *testing.T) {
	as := guardFixture()
	as.Capability.Provides = nil
	msg := joinErrs(validateAppSpec(as))
	for _, want := range []string{"audit.store", `"db"`, "capability.provides"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q missing %q", msg, want)
		}
	}
}

// TestGate1_AppNameDeclaredOnce meta.name 与 bootstrap.app.name 只能有一处
// （契约 app.name 缺省取 meta.name）：两侧都声明且不一致时生成期报错。
func TestGate1_AppNameDeclaredOnce(t *testing.T) {
	as := guardFixture()
	as.Bootstrap.App.Name = "other"
	msg := joinErrs(validateAppSpec(as))
	for _, want := range []string{`bootstrap.app.name="other"`, `meta.name="demoapp"`, "at most one place"} {
		if !strings.Contains(msg, want) {
			t.Errorf("app.name 双处声明未被报告: error %q 缺少 %q", msg, want)
		}
	}
}

// TestGate1_Domains 域清单：name 唯一、go_package 必填、import 别名不冲突。
func TestGate1_Domains(t *testing.T) {
	as := guardFixture()
	as.Domains = append(as.Domains, &appspecv1.DomainSpec{Name: "greet"})
	msg := joinErrs(validateAppSpec(as))
	if !strings.Contains(msg, `domains[1].name "greet" duplicates domains[0].name`) {
		t.Errorf("duplicate domain name not reported: %s", msg)
	}

	as2 := guardFixture()
	as2.Domains[0].GoPackage = ""
	msg = joinErrs(validateAppSpec(as2))
	if !strings.Contains(msg, "go_package is required") {
		t.Errorf("missing go_package not reported: %s", msg)
	}

	as3 := guardFixture()
	as3.Domains = append(as3.Domains, &appspecv1.DomainSpec{
		Name: "greet2", HttpOnly: true, GoPackage: "demo.example/app/internal/apiserver/greetv2",
	})
	// greetv2 基名不同 → 别名不冲突，应通过。
	if errs := validateAppSpec(as3); len(errs) != 0 {
		t.Errorf("distinct base names must pass: %v", errs)
	}
	as3.Domains[1].GoPackage = "demo.example/app/other/greetv1" // 基名同为 greetv1
	msg = joinErrs(validateAppSpec(as3))
	if !strings.Contains(msg, "import alias") {
		t.Errorf("alias collision not reported: %s", msg)
	}
}

// TestGate1_DomainServiceKinds 域声明三选一：service（单数）/ services（复数）/
// http_only。互斥、必填、逐项唯一与短名唯一都在 Gate1 报出——这些错误若留到
// 生成物里才会以“少了绑定文件”或“接口重名”暴露，定位代价高。
func TestGate1_DomainServiceKinds(t *testing.T) {
	if errs := validateAppSpec(domainKindsFixture(guardFixture())); len(errs) != 0 {
		t.Fatalf("fixture with services[] and http_only domains must pass Gate1: %v", errs)
	}

	cases := map[string]struct {
		mutate func(*appspecv1.DomainSpec)
		want   string
	}{
		"singular and list": {
			func(d *appspecv1.DomainSpec) { d.Services = []string{"greet.v1.GreetService"} },
			"service and services are mutually exclusive",
		},
		"neither": {
			func(d *appspecv1.DomainSpec) { d.Service = "" },
			"declare service or services, or set http_only",
		},
		"http_only with service": {
			func(d *appspecv1.DomainSpec) { d.HttpOnly = true },
			"http_only domains must not declare service, services or proto_package",
		},
		"http_only with proto package": {
			func(d *appspecv1.DomainSpec) {
				d.HttpOnly, d.Service, d.ProtoPackage = true, "", "greet.v1"
			},
			"http_only domains must not declare service, services or proto_package",
		},
		"empty services entry": {
			func(d *appspecv1.DomainSpec) { d.Service, d.Services = "", []string{""} },
			"services[0] is empty",
		},
		"duplicate service": {
			func(d *appspecv1.DomainSpec) {
				d.Service, d.Services = "", []string{"greet.v1.GreetService", "greet.v1.GreetService"}
			},
			"duplicates domains[0].services[0]",
		},
		"duplicate short name": {
			func(d *appspecv1.DomainSpec) {
				d.Service, d.Services = "", []string{"a.v1.UserService", "b.v1.UserService"}
			},
			"share the short name",
		},
	}
	for name, tc := range cases {
		as := guardFixture()
		tc.mutate(as.Domains[0])
		msg := joinErrs(validateAppSpec(as))
		if !strings.Contains(msg, tc.want) {
			t.Errorf("%s: error %q missing %q", name, msg, tc.want)
		}
	}
}

// TestGate1_MetaRequired meta.name/meta.module 必填（目录树与 import 前缀的根）。
func TestGate1_MetaRequired(t *testing.T) {
	as := guardFixture()
	as.Meta.Name = ""
	as.Meta.Module = ""
	msg := joinErrs(validateAppSpec(as))
	if !strings.Contains(msg, "meta.name is required") || !strings.Contains(msg, "meta.module is required") {
		t.Errorf("required meta fields not reported: %s", msg)
	}
}

// TestGate1_Variants 变体声明：name 必填/形状/唯一；生效条件 must declare
// exactly one of when（go/build/constraint 表达式）与 build_tags（&& 糖），
// build_tags 逐项仍按单 tag 校验（表达式写 when）。
func TestGate1_Variants(t *testing.T) {
	valid := guardFixture()
	valid.Variants = []*appspecv1.Variant{{
		Name: "grpcgw", BuildTags: []string{"grpcgw"}, Description: "d",
	}, {
		Name: "linux_amd64", BuildTags: []string{"linux", "amd64", "go1.27"},
	}, {
		Name: "gateway_only", When: "grpcgw && !nacos",
	}}
	if errs := validateAppSpec(valid); len(errs) != 0 {
		t.Fatalf("valid variants must pass Gate1: %v", errs)
	}

	cases := map[string]struct {
		variants []*appspecv1.Variant
		want     string
	}{
		"empty name": {
			[]*appspecv1.Variant{{BuildTags: []string{"grpcgw"}}},
			`variants[0].name is required`,
		},
		"invalid name": {
			[]*appspecv1.Variant{{Name: "GrpcGW", BuildTags: []string{"grpcgw"}}},
			`variants[0].name "GrpcGW" is invalid`,
		},
		"duplicate name": {
			[]*appspecv1.Variant{
				{Name: "grpcgw", BuildTags: []string{"grpcgw"}},
				{Name: "grpcgw", When: "nacos"},
			},
			`variants[1].name "grpcgw" is declared twice`,
		},
		"missing condition": {
			[]*appspecv1.Variant{{Name: "grpcgw"}},
			`variants[0] needs a condition`,
		},
		"both forms": {
			[]*appspecv1.Variant{{Name: "grpcgw", BuildTags: []string{"grpcgw"}, When: "nacos"}},
			`declares both when and build_tags`,
		},
		"invalid expression": {
			[]*appspecv1.Variant{{Name: "grpcgw", When: "grpcgw &&"}},
			`is not a valid go/build/constraint expression`,
		},
		"multiline expression": {
			[]*appspecv1.Variant{{Name: "grpcgw", When: "grpcgw\n&& nacos"}},
			`must be a single-line go/build/constraint expression`,
		},
		"blank tag": {
			[]*appspecv1.Variant{{Name: "grpcgw", BuildTags: []string{"  "}}},
			`variants[0].build_tags[0] is empty`,
		},
		"whitespace tag": {
			[]*appspecv1.Variant{{Name: "grpcgw", BuildTags: []string{" grpcgw"}}},
			`has surrounding whitespace`,
		},
		"duplicate tag": {
			[]*appspecv1.Variant{{Name: "grpcgw", BuildTags: []string{"grpcgw", "grpcgw"}}},
			`variants[0].build_tags[1] "grpcgw" is duplicated`,
		},
		"comma expression": {
			[]*appspecv1.Variant{{Name: "grpcgw", BuildTags: []string{"grpcgw,nacos"}}},
			`use when for expressions`,
		},
		"negation expression": {
			[]*appspecv1.Variant{{Name: "grpcgw", BuildTags: []string{"!nacos"}}},
			`use when for expressions`,
		},
		"conjunction expression": {
			[]*appspecv1.Variant{{Name: "grpcgw", BuildTags: []string{"grpcgw&&nacos"}}},
			`use when for expressions`,
		},
	}
	for name, tc := range cases {
		as := guardFixture()
		as.Variants = tc.variants
		msg := joinErrs(validateAppSpec(as))
		if !strings.Contains(msg, tc.want) {
			t.Errorf("%s: error %q missing %q", name, msg, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// 契约段定位（bootstrap 是唯一真相源）
// ---------------------------------------------------------------------------

// TestContractBootstrap bootstrap 非空时原样返回（不复制、不改写）；未声明
// 时返回空配置而非 nil，让 Gate2 仍能派生 app.name 等默认键。
func TestContractBootstrap(t *testing.T) {
	fx := guardFixture()
	if got := contractBootstrap(fx); got != fx.Bootstrap {
		t.Error("declared bootstrap must pass through unchanged")
	}
	empty := contractBootstrap(&appspecv1.AppSpec{Meta: &appspecv1.AppMeta{Name: "legacy"}})
	if empty == nil {
		t.Fatal("absent bootstrap must normalize to an empty config")
	}
	if !proto.Equal(empty, &bootstrapv1.BootstrapConfig{}) {
		t.Errorf("absent bootstrap must be empty, got: %v", empty)
	}
}

// TestGate1_RemovedShortcutFieldsRejected：旧快捷方式字段已从 AppSpec 移除，
// protojson 解析必须拒绝（否则声明面会静默丢字段）。
func TestGate1_RemovedShortcutFieldsRejected(t *testing.T) {
	cases := map[string]string{
		"server":            `{"meta":{"name":"a","module":"m"},"server":{"http":true}}`,
		"audit_backends":    `{"meta":{"name":"a","module":"m"},"auditBackends":["log"]}`,
		"bundle_normalized": `{"meta":{"name":"a","module":"m"},"bundleNormalized":true}`,
	}
	for field, raw := range cases {
		as := &appspecv1.AppSpec{}
		err := protojson.Unmarshal([]byte(raw), as)
		if err == nil {
			t.Errorf("%s: removed field must be rejected by protojson", field)
			continue
		}
		if !strings.Contains(err.Error(), "unknown field") {
			t.Errorf("%s: error must name the unknown field, got: %v", field, err)
		}
	}
}

// ---------------------------------------------------------------------------
// Gate2 · 生成期契约门
// ---------------------------------------------------------------------------

// TestGate2_RoundTripGreen 参考夹具：bootstrap → 配置树 → YAML → 回读 →
// 未知键校验全绿；配置含 app.name（缺省取 meta.name 的投影生效）。
func TestGate2_RoundTripGreen(t *testing.T) {
	as := guardFixture()
	cfg, err := contractGate(as, contractBootstrap(as))
	if err != nil {
		t.Fatalf("Gate2 round-trip: %v", err)
	}
	s := string(cfg)
	for _, want := range []string{"app:", "name: demoapp", "server:", "http:", `addr: :18080`, "audit:", "backends:"} {
		if !strings.Contains(s, want) {
			t.Errorf("generated config missing %q:\n%s", want, s)
		}
	}
}

// TestGate2_UnknownKeyRed 键写错生成期即报（回归锁的触发证明：绕过描述符的
// 键路径在 Gate2 爆红）。
func TestGate2_UnknownKeyRed(t *testing.T) {
	bad := map[string]any{
		"app":    map[string]any{"name": "demoapp"},
		"server": map[string]any{"htpp": map[string]any{"addr": ":8080"}}, // 拼写错误
	}
	err := checkContractKeys(bad)
	if err == nil {
		t.Fatal("unknown key must be rejected (Gate2)")
	}
	if !strings.Contains(err.Error(), "server.htpp") {
		t.Errorf("error must name the unknown key path, got: %v", err)
	}
}

// TestGate2_DurationIsLiteral Duration 必须按 protojson 字面量（"15s"）落盘：
// bconf 的 coerceDuration 只接受 duration 串，生成物写成 {seconds:15} 会
// 让配置装载在启动期失败。
func TestGate2_DurationIsLiteral(t *testing.T) {
	bs := &bootstrapv1.BootstrapConfig{App: &bootstrapv1.App{StopTimeout: durationpb.New(15 * time.Second)}}
	cfg, err := contractGate(&appspecv1.AppSpec{Meta: &appspecv1.AppMeta{Name: "demo"}}, bs)
	if err != nil {
		t.Fatalf("Gate2: %v", err)
	}
	if !strings.Contains(string(cfg), "stop_timeout: 15s") {
		t.Errorf("duration must serialize as a protojson literal:\n%s", cfg)
	}
}

// TestGate2_EmptySegmentStaysObject 段存在性是语义：出现但为空的消息段必须
// 序列化为空对象而非 null（null 经 protojson 即「未设置」，段会被装载器丢弃）。
func TestGate2_EmptySegmentStaysObject(t *testing.T) {
	bs := &bootstrapv1.BootstrapConfig{Server: &bootstrapv1.Server{Http: &bootstrapv1.Server_Http{}}}
	tree, err := contractTree(&appspecv1.AppSpec{Meta: &appspecv1.AppMeta{Name: "demo"}}, bs)
	if err != nil {
		t.Fatalf("contractTree: %v", err)
	}
	seg, ok := tree["server"].(map[string]any)["http"].(map[string]any)
	if !ok || seg == nil {
		t.Fatalf("empty http segment must stay an object, got: %#v", tree["server"])
	}
	cfg, err := contractGate(&appspecv1.AppSpec{Meta: &appspecv1.AppMeta{Name: "demo"}}, bs)
	if err != nil {
		t.Fatalf("Gate2: %v", err)
	}
	if !strings.Contains(string(cfg), "http: {}") {
		t.Errorf("empty segment must serialize as {} (not null):\n%s", cfg)
	}
}

// ---------------------------------------------------------------------------
// 字段消费机器守卫（G8 通用解）
// ---------------------------------------------------------------------------

// variantFixture 挂上机器守卫与生成测试共用的变体声明：取值与
// fieldConsumers 的 variants 标记一一同构（改一处必须同步另一处）。grpcgw
// 带一组命中增量（组件 + 契约补丁），让「声明恒可见、命中才并入装配」两条
// 口径都能在生成树上被断言。
func variantFixture(as *appspecv1.AppSpec) *appspecv1.AppSpec {
	as.Variants = []*appspecv1.Variant{
		{
			Name: "grpcgw", BuildTags: []string{"grpcgw"}, Description: "gateway wiring behind the grpcgw tag",
			Effects: &appspecv1.VariantEffect{
				Components: []*appspecv1.ComponentSpec{{
					Kind: "heartbeat", Name: "demo.gw", ConfigPrefix: "demo.gw",
					Params: map[string]string{"interval": "15s"},
				}},
				Patches: []*appspecv1.VariantPatch{{
					Path: "app.env", Value: "prod", Reason: "production builds are tagged grpcgw",
				}},
			},
		},
		{
			Name: "linux_amd64", When: "linux && amd64",
		},
	}
	return as
}

// renderedFixture 把参考夹具走完整树构建（Gate1 → 归一化 → Gate2 → buildTree），
// 拼接全部生成物文本——机器守卫的断言面。变体字段的消费者只在声明了
// variants 时才落盘（variants.gen.go / assemble.gen.go 的调用），域声明形态的
// 消费者（services[] / http_only）只在声明了对应域时才出现，所以各追加一份
// 带声明的渲染。
func renderedFixture(t *testing.T) string {
	t.Helper()
	return renderSpecForGuard(t, guardFixture()) +
		renderSpecForGuard(t, variantFixture(guardFixture())) +
		renderSpecForGuard(t, domainKindsFixture(guardFixture()))
}

// domainKindsFixture 在参考夹具上追加 services[] 与 http_only 域：机器守卫
// 据此核对域声明三种形态的消费者标记（见 fieldConsumers），Gate1 校验三态
// 互斥时也复用它。
func domainKindsFixture(base *appspecv1.AppSpec) *appspecv1.AppSpec {
	as := proto.Clone(base).(*appspecv1.AppSpec)
	as.Domains = append(as.Domains,
		&appspecv1.DomainSpec{
			Name:      "admin",
			Services:  []string{"greet.v1.GreetAdminService"},
			GoPackage: "demo.example/app/internal/apiserver/greetadminv1",
		},
		&appspecv1.DomainSpec{
			Name:      "portal",
			HttpOnly:  true,
			GoPackage: "demo.example/app/internal/apiserver/portalv1",
		},
	)
	return as
}

// renderSpecForGuard 是 renderedFixture 的单份渲染。
func renderSpecForGuard(t *testing.T, as *appspecv1.AppSpec) string {
	t.Helper()
	if err := guardErrs(validateAppSpec(as)); err != nil {
		t.Fatalf("fixture must pass Gate1: %v", err)
	}
	cfg, err := contractGate(as, contractBootstrap(as))
	if err != nil {
		t.Fatalf("contractGate: %v", err)
	}
	files, err := buildTree(buildTreeView(as, contractBootstrap(as)), map[string][]byte{"": cfg})
	if err != nil {
		t.Fatalf("buildTree: %v", err)
	}
	var sb strings.Builder
	for _, f := range files {
		sb.Write(f.Raw)
	}
	return sb.String()
}

// TestMachineGuard_AllFieldsConsumed 正例：遍历 AppSpec 描述符，每个叶子字段
// 都有登记的消费者，且标记真实出现在生成物文本中。
func TestMachineGuard_AllFieldsConsumed(t *testing.T) {
	rendered := renderedFixture(t)
	if errs := checkFieldConsumers(rendered); len(errs) != 0 {
		t.Fatalf("every declared field must have a consumer, got:\n%s", joinErrs(errs))
	}
}

// TestTree_DomainDepsGolden 正向覆盖 domains[].deps 的消费：声明 deps 时
// domains.gen.go 必须产出 setupDeclaredDomainDeps（逐域 Setup + 逐项闭包），
// 且 deps.imports 进 import 块——deps 被登记为 builderConsumed（条件性落
// 文本，守卫夹具无 deps），故由本测试钉住其真实渲染。
func TestTree_DomainDepsGolden(t *testing.T) {
	as := guardFixture()
	as.Domains[0].Deps = []*appspecv1.DomainDep{{
		Field: "Store",
		Id:    "greet.store",
		Expr:  "func() *store.Store[greetmodel.Greeting] { return src.Store().Greeting }",
		Imports: []*appspecv1.DomainDepImport{
			// 无别名：包名即路径末段。
			{Path: "github.com/kalandramo/bald/pkg/store"},
			// 有别名：包名不等于路径末段（greetmodel 包的实际路径是 .../model）。
			{Path: "example.com/app/internal/apiserver/model", Alias: "greetmodel"},
		},
	}}
	rendered := renderSpecForGuard(t, as)
	for _, want := range []string{
		"func setupDeclaredDomainDeps(src DomainDepSources) {",
		"greetv1.Setup(greetv1.Deps{",
		"Store: func() *store.Store[greetmodel.Greeting] { return src.Store().Greeting },",
		`	"github.com/kalandramo/bald/pkg/store"`,
		`	greetmodel "example.com/app/internal/apiserver/model"`,
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("domain deps output missing %q", want)
		}
	}
}

// TestTree_DomainDepsImportDedup 正向覆盖 deps.imports 的去重与排序：多个域
// 引用同一 import 时，domains.gen.go 的 import 块只出现一次（重复 import 会
// 直接破编译），且按路径稳定排序使 --check 字节稳定。
func TestTree_DomainDepsImportDedup(t *testing.T) {
	as := guardFixture()
	dep := func(field, id, expr string) *appspecv1.DomainDep {
		return &appspecv1.DomainDep{
			Field: field, Id: id, Expr: expr,
			Imports: []*appspecv1.DomainDepImport{
				{Path: "github.com/kalandramo/bald/pkg/authn"},
				{Path: "github.com/kalandramo/bald/authz"},
			},
		}
	}
	as.Domains[0].Deps = []*appspecv1.DomainDep{
		dep("Authn", "authn", "func() authn.Authenticator { return src.Authn() }"),
		dep("Authz", "authz", "func() authz.Authorizer { return src.Authz() }"),
	}
	rendered := renderSpecForGuard(t, as)
	for _, path := range []string{"pkg/authn", "authz"} {
		if got := strings.Count(rendered, `"github.com/kalandramo/bald/`+path+`"`); got != 1 {
			t.Fatalf("import %q must appear exactly once in the generated tree, got %d", path, got)
		}
	}
	// 按完整路径字典序：`.../authz` 应排在 `.../pkg/authn` 之前（ADR-0009 迁走 authz 后）
	if strings.Index(rendered, "authz\"") > strings.Index(rendered, "pkg/authn\"") {
		t.Fatal("deps imports must be sorted by path (stable --check bytes)")
	}
}

// TestValidate_DomainDepImportAliasConsistent 负例（红）：同一 import path 在
// 不同域声明了不同别名——一个生成文件的 import 块里同一 path 只能出现一次，
// 别名冲突必然产出不可编译的重复 import，必须在 Gate1 拒。
func TestValidate_DomainDepImportAliasConsistent(t *testing.T) {
	as := guardFixture()
	as.Domains[0].Deps = []*appspecv1.DomainDep{{
		Field: "Store", Id: "s", Expr: "func() int { return 0 }",
		Imports: []*appspecv1.DomainDepImport{{Path: "example.com/m", Alias: "a"}},
	}}
	// 第二个域（http_only：不需要 proto service）声明同一 path 的另一个别名。
	as.Domains = append(as.Domains, &appspecv1.DomainSpec{
		Name:      "greet-two",
		HttpOnly:  true,
		GoPackage: "example.com/app/internal/apiserver/domains/greettwod",
		Deps: []*appspecv1.DomainDep{{
			Field: "Store", Id: "s", Expr: "func() int { return 0 }",
			Imports: []*appspecv1.DomainDepImport{{Path: "example.com/m", Alias: "b"}},
		}},
	})

	errs := validateAppSpec(as)
	if len(errs) == 0 {
		t.Fatal("conflicting aliases for one import path must be rejected (test must be red)")
	}
	if !strings.Contains(joinErrs(errs), "conflicts with earlier alias") {
		t.Fatalf("unexpected report: %s", joinErrs(errs))
	}
}

// TestTree_NoDomainDepsNoSetup 负向覆盖：域未声明 deps 时不得渲染
// setupDeclaredDomainDeps（否则引用不存在的 DomainDepSources 会破编译）。
func TestTree_NoDomainDepsNoSetup(t *testing.T) {
	rendered := renderSpecForGuard(t, guardFixture())
	if strings.Contains(rendered, "setupDeclaredDomainDeps(") {
		t.Fatal("no deps declared, but setupDeclaredDomainDeps was rendered")
	}
}

// TestMachineGuard_UnconsumedFieldRed 负例（红）：从守卫表摘除一个消费者登记，
// 守卫必须报「declared but has no consumer」——死声明从此不可能再上线
// （新增字段忘接消费者 = 测试红）。
func TestMachineGuard_UnconsumedFieldRed(t *testing.T) {
	rendered := renderedFixture(t)
	saved := builderConsumed["bald.appspec.v1.AppSpec.layout.root"]
	delete(builderConsumed, "bald.appspec.v1.AppSpec.layout.root")
	defer func() { builderConsumed["bald.appspec.v1.AppSpec.layout.root"] = saved }()

	errs := checkFieldConsumers(rendered)
	if len(errs) == 0 {
		t.Fatal("field without consumer registration must be reported (test must be red)")
	}
	if !strings.Contains(joinErrs(errs), "no consumer") {
		t.Errorf("unexpected report: %s", joinErrs(errs))
	}
}

// TestMachineGuard_MarkerNotEmittedRed 负例（红）：登记了标记但生成物未消费
// （如 bundle.normalized=true 而 HTTP 面缺席 → bundle.Normalized 不出现），
// 守卫同样报红。
func TestMachineGuard_MarkerNotEmittedRed(t *testing.T) {
	// 无 HTTP 面的声明：bundle.Normalized 无落点（apiserver.go 不 seed）。
	as := guardFixture()
	as.Bootstrap.Server = &bootstrapv1.Server{Grpc: &bootstrapv1.Server_Grpc{Addr: ":19090"}}
	as.Bundle = &appspecv1.BundleSpec{Normalized: true}
	cfg, err := contractGate(as, contractBootstrap(as))
	if err != nil {
		t.Fatalf("contractGate: %v", err)
	}
	files, err := buildTree(buildTreeView(as, contractBootstrap(as)), map[string][]byte{"": cfg})
	if err != nil {
		t.Fatalf("buildTree: %v", err)
	}
	var sb strings.Builder
	for _, f := range files {
		sb.Write(f.Raw)
	}
	errs := checkFieldConsumers(sb.String())
	found := false
	for _, e := range errs {
		if strings.Contains(e.Error(), "bundle.normalized=true → 归一化默认开启") {
			found = true
		}
	}
	if !found {
		t.Errorf("bundle.normalized consumer marker must be reported missing when no HTTP face is declared, got:\n%s", joinErrs(errs))
	}
}

// ---------------------------------------------------------------------------
// 目标目录树：布局 / 三态归属 / 行数预算
// ---------------------------------------------------------------------------

// genFixtureTree 在临时目录落参考夹具的目录树（--adopt 语义由调用方控制）。
func genFixtureTree(t *testing.T, dir string, adopt bool) (*bytes.Buffer, error) {
	t.Helper()
	as := guardFixture()
	if err := guardErrs(validateAppSpec(as)); err != nil {
		t.Fatalf("fixture Gate1: %v", err)
	}
	cfg, err := contractGate(as, contractBootstrap(as))
	if err != nil {
		t.Fatalf("contractGate: %v", err)
	}
	files, err := buildTree(buildTreeView(as, contractBootstrap(as)), map[string][]byte{"": cfg})
	if err != nil {
		t.Fatalf("buildTree: %v", err)
	}
	streams, out := testStreams()
	err = emitTree(dir, files, adopt, streams)
	return out, err
}

// TestTree_Layout 断言目标目录树的路径集合与归属。
func TestTree_Layout(t *testing.T) {
	dir := t.TempDir()
	out, err := genFixtureTree(t, dir, false)
	if err != nil {
		t.Fatalf("gen: %v", err)
	}
	// 14 条原有落盘项 + build/docker/<app>/Dockerfile（交付面）+ .dockerignore
	// （构建上下文过滤）：交付面是 G5 补的，数量变化本身是「新增产物要过清单
	// 闸门」的信号，测试据此要求同步 appspec_budget_test.go 的预算清单。
	if n := strings.Count(out.String(), "generated:"); n != 16 {
		t.Errorf("first run must generate 16 files, got %d:\n%s", n, out.String())
	}
	owned := []string{
		filepath.Join("cmd", "demoapp", "main.go"),
		filepath.Join("cmd", "demoapp", "app", "command.go"),
		filepath.Join("internal", "bootstrap", "assemble.gen.go"),
		filepath.Join("internal", "bootstrap", "domains.gen.go"),
		filepath.Join("internal", "apiserver", "layering_invariant_test.go"),
		filepath.Join("configs", "demoapp.yaml"),
		"taskfile.yml",
	}
	seeded := []string{
		filepath.Join("internal", "bootstrap", "custom.go"),
		filepath.Join("cmd", "demoapp", "app", "custom.go"),
		filepath.Join("internal", "bootstrap", "seed", "seed.go"),
		filepath.Join("internal", "bootstrap", "seed", "policies.go"),
		filepath.Join("internal", "apiserver", "apiserver.go"),
		// buf 流水线配置：插件集合/依赖/输出路径是树的属性（种子后归用户）。
		filepath.Join("api", "buf.yaml"),
		filepath.Join("api", "buf.gen.yaml"),
	}
	for _, p := range owned {
		data, err := os.ReadFile(filepath.Join(dir, p))
		if err != nil {
			t.Errorf("owned file %q missing: %v", p, err)
			continue
		}
		if !strings.Contains(string(data), "DO NOT EDIT") && filepath.Ext(p) == ".go" {
			t.Errorf("owned .go file %q must carry DO NOT EDIT header", p)
		}
	}
	for _, p := range seeded {
		data, err := os.ReadFile(filepath.Join(dir, p))
		if err != nil {
			t.Errorf("seeded file %q missing: %v", p, err)
			continue
		}
		if !strings.Contains(string(data), "生成一次") {
			t.Errorf("seeded file %q must be marked 生成一次 (seed-once)", p)
		}
	}
}

// TestTree_LineBudget main.go ≤25 行。
func TestTree_LineBudget(t *testing.T) {
	dir := t.TempDir()
	if _, err := genFixtureTree(t, dir, false); err != nil {
		t.Fatalf("gen: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "cmd", "demoapp", "main.go"))
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	lines := strings.Count(strings.TrimRight(string(data), "\n"), "\n") + 1
	if lines > 25 {
		t.Errorf("cmd/<app>/main.go must stay within 25 lines, got %d:\n%s", lines, data)
	}
}

// TestTree_OwnershipAcrossRegenerations 三态行为（回归生成）：
// 第一次全 generated:；第二次无 --adopt 在 owned 文件上拒绝（错误给出两种
// 放行开关）；--adopt 放行后 owned 覆盖、seeded kept: 且用户改动保留。
func TestTree_OwnershipAcrossRegenerations(t *testing.T) {
	dir := t.TempDir()
	if _, err := genFixtureTree(t, dir, false); err != nil {
		t.Fatalf("first gen: %v", err)
	}
	// 用户手改一个 seeded 文件——重生成必须原样保留。
	seedPath := filepath.Join(dir, "internal", "bootstrap", "seed", "seed.go")
	handEdit := "package seed\n\n// user touched this\n"
	if err := os.WriteFile(seedPath, []byte(handEdit), 0o644); err != nil {
		t.Fatalf("hand-edit seed: %v", err)
	}

	// 第二次：无 --adopt → owned 拒绝。
	if _, err := genFixtureTree(t, dir, false); err == nil {
		t.Fatal("second gen without --adopt must fail on owned files")
	} else if !strings.Contains(err.Error(), "--adopt") {
		t.Errorf("refusal must mention --adopt, got: %v", err)
	}
	// 拒绝路径不得半途改动文件（emitTree 逐文件落盘，首个 owned 拒绝即返回）。
	if got, _ := os.ReadFile(seedPath); string(got) != handEdit {
		t.Errorf("seeded file must survive refused regen, got: %q", got)
	}

	// 第三次：--adopt → owned 覆盖 + seeded kept:。
	out, err := genFixtureTree(t, dir, true)
	if err != nil {
		t.Fatalf("adopt regen: %v", err)
	}
	// seed.go、seed/policies.go、apiserver.go、bootstrap/custom.go 与
	// cmd/<app>/app/custom.go（自定义接线钩子，播种后归用户）、api/buf.yaml 与
	// api/buf.gen.yaml（buf 流水线配置，播种后归用户）、build/docker/<app>/Dockerfile
	// 与 .dockerignore（交付面，基础镜像与忽略清单因团队而异，播种后归用户）。
	if kept := strings.Count(out.String(), "kept:"); kept != 9 {
		t.Errorf("adopt regen must report kept: for 9 seeded files, got %d:\n%s", kept, out.String())
	}
	if got, _ := os.ReadFile(seedPath); string(got) != handEdit {
		t.Errorf("seeded file must survive --adopt regen, got: %q", got)
	}
	mainPath := filepath.Join(dir, "cmd", "demoapp", "main.go")
	before, _ := os.ReadFile(mainPath)
	if _, err := genFixtureTree(t, dir, true); err != nil {
		t.Fatalf("adopt regen 2: %v", err)
	}
	after, _ := os.ReadFile(mainPath)
	if !bytes.Equal(before, after) {
		t.Error("owned regeneration must be deterministic (byte-identical)")
	}
}

// TestGenApp_VariantsProjectedToPlan：AppSpec.variants 落
// internal/bootstrap/variants.gen.go（声明恒进计划，不带 tag 也能审计），
// 每个变体另落一份 variant_<name>.gen.go（//go:build 与声明同源，命中即把
// 实现注册进 variantImpls）；未声明 variants 的树两份产物都不落、
// assemble.gen.go 也不出现调用。
func TestGenApp_VariantsProjectedToPlan(t *testing.T) {
	as := guardFixture()
	as.Variants = []*appspecv1.Variant{
		{Name: "grpcgw", BuildTags: []string{"grpcgw"}, Description: "gateway registration injected by -tags grpcgw"},
		{Name: "nacos_config", BuildTags: []string{"nacos", "config"}},
	}
	dir, specPath := runGenAppInTemp(t, as)

	raw, err := os.ReadFile(filepath.Join(dir, "internal", "bootstrap", "variants.gen.go"))
	if err != nil {
		t.Fatalf("read variants.gen.go: %v", err)
	}
	src := string(raw)
	for _, want := range []string{
		"package bootstrap",
		"func variantOptions() []api.Option {",
		"opts := []api.Option{api.WithVariantDecls(",
		"var variantImpls []api.VariantImpl",
		"for i := range variantImpls {",
		`Name:   "grpcgw",`,
		`When:   "grpcgw",`,
		`Detail: "gateway registration injected by -tags grpcgw",`,
		`Name:   "nacos_config",`,
		`When:   "nacos && config",`,
		`Detail: "build-tag variant declared in AppSpec.variants (when: nacos && config)",`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("variants.gen.go missing %q:\n%s", want, src)
		}
	}
	// 每变体一份 //go:build 实现文件：文件约束 = 声明 When，编译进来即注册。
	for _, tc := range []struct{ file, buildLine, name string }{
		{"variant_grpcgw.gen.go", "//go:build grpcgw", `Name: "grpcgw"`},
		{"variant_nacos_config.gen.go", "//go:build nacos && config", `Name: "nacos_config"`},
	} {
		impl, err := os.ReadFile(filepath.Join(dir, "internal", "bootstrap", tc.file))
		if err != nil {
			t.Fatalf("read %s: %v", tc.file, err)
		}
		for _, want := range []string{tc.buildLine, "variantImpls = append(variantImpls, api.VariantImpl{", tc.name} {
			if !strings.Contains(string(impl), want) {
				t.Errorf("%s missing %q:\n%s", tc.file, want, impl)
			}
		}
	}

	assemble, err := os.ReadFile(filepath.Join(dir, "internal", "bootstrap", "assemble.gen.go"))
	if err != nil {
		t.Fatalf("read assemble.gen.go: %v", err)
	}
	if !strings.Contains(string(assemble), "opts = append(opts, variantOptions()...)") {
		t.Errorf("assemble.gen.go must wire variantOptions:\n%s", assemble)
	}

	// 变体投影是 owned 产物：重跑 --check 必须零差异。
	cmd := genAppCmd(NewDefaultIOStreams())
	cmd.SetArgs([]string{"--spec", specPath, "--check"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("gen app --check after variants: %v", err)
	}

	plainDir := t.TempDir()
	if _, err := genFixtureTree(t, plainDir, false); err != nil {
		t.Fatalf("gen plain tree: %v", err)
	}
	if _, err := os.Stat(filepath.Join(plainDir, "internal", "bootstrap", "variants.gen.go")); !os.IsNotExist(err) {
		t.Errorf("a tree without AppSpec.variants must not emit variants.gen.go: %v", err)
	}
	plainAssemble, err := os.ReadFile(filepath.Join(plainDir, "internal", "bootstrap", "assemble.gen.go"))
	if err != nil {
		t.Fatalf("read plain assemble.gen.go: %v", err)
	}
	if strings.Contains(string(plainAssemble), "variantOptions") {
		t.Errorf("a tree without AppSpec.variants must not reference variantOptions:\n%s", plainAssemble)
	}
}

// TestGenApp_VariantsPrunedWhenUndeclared 声明移除后旧产物必须退场：变体
// 列表清空（或整个 variants 字段消失）时，--adopt 要删掉上一轮的
// variants.gen.go 与逐变体实现文件，assemble.gen.go 也不再引用
// variantOptions——owned 文件的归属由当前声明重算，不认历史写入者。
func TestGenApp_VariantsPrunedWhenUndeclared(t *testing.T) {
	dir := t.TempDir()
	scaffoldModule(t, dir, "demo.example/app")
	specPath := writeSpecJSON(t, dir, variantFixture(guardFixture()))
	t.Chdir(dir)
	gen := func() {
		cmd := genAppCmd(NewDefaultIOStreams())
		cmd.SetArgs([]string{"--spec", specPath, "--adopt"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("gen app: %v", err)
		}
	}
	variantsPath := filepath.Join(dir, "internal", "bootstrap", "variants.gen.go")
	gen()
	if _, err := os.Stat(variantsPath); err != nil {
		t.Fatalf("declared variants must emit variants.gen.go: %v", err)
	}

	writeSpecJSON(t, dir, guardFixture())
	gen()
	if _, err := os.Stat(variantsPath); !os.IsNotExist(err) {
		t.Errorf("dropping AppSpec.variants must prune the stale owned file: %v", err)
	}
	for _, name := range []string{"variant_grpcgw.gen.go", "variant_linux_amd64.gen.go"} {
		if _, err := os.Stat(filepath.Join(dir, "internal", "bootstrap", name)); !os.IsNotExist(err) {
			t.Errorf("dropping AppSpec.variants must prune %s: %v", name, err)
		}
	}
	assemble, err := os.ReadFile(filepath.Join(dir, "internal", "bootstrap", "assemble.gen.go"))
	if err != nil {
		t.Fatalf("read assemble.gen.go: %v", err)
	}
	if strings.Contains(string(assemble), "variantOptions") {
		t.Errorf("assemble.gen.go must drop the call after variants are undeclared:\n%s", assemble)
	}
}

// TestTree_VariantsProjectedAtRuntime 运行期口径：同一份生成树，声明与增量
// **恒**出现在 doctor 的 variants 段（不带 tag 也能审计「命中会加什么」），
// 但只有带 -tags 构建的二进制把变体标为 active 并把增量并入装配（组件节点、
// 契约补丁）——命中的唯一依据是这个二进制实际怎么编的，不是生成期猜的 tag
// 组合；已声明变体不进 ambient。
func TestTree_VariantsProjectedAtRuntime(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not in PATH")
	}
	dir, _ := runGenAppInTemp(t, variantFixture(guardFixture()))
	for _, tc := range []struct {
		name string
		tags []string
		want bool
	}{
		{"tagged", []string{"grpcgw"}, true},
		{"untagged", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 带扩展名：Windows 上 `go build -o <无扩展名>` 会另存成
			// `<name>.exe`，exec 原路径直接失败（同包的另三处构建同样用 .bin）。
			bin := filepath.Join(t.TempDir(), "demoapp.bin")
			args := []string{"build"}
			if len(tc.tags) > 0 {
				args = append(args, "-tags", strings.Join(tc.tags, ","))
			}
			args = append(args, "-o", bin, "./cmd/demoapp")
			build := exec.Command("go", args...)
			build.Dir = dir
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("build %v: %v\n%s", tc.tags, err, out)
			}
			doctor := exec.Command(bin, "doctor", "--config", "configs/demoapp.yaml")
			doctor.Dir = dir
			out, err := doctor.CombinedOutput()
			if err != nil {
				t.Fatalf("doctor: %v\n%s", err, out)
			}
			// 声明增量恒可见：未命中只是不并入装配，声明面不舍弃。
			for _, want := range []string{
				"component demo.gw (segment demo.gw)",
				"patch app.env=prod (reason: production builds are tagged grpcgw)",
			} {
				if !strings.Contains(string(out), want) {
					t.Errorf("declared effect %q must be listed in doctor:\n%s", want, out)
				}
			}
			// 命中才真正并入：补丁改计划元数据，组件成为计划节点。
			applied := strings.Contains(string(out), "(env=prod)") &&
				strings.Contains(string(out), "component.demo.gw")
			if applied != tc.want {
				t.Errorf("variant effects applied = %v, want %v:\n%s", applied, tc.want, out)
			}
			// 已声明变体不得产 ambient 旁白。
			if has := strings.Contains(string(out), "ambient [variant:grpcgw]"); has {
				t.Errorf("declared variants must not emit ambient diagnostics:\n%s", out)
			}
			if tagsLine := strings.Contains(string(out), "build tags: grpcgw"); tagsLine != tc.want {
				t.Errorf("build tags line mismatch (got %v, want %v):\n%s", tagsLine, tc.want, out)
			}
			// 声明面恒可见：变体总数与声明名不随构建变化，只有 active 计数变。
			// 夹具第二个变体 when=linux && amd64 由主机平台求值，不能写死
			// 0——验收 CI 跑在 linux/amd64 上它本来就命中。
			active := 0
			if tc.want {
				active++
			}
			if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
				active++
			}
			wantActive := strconv.Itoa(active)
			if !strings.Contains(string(out), "variants: 2 (active "+wantActive+")") {
				t.Errorf("variants section must report 2 declared, active=%s:\n%s", wantActive, out)
			}
			for _, name := range []string{"grpcgw", "linux_amd64"} {
				if !strings.Contains(string(out), name) {
					t.Errorf("declared variant %q must be listed in doctor:\n%s", name, out)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// 真编译 + 冒烟（沿用既有设施：临时 module 脚手架 + go build + 起服务）
// ---------------------------------------------------------------------------

// scaffoldModule 在 dir 落一个与 _example/bald 同构的消费者 module：
// go.mod 逐行改写（module 行换名、replace 相对路径转绝对），go.sum 原样复制
// ——依赖闭包与 _example 完全一致，离线可构建。
//
// hermetic 化：_example/bald/go.mod 的 kratos fork replace（../../../kratos/...）
// 指向 bald 仓库的**兄弟目录** checkout，只在开发机上存在；GitHub runner 只有
// 仓库本身（checkout 在 <workspace>/bald，兄弟目录解析到 <workspace>/kratos，
// 不存在），go mod tidy 加载模块图即失败。剔除规则：replace 目标缺 go.mod 的
// 整行剔除，并连带剔除该模块的零时间占位版本 require
// （v?…-00010101000000-000000000000 只可能经 replace 满足，留 require 去 replace
// 在 proxy 上必 404）。剔除判据 = 目标缺 go.mod **或逃出仓库 checkout**（与
// TestScaffoldModule_ReplacesAreHermetic 同一不变量——只判存在性会漏掉本机恰有
// 兄弟 checkout 的机器）。生成树不 import kratos
// contrib fork（夹具无 registry/nacos 配置，本仓 registry/nacos 也只依赖
// 真版本 kratos v3.0.0），剔除不改变被测生成物的依赖闭包；_example/bald
// 本体（用户面）不动。
func scaffoldModule(t *testing.T, dir, module string) {
	t.Helper()
	base := exampleModule(t)
	gomod, err := os.ReadFile(filepath.Join(base, "go.mod"))
	if err != nil {
		t.Fatalf("read example go.mod: %v", err)
	}
	lines := strings.Split(string(gomod), "\n")
	// 第一遍：module 换名、replace 目标转绝对；目标缺 go.mod 或逃出仓库
	// checkout 的记入 dropped，行体置删除标记。
	const drop = "\x00drop"
	var dropped = map[string]bool{}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "module "):
			lines[i] = "module " + module
		case strings.HasPrefix(trimmed, "replace "):
			parts := strings.SplitN(trimmed, "=>", 2)
			if len(parts) != 2 {
				continue
			}
			fields := strings.Fields(parts[0])
			if len(fields) < 2 {
				continue
			}
			target := filepath.Join(base, strings.TrimSpace(parts[1]))
			// hermetic 判据与 TestScaffoldModule_ReplacesAreHermetic 同一不变量：
			// 目标必须仍在仓库 checkout 内（根从 base 派生，不依赖进程 cwd）且
			// 自带 go.mod。只判存在性不够——本机恰有 kratos 兄弟 checkout 时
			// 外指 replace 在本机成立、runner 上必炸。
			root := filepath.Clean(filepath.Join(base, "..", ".."))
			inside := false
			if rel, relErr := filepath.Rel(root, target); relErr == nil &&
				rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				inside = true
			}
			if _, err := os.Stat(filepath.Join(target, "go.mod")); err != nil || !inside {
				dropped[fields[1]] = true
				lines[i] = drop
				continue
			}
			lines[i] = parts[0] + "=> " + target
		}
	}
	// 第二遍：剔除删除标记行 + 已删 replace 模块的占位版本 require
	// （require ( 块内条目与单行 require 都处理）。
	filtered := lines[:0]
	inRequire := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == drop:
			continue
		case strings.HasPrefix(trimmed, "require ("):
			inRequire = true
		case inRequire && trimmed == ")":
			inRequire = false
		case len(dropped) > 0 && (inRequire || strings.HasPrefix(trimmed, "require ")):
			fields := strings.Fields(strings.TrimPrefix(trimmed, "require "))
			if len(fields) >= 2 && dropped[fields[0]] &&
				strings.HasSuffix(fields[1], "-00010101000000-000000000000") {
				continue
			}
		}
		filtered = append(filtered, line)
	}
	lines = filtered
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	gosum, err := os.ReadFile(filepath.Join(base, "go.sum"))
	if err != nil {
		t.Fatalf("read example go.sum: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.sum"), gosum, 0o644); err != nil {
		t.Fatalf("write go.sum: %v", err)
	}
}

// TestScaffoldModule_ReplacesAreHermetic 把 Linux CI 的失败模式钉成全平台可跑
// 的不变量（不依赖 runner 也能验）：脚手架 go.mod 的每个 replace 目标必须
// 落在仓库 checkout 内且自带 go.mod——runner 上只有仓库本身，指向兄弟目录
// 的 replace 只在本机碰巧成立（tidy 全红的根因）；每个
// 零时间占位版本 require 必须有 replace 兜底（占位伪版本 proxy 上不存在）。
func TestScaffoldModule_ReplacesAreHermetic(t *testing.T) {
	dir := t.TempDir()
	scaffoldModule(t, dir, "demo.example/hermetic")
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatalf("read scaffolded go.mod: %v", err)
	}
	root := repoRoot(t)
	replaced := map[string]bool{}
	isInsideRepo := func(target string) (bool, error) {
		rel, err := filepath.Rel(root, target)
		if err != nil {
			return false, err
		}
		return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)), nil
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "replace ") {
			continue
		}
		parts := strings.SplitN(trimmed, "=>", 2)
		if len(parts) != 2 {
			t.Errorf("malformed replace line: %q", trimmed)
			continue
		}
		fields := strings.Fields(parts[0])
		if len(fields) < 2 {
			t.Errorf("malformed replace line: %q", trimmed)
			continue
		}
		mod, target := fields[1], strings.TrimSpace(parts[1])
		if !filepath.IsAbs(target) {
			t.Errorf("replace %s target must be absolute, got %q", mod, target)
			continue
		}
		if _, err := os.Stat(filepath.Join(target, "go.mod")); err != nil {
			t.Errorf("replace %s target %s must contain go.mod: %v", mod, target, err)
			continue
		}
		if inside, err := isInsideRepo(target); err != nil || !inside {
			t.Errorf("replace %s target %s escapes the repo checkout %s (rel=%q, err=%v): a sibling-of-repo replace only resolves on machines with that sibling present", mod, target, root, rel2s(root, target), err)
			continue
		}
		replaced[mod] = true
	}
	inRequire := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "require ("):
			inRequire = true
			continue
		case inRequire && trimmed == ")":
			inRequire = false
			continue
		}
		fields := strings.Fields(strings.TrimPrefix(trimmed, "require "))
		if len(fields) < 2 || !strings.HasPrefix(fields[1], "v") {
			continue
		}
		if strings.HasSuffix(fields[1], "-00010101000000-000000000000") && !replaced[fields[0]] {
			t.Errorf("placeholder-version require %s %s has no replace: go mod tidy would try the zero-time pseudo-version on the proxy and 404", fields[0], fields[1])
		}
	}
}

// rel2s 是守卫报错用的相对化捷径（失败时退回原样，不影响断言）。
func rel2s(root, target string) string {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return target
	}
	return rel
}

// writeSpecJSON 把 AppSpec 结构写为 protojson 文件（gen app --spec 的输入）。
func writeSpecJSON(t *testing.T, dir string, as *appspecv1.AppSpec) string {
	t.Helper()
	opts := protojson.MarshalOptions{Indent: "  "}
	data, err := opts.Marshal(as)
	if err != nil {
		t.Fatalf("marshal spec: %v", err)
	}
	path := filepath.Join(dir, "appspec.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}
	return path
}

// runGenAppInTemp 把参考夹具生成到临时 module（复用 runGenAppSpec 全流水线：
// 三道门 + 三态落盘），并在声明域存在时跟进 gen domain——域产物
// （域包声明值骨架 + 清单扇出 + 逐域 handler）由 gen domain 落地，测试不再
// 自备域包脚手架。返回 module 目录与 spec 路径。
func runGenAppInTemp(t *testing.T, as *appspecv1.AppSpec) (string, string) {
	t.Helper()
	dir := t.TempDir()
	scaffoldModule(t, dir, as.GetMeta().GetModule())
	specPath := writeSpecJSON(t, dir, as)
	t.Chdir(dir) // gen app 的产出根 = CWD（CLI 语义）；相对树必须落在临时 module 内
	cmd := genAppCmd(NewDefaultIOStreams())
	cmd.SetArgs([]string{"--spec", specPath, "--adopt"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("gen app --spec: %v", err)
	}
	if len(as.GetDomains()) > 0 {
		writeFixtureProto(t, dir) // gen domain 的 service 校验与注解派生以真实 proto 为输入
		dcmd := genDomainCmd(NewDefaultIOStreams())
		dcmd.SetArgs([]string{"--spec", specPath, "--adopt"})
		if err := dcmd.Execute(); err != nil {
			t.Fatalf("gen domain: %v", err)
		}
	}
	return dir, specPath
}

// writeFixtureProto 在临时 module 落一个与 guardFixture 声明同构的最小域
// proto（package greet.v1 + GreetService + google.api.http 注解）：service
// 全名与 guardFixture.domains[0].service 对账；REST 资源段用复数 greets，
// 使 gRPC 面（greet）与 HTTP 面（greets）归一化结果不同——授权别名表的
// 非空路径由此得到真实输入。第二个 service（GreetAdminService）供 services[]
// 聚合测试声明，未声明的测试不受影响。
func writeFixtureProto(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "api", "proto", "greet", "v1", "greet.proto")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir proto dir: %v", err)
	}
	src := `syntax = "proto3";

package greet.v1;

import "google/api/annotations.proto";

option go_package = "demo.example/app/api/gen/go/greet/v1;greetv1";

// GreetService 是测试夹具域 service（与 guardFixture 的 domains[0].service 对账）。
service GreetService {
  rpc Greet(GreetRequest) returns (GreetResponse) {
    option (google.api.http) = {
      post: "/v1/greets"
      body: "*"
    };
  }

  rpc GreetGet(GreetGetRequest) returns (GreetResponse) {
    option (google.api.http) = {
      get: "/v1/greets/{name}"
    };
  }
}

// GreetAdminService 是 services[] 聚合测试的第二个 service。
service GreetAdminService {
  rpc AdminGreet(GreetGetRequest) returns (GreetResponse) {
    option (google.api.http) = {
      get: "/v1/admin/greets/{name}"
    };
  }
}

message GreetRequest {
  string name = 1;
}

message GreetGetRequest {
  string name = 1;
}

message GreetResponse {
  string greet = 1;
}
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatalf("write fixture proto: %v", err)
	}
	// buf generate 的等价物：绑定文件默认生成，import 这里的消息类型——
	// 桩必须满足 proto.Message（web.BindProtoRequest/WriteProtoResponse 的
	// 签名要求），所以用 emptypb.Empty 的类型别名（真实流水线由 protoc-gen-go
	// 产出完整实现；这里只要「存在且可编译」）。
	pkgDir := filepath.Join(dir, "api", "gen", "go", "greet", "v1")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatalf("mkdir proto go package: %v", err)
	}
	stub := `package greetv1

import "google.golang.org/protobuf/types/known/emptypb"

// 测试桩：真实产物由 protoc-gen-go 生成；别名只为让生成绑定可编译。
type GreetRequest = emptypb.Empty

type GreetGetRequest = emptypb.Empty

type GreetResponse = emptypb.Empty
`
	if err := os.WriteFile(filepath.Join(pkgDir, "greet.pb.go"), []byte(stub), 0o644); err != nil {
		t.Fatalf("write proto go stub: %v", err)
	}
}

// TestTree_GeneratedProjectCompiles 生成的工程在独立消费者 module 内真实
// go build 通过（http+grpc / full 网关 / 纯域清单三形态）。
func TestTree_GeneratedProjectCompiles(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not in PATH")
	}
	full := guardFixture()
	full.Bootstrap.Server.Http.Driver = "grpc-gateway"
	withVariants := guardFixture()
	withVariants.Variants = []*appspecv1.Variant{{
		Name: "grpcgw", BuildTags: []string{"grpcgw"}, Description: "d",
	}}
	cases := map[string]*appspecv1.AppSpec{
		"httpgrpc":    guardFixture(),
		"variants":    withVariants,
		"fullgateway": full,
		"domainsonly": {
			Meta: &appspecv1.AppMeta{Name: "demodomain", Module: "demo.example/app", Desc: "d"},
			Domains: []*appspecv1.DomainSpec{{
				Name: "greet", ProtoPackage: "greet.v1", Service: "greet.v1.GreetService",
				GoPackage: "demo.example/app/internal/apiserver/greetv1",
			}},
		},
	}
	for name, as := range cases {
		as := as
		t.Run(name, func(t *testing.T) {
			dir, _ := runGenAppInTemp(t, as)
			build := exec.Command("go", "build", "./...")
			build.Dir = dir
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("generated project does not compile: %v\n%s", err, out)
			}
		})
	}
}

// TestTree_GeneratedProjectRuns 冒烟：编译并真实运行生成的工程（无传输面，
// Run 阻塞在信号等待），走 MustServe 全链路（--config 解析、契约装载、
// StrictContract、std Provider 装配）——编译过但启动即崩会被本测试捕获。
func TestTree_GeneratedProjectRuns(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not in PATH")
	}
	as := &appspecv1.AppSpec{
		Meta: &appspecv1.AppMeta{Name: "smoketree", Module: "demo.example/app", Desc: "smoke"},
	}
	dir, _ := runGenAppInTemp(t, as)
	bin := filepath.Join(dir, "smoketree.bin")
	build := exec.Command("go", "build", "-o", bin, "./cmd/smoketree")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	cmd := exec.Command(bin)
	cmd.Dir = dir // configs/smoketree.yaml 相对运行目录
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Start(); err != nil {
		t.Fatalf("start generated app: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		t.Fatalf("generated app exited prematurely (err=%v):\n%s", err, out.String())
	case <-time.After(3 * time.Second):
		// 3s 仍存活：装配正确，Run 正常阻塞在信号等待。
	}
	_ = cmd.Process.Kill()
	_ = <-done
}

// joinErrs 聚合错误列表为可断言文本。
func joinErrs(errs []error) string {
	var sb strings.Builder
	for _, e := range errs {
		sb.WriteString(e.Error())
		sb.WriteString("\n")
	}
	return sb.String()
}
