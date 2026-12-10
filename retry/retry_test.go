package retry

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// ExponentialBackoff
// ---------------------------------------------------------------------------

func TestExponentialBackoff_Delay(t *testing.T) {
	b := ExponentialBackoff{Initial: 100 * time.Millisecond, Factor: 2, Max: 10 * time.Second}

	tests := []struct {
		attempt int
		want    time.Duration
	}{
		{0, 100 * time.Millisecond},
		{1, 200 * time.Millisecond},
		{2, 400 * time.Millisecond},
		{3, 800 * time.Millisecond},
		{4, 1600 * time.Millisecond},
	}
	for _, tt := range tests {
		got := b.Delay(tt.attempt)
		if got != tt.want {
			t.Errorf("Delay(%d) = %v, want %v", tt.attempt, got, tt.want)
		}
	}
}

func TestExponentialBackoff_MaxCap(t *testing.T) {
	b := ExponentialBackoff{Initial: 1 * time.Second, Factor: 2, Max: 3 * time.Second}
	// attempt=2 → 1*2^2 = 4s → capped to 3s
	if got := b.Delay(2); got != 3*time.Second {
		t.Errorf("Delay(2) = %v, want 3s (capped)", got)
	}
}

// Zero-value Factor must not collapse the curve to zero (regression: the
// design doc and package-comment examples used to omit Factor, which made
// every delay after the first 0).
func TestExponentialBackoff_ZeroFactorDefaults(t *testing.T) {
	b := ExponentialBackoff{Initial: 100 * time.Millisecond, Max: 5 * time.Second}
	if got := b.Delay(0); got != 100*time.Millisecond {
		t.Errorf("Delay(0) = %v, want 100ms", got)
	}
	if got := b.Delay(1); got != 200*time.Millisecond {
		t.Errorf("Delay(1) = %v, want 200ms (Factor<=0 normalised to 2)", got)
	}
	if got := b.Delay(3); got != 800*time.Millisecond {
		t.Errorf("Delay(3) = %v, want 800ms", got)
	}
}

func TestFixedBackoff(t *testing.T) {
	b := FixedBackoff(500 * time.Millisecond)
	for i := 0; i < 5; i++ {
		if got := b.Delay(i); got != 500*time.Millisecond {
			t.Errorf("FixedBackoff.Delay(%d) = %v, want 500ms", i, got)
		}
	}
}

func TestLinearBackoff(t *testing.T) {
	b := LinearBackoff{Initial: 100 * time.Millisecond, Step: 100 * time.Millisecond, Max: 1 * time.Second}
	// attempt=0 → 100ms, attempt=1 → 200ms, attempt=2 → 300ms
	if got := b.Delay(0); got != 100*time.Millisecond {
		t.Errorf("Linear.Delay(0) = %v, want 100ms", got)
	}
	if got := b.Delay(2); got != 300*time.Millisecond {
		t.Errorf("Linear.Delay(2) = %v, want 300ms", got)
	}
	// attempt=9 → 100+100*9 = 1000ms → at max
	if got := b.Delay(9); got != 1*time.Second {
		t.Errorf("Linear.Delay(9) = %v, want 1s", got)
	}
	// attempt=10 → would be 1100ms → capped to 1s
	if got := b.Delay(10); got != 1*time.Second {
		t.Errorf("Linear.Delay(10) = %v, want 1s (capped)", got)
	}
}

// ---------------------------------------------------------------------------
// Jitter
// ---------------------------------------------------------------------------

func TestNoJitter(t *testing.T) {
	d := 200 * time.Millisecond
	rng := func() float64 { return 0.5 }
	if got := NoJitter(d, rng); got != d {
		t.Errorf("NoJitter = %v, want %v", got, d)
	}
}

// 默认抖动必须是 FullJitter：OCC/限流等惊群场景下 NoJitter 是 AWS 论文里的
// "clear loser"（work 更多、耗时更长），EqualJitter 在带抖动的方案里也略逊。
// 用 rng=0/0.5/1 三点把三种策略区分开——只断言非 nil 抓不到「默认值漂回
// NoJitter/EqualJitter」。nil 策略忽略的回归另见 TestNew_NilStrategiesIgnored。
func TestNew_DefaultJitterIsFullJitter(t *testing.T) {
	d := 200 * time.Millisecond
	r := New()
	for _, tt := range []struct {
		rng  float64
		want time.Duration
	}{
		{0, 0},
		{0.5, 100 * time.Millisecond},
		{0.999, 199800 * time.Microsecond},
	} {
		if got := r.jitter(d, func() float64 { return tt.rng }); got != tt.want {
			t.Errorf("default jitter(rng=%v) = %v, want %v (FullJitter)", tt.rng, got, tt.want)
		}
	}
}

func TestFullJitter(t *testing.T) {
	d := 200 * time.Millisecond
	// rng = 0 → 0ms
	if got := FullJitter(d, func() float64 { return 0 }); got != 0 {
		t.Errorf("FullJitter(rng=0) = %v, want 0", got)
	}
	// rng = 1 → 200ms (but rng is [0,1), so 0.999... ≈ 200ms; test with 0.5)
	if got := FullJitter(d, func() float64 { return 0.5 }); got != 100*time.Millisecond {
		t.Errorf("FullJitter(rng=0.5) = %v, want 100ms", got)
	}
}

func TestEqualJitter(t *testing.T) {
	d := 200 * time.Millisecond
	// half = 100ms; rng=0 → 100ms, rng=0.5 → 150ms, rng=1 (exclusive) → ~200ms
	if got := EqualJitter(d, func() float64 { return 0 }); got != 100*time.Millisecond {
		t.Errorf("EqualJitter(rng=0) = %v, want 100ms", got)
	}
	if got := EqualJitter(d, func() float64 { return 0.5 }); got != 150*time.Millisecond {
		t.Errorf("EqualJitter(rng=0.5) = %v, want 150ms", got)
	}
}

// ---------------------------------------------------------------------------
// Classifiers
// ---------------------------------------------------------------------------

func TestRetryAny(t *testing.T) {
	if !RetryAny(errors.New("x")) {
		t.Error("RetryAny should return true for any error")
	}
}

func TestRetryNever(t *testing.T) {
	if RetryNever(errors.New("x")) {
		t.Error("RetryNever should return false")
	}
}

func TestRetryIf(t *testing.T) {
	sentinel := errors.New("retryable")
	pred := RetryIf(func(err error) bool {
		return errors.Is(err, sentinel)
	})
	if !pred(sentinel) {
		t.Error("RetryIf should return true for sentinel")
	}
	if pred(errors.New("other")) {
		t.Error("RetryIf should return false for non-sentinel")
	}
}

// ---------------------------------------------------------------------------
// Retrier.Do
// ---------------------------------------------------------------------------

func TestDo_SuccessOnFirstAttempt(t *testing.T) {
	r := New(WithMaxAttempts(3))
	calls := 0
	err := r.Do(context.Background(), func(_ context.Context) error {
		calls++
		return nil
	})
	if err != nil {
		t.Fatalf("Do error = %v", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1", calls)
	}
}

func TestDo_SuccessAfterRetries(t *testing.T) {
	r := New(
		WithMaxAttempts(4),
		WithBackoff(FixedBackoff(1*time.Millisecond)),
	)
	calls := 0
	err := r.Do(context.Background(), func(_ context.Context) error {
		calls++
		if calls < 3 {
			return errors.New("transient")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Do error = %v", err)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}

func TestDo_MaxAttemptsExceeded(t *testing.T) {
	r := New(
		WithMaxAttempts(3),
		WithBackoff(FixedBackoff(1*time.Millisecond)),
	)
	calls := 0
	err := r.Do(context.Background(), func(_ context.Context) error {
		calls++
		return errors.New("always fails")
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrMaxAttempts) {
		t.Errorf("err = %v, want ErrMaxAttempts", err)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}

func TestDo_ClassifierStopsImmediately(t *testing.T) {
	sentinel := errors.New("non-retryable")
	r := New(
		WithMaxAttempts(5),
		WithBackoff(FixedBackoff(1*time.Millisecond)),
		WithClassifier(RetryIf(func(err error) bool {
			return !errors.Is(err, sentinel)
		})),
	)
	calls := 0
	err := r.Do(context.Background(), func(_ context.Context) error {
		calls++
		return sentinel
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("err = %v, want sentinel", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1 (should stop immediately)", calls)
	}
}

func TestDo_ContextCanceled(t *testing.T) {
	r := New(
		WithMaxAttempts(10),
		WithBackoff(FixedBackoff(100*time.Millisecond)),
		// 这条测的是取消语义，不是抖动；显式钉住不抖动，避免默认 FullJitter
		// 把 100ms 退避随机成任意值而让「10ms 后必然还在等」的前提失效。
		WithJitter(NoJitter),
	)
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0

	// Cancel after the first call
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err := r.Do(ctx, func(_ context.Context) error {
		calls++
		return errors.New("fail")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	// Should be cancelled before all 10 attempts
	if calls >= 10 {
		t.Errorf("calls = %d, expected fewer than 10 (cancelled)", calls)
	}
}

func TestDo_MaxTotalWait(t *testing.T) {
	r := New(
		WithMaxAttempts(100),
		WithBackoff(FixedBackoff(50*time.Millisecond)),
		WithMaxTotalWait(100*time.Millisecond),
		// 预算边界依赖精确的 50ms 退避；默认 FullJitter 会随机缩短等待，
		// 让「两次重试就撞预算」的假设不再确定。
		WithJitter(NoJitter),
	)
	start := time.Now()
	err := r.Do(context.Background(), func(_ context.Context) error {
		return errors.New("always fails")
	})
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("err = %v, want ErrTimeout", err)
	}
	// Should have stopped well before 100 attempts * 50ms = 5s
	if elapsed > 500*time.Millisecond {
		t.Errorf("elapsed = %v, expected < 500ms", elapsed)
	}
}

func TestDo_NilFunction(t *testing.T) {
	r := New(WithMaxAttempts(2))
	// fn that returns nil immediately
	err := r.Do(context.Background(), func(_ context.Context) error {
		return nil
	})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWithMaxAttempts_LessThanOne(t *testing.T) {
	// 下界是构造期编程错误：静默保留默认会把「不重试」变成「重试三次」。
	for _, n := range []int{0, -1} {
		func() {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatalf("WithMaxAttempts(%d) 应 panic", n)
				}
				msg, _ := r.(string)
				for _, want := range []string{"must be >= 1", "pass 1 for no retry"} {
					if !strings.Contains(msg, want) {
						t.Fatalf("panic 文案缺 %q: %v", want, msg)
					}
				}
			}()
			New(WithMaxAttempts(n))
		}()
	}
	// 合法值不受影响。
	if r := New(WithMaxAttempts(1)); r.maxAttempts != 1 {
		t.Errorf("maxAttempts = %d, want 1", r.maxAttempts)
	}
}

// ---------------------------------------------------------------------------
// Retrier with Jitter integration
// ---------------------------------------------------------------------------

func TestDo_WithJitter(t *testing.T) {
	r := New(
		WithMaxAttempts(3),
		WithBackoff(ExponentialBackoff{Initial: 10 * time.Millisecond, Factor: 2, Max: 1 * time.Second}),
		WithJitter(FullJitter),
		WithRNG(rand.New(rand.NewSource(42))), // deterministic
	)
	calls := 0
	err := r.Do(context.Background(), func(_ context.Context) error {
		calls++
		if calls < 3 {
			return errors.New("retry")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Do error = %v", err)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}

// ---------------------------------------------------------------------------
// WithRNG option
// ---------------------------------------------------------------------------

func TestWithRNG(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	r := New(WithRNG(rng))
	if r.rng == nil {
		t.Error("WithRNG should set r.rng")
	}
	// Should produce deterministic values
	v1 := r.random()
	r2 := New(WithRNG(rand.New(rand.NewSource(42))))
	v2 := r2.random()
	if v1 != v2 {
		t.Errorf("deterministic RNG mismatch: %v vs %v", v1, v2)
	}
}

// ---------------------------------------------------------------------------
// Example end-to-end
// ---------------------------------------------------------------------------

func TestExample_RetryWithBackoff(t *testing.T) {
	var attempts int
	r := New(
		WithMaxAttempts(5),
		WithBackoff(ExponentialBackoff{
			Initial: 1 * time.Millisecond,
			Factor:  2,
			Max:     10 * time.Millisecond,
		}),
		WithJitter(EqualJitter),
		WithRNG(rand.New(rand.NewSource(1))),
	)

	op := func(_ context.Context) error {
		attempts++
		if attempts < 4 {
			return fmt.Errorf("attempt %d failed", attempts)
		}
		return nil
	}

	if err := r.Do(context.Background(), op); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if attempts != 4 {
		t.Errorf("attempts = %d, want 4", attempts)
	}
}

// ---------------------------------------------------------------------------
// Nil strategies are ignored (regression: they used to panic inside Do)
// ---------------------------------------------------------------------------

func TestNew_NilStrategiesIgnored(t *testing.T) {
	r := New(WithBackoff(nil), WithJitter(nil), WithClassifier(nil), WithClock(nil))
	if r.backoff == nil || r.jitter == nil || r.classifier == nil || r.timer == nil {
		t.Fatalf("nil strategies must keep the defaults: backoff=%v jitter=%v classifier=%v clock=%v",
			r.backoff != nil, r.jitter != nil, r.classifier != nil, r.timer != nil)
	}

	// Do must not panic with the defaults in place.
	calls := 0
	r = New(
		WithMaxAttempts(2),
		WithBackoff(nil),
		WithJitter(nil),
		WithClassifier(nil),
		WithBackoff(FixedBackoff(time.Millisecond)), // override default to keep the test fast
	)
	err := r.Do(context.Background(), func(_ context.Context) error {
		calls++
		return errors.New("always fails")
	})
	if !errors.Is(err, ErrMaxAttempts) {
		t.Errorf("err = %v, want ErrMaxAttempts", err)
	}
	if calls != 2 {
		t.Errorf("calls = %d, want 2", calls)
	}
}

// ---------------------------------------------------------------------------
// Concurrency: an injected RNG must be shareable across goroutines
// ---------------------------------------------------------------------------

func TestDo_ConcurrentWithRNG(t *testing.T) {
	// *rand.Rand is not safe for concurrent use on its own; Retrier serialises
	// access to it. Run with -race to guard this.
	r := New(
		WithMaxAttempts(3),
		WithBackoff(FixedBackoff(time.Millisecond)),
		WithJitter(FullJitter),
		WithRNG(rand.New(rand.NewSource(42))),
	)

	const goroutines = 16
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			err := r.Do(context.Background(), func(_ context.Context) error {
				return errors.New("transient")
			})
			if !errors.Is(err, ErrMaxAttempts) {
				t.Errorf("err = %v, want ErrMaxAttempts", err)
			}
		}()
	}
	wg.Wait()
}

// ---------------------------------------------------------------------------
// WithClock: the total-wait budget can be tripped deterministically
// ---------------------------------------------------------------------------

func TestWithClock_DeterministicTimeout(t *testing.T) {
	var calls int
	now := time.Unix(0, 0)
	r := New(
		WithMaxAttempts(100),
		// Long enough that any real sleep would be obvious.
		WithBackoff(FixedBackoff(30*time.Second)),
		// 预算由假时钟推进触发，与退避长度无关；显式 NoJitter 让这条断言
		// 不受默认抖动策略变动的影响。
		WithJitter(NoJitter),
		WithMaxTotalWait(100*time.Millisecond),
		// Every read jumps 1s ahead, so the budget is already blown when the
		// first backoff is computed.
		WithClock(func() time.Time {
			now = now.Add(time.Second)
			return now
		}),
	)

	start := time.Now()
	err := r.Do(context.Background(), func(_ context.Context) error {
		calls++
		return errors.New("always fails")
	})
	elapsed := time.Since(start)

	if !errors.Is(err, ErrTimeout) {
		t.Errorf("err = %v, want ErrTimeout", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1 (budget trips before the 2nd attempt)", calls)
	}
	// The 30s backoff must never actually be slept.
	if elapsed > time.Second {
		t.Errorf("elapsed = %v, want no real waiting", elapsed)
	}
}

// ExponentialBackoff 的零值安全：省略 Initial（零值）不得塌缩成全零间隔热重试。
// 与 Factor 的归一化对称——「零基数的指数曲线」在数学上恒为 0，不是有效策略。
func TestExponentialBackoff_ZeroInitialDefaults(t *testing.T) {
	b := ExponentialBackoff{Max: time.Hour} // Initial / Factor 均省略
	d0, d1, d2 := b.Delay(0), b.Delay(1), b.Delay(2)
	if d0 <= 0 {
		t.Fatalf("Delay(0) = %v, want > 0 (zero Initial must not produce a busy retry loop)", d0)
	}
	if d1 <= d0 || d2 <= d1 {
		t.Fatalf("delays should grow: d0=%v d1=%v d2=%v", d0, d1, d2)
	}
}

// 负 Initial 同样归一（与 Factor 的 <= 0 口径一致）。
func TestExponentialBackoff_NegativeInitialDefaults(t *testing.T) {
	if got := (ExponentialBackoff{Initial: -time.Second, Factor: 2, Max: time.Hour}).Delay(0); got <= 0 {
		t.Fatalf("Delay(0) with negative Initial = %v, want > 0", got)
	}
}

// LinearBackoff 刻意**不**归一 Initial：Initial=0 + Step>0 是合法曲线
// （首次重试立即、随后线性增长），归一化会破坏它。
func TestLinearBackoff_ZeroInitialIsValid(t *testing.T) {
	b := LinearBackoff{Step: 100 * time.Millisecond, Max: time.Hour}
	if got := b.Delay(0); got != 0 {
		t.Fatalf("LinearBackoff.Delay(0) with Initial=0 = %v, want 0 (valid: immediate first retry)", got)
	}
	if got := b.Delay(1); got != 100*time.Millisecond {
		t.Fatalf("LinearBackoff.Delay(1) = %v, want 100ms", got)
	}
}
