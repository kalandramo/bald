package appkit

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/registry"
	grpcserver "github.com/kalandramo/bald/transport/grpc"
	httpserver "github.com/kalandramo/bald/transport/http"
)

// mockServer 是一个可控的测试服务器，满足 transport.Server 接口。
type mockServer struct {
	addr       string
	started    atomic.Bool
	stopped    atomic.Bool
	startBlock chan struct{} // 关闭后 Start 才返回 nil
	startErr   error         // 若非 nil，Start 立即返回该错误（模拟崩溃）
	stopDelay  time.Duration // 模拟 Stop 耗时
}

func newMock(addr string) *mockServer {
	return &mockServer{addr: addr, startBlock: make(chan struct{})}
}

func (m *mockServer) Start(ctx context.Context) error {
	m.started.Store(true)
	if m.startErr != nil {
		return m.startErr
	}
	select {
	case <-m.startBlock:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m *mockServer) Stop(ctx context.Context) error {
	if m.stopDelay > 0 {
		select {
		case <-time.After(m.stopDelay):
		case <-ctx.Done():
		}
	}
	m.stopped.Store(true)
	return nil
}

// Endpoint 返回带端口的地址——**真实 server 的 endpoint 必有端口**（这是
// 可注册的前提）。mock 若返回无端口地址（如 `mock://reg1`），
// 会被 buildInstance 的可注册性过滤剔除，与真实行为不符。
func (m *mockServer) Endpoint() string { return "mock://" + m.addr + ":9999" }

// Stop 必须接收未取消的 ctx，stopTimeout 才生效。
// stopTimeout=50ms，server Stop 耗时 30ms，应当正常返回（未触发超时）。
func TestStop_TimeoutRespected(t *testing.T) {
	srv := newMock("s1")
	srv.stopDelay = 30 * time.Millisecond

	app := NewApp(
		api.Name("bug1"),
		api.StopTimeout(50*time.Millisecond),
		api.Servers(srv),
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel() // 触发停机
	}()

	if err := app.Run(ctx); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !srv.stopped.Load() {
		t.Fatal("expected server to be stopped")
	}
}

// 某 server Start 崩溃，其余 server 必须被级联停止。
func TestStart_CrashCascadeStop(t *testing.T) {
	good := newMock("good")
	bad := newMock("bad")
	bad.startErr = errors.New("boom")

	app := NewApp(
		api.Name("bug3"),
		api.Servers(good, bad),
	)

	err := app.Run(context.Background())
	if err == nil {
		t.Fatal("expected Run to return the crash error")
	}
	if !errors.Is(err, bad.startErr) {
		t.Fatalf("expected crash error, got %v", err)
	}
	// 等待级联停止完成
	time.Sleep(20 * time.Millisecond)
	if !good.stopped.Load() {
		t.Fatal("expected healthy server to be cascade-stopped after crash")
	}
}

// TestRun_SuccessThenRetryDoesNotPanic 同一 App 实例在一次成功 Run 之后
// 再次 Run，必须**不 panic**。
//
// 背景：Run 的 `defer close(a.done)` 是裸 defer——一次成功后 running 被归还为
// false，再次 Run 的 CAS 成功 → 再次执行 close(a.done) → close of closed
// channel panic（进程级崩溃，比返回错误危险得多）。
//
// 语义边界：同一实例成功后**不应**再 Run（会重复启动服务器）；本测试只要求
// 这个误用是「fail-safe 的可诊断行为」而非「panic 崩溃」。用 recover 捕获，
// 把 panic 转成可读失败。
func TestRun_SuccessThenRetryDoesNotPanic(t *testing.T) {
	withArgs(t, []string{})

	srv := newMock("retry-once")
	app := NewApp(api.Name("retry-once"), api.Servers(srv))

	runOnce := func(tag string) (err error) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("%s: Run panicked (want no panic): %v", tag, r)
			}
		}()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			time.Sleep(10 * time.Millisecond)
			cancel() // 触发优雅停机
		}()
		return app.Run(ctx)
	}

	if err := runOnce("first"); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	// Done() 已关闭（首次 Run 结束）。
	select {
	case <-app.Done():
	default:
		t.Fatal("Done() should be closed after first Run")
	}

	// 第二次：不得 panic（close of closed channel）。
	_ = runOnce("second")
}

// 防重入：重复调用 Run 应返回 ErrAlreadyRunning。
func TestRun_NoReentrant(t *testing.T) {
	srv := newMock("s")
	app := NewApp(api.Name("reentrant"), api.Servers(srv))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 用 channel 传递结果：直接读写共享变量并与轮询并发会构成数据竞争
	// （go test -race 可复现），必须经 channel 建立 happens-before。
	done1 := make(chan error, 1)
	done2 := make(chan error, 1)
	go func() { done1 <- app.Run(ctx) }()
	go func() {
		time.Sleep(5 * time.Millisecond)
		done2 <- app.Run(ctx)
	}()

	// 等待第二个 Run 返回后，让第一个 Run 正常退出。
	if err := <-done2; err != ErrAlreadyRunning {
		t.Fatalf("expected ErrAlreadyRunning, got %v", err)
	}
	cancel() // 让首个 Run 通过 ctx 取消退出（模拟停机信号）
	_ = <-done1
}

// 可观察性：Run 结束后 Done() 应关闭。
func TestObservability_DoneAndErr(t *testing.T) {
	srv := newMock("obs")
	app := NewApp(api.Name("obs"), api.Servers(srv))

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	if err := app.Run(ctx); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	select {
	case <-app.Done():
	case <-time.After(time.Second):
		t.Fatal("Done() not closed after Run")
	}
	if app.Err() != nil {
		t.Fatalf("expected nil err, got %v", app.Err())
	}
}

// TestRun_ConfigLoadFailureAllowsRetry 验证配置加载失败可回收重入槽：
// 失败时归还 running 但不 close done，因此后续仍可重试 Run。
//
// loadConfig 在防重入 CAS 之后，失败路径必须显式归还 running 且不注册
// defer close——否则一次配置失败就会永久占住 running/done，后续 Run 无法重试。
func TestRun_ConfigLoadFailureAllowsRetry(t *testing.T) {
	withArgs(t, []string{})

	// 用一个必然失败的 Bind 让 loadConfig 返回错误。
	a := NewApp(api.Name("retry"), api.Bind("http", struct{}{}))

	if err := a.Run(context.Background()); err == nil {
		t.Fatal("Run succeeded, want config load error")
	}

	// done 不应被关闭：本次 Run 从未真正进入运行态。
	select {
	case <-a.Done():
		t.Fatal("Done() closed after config load failure, should stay open")
	default:
	}

	// running 已归还，仍可再次尝试（此处仍会因同样的配置错误失败，但不应
	// 返回 ErrAlreadyRunning，否则说明重入槽泄漏）。
	secondErr := a.Run(context.Background())
	if secondErr == nil {
		t.Fatal("second Run succeeded, want config load error")
	}
	if errors.Is(secondErr, ErrAlreadyRunning) {
		t.Fatal("second Run returned ErrAlreadyRunning: running slot leaked after config failure")
	}
}

// TestRun_ConcurrentLoadConfigSafe 回归防护：并发 Run 不得并发执行 loadConfig。
//
// loadConfig 抢在防重入 CAS 之前执行时，两个并发 Run 会同时执行它，并发写
// a.cfg.cfgFile（pflag 绑定了该字段的地址）与 a.cfg.v，go test -race 可稳定复现。
func TestRun_ConcurrentLoadConfigSafe(t *testing.T) {
	withArgs(t, []string{})

	srv := newMock("concurrent")
	a := NewApp(api.Name("concurrent"), api.Servers(srv))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const total = 4
	results := make(chan error, total)
	for i := 0; i < total; i++ {
		go func() { results <- a.Run(ctx) }()
	}

	// 恰好一个 Run 成功进入运行态，其余立即返回 ErrAlreadyRunning。
	// 注意：成功的那个会一直阻塞在 mock 的 startBlock 上，
	// 所以先收 total-1 个 ErrAlreadyRunning，再取消 ctx 收尾。
	for i := 0; i < total-1; i++ {
		select {
		case err := <-results:
			if !errors.Is(err, ErrAlreadyRunning) {
				t.Fatalf("Run #%d = %v, want ErrAlreadyRunning", i+1, err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("Run #%d did not return in time", i+1)
		}
	}

	// 收尾：取消 ctx，让仍在运行态的那个 Run 退出。
	cancel()
	select {
	case err := <-results:
		if err != nil {
			t.Fatalf("the running Run returned %v after cancel, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the running Run did not exit after cancel")
	}
}

// registry: 正常启动应 Register，停机应 Deregister。
func TestRegistry_RegisterDeregister(t *testing.T) {
	reg := &recordingRegistrar{}
	srv := newMock("reg1")

	app := NewApp(
		api.ID("node-1"),
		api.Name("svc"),
		api.Version("v1"),
		api.Registrar(reg),
		api.Servers(srv),
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	if err := app.Run(ctx); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	if !reg.registered {
		t.Fatal("expected Register to be called")
	}
	if !reg.deregistered {
		t.Fatal("expected Deregister to be called")
	}
	if len(reg.instance.Endpoints) != 1 || reg.instance.Endpoints[0] != "mock://reg1:9999" {
		t.Fatalf("unexpected endpoints: %v", reg.instance.Endpoints)
	}
	if reg.instance.ID != "node-1" || reg.instance.Name != "svc" {
		t.Fatalf("unexpected instance meta: %+v", reg.instance)
	}
}

// 分阶段停机顺序与独立超时。
// 验证顺序为 beforeStop -> transport.Stop -> afterStop，且各阶段用各自独立超时 ctx。
func TestP0_StopPhasesOrderAndTimeout(t *testing.T) {
	var mu sync.Mutex
	var order []string
	record := func(s string) {
		mu.Lock()
		order = append(order, s)
		mu.Unlock()
	}

	srv := newMock("phased")
	srv.stopDelay = 5 * time.Millisecond

	app := NewApp(
		api.Name("phased"),
		api.StopTimeout(50*time.Millisecond),
		api.Servers(srv),
		api.BeforeStop(func(ctx context.Context) error {
			record("beforeStop")
			// 阶段1 应拿到的 ctx 有自己的 deadline（独立超时）。
			if _, ok := ctx.Deadline(); !ok {
				t.Error("beforeStop ctx has no deadline")
			}
			return nil
		}),
		api.AfterStop(func(ctx context.Context) error {
			record("afterStop")
			if _, ok := ctx.Deadline(); !ok {
				t.Error("afterStop ctx has no deadline")
			}
			return nil
		}),
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	if err := app.Run(ctx); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	mu.Lock()
	got := append([]string(nil), order...)
	mu.Unlock()
	want := []string{"beforeStop", "afterStop"}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("stop phase order = %v, want %v", got, want)
	}
	if !srv.stopped.Load() {
		t.Fatal("expected server stopped between phases")
	}
}

// 生命周期钩子 panic 不应拖垮整机停机（recover 隔离）。
func TestP0_HookPanicIsolated(t *testing.T) {
	srv := newMock("panichook")
	srv.stopDelay = 2 * time.Millisecond

	app := NewApp(
		api.Name("panichook"),
		api.Servers(srv),
		api.BeforeStop(func(ctx context.Context) error {
			panic("boom in beforeStop")
		}),
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	// Run 应正常返回（panic 被 recover 隔离），且服务器仍被停止。
	if err := app.Run(ctx); err != nil {
		t.Fatalf("Run should not fail on hook panic, got: %v", err)
	}
	if !srv.stopped.Load() {
		t.Fatal("expected server stopped despite hook panic")
	}
}

// recordingRegistrar 记录注册/反注册调用。
type recordingRegistrar struct {
	mu           sync.Mutex
	registered   bool
	deregistered bool
	instance     *registry.ServiceInstance
}

func (r *recordingRegistrar) Register(_ context.Context, in *registry.ServiceInstance) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.registered = true
	r.instance = in
	return nil
}

func (r *recordingRegistrar) Deregister(_ context.Context, _ *registry.ServiceInstance) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deregistered = true
	return nil
}

// --- 配置集成（单元测试级，内存源，无外部依赖） ---

// memRemoteSource 内存实现 config.RemoteSource，用于 appkit 端到端测试。
type memRemoteSource struct {
	data   []byte
	format string
}

func (s *memRemoteSource) Read(_ context.Context) ([]byte, string, error) {
	return s.data, s.format, nil
}
func (s *memRemoteSource) Watch(_ context.Context, _ func([]byte, string)) error {
	return nil
}

// TestAppKit_ConfigLoadedAndExposed：WithConfig + RemoteConfig 注入后，
// Run 启动期把合并结果放入 a.Settings()/Config()，BeforeStart 可读到正确值。
func TestAppKit_ConfigLoadedAndExposed(t *testing.T) {
	// 远程基准：http.addr=:8080
	remote := &memRemoteSource{data: []byte("http:\n  addr: \":8080\""), format: "yaml"}
	// 本地覆盖：http.addr=:9090
	dir := t.TempDir()
	localPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(localPath, []byte("http:\n  addr: \":9090\""), 0o644); err != nil {
		t.Fatalf("write local: %v", err)
	}

	srv := newMock("cfg")
	var loadedAddr string
	var app *App
	app = NewApp(
		api.Name("cfg-demo"),
		api.ConfigFile(localPath),
		api.RemoteConfig(remote),
		api.Servers(srv),
		api.BeforeStart(func(_ context.Context) error {
			m := app.Settings()
			if m == nil {
				t.Fatal("Settings() is nil in BeforeStart")
			}
			loadedAddr = readSetting(app, "http.addr")
			return nil
		}),
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(10 * time.Millisecond); cancel() }()
	if err := app.Run(ctx); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// 本地应覆盖远程基准。
	if loadedAddr != ":9090" {
		t.Fatalf("BeforeStart saw http.addr=%q, want :9090", loadedAddr)
	}
}

// readSetting 从 Settings() 快照按点路径读字符串（点路径读取走
// bootstrap/config 的 At/String 值语义）。
func readSetting(a *App, key string) string {
	v, ok := config.At(a.Settings(), key)
	if !ok {
		return ""
	}
	return config.String(v)
}

// TestAppKit_ConfigMissingFileNoError：本地文件缺失不报错，远程基准生效。
func TestAppKit_ConfigMissingFileNoError(t *testing.T) {
	remote := &memRemoteSource{data: []byte("http:\n  addr: \":7070\""), format: "yaml"}
	srv := newMock("cfg2")
	var loadedAddr string
	var app *App
	app = NewApp(
		api.Name("cfg-demo"),
		// 不传 ConfigFile：纯远程/纯 flag 配置，本地文件缺失不应报错。
		api.RemoteConfig(remote),
		api.Servers(srv),
		api.BeforeStart(func(_ context.Context) error {
			loadedAddr = readSetting(app, "http.addr")
			return nil
		}),
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(10 * time.Millisecond); cancel() }()
	if err := app.Run(ctx); err != nil {
		t.Fatalf("Run should not fail without local file: %v", err)
	}
	if loadedAddr != ":7070" {
		t.Fatalf("http.addr=%q, want :7070 (remote baseline)", loadedAddr)
	}
}

// --- 多 server Endpoint 聚合（动态端口 :0）注册 ---

// realHTTPServer / realGRPCServer 包装真实 server，供 appkit 端到端编排测试，
// 验证 buildInstance 正确聚合多个 :0 动态端口后的 Endpoint。
func TestAppKit_MultiServerEndpointAggregation(t *testing.T) {
	reg := &recordingRegistrar{}
	httpSrv := httpserver.NewHTTPServer(&bootstrapv1.Server_Http{Addr: ":0"}, http.NewServeMux())
	grpcSrv := grpcserver.NewGRPCServerWithRegister(&bootstrapv1.Server_Grpc{Addr: ":0"}, nil, nil)

	app := NewApp(
		api.ID("node-multi"),
		api.Name("multi-svc"),
		api.Version("v1.2.3"),
		api.Registrar(reg),
		api.Servers(grpcSrv, httpSrv),
	)

	ctx, cancel := context.WithCancel(context.Background())
	// 等真正进入运行态（注册已完成）再取消，验证优雅退出路径；固定延迟在
	// 慢机器上可能落在 waitForEndpoints 阶段，导致 Run 返回 context 错误。
	go func() {
		select {
		case <-app.startedCh:
		case <-time.After(5 * time.Second):
		}
		cancel()
	}()
	if err := app.Run(ctx); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// 注册实例应含两个 Endpoint（grpc + http），均为真实解析端口，非 :0。
	inst := reg.instance
	if inst == nil {
		t.Fatal("instance not recorded")
	}
	if len(inst.Endpoints) != 2 {
		t.Fatalf("endpoints len = %d, want 2 (grpc + http)", len(inst.Endpoints))
	}
	for _, ep := range inst.Endpoints {
		if strings.HasSuffix(ep, ":0") {
			t.Fatalf("endpoint still :0, dynamic port not resolved: %q", ep)
		}
		// 注册地址必须对调用方可达：host 不能是通配符 / 空 / 环回地址。
		// 直接返回 ln.Addr() 会得到 0.0.0.0:port，其他节点无法直连。
		u, err := url.Parse(ep)
		if err != nil {
			t.Fatalf("parse endpoint %q: %v", ep, err)
		}
		host := u.Hostname()
		ip := net.ParseIP(host)
		if ip == nil {
			t.Fatalf("endpoint %q host %q is not an IP (unreachable wildcard?)", ep, host)
		}
		if ip.IsUnspecified() || ip.IsLoopback() {
			t.Fatalf("endpoint %q host %q is unspecified/loopback, not reachable by peers", ep, host)
		}
	}
	// 多 server 时 Kind 应为 mixed。
	if inst.Kind != "mixed" {
		t.Fatalf("kind = %q, want mixed", inst.Kind)
	}
	if inst.Metadata["scheme"] != "mixed" {
		t.Fatalf("metadata scheme = %q, want mixed", inst.Metadata["scheme"])
	}
	if inst.Version != "v1.2.3" || inst.ID != "node-multi" || inst.Name != "multi-svc" {
		t.Fatalf("unexpected instance meta: %+v", inst)
	}
}

// --- 回归：不可注册的 endpoint 不得进 ServiceInstance ---

// 进程内组件（cron 定时调度器）的 Endpoint() 返回描述性字符串
// `cron://scheduler`——非空但**无端口**。注册中心对 endpoint 取
// url.Host 后调 net.SplitHostPort，无端口即报 "missing port in address"
// 并中止注册 → **启动失败**。
//
// buildInstance 只收集可注册的 endpoint（host 含端口）；本测试锁住该行为
// ——若回归，注册阶段会重新崩。
func TestBuildInstance_NonRegistrableEndpointFiltered(t *testing.T) {
	// 直接构造 App（不 Run）：buildInstance 是纯函数，无需启动 server。
	app := NewApp(
		api.ID("node-d16"),
		api.Name("d16-svc"),
		api.Servers(
			&stubEndpointServer{ep: "cron://scheduler"}, // 进程内调度器：无端口
			&stubEndpointServer{ep: "http://127.0.0.1:8080"},
			&stubEndpointServer{ep: "asynq://10.0.0.1:6379"},
			&stubEndpointServer{ep: ""}, // 无端点（既有过滤）
		),
	)

	inst := app.buildInstance()
	if inst == nil {
		t.Fatal("buildInstance returned nil")
	}
	if len(inst.Endpoints) != 2 {
		t.Fatalf("endpoints = %v (len %d), want 2（cron 与空串被过滤）",
			inst.Endpoints, len(inst.Endpoints))
	}
	for _, ep := range inst.Endpoints {
		if !registrableEndpoint(ep) {
			t.Fatalf("不可注册的 endpoint 混入: %q", ep)
		}
		if strings.HasPrefix(ep, "cron://") {
			t.Fatalf("cron endpoint 未被过滤: %q", ep)
		}
	}
}

// TestRegistrableEndpointPredicate 锁住判定函数本身。
func TestRegistrableEndpointPredicate(t *testing.T) {
	cases := []struct {
		ep   string
		want bool
	}{
		{"cron://scheduler", false},     // 无端口 → 注册会崩
		{"", false},                     // 空
		{"http://127.0.0.1:8080", true}, // 正常
		{"asynq://10.0.0.1:6379", true}, // 有端口
		{"http://:8080", true},          // 仅端口（listen 地址）合法
		{"://nohost:1", false},          // 无 scheme → url.Parse 失败或 Host 空
		{"cron://scheduler:1", true},    // 有端口即认为可注册（由注册中心最终校验）
	}
	for _, c := range cases {
		if got := registrableEndpoint(c.ep); got != c.want {
			t.Errorf("registrableEndpoint(%q) = %v, want %v", c.ep, got, c.want)
		}
	}
}

// stubEndpointServer 是最小 transport.Server 桩，仅提供 Endpoint 值。
// Start/Stop 不做事——buildInstance 不需要它们。
type stubEndpointServer struct{ ep string }

func (s *stubEndpointServer) Start(context.Context) error { return nil }
func (s *stubEndpointServer) Stop(context.Context) error  { return nil }
func (s *stubEndpointServer) Endpoint() string            { return s.ep }

// OnRole 角色限定：Option 只落到匹配角色的 Decl 上——多角色二进制里同一份
// 变体实现（如网关接线）只服务该传输面的角色，另一角色装配保持干净。
func TestOption_OnRoleScoping(t *testing.T) {
	scoped := api.OnRole("api", optionFunc(func(d *api.Decl) {
		d.Components = append(d.Components, planComponent{name: "gw"})
	}))

	worker := newDecl(api.WithRole("worker"), scoped)
	if len(worker.Components) != 0 {
		t.Errorf("scoped option leaked into role %q: %d component(s)", worker.Role, len(worker.Components))
	}

	api := newDecl(api.WithRole("api"), scoped)
	if len(api.Components) != 1 || api.Components[0].Name() != "gw" {
		t.Errorf("scoped option did not apply for role %q: %+v", api.Role, api.Components)
	}

	// 无角色（单角色应用）不等于任意角色：限定选项保持不生效。
	if d := newDecl(scoped); len(d.Components) != 0 {
		t.Errorf("scoped option must not apply to an un-roled app: %+v", d.Components)
	}
}
