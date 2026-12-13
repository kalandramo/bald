package appkit

// contract_faces_test.go 钉住契约钩子的装配语义：钩子收到的是装载后的真实段、
// 两条声明口不得同时生效、钩子建的资源停机释放、启动失败也回滚、--plan 只认
// 声明不执行用户代码。

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	"github.com/kalandramo/bald/api"
	bconf "github.com/kalandramo/bald/bconf"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	log "github.com/kalandramo/bald/log"
)

func httpMW(rate float64, burst int32) *bootstrapv1.Server_Http_Middleware {
	return &bootstrapv1.Server_Http_Middleware{
		RateLimit: &bootstrapv1.Server_Http_Middleware_RateLimit{Rate: rate, Burst: burst},
	}
}

func grpcMW(ms int64) *bootstrapv1.Server_Grpc_Middleware {
	return &bootstrapv1.Server_Grpc_Middleware{
		Timeout: &bootstrapv1.Server_Grpc_Middleware_Timeout{DefaultTimeoutMs: ms},
	}
}

// restoreLogger 复原 assemble 阶段 A 替换的全局 logger（测试之间的隔离）。
func restoreLogger(t *testing.T) {
	t.Helper()
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })
}

// runThenStop 真实启动到 startedCh，在启动态执行 fn（可为 nil），再取消 ctx 等
// Run 返回——Effect 回放（钩子资源的释放点）就发生在这一段。
func runThenStop(t *testing.T, a *App, fn func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	select {
	case <-a.startedCh:
	case err := <-done:
		cancel()
		t.Fatalf("Run returned before start: %v", err)
	case <-time.After(10 * time.Second):
		cancel()
		t.Fatal("Run did not reach startedCh")
	}
	if fn != nil {
		fn()
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

// stdFaces 是测试用的最小框架 Provider 集：assemble 不自动注入内置默认，真实
// 应用在生成物 Options() 里给 std.Standard()。
func stdFaces() api.Option {
	return api.Providers(stubStandardHTTPProvider(), stubStandardGRPCProvider())
}

// TestContractFace_HTTPSeesLoadedSegment 是「契约段有真消费者」的判据：钩子拿到
// 的就是装载后的 server.http.middleware，不是零值、也不是调用方自拼的副本。
func TestContractFace_HTTPSeesLoadedSegment(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	want := httpMW(10, 3)
	cfg.Server.Http.Middleware = want

	var got *bootstrapv1.Server_Http_Middleware
	a, err := assemble(newDecl(stdFaces(), api.WithHTTPContract(
		func(mw *bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			got = mw
			return http.NotFoundHandler(), nil, nil
		})), cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if got != want {
		t.Fatalf("hook received %+v, want the contract segment %+v", got, want)
	}
	if a.httpHandler == nil {
		t.Fatal("resolved handler did not reach the app")
	}
	runThenStop(t, a, nil)
	if len(a.servers) != 1 {
		t.Fatalf("HTTP face did not start a server: %d", len(a.servers))
	}
}

// TestContractFace_GRPCSeesLoadedSegment 对偶：gRPC 钩子收到 server.grpc.middleware，
// 产出的选项并入 GRPCOptionFuncs 队列（链序 = 登记顺序，见 Decl 注释）。
func TestContractFace_GRPCSeesLoadedSegment(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	want := grpcMW(40)
	cfg.Server.Grpc.Middleware = want

	var got *bootstrapv1.Server_Grpc_Middleware
	marker := grpc.EmptyServerOption{}
	spec := newDecl(
		stdFaces(),
		api.WithGRPC(func(*grpc.Server) {}),
		api.WithGRPCOptionsContract(func(mw *bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
			got = mw
			return []grpc.ServerOption{marker}, nil, nil
		}),
	)
	a, err := assemble(spec, cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if got != want {
		t.Fatalf("hook received %+v, want %+v", got, want)
	}
	// PR2 起钩子产物写进**构建视图**，不写回调用方声明（计划的输入与运行期产物
	// 是两份东西）——所以队列长度断言改为「原始声明没被写回」，同时用运行期
	// 是否起得来证明产物真的进了链。
	if len(spec.GRPCOptionFuncs) != 0 {
		t.Fatalf("contract hook must not write back into the caller's Decl: %d entries", len(spec.GRPCOptionFuncs))
	}
	runThenStop(t, a, nil)
}

// TestContractFace_BothHTTPDeclsFail 钉住「两条口二选一」：不是末者胜——静默
// 覆盖等于让另一条声明里的链配置不生效且不吭声。
func TestContractFace_BothHTTPDeclsFail(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	_, err := assemble(newDecl(
		api.WithHTTP(new(http.ServeMux)),
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return http.NotFoundHandler(), nil, nil
		})), cfg, nil)
	if err == nil || !strings.Contains(err.Error(), "declared twice") {
		t.Fatalf("want declared-twice error, got %v", err)
	}
}

// TestContractFace_HTTPContractNilClearsFace：业务/变体用 WithHTTP(nil) 撤面时，
// 契约钩子一并撤——否则已声明的钩子会把面装回来。
func TestContractFace_HTTPContractNilClearsFace(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	called := 0
	spec := newDecl(
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			called++
			return http.NotFoundHandler(), nil, nil
		}),
		api.WithHTTP(nil),
	)
	a, err := assemble(spec, cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if called != 0 {
		t.Fatalf("cleared face still ran the hook %d time(s)", called)
	}
	if a.httpHandler != nil {
		t.Fatal("WithHTTP(nil) must leave the app without an HTTP face")
	}
	// 不 Run：撤面后 server 段确实没有消费者，L3 覆盖检查会在启动时报错——
	// 那是预期的 fail-fast，本用例只验 Decl 层的「nil 清掉两条口」。
}

// TestContractFace_HandlerNilFails：钩子返回 nil handler 是接线错误，不能退化成
// 「面存在但什么都不响应」。
func TestContractFace_HandlerNilFails(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	_, err := assemble(newDecl(api.WithHTTPContract(
		func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return nil, nil, nil
		})), cfg, nil)
	if err == nil || !strings.Contains(err.Error(), "handler is nil") {
		t.Fatalf("want nil-handler error, got %v", err)
	}
}

// TestContractFace_NilHandlerClosesHookResource 盯住批次交接点：钩子**成功返回**却
// 给出非法 handler（`(nil, closeFn, nil)`）时，被拒绝的那次调用留下的资源仍须恰好
// 释放一次——框架不能因为「接线写错了」就把随成功返回值交还的 closeFn 丢掉。
//
// 与 PartialFailure* 两条的区别：那两条的失效点在**下一个钩子**报错；本条只有一个
// 钩子且它没报错，失效点是返回值自身的形状——资源已建成、面却没接上。
// 判据不需要 Run/Stop：泄漏发生在装配返回的那一刻。
func TestContractFace_NilHandlerClosesHookResource(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	closes := 0
	_, err := assemble(newDecl(stdFaces(), api.WithHTTPContract(
		func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return nil, func() error { closes++; return nil }, nil
		})), cfg, nil)
	if err == nil || !strings.Contains(err.Error(), "handler is nil") {
		t.Fatalf("want nil-handler error, got %v", err)
	}
	// 恰好一次：0 = closeFn 随拒绝被丢弃（泄漏）；2 = 调用方也拿到了一份（双重释放）。
	if closes != 1 {
		t.Fatalf("被拒绝的钩子交还的 closeFn 执行次数 = %d, want 1", closes)
	}
}

// TestContractFace_HookErrorFailsFast：钩子的配置错误（桥在显式段非法时报的错）
// 必须原样终止启动，不能降级成「没有链」。两面各验一次。
func TestContractFace_HookErrorFailsFast(t *testing.T) {
	restoreLogger(t)
	sentinel := errors.New("boom")

	t.Run("grpc", func(t *testing.T) {
		cfg := bconf.NewBootstrap()
		dynamicAddr(cfg)
		_, err := assemble(newDecl(
			api.WithGRPC(func(*grpc.Server) {}),
			api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
				return nil, nil, sentinel
			})), cfg, nil)
		if !errors.Is(err, sentinel) {
			t.Fatalf("hook error did not surface: %v", err)
		}
		if !strings.Contains(err.Error(), "WithGRPCOptionsContract") {
			t.Fatalf("error lost the declaring Option name: %v", err)
		}
	})

	t.Run("http", func(t *testing.T) {
		cfg := bconf.NewBootstrap()
		dynamicAddr(cfg)
		_, err := assemble(newDecl(api.WithHTTPContract(
			func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
				return nil, nil, sentinel
			})), cfg, nil)
		if !errors.Is(err, sentinel) {
			t.Fatalf("hook error did not surface: %v", err)
		}
		if !strings.Contains(err.Error(), "WithHTTPContract") {
			t.Fatalf("error lost the declaring Option name: %v", err)
		}
	})
}

// TestContractFace_CloseOnStop：钩子建的资源（桥新建的限流器）经框架 Effect 在
// 停机回放时释放，且只释放一次。
func TestContractFace_CloseOnStop(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	closes := 0
	a, err := assemble(newDecl(stdFaces(), api.WithHTTPContract(
		func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return http.NotFoundHandler(), func() error { closes++; return nil }, nil
		})), cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if closes != 0 {
		t.Fatalf("close ran during assembly: %d", closes)
	}
	runThenStop(t, a, nil)
	if closes != 1 {
		t.Fatalf("close count = %d, want 1", closes)
	}
}

// TestContractFace_CloseOnFailedStart：启动失败（beforeStart 报错）时也要回放
// 释放——否则每次重启失败泄漏一个桶。
func TestContractFace_CloseOnFailedStart(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	closes := 0
	a, err := assemble(newDecl(
		stdFaces(),
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return http.NotFoundHandler(), func() error { closes++; return nil }, nil
		}),
		api.BeforeStart(func(context.Context) error { return errors.New("beforeStart failed") }),
	), cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if err := a.Run(context.Background()); err == nil {
		t.Fatal("want Run to fail")
	}
	if closes != 1 {
		t.Fatalf("close count after failed start = %d, want 1", closes)
	}
}

// TestContractFace_AssembleErrorBeforeHooks：能力声明与契约段不一致（声明了 HTTP
// 面却没有 server.http 段）时，错误发生在**计划推导**阶段——钩子根本没被执行，
// 因此没有资源需要释放。这比旧实现更早 fail-fast：不先造资源再回滚。
func TestContractFace_AssembleErrorBeforeHooks(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	cfg.Server.Http = nil // 声明了 HTTP 面却没有该段：validateCapabilities 报错
	closes := 0
	_, err := assemble(newDecl(api.WithHTTPContract(
		func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return http.NotFoundHandler(), func() error { closes++; return nil }, nil
		})), cfg, nil)
	if err == nil || !strings.Contains(err.Error(), "server.http is nil") {
		t.Fatalf("want nil-segment error, got %v", err)
	}
	if closes != 0 {
		t.Fatalf("close count on assemble error = %d, want 0（计划期 fail-fast，钩子未执行）", closes)
	}
}

// TestContractFace_VariantPatchGuardFails：变体在钩子求值之后补丁 middleware 段
// 时必须报错——「改了配置却不改变链」正是本项修复要消灭的那类静默。
func TestContractFace_VariantPatchGuardFails(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Server.Http.Middleware = &bootstrapv1.Server_Http_Middleware{
		RequestId: &bootstrapv1.Server_Http_Middleware_RequestId{
			HeaderName: proto.String("x-request-id"),
		},
	}
	_, err := assemble(newDecl(
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return http.NotFoundHandler(), nil, nil
		}),
		api.WithVariantDecls(api.VariantDecl{Name: "gw", Effects: api.VariantEffect{
			Patches: []api.VariantPatch{{
				Path:   "server.http.middleware.request_id.header_name",
				Value:  "x-trace-id",
				Reason: "pin the guard",
			}},
		}}),
	), cfg, nil)
	if err == nil || !strings.Contains(err.Error(), "patched server.http.middleware") {
		t.Fatalf("want variant patch guard error, got %v", err)
	}
}

// TestContractFace_PatchGuardScopedToConsumedFace：补丁守卫也按「哪一面真有钩子」收窄。
//
// 只注册 gRPC 钩子时，HTTP 那条链不在钩子里造：变体补丁改 server.http.middleware 在构建期
// 照常进有效配置（HTTP handler 由 WithHTTP 提供，它的链读的是装配终值）。按「有任意钩子
// 就比较两面」的旧守卫会用一个不成立的前提（「HTTP 链已定型」）拒绝一次合法补丁。
//
// 反方向（只 HTTP 钩子 + 改 server.grpc.middleware）走不到这里：变体补丁只能写 string 字段，
// 而 grpc middleware 下面没有字符串字段——所以验的只能是这个可达方向。
func TestContractFace_PatchGuardScopedToConsumedFace(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Server.Http.Middleware = &bootstrapv1.Server_Http_Middleware{
		RequestId: &bootstrapv1.Server_Http_Middleware_RequestId{
			HeaderName: proto.String("x-request-id"),
		},
	}
	rec := &buildRecorder{}
	a, err := assemble(newDecl(
		api.Providers(stubStandardHTTPProvider(), grpcFaceProbe(rec)),
		api.WithHTTP(http.NotFoundHandler()),
		api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
			return nil, nil, nil
		}),
		api.WithVariantDecls(api.VariantDecl{Name: "gw", Effects: api.VariantEffect{
			Patches: []api.VariantPatch{{
				Path:   "server.http.middleware.request_id.header_name",
				Value:  "x-trace-id",
				Reason: "pin the per-face scope",
			}},
		}}),
	), cfg, nil)
	if err != nil {
		t.Fatalf("HTTP 面没有钩子，补丁改它不该被守卫拦下：%v", err)
	}
	if got := cfg.GetServer().GetHttp().GetMiddleware().GetRequestId().GetHeaderName(); got != "x-trace-id" {
		t.Fatalf("补丁没进有效配置（HTTP 面读到的 header_name = %q, want x-trace-id）", got)
	}
	if a.consumedContractSegments == nil || a.consumedContractSegments.httpConsumed || !a.consumedContractSegments.grpcConsumed {
		t.Fatalf("快照该只含 gRPC 面，实得 %+v", a.consumedContractSegments)
	}
}

// TestContractFace_PatchGuardIsQuietWithoutPatches 对偶：没补丁就不该报错——
// 判据不能是「声明了钩子就失败」。
func TestContractFace_PatchGuardIsQuietWithoutPatches(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Server.Http.Middleware = httpMW(1, 1)
	if _, err := assemble(newDecl(
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return http.NotFoundHandler(), nil, nil
		}),
		api.WithVariantDecls(api.VariantDecl{Name: "gw", Detail: "no patches"}),
	), cfg, nil); err != nil {
		t.Fatalf("unconditional variant without patches: %v", err)
	}
}

// TestContractFace_PlanDeclaresWithoutExecuting：--plan 路径认得出两面（imperative
// 投影与域路由节点都在），但一行用户代码都不执行——计划期无副作用是既有口径。
// 两面都要断言：钩子形态在计划期只有声明、没有求值产物，任何一面只看 handler
// （或只看已登记的选项队列）都会让 --plan 与真实启动给出不同计划。
func TestContractFace_PlanDeclaresWithoutExecuting(t *testing.T) {
	cfgPath := writePlanConfig(t, "contract-face",
		"server:\n  http:\n    addr: \"127.0.0.1:0\"\n    middleware:\n      rate_limit:\n        rate: 10\n        burst: 3\n  grpc:\n    addr: \"127.0.0.1:0\"\n")
	httpCalled, grpcCalled := 0, 0
	p, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			httpCalled++
			return http.NotFoundHandler(), nil, nil
		}),
		api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
			grpcCalled++
			return nil, nil, nil
		}),
		api.Domain{Name: "svc", Routes: func(http.Handler) error { return nil }})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if httpCalled != 0 || grpcCalled != 0 {
		t.Fatalf("plan path executed the contract hooks (http=%d grpc=%d)", httpCalled, grpcCalled)
	}
	seen := map[string]bool{}
	for _, im := range p.Imperative {
		if im.Kind == "serverCapability" {
			seen[im.Name] = true
		}
	}
	var routes bool
	for _, n := range p.Nodes {
		if n.Key == "domain.svc.routes" {
			routes = true
		}
	}
	if !seen["http"] || !seen["grpcOptions"] || !routes {
		t.Fatalf("plan lost the contract-declared faces (http=%v grpcOptions=%v routes=%v, got %+v)",
			seen["http"], seen["grpcOptions"], routes, p.Imperative)
	}
}

// TestContractFace_PlanVariantSkipsNilWrap：--plan 不执行钩子，契约形态在计划期
// 只有声明、没有 handler——命中变体的 WrapHTTP 必须跳过这一次（包 nil 会把
// panic 留给启动后的第一个请求），但路由清单照记；真实装配那一次必须包装到
// 求值后的 handler（否则「变体加了路由」只进计划，不进链）。
func TestContractFace_PlanVariantSkipsNilWrap(t *testing.T) {
	restoreLogger(t)
	newSpec := func(hookBody http.Handler) ([]api.Option, func() int, func() int) {
		var calls, nilCalls int
		wrap := func(next http.Handler) http.Handler {
			calls++
			if next == nil {
				nilCalls++
			}
			return next
		}
		opts := []api.Option{
			api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
				return hookBody, nil, nil
			}),
			api.WithVariantDecls(api.VariantDecl{Name: "gw", Effects: api.VariantEffect{
				Routes: []api.VariantRoute{{Method: "get", Path: "/gw/ping", RPC: "Ping"}},
			}}),
			api.WithVariantImpl(api.VariantImpl{Name: "gw", WrapHTTP: wrap}),
		}
		return opts, func() int { return calls }, func() int { return nilCalls }
	}

	cfgPath := writePlanConfig(t, "contract-face-wrap", "server:\n  http:\n    addr: \"127.0.0.1:0\"\n")
	opts, calls, nilCalls := newSpec(http.NewServeMux())
	p, err := Compile(context.Background(), append([]api.Option{api.ConfigFile(cfgPath)}, opts...)...)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if nilCalls() != 0 {
		t.Fatalf("plan path wrapped a nil handler (WrapHTTP calls=%d, nil-wraps=%d)", calls(), nilCalls())
	}
	var routed bool
	for _, r := range p.Routes {
		if r.Path == "/gw/ping" && r.Variant == "gw" {
			routed = true
		}
	}
	if !routed {
		t.Fatalf("variant route missing from plan: %+v", p.Routes)
	}

	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	opts, calls, nilCalls = newSpec(http.NewServeMux())
	if _, err := assemble(newDecl(append([]api.Option{stdFaces()}, opts...)...), cfg, nil); err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if nilCalls() != 0 || calls() != 1 {
		t.Fatalf("real assembly WrapHTTP calls=%d nil=%d, want exactly one non-nil wrap", calls(), nilCalls())
	}
}

// TestContractFace_ResolvedHandlerServes：resolve 后的 handler 真在 HTTP 面上
// 服务，且看到的是装载后的段（防「声明了钩子、装了面、handler 却是空转」）。
func TestContractFace_ResolvedHandlerServes(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Server.Http.Middleware = httpMW(1, 7)

	a, err := assemble(newDecl(stdFaces(), api.WithHTTPContract(
		func(mw *bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			burst := mw.GetRateLimit().GetBurst()
			return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if burst == 7 {
					w.WriteHeader(http.StatusTeapot)
					return
				}
				w.WriteHeader(http.StatusInternalServerError)
			}), nil, nil
		})), cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	runThenStop(t, a, func() {
		if a.servers[0].Endpoint() == "" {
			t.Error("HTTP face has no endpoint")
		}
		rec := httptest.NewRecorder()
		a.httpHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusTeapot {
			t.Fatalf("handler served %d, want 418 (must see the resolved burst=7 segment)", rec.Code)
		}
	})
}

// TestContractFace_PartialFailureClosesPriorHTTPHook 钉住「批次所有权」：HTTP 钩子
// 成功并交出 closeFn 之后，后续 gRPC 钩子失败——先取得的资源不能因为下一钩子失败
// 而失去所有者。要求恰好关闭一次，且调用方仍能用 errors.Is 认出原始错误。
//
// 为什么既有两条测试覆盖不到：CloseOnFailedStart 验的是「装配成功、启动失败」，
// RollbackOnAssembleError 验的是「钩子全部求值完、后续校验失败」——两者都晚于
// 这里的失效点：**钩子批次本身只完成了一半**。
func TestContractFace_PartialFailureClosesPriorHTTPHook(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	sentinel := errors.New("grpc hook exploded")
	closes := 0

	_, err := assemble(newDecl(
		stdFaces(),
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return http.NotFoundHandler(), func() error { closes++; return nil }, nil
		}),
		api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
			return nil, nil, sentinel
		}),
	), cfg, nil)
	if err == nil {
		t.Fatal("want assemble to fail when a later hook errors")
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("第二个钩子的原始错误丢失（errors.Is 认不出）：%v", err)
	}
	if closes != 1 {
		t.Fatalf("先成功的 HTTP 资源关闭次数 = %d, want 1（不能因后续钩子失败而失去所有者）", closes)
	}
}

// TestContractFace_PartialFailureClosesPriorGRPCHook 对偶：不用 HTTP 面时，两个连续
// gRPC 钩子中的第一个成功、第二个失败——同样由求值阶段负责释放，不依赖 Run/Stop。
func TestContractFace_PartialFailureClosesPriorGRPCHook(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	sentinel := errors.New("second grpc hook exploded")
	closes := 0

	_, err := assemble(newDecl(
		stdFaces(),
		api.WithGRPC(func(*grpc.Server) {}),
		api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
			return []grpc.ServerOption{grpc.EmptyServerOption{}}, func() error { closes++; return nil }, nil
		}),
		api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
			return nil, nil, sentinel
		}),
	), cfg, nil)
	if err == nil {
		t.Fatal("want assemble to fail when a later hook errors")
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("第二个钩子的原始错误丢失（errors.Is 认不出）：%v", err)
	}
	if closes != 1 {
		t.Fatalf("第一个 gRPC 钩子的资源关闭次数 = %d, want 1", closes)
	}
}

// TestContractFace_AllSucceedNoEarlyClose 是上两条的反向护栏：全部钩子成功时，
// 求值阶段**不得**提前关闭任何资源——所有权应在装配成功后一次性交给停机路径。
func TestContractFace_AllSucceedNoEarlyClose(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	closes := 0
	closeFn := func() error { closes++; return nil }

	a, err := assemble(newDecl(
		stdFaces(),
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return http.NotFoundHandler(), closeFn, nil
		}),
	), cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if closes != 0 {
		t.Fatalf("求值阶段就关闭了资源（close=%d）：所有权应在装配成功后交给停机路径", closes)
	}
	// 停机后恰好关一次，证明「推迟」没有变成「丢失」。
	runThenStop(t, a, nil)
	if closes != 1 {
		t.Fatalf("停机后关闭次数 = %d, want 1", closes)
	}
}

// TestContractFace_CleanupErrorDoesNotShadowOriginal 钉住错误合并方向：清理本身
// 失败时，原始钩子错误仍必须能被 errors.Is 认出——清理错误只能附带，不能顶替。
// 否则运维看到的会是「关闭桶失败」，而真正的原因（钩子为什么失败）被盖掉。
func TestContractFace_CleanupErrorDoesNotShadowOriginal(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	sentinel := errors.New("second hook exploded")
	closeErr := errors.New("bucket close failed")
	closes := 0

	_, err := assemble(newDecl(
		stdFaces(),
		api.WithHTTPContract(func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
			return http.NotFoundHandler(), func() error { closes++; return closeErr }, nil
		}),
		api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
			return nil, nil, sentinel
		}),
	), cfg, nil)
	if err == nil {
		t.Fatal("want assemble to fail")
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("清理错误顶替了原始错误（errors.Is 认不出 sentinel）：%v", err)
	}
	if !errors.Is(err, closeErr) {
		t.Fatalf("清理错误没有随错误一起上报（漏了资源释放失败的信号）：%v", err)
	}
	if closes != 1 {
		t.Fatalf("close count = %d, want 1（恰好一次）", closes)
	}
}
