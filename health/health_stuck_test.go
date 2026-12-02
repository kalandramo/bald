package health

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestCheck_StuckCheckerDoesNotAccumulate 钉 S-2：忽略 ctx 的检查器会让 Check
// 在预算内返回，但那次 Check 的 goroutine 会永久滞留。若每次探测都新起一个，
// 滞留量就与探测频率成正比（K8s 每秒一次 → 每秒泄漏一个）。本用例用
// 「检查器实际被调用次数」直接证明滞留后不再叠加，而不是数 goroutine。
//
// 注意拦截条件是「已超预算仍未返回」（stuck），而不是「有执行在飞」——后者会
// 让并发的正常探测互相判不健康，见 TestCheck_ConcurrentChecksDoNotFalseDown。
func TestCheck_StuckCheckerDoesNotAccumulate(t *testing.T) {
	unblock := make(chan struct{})
	var entries atomic.Int32
	blocking := PingFunc(func(ctx context.Context) error {
		entries.Add(1)
		<-unblock // 故意不监听 ctx：模拟违约实现
		return nil
	})

	h := New(WithTimeout(20 * time.Millisecond))
	h.Register("slow", blocking)

	for i := 0; i < 5; i++ {
		start := time.Now()
		res := h.Check(context.Background())
		if d := time.Since(start); d > 2*time.Second {
			t.Fatalf("第 %d 次 Check 耗时 %v：超时预算未生效", i+1, d)
		}
		if res.Status != StatusDown {
			t.Fatalf("第 %d 次 Check 状态 = %v，want down（滞留/超时必须判不健康）", i+1, res.Status)
		}
		msg, _ := res.Details["slow"].(map[string]any)["message"].(string)
		if i == 0 && !strings.Contains(msg, "timed out") {
			t.Errorf("首次超时的诊断应说明超时，实际 %q", msg)
		}
		if i > 0 && !strings.Contains(msg, "still running") {
			t.Errorf("第 %d 次应说明上一轮仍在执行，实际 %q", i+1, msg)
		}
	}

	if got := entries.Load(); got != 1 {
		t.Fatalf("阻塞检查器被调用 %d 次，want 1——滞留拦截失效会让每次探测多泄漏一个 goroutine", got)
	}
	if got := h.Stuck(); len(got) != 1 || got[0] != "slow" {
		t.Fatalf("Stuck() = %v，want [slow]（滞留必须可观测）", got)
	}

	// 检查器真正返回后，占用位与滞留标记都应清除，且后续探测恢复。
	close(unblock)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(h.Stuck()) > 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if got := h.Stuck(); len(got) != 0 {
		t.Fatalf("检查器已返回，Stuck() 仍报 %v", got)
	}

	if res := h.Check(context.Background()); res.Status != StatusUp {
		t.Fatalf("释放后 Check 状态 = %v，want up", res.Status)
	}
	if got := entries.Load(); got != 2 {
		t.Errorf("释放后应重新执行一次，实际调用 %d 次", got)
	}
}

// TestCheck_ConcurrentChecksDoNotFalseDown 钉住「不因并发就判不健康」：框架
// 自身就让同一个 Health 同时被两个来源探测——HTTP /readyz（standard.go 的
// withProbes）与 gRPC 健康轮询（interval 默认 2s，transport/grpc/contract 的
// health 转发同一 d.Health）。两者的时间窗结构性重叠。
//
// 若把「滞留拦截」错做成对任何在飞执行都拒绝重入，重叠时后一个探测会对一个
// 完全健康的检查器返回 Down，readiness 抖成 503/NOT_SERVING。本用例用一个
// 「耗时但守约」的检查器并发跑两次 Check，要求两次都 Up。
func TestCheck_ConcurrentChecksDoNotFalseDown(t *testing.T) {
	var entered sync.WaitGroup
	entered.Add(2) // 两次 Check 都必须真的执行检查器
	polite := PingFunc(func(ctx context.Context) error {
		entered.Done()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(30 * time.Millisecond):
			return nil
		}
	})

	h := New(WithTimeout(500 * time.Millisecond))
	h.Register("slow", polite)

	start := make(chan struct{})
	results := make([]Result, 2)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i] = h.Check(context.Background())
		}(i)
	}
	close(start)
	wg.Wait()

	for i, res := range results {
		if res.Status != StatusUp {
			t.Errorf("第 %d 个并发 Check 状态 = %v（%v），want up——重叠探测不得被判不健康",
				i+1, res.Status, res.Details["slow"])
		}
	}
	if got := h.Stuck(); len(got) != 0 {
		t.Errorf("守约检查器不应滞留，Stuck() = %v", got)
	}
}

// TestCheck_CooperativeCheckerNotStuck 钉正例：尊重 ctx 的检查器不会进
// Stuck()，即便它自己返回 StatusDown。Stuck 只表示「超预算未返回」，
// 不能与「检查失败」混为一谈。
func TestCheck_CooperativeCheckerNotStuck(t *testing.T) {
	slowButPolite := PingFunc(func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
			return nil
		}
	})
	failing := PingFunc(func(context.Context) error { return errStub("boom") })

	h := New(WithTimeout(50 * time.Millisecond))
	h.Register("polite", slowButPolite)
	h.Register("failing", failing)

	res := h.Check(context.Background())
	if res.Status != StatusDown {
		t.Fatalf("状态 = %v，want down（有检查器失败）", res.Status)
	}
	if got := h.Stuck(); len(got) != 0 {
		t.Errorf("Stuck() = %v，want 空——守约检查器不构成滞留", got)
	}
	// 再次探测仍应正常执行（占用位已释放）。
	if res := h.Check(context.Background()); res.Status != StatusDown {
		t.Fatalf("第二次 Check 状态 = %v，want down", res.Status)
	}
}

// errStub 是最小 error 实现，避免为一处失败用例引入额外依赖。
type errStub string

func (e errStub) Error() string { return string(e) }
