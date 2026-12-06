package codegen

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	appspecv1 "github.com/kalandramo/bald/bconf/gen/go/bald/appspec/v1"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// appspec_roles_test.go 钉 Gate1 的 roles 校验块。负面用例缺一不可：
// 重名 / 引用不存在的域 / 并集缺域——没有失败用例的校验等于没写。正面用例
// 钉「roles 为空 = 单角色，零迁移」：旧 spec 一条不许被新规则误伤。

// rolesOn 在参考夹具（domains 全集 = {greet}）上挂角色声明，其余字段不动。
func rolesOn(roles ...*appspecv1.RoleSpec) *appspecv1.AppSpec {
	as := guardFixture()
	as.Meta.Roles = roles
	return as
}

// TestGate1_RoleDuplicateName 角色重名必须报错（cmd/<app>-<role>/ 目录会撞车）。
func TestGate1_RoleDuplicateName(t *testing.T) {
	as := rolesOn(
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"greet"}},
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"greet"}},
	)
	msg := joinErrs(validateAppSpec(as))
	for _, want := range []string{`meta.roles[1].name "api"`, "重复", "meta.roles.name"} {
		if !strings.Contains(msg, want) {
			t.Errorf("重名未被正确报告: error %q 缺少 %q\n全部错误: %s", msg, want, msg)
		}
	}
}

// TestGate1_RoleUnknownDomain 角色引用了 domains[].name 里不存在的域。
func TestGate1_RoleUnknownDomain(t *testing.T) {
	as := rolesOn(
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"greet", "ghost"}},
	)
	msg := joinErrs(validateAppSpec(as))
	for _, want := range []string{`"ghost"`, "未在 domains[].name 中声明", "多余=[ghost]"} {
		if !strings.Contains(msg, want) {
			t.Errorf("引用不存在的域未被正确报告: error %q 缺少 %q\n全部错误: %s", msg, want, msg)
		}
	}
}

// TestGate1_RoleUnionMissingDomain 并集缺域：greet 声明了却没有任何角色承载。
func TestGate1_RoleUnionMissingDomain(t *testing.T) {
	as := rolesOn(
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"other"}},
		&appspecv1.RoleSpec{Name: "runner", Domains: []string{"other"}},
	)
	msg := joinErrs(validateAppSpec(as))
	for _, want := range []string{"缺失=[greet]", "多余=[other]", "并集必须等于 domains 全集"} {
		if !strings.Contains(msg, want) {
			t.Errorf("并集缺域未被正确报告: error %q 缺少 %q\n全部错误: %s", msg, want, msg)
		}
	}
}

// TestGate1_RolesEmptySingleRole 正面：roles 为空 = 单角色，Gate1 一律放行
// （零迁移——旧 6 字段 / 无角色 spec 的既有行为不许被新块破坏）。
func TestGate1_RolesEmptySingleRole(t *testing.T) {
	as := guardFixture()
	if len(as.GetMeta().GetRoles()) != 0 {
		t.Fatalf("夹具必须不带 roles，实际: %v", as.GetMeta().GetRoles())
	}
	if errs := validateAppSpec(as); len(errs) != 0 {
		t.Errorf("roles 为空时不得产生任何错误，got:\n%s", joinErrs(errs))
	}
}

// TestGate1_RolesValidMultiRole 正面：合法的多角色声明不得误伤
// （api 承载 greet、runner 不承载域——并集仍等于全集）。
func TestGate1_RolesValidMultiRole(t *testing.T) {
	as := rolesOn(
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"greet"}},
		&appspecv1.RoleSpec{Name: "runner", Server: &appspecv1.ServerSpec{}},
	)
	if errs := validateAppSpec(as); len(errs) != 0 {
		t.Errorf("合法 roles 必须通过 Gate1，got:\n%s", joinErrs(errs))
	}
}

// ---------------------------------------------------------------------------
// 角色扇出：机器守卫下探 / 目录树布局 / 每角色契约 / 确定性 / 编译
// ---------------------------------------------------------------------------

// fanoutFixture 扩到两域两角色：api 承载 greet 并开 HTTP 面，runner 承载
// task 且不开任何传输面。域与面都按角色切分，才能证明扇出真的分叉了。
func fanoutFixture(t *testing.T) *appspecv1.AppSpec {
	t.Helper()
	as := rolesOn(
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"greet"},
			Server: &appspecv1.ServerSpec{Http: true, HttpAddr: ":18080"}},
		&appspecv1.RoleSpec{Name: "runner", Domains: []string{"task"},
			Server: &appspecv1.ServerSpec{}},
	)
	as.Domains = append(as.GetDomains(), &appspecv1.DomainSpec{
		Name: "task", ProtoPackage: "task.v1", Service: "task.v1.TaskService",
		GoPackage: "demo.example/app/internal/apiserver/taskv1",
	})
	if errs := validateAppSpec(as); len(errs) != 0 {
		t.Fatalf("fanout 夹具必须通过 Gate1:\n%s", joinErrs(errs))
	}
	return as
}

// renderAppTree 走完整生成流水线（归一化 → Gate2 → 每角色契约 → buildTree），
// 返回落盘项清单与全部生成物拼接文本（机器守卫的断言面）。
func renderAppTree(t *testing.T, as *appspecv1.AppSpec) ([]genFile, string) {
	t.Helper()
	bs := contractBootstrap(as)
	cfg, err := contractGate(as, bs)
	if err != nil {
		t.Fatalf("contractGate: %v", err)
	}
	view := buildTreeView(as, bs)
	cfgs, err := roleContracts(as, bs, cfg, view)
	if err != nil {
		t.Fatalf("roleContracts: %v", err)
	}
	files, err := buildTree(view, cfgs)
	if err != nil {
		t.Fatalf("buildTree: %v", err)
	}
	var sb strings.Builder
	for _, fl := range files {
		sb.Write(fl.Raw)
	}
	return files, sb.String()
}

// fileAt 从落盘项清单里取路径对应的内容（路径按 emitTree 的 Join 口径）。
func fileAt(t *testing.T, files []genFile, elems ...string) string {
	t.Helper()
	p := filepath.Join(elems...)
	for _, fl := range files {
		if fl.Path == p {
			return string(fl.Raw)
		}
	}
	t.Fatalf("落盘项缺少 %s，实际清单：%v", p, pathsOf(files))
	return ""
}

// pathsOf 是断言失败时的清单可读形式。
func pathsOf(files []genFile) []string {
	outs := make([]string, 0, len(files))
	for _, fl := range files {
		outs = append(outs, fl.Path)
	}
	return outs
}

// TestMachineGuard_RoleFieldsConsumed 让守卫真正下探 meta.roles：roles 非空
// 时 checkFieldConsumers 才会进入 repeated 元素，逐字段要求消费者登记。
// 没有本用例，登记的 9 个 meta.roles.* 键等于没被验证过（拼错也无人知）。
func TestMachineGuard_RoleFieldsConsumed(t *testing.T) {
	_, rendered := renderAppTree(t, fanoutFixture(t))
	// 变体字段的消费者只在声明了 variants 时落盘：追加一份带变体的渲染，
	// 守卫才能核对 variants.* 的标记（角色夹具本身不声明变体，布局集合不变）。
	_, vrendered := renderAppTree(t, variantFixture(fanoutFixture(t)))
	// 域声明形态（services[] / http_only）同理：各追加一份带声明的渲染。
	_, krendered := renderAppTree(t, domainKindsFixture(fanoutFixture(t)))
	if errs := checkFieldConsumers(rendered + vrendered + krendered); len(errs) != 0 {
		t.Fatalf("roles 的每个字段都必须有消费者，got:\n%s", joinErrs(errs))
	}
}

// TestMachineGuard_RoleFieldUnregisteredRed 负例：摘掉一个 roles 字段登记，
// 守卫必须报红——证明上一条正例不是「因为没下探所以恒绿」。
func TestMachineGuard_RoleFieldUnregisteredRed(t *testing.T) {
	_, rendered := renderAppTree(t, fanoutFixture(t))
	key := "bald.appspec.v1.AppSpec.meta.roles.server.http_addr"
	saved := builderConsumed[key]
	delete(builderConsumed, key)
	defer func() { builderConsumed[key] = saved }()
	msg := joinErrs(checkFieldConsumers(rendered))
	if !strings.Contains(msg, "no consumer") {
		t.Fatalf("摘除 roles 字段登记必须报 no consumer，got: %s", msg)
	}
	if !strings.Contains(msg, "meta.roles.server.http_addr") {
		t.Errorf("报错必须点名被摘除的字段，got: %s", msg)
	}
}

// TestTree_RoleFanoutLayout 钉两角色时的完整落盘集合：共享文件仍一份，
// cmd 与 configs 按角色各一份；多角色树另有一份 roles.gen.go（角色枚举，
// P1-4：类型化角色名，未知角色在 ParseRole 处报出可用清单）。
func TestTree_RoleFanoutLayout(t *testing.T) {
	files, _ := renderAppTree(t, fanoutFixture(t))
	want := []string{
		filepath.Join("internal", "bootstrap", "assemble.gen.go"),
		filepath.Join("internal", "bootstrap", "roles.gen.go"),
		filepath.Join("internal", "bootstrap", "domains.gen.go"),
		filepath.Join("internal", "bootstrap", "custom.go"),
		filepath.Join("internal", "apiserver", "layering_invariant_test.go"),
		filepath.Join("api", "buf.yaml"),
		filepath.Join("api", "buf.gen.yaml"),
		"taskfile.yml",
		".dockerignore",
		filepath.Join("cmd", "demoapp-api", "main.go"),
		filepath.Join("cmd", "demoapp-api", "app", "command.go"),
		filepath.Join("cmd", "demoapp-api", "app", "custom.go"),
		filepath.Join("build", "docker", "demoapp-api", "Dockerfile"),
		filepath.Join("cmd", "demoapp-runner", "main.go"),
		filepath.Join("cmd", "demoapp-runner", "app", "command.go"),
		filepath.Join("cmd", "demoapp-runner", "app", "custom.go"),
		filepath.Join("build", "docker", "demoapp-runner", "Dockerfile"),
		filepath.Join("configs", "demoapp-api.yaml"),
		filepath.Join("configs", "demoapp-runner.yaml"),
		filepath.Join("internal", "bootstrap", "seed", "seed.go"),
		filepath.Join("internal", "bootstrap", "seed", "policies.go"),
		filepath.Join("internal", "apiserver", "apiserver.go"),
	}
	if len(files) != len(want) {
		t.Fatalf("落盘项数 = %d，期望 %d\n实际: %v", len(files), len(want), pathsOf(files))
	}
	got := map[string]bool{}
	for _, fl := range files {
		got[fl.Path] = true
	}
	for _, w := range want {
		if !got[w] {
			t.Errorf("缺少落盘项 %s", w)
		}
	}
	for _, fl := range files {
		if strings.HasPrefix(fl.Path, "cmd"+string(filepath.Separator)) &&
			fl.Path != filepath.Join("cmd", "demoapp-api", "app", "custom.go") &&
			fl.Path != filepath.Join("cmd", "demoapp-runner", "app", "custom.go") &&
			fl.Own != owned {
			t.Errorf("角色 cmd 生成物必须 owned，%s 实际归属 %v", fl.Path, fl.Own)
		}
	}
}

// TestTree_RoleFanoutDiverges 钉「扇出不是空转」：两角色的 command.go、装配
// 入口、域清单必须真的不同——只是目录名不同 = 扇出失败。
func TestTree_RoleFanoutDiverges(t *testing.T) {
	files, rendered := renderAppTree(t, fanoutFixture(t))
	apiCmd := fileAt(t, files, "cmd", "demoapp-api", "app", "command.go")
	runnerCmd := fileAt(t, files, "cmd", "demoapp-runner", "app", "command.go")
	if apiCmd == runnerCmd {
		t.Error("两角色的 command.go 逐字节相同：扇出空转")
	}
	// P1-4 起角色是类型化常量：cmd 里写 RoleApi 而不是 "api"（拼错编译期就红）。
	if !strings.Contains(apiCmd, `bootstrap.Options(bootstrap.RoleApi)`) {
		t.Errorf("api command.go 必须按角色调 Options，got:\n%s", apiCmd)
	}
	if !strings.Contains(runnerCmd, `bootstrap.Options(bootstrap.RoleRunner)`) {
		t.Errorf("runner command.go 必须按角色调 Options，got:\n%s", runnerCmd)
	}
	if !strings.Contains(rendered, "func Options(role Role)") {
		t.Error("多角色时 assemble.gen.go 必须生成 Options(role Role)")
	}
	if !strings.Contains(rendered, "func domainOptionsForRole(role string)") {
		t.Error("多角色时 domains.gen.go 必须生成 domainOptionsForRole")
	}
	if !strings.Contains(rendered, `case "api":`) || !strings.Contains(rendered, `case "runner":`) {
		t.Errorf("Options 必须按角色出 case，got:\n%s", rendered)
	}
	dom := fileAt(t, files, "internal", "bootstrap", "domains.gen.go")
	if !strings.Contains(dom, "domainOptionsApi") || !strings.Contains(dom, "domainOptionsRunner") {
		t.Errorf("域清单必须按角色各出一份，got:\n%s", dom)
	}
	if strings.Count(dom, "greetv1.Domain,") != 1 || strings.Count(dom, "taskv1.Domain,") != 1 {
		t.Errorf("每个域只能被它的角色承载一次，got:\n%s", dom)
	}
}

// TestTree_RoleFanoutConfigs 钉住每角色一份契约的实质：runner 的契约里没有 server 段。
// serverCovered 只在段存在时才要求覆盖，段缺席即无从要求——「不装 HTTP」
// 因此不依赖任何运行期豁免。
func TestTree_RoleFanoutConfigs(t *testing.T) {
	files, _ := renderAppTree(t, fanoutFixture(t))
	apiCfg := fileAt(t, files, "configs", "demoapp-api.yaml")
	runnerCfg := fileAt(t, files, "configs", "demoapp-runner.yaml")
	if !strings.Contains(apiCfg, "server:") || !strings.Contains(apiCfg, ":18080") {
		t.Errorf("api 契约必须有 server.http 与地址，got:\n%s", apiCfg)
	}
	if strings.Contains(runnerCfg, "server:") {
		t.Errorf("runner 契约不得有 server 段，got:\n%s", runnerCfg)
	}
	if strings.Contains(runnerCfg, "runner") {
		t.Errorf("契约里不得出现角色名（角色是代码侧概念，不进契约），got:\n%s", runnerCfg)
	}
}

// TestTree_RoleFanoutDeterminism 重生成必须逐字节一致（覆盖全部角色文件）。
func TestTree_RoleFanoutDeterminism(t *testing.T) {
	first, _ := renderAppTree(t, fanoutFixture(t))
	second, _ := renderAppTree(t, fanoutFixture(t))
	if len(first) != len(second) {
		t.Fatalf("两次生成项数不同: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i].Path != second[i].Path {
			t.Fatalf("落盘顺序不稳定: %s vs %s", first[i].Path, second[i].Path)
		}
		if !bytes.Equal(first[i].Raw, second[i].Raw) {
			t.Errorf("%s 重生成不逐字节一致", first[i].Path)
		}
	}
}

// TestTree_RoleFanoutLineBudget 入口预算对每个角色都成立（不是只查首角色）。
func TestTree_RoleFanoutLineBudget(t *testing.T) {
	files, _ := renderAppTree(t, fanoutFixture(t))
	checked := 0
	for _, fl := range files {
		if filepath.Base(fl.Path) != "main.go" {
			continue
		}
		lines := strings.Count(strings.TrimRight(string(fl.Raw), "\n"), "\n") + 1
		if lines > 25 {
			t.Errorf("%s = %d 行，预算 25:\n%s", fl.Path, lines, fl.Raw)
		}
		checked++
	}
	if checked != 2 {
		t.Fatalf("两角色应有 2 个 main.go 受检，实际 %d", checked)
	}
}

// TestTree_RoleFanoutTaskfile 钉 run 目标按角色出，且单角色仍是 run + ./cmd/<app>
// （基础视图的 CmdName 若为空会生成 `go run ./cmd/`，实测踩过）。
func TestTree_RoleFanoutTaskfile(t *testing.T) {
	files, _ := renderAppTree(t, fanoutFixture(t))
	tf := fileAt(t, files, "taskfile.yml")
	for _, want := range []string{"run-api:", "go run ./cmd/demoapp-api", "run-runner:", "go run ./cmd/demoapp-runner"} {
		if !strings.Contains(tf, want) {
			t.Errorf("多角色 taskfile 缺少 %q，got:\n%s", want, tf)
		}
	}
	single, _ := renderAppTree(t, guardFixture())
	stf := fileAt(t, single, "taskfile.yml")
	if !strings.Contains(stf, "run:") || !strings.Contains(stf, "go run ./cmd/demoapp") {
		t.Errorf("单角色 taskfile 必须保持 run + ./cmd/<app>，got:\n%s", stf)
	}
}

// TestTree_RoleFanoutCompiles 是最强的一条：两角色的生成物在独立消费者
// module 内真实 go build 通过。夹具只声明一个域（gen domain 的 proto 夹具
// 只有 greet.v1），runner 不承载域、不开面——正是 inspectd 的进程形状。
func TestTree_RoleFanoutCompiles(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not in PATH")
	}
	as := rolesOn(
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"greet"},
			Server: &appspecv1.ServerSpec{Http: true, HttpAddr: ":18080"}},
		&appspecv1.RoleSpec{Name: "runner", Server: &appspecv1.ServerSpec{}},
	)
	dir, _ := runGenAppInTemp(t, as)
	build := exec.Command("go", "build", "./...")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("多角色生成物编译失败: %v\n%s", err, out)
	}
	for _, p := range []string{
		filepath.Join("cmd", "demoapp-api", "main.go"),
		filepath.Join("cmd", "demoapp-runner", "main.go"),
		filepath.Join("configs", "demoapp-runner.yaml"),
	} {
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			t.Errorf("生成树缺少 %s: %v", p, err)
		}
	}
}

// TestTree_MiddlewareInheritedByRoles 钉住横切链配置的角色继承：角色的
// server 快捷方式只投影 addr/driver，middleware 两段必须从 AppSpec.bootstrap
// 继承进每份角色契约——否则「在 AppSpec 里配了限流」在角色契约文件里静默消失，
// 配置面与链之间又缺一次调用（WithHTTPContract/WithGRPCOptionsContract 要消灭
// 的正是这类静默）。
//
// 反面同样要钉：转码面（driver=grpc-gateway）不挂 gin 链，HTTP 的 middleware
// 段不得进它的契约——「写进契约却没有消费者」和不继承一样坏。
func TestTree_MiddlewareInheritedByRoles(t *testing.T) {
	as := rolesOn(
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"greet"},
			Server: &appspecv1.ServerSpec{Http: true, HttpAddr: ":18080", Grpc: true, GrpcAddr: ":19090"}},
		&appspecv1.RoleSpec{Name: "task", Server: &appspecv1.ServerSpec{Grpc: true, GrpcAddr: ":19091"}},
		&appspecv1.RoleSpec{Name: "gw", Server: &appspecv1.ServerSpec{Gateway: true, HttpAddr: ":18081"}},
	)
	as.Bootstrap = contractBootstrap(as)
	as.Bootstrap.Server = &bootstrapv1.Server{
		Http: &bootstrapv1.Server_Http{Middleware: &bootstrapv1.Server_Http_Middleware{
			RateLimit: &bootstrapv1.Server_Http_Middleware_RateLimit{Rate: 50, Burst: 10},
		}},
		Grpc: &bootstrapv1.Server_Grpc{Middleware: &bootstrapv1.Server_Grpc_Middleware{
			Timeout: &bootstrapv1.Server_Grpc_Middleware_Timeout{DefaultTimeoutMs: 800},
		}},
	}
	if errs := validateAppSpec(as); len(errs) != 0 {
		t.Fatalf("夹具必须通过 Gate1:\n%s", joinErrs(errs))
	}
	files, _ := renderAppTree(t, as)

	apiCfg := fileAt(t, files, "configs", "demoapp-api.yaml")
	for _, want := range []string{"rate_limit:", "rate: 50", "burst: 10", "timeout:", "default_timeout_ms: 800"} {
		if !strings.Contains(apiCfg, want) {
			t.Errorf("api 契约必须继承两面配置段 %q，got:\n%s", want, apiCfg)
		}
	}

	taskCfg := fileAt(t, files, "configs", "demoapp-task.yaml")
	if !strings.Contains(taskCfg, "default_timeout_ms: 800") {
		t.Errorf("纯 gRPC 角色必须继承 grpc 链配置，got:\n%s", taskCfg)
	}
	if strings.Contains(taskCfg, "rate_limit") {
		t.Errorf("该角色没有 HTTP 面，不得带进 http 链配置，got:\n%s", taskCfg)
	}

	gwCfg := fileAt(t, files, "configs", "demoapp-gw.yaml")
	if !strings.Contains(gwCfg, "driver: grpc-gateway") {
		t.Errorf("网关角色契约必须投影 driver，got:\n%s", gwCfg)
	}
	if strings.Contains(gwCfg, "middleware") {
		t.Errorf("转码面不挂 gin 链，middleware 段不得进它的契约，got:\n%s", gwCfg)
	}
}

// ---------------------------------------------------------------------------
// 作业面（cron / asynq）：ServerSpec 开关 + 段内容继承全局
// ---------------------------------------------------------------------------

// jobFacesFixtureOn 在两角色夹具上把作业面开关放到 worker：api 只开 HTTP，
// worker 开 gRPC + cron + asynq。global 段内容由参数决定（继承语义的证据）。
func jobFacesFixtureOn(t *testing.T, global *bootstrapv1.Server) *appspecv1.AppSpec {
	t.Helper()
	as := rolesOn(
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"greet"},
			Server: &appspecv1.ServerSpec{Http: true, HttpAddr: ":18080"}},
		&appspecv1.RoleSpec{Name: "worker",
			Server: &appspecv1.ServerSpec{Grpc: true, GrpcAddr: ":19091", Cron: true, Asynq: true}},
	)
	as.Bootstrap = contractBootstrap(as)
	as.Bootstrap.Server = global
	if errs := validateAppSpec(as); len(errs) != 0 {
		t.Fatalf("作业面夹具必须通过 Gate1:\n%s", joinErrs(errs))
	}
	return as
}

// ---------------------------------------------------------------------------
// N-7 四面（sse / websocket / kafka / rabbitmq）：投影语义与角色接线
// ---------------------------------------------------------------------------

// n7Global 是四面都有内容的契约 server 段（投影继承的证据源）。
func n7Global() *bootstrapv1.Server {
	return &bootstrapv1.Server{
		Sse:       &bootstrapv1.Server_Sse{Addr: ":18091", Path: "/events"},
		Websocket: &bootstrapv1.Server_Websocket{Addr: ":18092", Path: "/ws"},
		Kafka:     &bootstrapv1.Server_Kafka{Addrs: []string{"127.0.0.1:9092"}, Codec: "json"},
		Rabbitmq:  &bootstrapv1.Server_Rabbitmq{Addrs: []string{"amqp://127.0.0.1:5672"}},
	}
}

// TestProjectServer_FourFacesCronPattern 钉 A3：四面投影与 cron 先例逐字同型
// ——开关开+全局有段 ⇒ 整段继承；开关开+全局无段 ⇒ 非空空段（实现默认起面）；
// 开关关 ⇒ 整段缺席（裁段语义不变）。
func TestProjectServer_FourFacesCronPattern(t *testing.T) {
	global := n7Global()
	out := projectServer(&appspecv1.ServerSpec{Sse: true, Websocket: true, Kafka: true, Rabbitmq: true}, global)
	if out.GetSse().GetAddr() != ":18091" || out.GetSse().GetPath() != "/events" {
		t.Errorf("sse 段必须整段继承全局，got %+v", out.GetSse())
	}
	if out.GetWebsocket().GetPath() != "/ws" {
		t.Errorf("websocket 段必须整段继承全局，got %+v", out.GetWebsocket())
	}
	if len(out.GetKafka().GetAddrs()) != 1 || out.GetKafka().GetCodec() != "json" {
		t.Errorf("kafka 段必须整段继承全局，got %+v", out.GetKafka())
	}
	if len(out.GetRabbitmq().GetAddrs()) != 1 {
		t.Errorf("rabbitmq 段必须整段继承全局，got %+v", out.GetRabbitmq())
	}
	// 开关开、全局无段：非空空段。
	out2 := projectServer(&appspecv1.ServerSpec{Sse: true}, nil)
	if out2.GetSse() == nil {
		t.Fatal("开关开+全局无段必须投影非空空段")
	}
	if out2.GetWebsocket() != nil || out2.GetKafka() != nil || out2.GetRabbitmq() != nil {
		t.Errorf("未开开关不得出段，got %+v", out2)
	}
	// 开关关：即使全局有段也整段裁掉。
	out3 := projectServer(&appspecv1.ServerSpec{Http: true, HttpAddr: ":1"}, global)
	if out3.GetSse() != nil || out3.GetWebsocket() != nil || out3.GetKafka() != nil || out3.GetRabbitmq() != nil {
		t.Errorf("开关关必须裁段，got %+v", out3)
	}
}

// TestTree_FourFacesProjectedAndWiredByRole 钉 A2+A5 的角色腿：worker 声明四面后
// 其契约 YAML 出四段、api 一段都不出；生成装配的四面 Provider 与 import 到位。
func TestTree_FourFacesProjectedAndWiredByRole(t *testing.T) {
	global := n7Global()
	global.Http = &bootstrapv1.Server_Http{Addr: ":18080"}
	global.Grpc = &bootstrapv1.Server_Grpc{Addr: ":19091"}
	as := rolesOn(
		&appspecv1.RoleSpec{Name: "api", Domains: []string{"greet"},
			Server: &appspecv1.ServerSpec{Http: true}},
		&appspecv1.RoleSpec{Name: "worker",
			Server: &appspecv1.ServerSpec{Grpc: true, Sse: true, Websocket: true, Kafka: true, Rabbitmq: true}},
	)
	as.Bootstrap = contractBootstrap(as)
	as.Bootstrap.Server = global
	if errs := validateAppSpec(as); len(errs) != 0 {
		t.Fatalf("四面夹具必须通过 Gate1/Gate2:\n%s", joinErrs(errs))
	}
	files, rendered := renderAppTree(t, as)
	for _, want := range []string{
		"ssecontract.AppProvider()",
		"wscontract.AppProvider()",
		"kafkacontract.AppProvider()",
		"rabbitmqcontract.AppProvider()",
		`"github.com/kalandramo/bald/transport/sse/contract"`,
		`"github.com/kalandramo/bald/transport/websocket/contract"`,
		`"github.com/kalandramo/bald/transport/kafka/contract"`,
		`"github.com/kalandramo/bald/transport/rabbitmq/contract"`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("生成装配缺 %q", want)
		}
	}
	workerCfg := fileAt(t, files, "configs", "demoapp-worker.yaml")
	apiCfg := fileAt(t, files, "configs", "demoapp-api.yaml")
	for _, key := range []string{"sse:", "websocket:", "kafka:", "rabbitmq:"} {
		if !strings.Contains(workerCfg, key) {
			t.Errorf("worker 契约必须投影 %s 段，got:\n%s", key, workerCfg)
		}
		if strings.Contains(apiCfg, key) {
			t.Errorf("api 未声明 %s，契约不得出该段，got:\n%s", key, apiCfg)
		}
	}
	if !strings.Contains(workerCfg, "/events") || !strings.Contains(workerCfg, "json") {
		t.Errorf("worker 契约必须带全局段内容（继承证据），got:\n%s", workerCfg)
	}
}

// TestTree_JobFacesProjectedByRole 钉住「开关进该角色、不进别的角色」：
// worker 声明 cron+asynq 后其契约必须出这两段，api 未声明则整段缺席——
// 扇出不是空转，开关是逐角色的。装配侧同时必须按角色 case 出两个 AppProvider。
func TestTree_JobFacesProjectedByRole(t *testing.T) {
	files, rendered := renderAppTree(t, jobFacesFixtureOn(t, &bootstrapv1.Server{
		Cron:  &bootstrapv1.Server_Cron{Location: "Asia/Shanghai"},
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"},
	}))
	workerCfg := fileAt(t, files, "configs", "demoapp-worker.yaml")
	apiCfg := fileAt(t, files, "configs", "demoapp-api.yaml")
	if !strings.Contains(workerCfg, "cron:") || !strings.Contains(workerCfg, "asynq:") {
		t.Errorf("worker 契约必须有 cron/asynq 两段，got:\n%s", workerCfg)
	}
	if strings.Contains(apiCfg, "cron:") || strings.Contains(apiCfg, "asynq:") {
		t.Errorf("api 未声明作业面，契约不得出 cron/asynq 段，got:\n%s", apiCfg)
	}
	// 装配：worker 分支出两个段驱动 Provider，api 分支不出。
	if !strings.Contains(rendered, "croncontract.AppProvider(croncontract.WithJobs(cronJobs))") {
		t.Error("worker 角色必须经 croncontract.AppProvider 声明 cron 面")
	}
	if !strings.Contains(rendered, "asynqcontract.AppProvider(asynqcontract.WithHandlers(asynqHandlers))") {
		t.Error("worker 角色必须经 asynqcontract.AppProvider 声明 asynq 面")
	}
	if !strings.Contains(rendered, `case "worker":`) {
		t.Errorf("Options 必须为 worker 出 case，got:\n%s", rendered)
	}
	// owned 钩子：作业注册点是生成物的一部分，缺它等于声明无落点。
	for _, want := range []string{
		"func cronJobs(_ *cron.Server) error",
		"func asynqHandlers(_ context.Context, _ *asynq.Server) error",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("装配生成物缺少 owned 钩子 %q", want)
		}
	}
}

// TestTree_JobSegmentContentInheritedGlobal 钉住段内容继承全局：AppSpec 不复制
// bconf 字段——redis_address / location 只在全局 bootstrap.server 声明一处，
// 角色 ServerSpec 只给 bool 开关。投影后 worker 契约里的这两值必须来自全局。
func TestTree_JobSegmentContentInheritedGlobal(t *testing.T) {
	files, _ := renderAppTree(t, jobFacesFixtureOn(t, &bootstrapv1.Server{
		Cron:  &bootstrapv1.Server_Cron{Location: "Asia/Shanghai"},
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"},
	}))
	workerCfg := fileAt(t, files, "configs", "demoapp-worker.yaml")
	for _, want := range []string{"location: Asia/Shanghai", "redis_address: 127.0.0.1:6379"} {
		if !strings.Contains(workerCfg, want) {
			t.Errorf("worker 契约必须继承全局作业段内容 %q，got:\n%s", want, workerCfg)
		}
	}
}

// TestTree_JobSwitchWithoutGlobalSegmentEmitsEmpty 钉住「开关开但全局无段」这条
// 腿：投影必须出**非空空段**，而不是整段缺席。cron/asynq 的契约 Provider 见
// nil 段即跳过该面，空段才表示「用实现默认起这一面」——把它投影成 nil 会让
// 「声明了 cron 却不启动 cron」静默发生。
func TestTree_JobSwitchWithoutGlobalSegmentEmitsEmpty(t *testing.T) {
	files, _ := renderAppTree(t, jobFacesFixtureOn(t, &bootstrapv1.Server{}))
	workerCfg := fileAt(t, files, "configs", "demoapp-worker.yaml")
	for _, want := range []string{"cron:", "asynq:"} {
		if !strings.Contains(workerCfg, want) {
			t.Errorf("开关开但全局无段时仍须投影非空空段 %q，got:\n%s", want, workerCfg)
		}
	}
}

// TestTree_JobFacesSingleRole 钉住单角色路径：作业面不只属于多角色。单角色
// （roles 为空）时 v.HasCron/HasAsynq 直接来自全局 bootstrap.server，装配的
// 非多角色分支必须照样出两个段驱动 Provider——否则「一个只想跑定时任务的进程」
// 拿不到一等声明面，特性只对多角色兑现。
func TestTree_JobFacesSingleRole(t *testing.T) {
	as := guardFixture()
	as.Bootstrap.Server.Cron = &bootstrapv1.Server_Cron{Location: "UTC"}
	as.Bootstrap.Server.Asynq = &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"}
	if errs := validateAppSpec(as); len(errs) != 0 {
		t.Fatalf("单角色作业面夹具必须通过 Gate1:\n%s", joinErrs(errs))
	}
	files, rendered := renderAppTree(t, as)
	if strings.Contains(rendered, "func Options(role string)") {
		t.Error("单角色不得生成多角色 Options(role) 形状")
	}
	for _, want := range []string{
		"croncontract.AppProvider(croncontract.WithJobs(cronJobs))",
		"asynqcontract.AppProvider(asynqcontract.WithHandlers(asynqHandlers))",
		"func cronJobs(_ *cron.Server) error",
		"func asynqHandlers(_ context.Context, _ *asynq.Server) error",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("单角色装配必须出 %q，got:\n%s", want, rendered)
		}
	}
	cfg := fileAt(t, files, "configs", "demoapp.yaml")
	for _, want := range []string{"cron:", "location: UTC", "asynq:", "redis_address: 127.0.0.1:6379"} {
		if !strings.Contains(cfg, want) {
			t.Errorf("单角色契约必须投影作业面 %q，got:\n%s", want, cfg)
		}
	}
}

// TestMachineGuard_JobRoleFieldsConsumed 让守卫下探 meta.roles.server 的
// cron/asynq 两个新字段：登记缺失即 no consumer 报红（证明 builderConsumed
// 里这两条不是摆设）。checkFieldConsumers 扫的是全局字段登记表，文本里没有
// variants/domain-kinds 标记就红——所以与 TestMachineGuard_RoleFieldsConsumed
// 一样拼 base+variant+domainKinds 三份渲染，再在其上单独摘 cron/asynq 登记。
func TestMachineGuard_JobRoleFieldsConsumed(t *testing.T) {
	job := func() *appspecv1.AppSpec {
		return jobFacesFixtureOn(t, &bootstrapv1.Server{})
	}
	_, base := renderAppTree(t, job())
	_, vrendered := renderAppTree(t, variantFixture(job()))
	_, krendered := renderAppTree(t, domainKindsFixture(job()))
	rendered := base + vrendered + krendered
	if errs := checkFieldConsumers(rendered); len(errs) != 0 {
		t.Fatalf("cron/asynq 角色字段都必须有消费者，got:\n%s", joinErrs(errs))
	}
	// 逐一摘除登记必须各自报红——否则「因为没登记所以恒绿」。
	for _, key := range []string{
		"bald.appspec.v1.AppSpec.meta.roles.server.cron",
		"bald.appspec.v1.AppSpec.meta.roles.server.asynq",
	} {
		saved := builderConsumed[key]
		if !saved {
			t.Fatalf("%s 必须登记为 builder 消费（否则上一条正例形同虚设）", key)
		}
		delete(builderConsumed, key)
		msg := joinErrs(checkFieldConsumers(rendered))
		builderConsumed[key] = saved
		if !strings.Contains(msg, "no consumer") || !strings.Contains(msg, key[strings.LastIndex(key, ".")+1:]) {
			t.Errorf("摘除 %s 登记必须点名报 no consumer，got: %s", key, msg)
		}
	}
}
