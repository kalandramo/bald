package contract

// contract_test.go —— asynq 契约装配的字段映射与三态语义。
//
// 锁定的不变量：
//  1. 段缺失 → (nil, nil, nil)，引擎跳过；
//  2. optional bool 为 nil 时不覆盖实现默认（反向陷阱防护）；
//  3. 显式 true/false 正确覆盖；
//  4. queues 有序列表 → 递减权重（保优先级，不退化为轮询）；
//  5. handler 回调在 server 构造后被调用（时序：早于 Start）。
//
// 用真实 asynq.Server（不 mock）——构造不联网，可安全实例化。

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"

	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/encoding/json"
	"github.com/kalandramo/bald/transport/asynq"
)

func boolPtr(b bool) *bool { return &b }

// TestProvider_SectionMissingSkips 段缺失 → nil server（跳过语义）。
func TestProvider_SectionMissingSkips(t *testing.T) {
	p := Provider()
	srv, cleanup, err := p(context.Background(), &bootstrapv1.Server{})
	if err != nil {
		t.Fatalf("Provider() error = %v, want nil", err)
	}
	if srv != nil {
		t.Fatalf("srv = %v, want nil (asynq section absent)", srv)
	}
	if cleanup != nil {
		t.Fatal("cleanup != nil on skip, want nil")
	}
}

func TestProvider_ValidationIsScopedToAsynqSection(t *testing.T) {
	factory := Provider()
	server, cleanup, err := factory(context.Background(), &bootstrapv1.Server{
		Http: &bootstrapv1.Server_Http{Addr: "invalid"},
	})
	if err != nil {
		t.Fatalf("Provider with missing Asynq section and invalid HTTP sibling returned error: %v", err)
	}
	if server != nil || cleanup != nil {
		t.Fatalf("Provider returned products without Asynq section: server=%T cleanup nil=%t", server, cleanup == nil)
	}

	server, _, err = factory(context.Background(), &bootstrapv1.Server{
		Http:  &bootstrapv1.Server_Http{Addr: "invalid"},
		Asynq: &bootstrapv1.Server_Asynq{},
	})
	if err != nil {
		t.Fatalf("Provider validated unrelated HTTP sibling: %v", err)
	}
	if server == nil {
		t.Fatal("Provider returned nil server for present Asynq section")
	}
}

// TestProvider_SectionPresentConstructs 段存在 → 构造出 *asynq.Server。
func TestProvider_SectionPresentConstructs(t *testing.T) {
	p := Provider()
	cfg := &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"},
	}
	srv, _, err := p(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Provider() error = %v, want nil", err)
	}
	if srv == nil {
		t.Fatal("srv = nil, want *asynq.Server")
	}
	if _, ok := firstServerAny(srv).(*asynq.Server); !ok {
		t.Fatalf("srv type = %T, want *asynq.Server", srv)
	}
}

func TestProvider_InvalidQueueDeclarationsFailBeforeConstruction(t *testing.T) {
	tests := []struct {
		name   string
		queues []string
		want   string
	}{
		{
			name:   "blank queue name",
			queues: []string{"critical", " \t"},
			want:   "server.asynq.queues[1]",
		},
		{
			name:   "duplicate queue name",
			queues: []string{"critical", "low", "critical"},
			want:   "duplicates server.asynq.queues[0]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			factory := Provider()
			server, cleanup, err := factory(context.Background(), &bootstrapv1.Server{
				Asynq: &bootstrapv1.Server_Asynq{Queues: tt.queues},
			})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Provider error = %v, want error containing %q", err, tt.want)
			}
			if server != nil || cleanup != nil {
				t.Fatalf("Provider returned products on invalid queue declaration: server=%T cleanup nil=%t", server, cleanup == nil)
			}
		})
	}
}

func TestProvider_InvalidNumericConfigFailsBeforeConstruction(t *testing.T) {
	const maxDurationMillis = int64((1<<63 - 1) / int64(time.Millisecond))
	tests := []struct {
		name string
		sec  *bootstrapv1.Server_Asynq
		want string
	}{
		{name: "negative redis db", sec: &bootstrapv1.Server_Asynq{RedisDb: -1}, want: "server.asynq.redis_db"},
		{name: "negative concurrency", sec: &bootstrapv1.Server_Asynq{Concurrency: -1}, want: "server.asynq.concurrency"},
		{name: "negative shutdown timeout", sec: &bootstrapv1.Server_Asynq{ShutdownTimeoutMs: -1}, want: "server.asynq.shutdown_timeout_ms"},
		{name: "overflowing shutdown timeout", sec: &bootstrapv1.Server_Asynq{ShutdownTimeoutMs: maxDurationMillis + 1}, want: "exceeds maximum"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			factory := Provider(WithCodecRegistration(func() { t.Fatal("codec registration ran for invalid config") }))
			server, cleanup, err := factory(context.Background(), &bootstrapv1.Server{Asynq: tt.sec})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Provider error = %v, want error containing %q", err, tt.want)
			}
			if server != nil || cleanup != nil {
				t.Fatalf("Provider returned products on invalid config: server=%T cleanup nil=%t", server, cleanup == nil)
			}
		})
	}
}

func TestProvider_MaximumShutdownTimeoutIsRepresentable(t *testing.T) {
	const maxDurationMillis = int64((1<<63 - 1) / int64(time.Millisecond))
	server, _, err := Provider()(context.Background(), &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{ShutdownTimeoutMs: maxDurationMillis},
	})
	if err != nil {
		t.Fatalf("Provider(max timeout) error = %v", err)
	}
	if server == nil {
		t.Fatal("Provider returned nil server with maximum representable shutdown timeout")
	}
}

// TestQueueWeights_DescendingByOrder 有序队列列表 → 递减权重（首项最高）。
func TestQueueWeights_DescendingByOrder(t *testing.T) {
	w := queueWeights([]string{"critical", "default", "low"})
	if w["critical"] != 3 || w["default"] != 2 || w["low"] != 1 {
		t.Fatalf("queueWeights = %v, want critical:3 default:2 low:1 (descending by contract order)", w)
	}
}

// TestBuildOpts_NilBoolsNotApplied 三态：optional bool 为 nil 时**不**产生 Option。
//
// 这是反向陷阱的直接防护：asynq 的调度器等开关实现默认启用，若 provider 恒传
// false 会关掉它们。buildOpts 对 nil 字段不追加 Option——体现为切片长度。
//
// 这里判的是「nil 时**不追加** Option」这个装配动作本身，长度就是它的直接观测——
// 追加了但传错值由 mapping_runtime_test.go 的运行期闸门负责（§7.19）。
//
// 本文件此前写的理由是「开关字段未导出且无 getter ⇒ 运行时不可观测」，该说法已被
// 实测推翻：asynq 消费者心跳会把 concurrency / queues 权重 / strict_priority 写进
// redis，`Inspector.Servers()` 能原样读回；scheduler_enabled 也经 `NewPeriodicTask`
// 的成功/明确错误显形。留着长度判据是因为它测的是另一件事（不追加 vs 追加），
// 不是因为运行期判不动。
func TestBuildOpts_NilBoolsNotApplied(t *testing.T) {
	// 仅 RedisAddress → 恰好 1 个 Option（nil 的 optional bool 均不追加）。
	sec := &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"}
	if n := len(buildOpts(sec)); n != 1 {
		t.Fatalf("len(buildOpts) = %d, want 1 (only redis_address; nil optionals must not append)", n)
	}
	// 构造本身必须成功（nil 三态不得导致 panic 或错误 Option）。
	if srv := asynq.NewServer(buildOpts(sec)...); srv == nil {
		t.Fatal("NewServer returned nil with nil optional bools")
	}
}

// TestBuildOpts_ExplicitFalseAppends 三态：显式 false 追加对应 Option
// （长度比 nil 时多 1），证明 nil 与 false 被区分。
func TestBuildOpts_ExplicitFalseAppends(t *testing.T) {
	nilCase := len(buildOpts(&bootstrapv1.Server_Asynq{RedisAddress: "x"}))

	sec := &bootstrapv1.Server_Asynq{
		RedisAddress:     "x",
		SchedulerEnabled: boolPtr(false),
	}
	if n := len(buildOpts(sec)); n != nilCase+1 {
		t.Fatalf("len(buildOpts) = %d, want %d (explicit false must append one Option)", n, nilCase+1)
	}
}

// TestWithHandlers_CalledAfterConstruct handler 回调在构造后被调用。
func TestWithHandlers_CalledAfterConstruct(t *testing.T) {
	called := false
	p := Provider(WithHandlers(func(_ context.Context, s *asynq.Server) error {
		called = true
		if s == nil {
			t.Fatal("handler got nil server")
		}
		return nil
	}))
	cfg := &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"},
	}
	if _, _, err := p(context.Background(), cfg); err != nil {
		t.Fatalf("Provider() error = %v", err)
	}
	if !called {
		t.Fatal("handler callback was not invoked")
	}
}

// TestProvider_HandlerErrorShortCircuits handler 返回 error → 装配失败。
func TestProvider_HandlerErrorShortCircuits(t *testing.T) {
	p := Provider(WithHandlers(func(context.Context, *asynq.Server) error {
		return context.DeadlineExceeded
	}))
	cfg := &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"},
	}
	if _, _, err := p(context.Background(), cfg); err == nil {
		t.Fatal("Provider() = nil error, want handler error propagated")
	}
}

// TestProvider_AddressResolverFallback 段 redis_address 为空 → 用解析器回退地址
// （保持既有部署兼容：配了 cache.redis 即启用 asynq）。
func TestProvider_AddressResolverFallback(t *testing.T) {
	called := false
	p := Provider(WithAddressResolver(func() string {
		called = true
		return "127.0.0.1:6379"
	}))
	cfg := &bootstrapv1.Server{Asynq: &bootstrapv1.Server_Asynq{}} // 地址空
	srv, _, err := p(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Provider() error = %v", err)
	}
	if srv == nil {
		t.Fatal("srv = nil, want constructed server via resolver fallback")
	}
	if !called {
		t.Fatal("address resolver was not invoked when section address is empty")
	}
}

// TestProvider_AddressResolverNotCalledWhenSectionSet 段显式配地址 → 不调解析器
// （显式配置优先于回退）。
func TestProvider_AddressResolverNotCalledWhenSectionSet(t *testing.T) {
	called := false
	p := Provider(WithAddressResolver(func() string {
		called = true
		return "should-not-be-used:6379"
	}))
	cfg := &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"},
	}
	if _, _, err := p(context.Background(), cfg); err != nil {
		t.Fatalf("Provider() error = %v", err)
	}
	if called {
		t.Fatal("address resolver was invoked despite explicit section address (explicit must win)")
	}
}

// TestProvider_CodecResolverFallback 段 codec 为空 → 用解析器回退（保 env 兼容）。
func TestProvider_CodecResolverFallback(t *testing.T) {
	called := false
	// 先注册 codec，避免 WithCodec 静默设 nil。
	registerTestCodec()
	p := Provider(
		WithCodecRegistration(registerTestCodec),
		WithCodecResolver(func() string {
			called = true
			return "json"
		}),
	)
	cfg := &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"}, // codec 空
	}
	if _, _, err := p(context.Background(), cfg); err != nil {
		t.Fatalf("Provider() error = %v", err)
	}
	if !called {
		t.Fatal("codec resolver was not invoked when section codec is empty")
	}
}

// TestProvider_CodecResolverNotCalledWhenSectionSet 段显式配 codec → 不调解析器。
func TestProvider_CodecResolverNotCalledWhenSectionSet(t *testing.T) {
	called := false
	p := Provider(
		WithCodecRegistration(registerTestCodec),
		WithCodecResolver(func() string {
			called = true
			return "should-not-be-used"
		}),
	)
	cfg := &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379", Codec: "json"},
	}
	if _, _, err := p(context.Background(), cfg); err != nil {
		t.Fatalf("Provider() error = %v", err)
	}
	if called {
		t.Fatal("codec resolver was invoked despite explicit section codec (explicit must win)")
	}
}

// TestProvider_CodecRegistrationPopulatesScopedRegistry ensures the initializer
// fills the same registry that name resolution reads. Package-global registration
// would be invisible while a scoped registry is configured.
func TestProvider_CodecRegistrationPopulatesScopedRegistry(t *testing.T) {
	registry := encoding.NewRegistry()
	p := Provider(
		WithCodecs(registry),
		WithCodecRegistration(func() { registry.MustRegister(json.New()) }),
	)

	srv, _, err := p(context.Background(), &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379", Codec: "json"},
	})
	if err != nil {
		t.Fatalf("Provider() error = %v, want scoped codec registration to resolve", err)
	}
	if srv == nil {
		t.Fatal("Provider() server = nil, want constructed server")
	}
}

// TestProvider_UnregisteredCodecFailsDuringBuild protects the declared codec
// contract: a missing name must fail before the server can reach its first task.
func TestProvider_UnregisteredCodecFailsDuringBuild(t *testing.T) {
	registry := encoding.NewRegistry()
	p := Provider(WithCodecs(registry))
	cfg := &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{
			RedisAddress: "127.0.0.1:6379",
			Codec:        "missing-codec",
		},
	}

	srv, cleanup, err := p(context.Background(), cfg)
	if err == nil {
		t.Fatal("Provider() error = nil, want unregistered codec error")
	}
	if srv != nil {
		t.Fatalf("Provider() server = %T, want nil on codec resolution failure", srv)
	}
	if cleanup != nil {
		t.Fatal("Provider() returned cleanup on codec resolution failure, want nil")
	}
	if got, want := err.Error(), `asynq: server.asynq.codec "missing-codec" is not registered`; got != want {
		t.Fatalf("Provider() error = %q, want %q", got, want)
	}
}

// TestProvider_ImplicitCodecDoesNotRejectEmptyScopedRegistry preserves the
// implicit codec path; callers may use raw bytes or override it with a server option.
func TestProvider_ImplicitCodecDoesNotRejectEmptyScopedRegistry(t *testing.T) {
	p := Provider(WithCodecs(encoding.NewRegistry()))
	srv, cleanup, err := p(context.Background(), &bootstrapv1.Server{
		Asynq: &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"},
	})
	if err != nil {
		t.Fatalf("Provider() error = %v, want implicit codec path to remain valid", err)
	}
	if srv == nil {
		t.Fatal("Provider() server = nil, want constructed server")
	}
	if cleanup != nil {
		t.Fatal("Provider() cleanup != nil, want nil")
	}
}

var testCodecOnce sync.Once

// registerTestCodec 注册 json codec（幂等），供本文件需 WithCodec 的用例。
func registerTestCodec() {
	testCodecOnce.Do(func() { encoding.MustRegister(json.New()) })
}
