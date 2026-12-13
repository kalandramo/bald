package appkit

// contract_segments_test.go 钉住「静态链所读的配置」这一侧的所有权：契约钩子在
// **构建阶段**把 server.http.middleware / server.grpc.middleware 求值成中间件链，
// 链造好就不再重造；而配置源层 / flag 层要到 BeforeStart 的 syncBootstrap 才合并，
// 热更更晚。于是「后加载的层改写了钩子读过的那一段」必须显形，不能静默。
//
// 只有真有钩子的那一面被冻住：另一面的 middleware 由面自己的迟后构造读终值，
// 后加载层改它照常生效。
//
// 五条判据：
//
//	TestRun_LaterLayerMiddlewareFailsBeforeBuild   后加载层改写链读过的那一段 →
//	                                               启动明确失败（BALD-E207），点名段，
//	                                               并且钩子建的资源仍恰好释放一次
//	TestRun_LaterLayerOtherValueStillStarts        后加载层改的是别的段（grpc.addr）→
//	                                               启动照常，链照旧，覆盖仍然生效
//	TestRun_LaterLayerOtherFaceMiddlewareStillStarts
//	                                               只注册一面的钩子，后加载层改**另一面**
//	                                               的 middleware → 启动照常（按面收窄）
//	TestRun_LaterLayerMiddlewareWithoutHookStarts  没声明契约钩子 → 没有静态链 →
//	                                               同一份改写不拦（范围收窄的判据：
//	                                               否则本检查会变成「段一律不许远程改」）
//	TestHotReload_ContractSegmentsFrozen           运行期改同一段 → 拒绝这一次热更
//	                                               （BALD-E206 进 Drift），旧契约仍生效
//
// 只有第一条会让人以为「所有段都不许晚到」——第二、三、四条不是陪衬，是边界本身：
// 段维度（别的段）与面维度（另一面的 middleware）各一条。

import (
	"context"
	"net/http"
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

// httpHookCounting 构造一个 HTTP 契约钩子：handler 合法、closeFn 计数。返回的
// 计数函数读的是「钩子交还的清理函数被执行了几次」——启动失败时它必须恰好是 1。
func httpHookCounting(closes *int) api.HTTPContractFunc {
	return func(*bootstrapv1.Server_Http_Middleware) (http.Handler, func() error, error) {
		return http.NotFoundHandler(), func() error {
			*closes++
			return nil
		}, nil
	}
}

// TestRun_LaterLayerMiddlewareFailsBeforeBuild：终态快照改写了链已读的段。
//
// 旧行为是静默：钩子按预装载值造链，配置源层后来给了另一个值，配置里写着限流、
// 进程里没有对应链路，而 `bald doctor` 说一切一致。两面都要覆盖——check 是一个
// 两段的循环，只测一面会放过「另一边漏比」的实现。
func TestRun_LaterLayerMiddlewareFailsBeforeBuild(t *testing.T) {
	t.Run("http", func(t *testing.T) {
		restoreLogger(t)
		cfg := bconf.NewBootstrap()
		dynamicAddr(cfg)
		cfg.Server.Http.Middleware = httpMW(1, 1) // 预装载值（文件/env 层可见）

		closes := 0
		a, err := assemble(newDecl(
			stdFaces(),
			api.WithHTTPContract(httpHookCounting(&closes)),
			remoteLayer(t, "server:\n  http:\n    middleware:\n      rate_limit:\n        rate: 99\n        burst: 9\n"),
		), cfg, nil)
		if err != nil {
			t.Fatalf("assemble: %v", err)
		}
		// 前提：链是按预装载值造的（记下的是那份，不是合并后的）。
		if a.consumedContractSegments == nil {
			t.Fatal("声明了契约钩子却没有记下链所依据的段（检查无从谈起）")
		}
		if !proto.Equal(cfg.GetServer().GetHttp().GetMiddleware(), httpMW(1, 1)) {
			t.Fatalf("装配期契约里的 middleware 不是预装载值（前提失效）：%v", cfg.GetServer().GetHttp().GetMiddleware())
		}

		assertStartupRejected(t, a, cfg, "server.http.middleware", &closes)
	})

	t.Run("grpc", func(t *testing.T) {
		restoreLogger(t)
		cfg := bconf.NewBootstrap()
		dynamicAddr(cfg)
		cfg.Server.Grpc.Middleware = grpcMW(10)

		closes := 0
		a, err := assemble(newDecl(
			grpcFaceProbe(&buildRecorder{}),
			api.WithGRPC(func(*grpc.Server) {}),
			api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
				return nil, func() error { closes++; return nil }, nil
			}),
			remoteLayer(t, "server:\n  grpc:\n    middleware:\n      timeout:\n        default_timeout_ms: 40\n"),
		), cfg, nil)
		if err != nil {
			t.Fatalf("assemble: %v", err)
		}
		assertStartupRejected(t, a, cfg, "server.grpc.middleware", &closes)
	})
}

// assertStartupRejected 断言「启动在链路既成事实之后、业务节点执行之前明确失败」：
// 挂上 BALD-E207、点名段、钩子资源恰好释放一次，并且**活契约一点没被写**。
//
// 最后一条不是细节：cfg 是交给 Provider / flag 绑定 / 诊断的活对象，先把它改成候选值
// 再拒绝，就是「启动失败、计划没换、但持有者看到一个没有计划支撑的配置」。
func assertStartupRejected(t *testing.T, a *App, cfg *bootstrapv1.BootstrapConfig, segment string, closes *int) {
	t.Helper()
	before := proto.Clone(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err := a.Run(ctx)
	if err == nil {
		t.Fatal("want startup to fail when a later layer rewrites the segment the chain read")
	}
	if !strings.Contains(err.Error(), "BALD-E207") {
		t.Fatalf("失败没有挂上可引用的码（BALD-E207）：%v", err)
	}
	if !strings.Contains(err.Error(), segment) {
		t.Fatalf("报错必须点名是哪一段被改写（want %q），got：%v", segment, err)
	}
	// 钩子建的是真实资源（限流器桶）：启动失败路径必须恰好释放一次。
	if *closes != 1 {
		t.Fatalf("被拒绝的启动里钩子资源释放次数 = %d, want 1（泄漏）：%v", *closes, err)
	}
	// 拒绝的那一轮不改活契约：候选合并只能落在私有副本上。
	if !proto.Equal(cfg, before) {
		t.Fatalf("启动被拒绝后活契约被改写了（拿不到计划支撑的候选值）：\nbefore=%v\nafter =%v", before, cfg)
	}
}

// TestRun_LaterLayerOtherValueStillStarts：范围收窄的正面判据——后加载层改的是
// 别的段（server.grpc.addr），链没读过它，启动照常，覆盖照样生效。
//
// 没有这一条，前一条很容易被「顺手扩成所有段」：那会把合法的远程值覆盖全变成
// 启动失败。
func TestRun_LaterLayerOtherValueStillStarts(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)

	closes := 0
	rec := &buildRecorder{}
	a, err := assemble(newDecl(
		grpcFaceProbe(rec),
		api.WithGRPC(func(*grpc.Server) {}),
		api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
			return nil, func() error { closes++; return nil }, nil
		}),
		remoteLayer(t, "server:\n  grpc:\n    addr: \"127.0.0.1:0\"\n"),
	), cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	runThenStop(t, a, nil)

	if _, addr := rec.snapshot(); addr != "127.0.0.1:0" {
		t.Fatalf("Build 读到的 server.grpc.addr = %q, want 合并后的 127.0.0.1:0（值覆盖被误杀）", addr)
	}
	if closes != 1 {
		t.Fatalf("正常停机后钩子资源释放次数 = %d, want 1", closes)
	}
}

// TestRun_LaterLayerOtherFaceMiddlewareStillStarts：范围按「哪一面真的有钩子」收窄。
//
// 只注册一面的钩子时，另一面的 middleware 段没有静态链：它由面自己的迟后构造读终值，
// 后加载层改它照常生效。按「有没有任意钩子」取两面快照的实现，在这两个方向都以
// 「另一条链已定型」拒绝启动——而那条链根本没被钩子造过，钩子也确实没收到那段配置。
//
// 两个方向各成一条子用例：只测一面会放过「选择逻辑写死成某一边」的实现。
func TestRun_LaterLayerOtherFaceMiddlewareStillStarts(t *testing.T) {
	t.Run("http hook, grpc segment", func(t *testing.T) {
		restoreLogger(t)
		cfg := bconf.NewBootstrap()
		dynamicAddr(cfg)
		cfg.Server.Grpc.Middleware = grpcMW(10) // 预装载值

		closes := 0
		a, err := assemble(newDecl(
			stdFaces(),
			api.WithHTTPContract(httpHookCounting(&closes)),
			remoteLayer(t, "server:\n  grpc:\n    middleware:\n      timeout:\n        default_timeout_ms: 40\n"),
		), cfg, nil)
		if err != nil {
			t.Fatalf("assemble: %v", err)
		}
		// 前提：快照只含真有钩子的那一面。
		if a.consumedContractSegments == nil ||
			!a.consumedContractSegments.httpConsumed || a.consumedContractSegments.grpcConsumed {
			t.Fatalf("快照该只含 HTTP 面，实得 %+v", a.consumedContractSegments)
		}

		runThenStop(t, a, nil)
		// 覆盖仍然生效：gRPC 面读的是合并后的终值。
		if ms := cfg.GetServer().GetGrpc().GetMiddleware().GetTimeout().GetDefaultTimeoutMs(); ms != 40 {
			t.Fatalf("server.grpc.middleware 的远程覆盖 = %d, want 40（另一面的覆盖被误杀）", ms)
		}
		if closes != 1 {
			t.Fatalf("正常停机后钩子资源释放次数 = %d, want 1", closes)
		}
	})

	t.Run("grpc hook, http segment", func(t *testing.T) {
		restoreLogger(t)
		cfg := bconf.NewBootstrap()
		dynamicAddr(cfg)
		cfg.Server.Http.Middleware = httpMW(1, 1)

		closes := 0
		rec := &buildRecorder{}
		a, err := assemble(newDecl(
			api.Providers(stubStandardHTTPProvider(), grpcFaceProbe(rec)),
			api.WithHTTP(http.NotFoundHandler()),
			api.WithGRPCOptionsContract(func(*bootstrapv1.Server_Grpc_Middleware) ([]grpc.ServerOption, func() error, error) {
				return nil, func() error { closes++; return nil }, nil
			}),
			remoteLayer(t, "server:\n  http:\n    middleware:\n      rate_limit:\n        rate: 99\n        burst: 9\n"),
		), cfg, nil)
		if err != nil {
			t.Fatalf("assemble: %v", err)
		}
		if a.consumedContractSegments == nil ||
			a.consumedContractSegments.httpConsumed || !a.consumedContractSegments.grpcConsumed {
			t.Fatalf("快照该只含 gRPC 面，实得 %+v", a.consumedContractSegments)
		}

		runThenStop(t, a, nil)
		if mw := cfg.GetServer().GetHttp().GetMiddleware().GetRateLimit(); mw.GetRate() != 99 || mw.GetBurst() != 9 {
			t.Fatalf("server.http.middleware 的远程覆盖 = %v, want 99/9（另一面的覆盖被误杀）", mw)
		}
		if closes != 1 {
			t.Fatalf("正常停机后钩子资源释放次数 = %d, want 1", closes)
		}
	})
}

// TestRun_LaterLayerMiddlewareWithoutHookStarts：没有契约钩子就没有静态链，同一份
// 改写不该拦——此时 middleware 段由面自己的构造路径消费（迟到也无妨）。
func TestRun_LaterLayerMiddlewareWithoutHookStarts(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Server.Http.Middleware = httpMW(1, 1)

	a, err := assemble(newDecl(
		stdFaces(),
		api.WithHTTP(http.NotFoundHandler()),
		remoteLayer(t, "server:\n  http:\n    middleware:\n      rate_limit:\n        rate: 99\n        burst: 9\n"),
	), cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if a.consumedContractSegments != nil {
		t.Fatal("没声明契约钩子却记了「链所依据的段」——本检查会误伤所有远程 middleware 覆盖")
	}
	runThenStop(t, a, nil)
}

// TestHotReload_ContractSegmentsFrozen：运行期改钩子读过的那一段同样不能静默。
//
// 冷启动能终止进程，热更不能——按既有语义拒绝这一次候选配置（E206 进 Drift），
// 旧契约与旧链继续自洽。
func TestHotReload_ContractSegmentsFrozen(t *testing.T) {
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })

	app := NewHarness()
	app.installPlan(&api.Plan{})
	cfg := bconf.NewBootstrap()
	cfg.Server.Http.Middleware = httpMW(1, 1)
	// 快照按面取：这里只声明了 HTTP 钩子，故只记 HTTP 面（gRPC 面没有钩子）。
	httpCloses := 0
	app.consumedContractSegments = snapshotContractSegments(cfg,
		newDecl(api.WithHTTPContract(httpHookCounting(&httpCloses))))

	cf := &countingLogSrc{}
	var slot loggerSlot
	lg, cleanup, err := cf.bootstrapLogger(context.Background())
	if err != nil {
		t.Fatalf("phase A: %v", err)
	}
	slot.install(lg, cleanup)

	hotReload(app, cfg, &api.Decl{}, cf, &slot, map[string]any{
		"server": map[string]any{
			"http": map[string]any{
				"middleware": map[string]any{
					"rate_limit": map[string]any{"rate": 99, "burst": 9},
				},
			},
		},
	})

	// 旧契约仍生效：链按 rate=1/burst=1 造过，契约不能显示成 99/9。
	if got := cfg.GetServer().GetHttp().GetMiddleware().GetRateLimit(); got.GetRate() != 1 || got.GetBurst() != 1 {
		t.Fatalf("热更被拒后契约 middleware = %v, want 原值 1/1（半生效）", got)
	}
	drifts, derr := app.Drift(context.Background())
	if derr != nil {
		t.Fatalf("Drift: %v", derr)
	}
	var found *Drift
	for i := range drifts {
		if drifts[i].Kind == DriftReloadRejected {
			found = &drifts[i]
			break
		}
	}
	if found == nil {
		t.Fatalf("被拒绝的热更必须在 Drift 里显形（Kind=%s），got %+v", DriftReloadRejected, drifts)
	}
	if !strings.Contains(found.Message, "BALD-E206") || !strings.Contains(found.Message, "server.http.middleware") {
		t.Errorf("拒绝原因必须带码与段名，got %q", found.Message)
	}
}
