// retry_contract_test.go 钉住 retry 族的**非法配置边界**（2026-12-10 选项体检）。
//
// 这一族的问题形状和 bundle/api 不同：不是「配了不生效」，而是**配了一个明显
// 有意图的值、被静默改成别的**。三处实测：
//
//	WithMaxAttempts(0)         → 静默保留默认 3（想关重试，得到重试三次）
//	WithBackupMaxRetries(0)    → 静默钳到 1（想不备份，得到一个备份）
//	NewHedger(0)               → time.NewTimer(0) 立即触发，每次调用都发备份，
//	                             下游负载被静默放大
//
// 统一修法：**下界违反 panic**（构造期编程错误，与 encoding.MustRegister 同款
// 语义），**上界限幅保留**（语义方向不变，只是限幅，有明确理由）。本文件同时
// 钉住这两侧——只测 panic 会把「上界钳制」误删。
package retry

import (
	"strings"
	"testing"
	"time"
)

// mustPanicContaining 断言 fn panic 且文案含全部关键词。
func mustPanicContaining(t *testing.T, name string, fn func(), wants ...string) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Fatalf("%s: 应 panic", name)
		}
		msg, _ := r.(string)
		for _, w := range wants {
			if !strings.Contains(msg, w) {
				t.Fatalf("%s: panic 文案缺 %q: %v", name, w, msg)
			}
		}
	}()
	fn()
}

// TestWithBackupMaxRetries_RejectsBelowOne 0/负数 = 想「不备份」，必须报错而不是钳到 1。
func TestWithBackupMaxRetries_RejectsBelowOne(t *testing.T) {
	for _, n := range []int{0, -1} {
		mustPanicContaining(t, "WithBackupMaxRetries", func() {
			NewHedger(time.Second, WithBackupMaxRetries(n))
		}, "at least one backup", "drop the Hedger")
	}
}

// TestWithBackupMaxRetries_CapsAboveTwo 上界限幅保留：5 → 2（语义方向不变，只是限幅）。
func TestWithBackupMaxRetries_CapsAboveTwo(t *testing.T) {
	h := NewHedger(time.Second, WithBackupMaxRetries(5))
	if got := h.cfg.maxBackups; got != 2 {
		t.Fatalf("maxBackups = %d, want 2（上界钳制不能被「下界 panic」一起删掉）", got)
	}
}

// TestNewHedger_RejectsNonPositiveDelay delay=0 会让每次调用立刻发备份。
func TestNewHedger_RejectsNonPositiveDelay(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Millisecond} {
		mustPanicContaining(t, "NewHedger", func() {
			NewHedger(d)
		}, "must be > 0", "multiplies downstream load")
	}
	// 正常值仍工作。
	if h := NewHedger(10 * time.Millisecond); h.cfg.delay != 10*time.Millisecond {
		t.Fatalf("delay = %v", h.cfg.delay)
	}
}

// TestWithBackupErrorRate_Clamps 上界/负值钳到 [0,1]，0 表示关闭节流（文档化语义）。
func TestWithBackupErrorRate_Clamps(t *testing.T) {
	cases := []struct{ in, want float64 }{
		{-0.5, 0},
		{0, 0},
		{0.5, 0.5},
		{2, 1},
	}
	for _, c := range cases {
		h := NewHedger(time.Second, WithBackupErrorRate(c.in))
		if got := h.cfg.backupErrRate; got != c.want {
			t.Errorf("WithBackupErrorRate(%v) → %v, want %v", c.in, got, c.want)
		}
	}
}
