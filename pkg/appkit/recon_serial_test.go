// recon_serial_test.go 钉住 ADR-0003 的两条并发不变量（2026-12-08 评审收口）：
//
//  1. **协调轮次串行**：三条入口（配置变更 / keywatch / 导出的 ReconcileNow）都能
//     落到同一个协调器 fn 上。不串行时可观测的坏结果有两种——同一个节点被两次
//     协调重入（候选两次 Start），或替换与停机交叠（归属指向已 Dispose 实例）。
//     判据用「在途计数峰值必须为 1」观测，而不是断言某个具体调用序：任何时刻
//     至多一轮协调在跑，才是「整轮串行」可验证的形态。
//  2. **替换与销毁互斥**：组件系统进入销毁后，替换的切引用必须被拒绝且归属不被
//     改写；停机同时清空归属表（不留悬挂引用）。
//
// 变异验活：摘掉 reconcileState.serialMu 的 Lock，第 1 条立刻红（峰值 > 1）。
package appkit

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// TestReconcileRoundsAreSerialized 并发四轮协调，在途峰值必须为 1。
func TestReconcileRoundsAreSerialized(t *testing.T) {
	a := NewHarness()

	var inFlight, peak atomic.Int32
	a.reconcile.reconcilers = []reconciler{{
		name: "serial.probe",
		fn: func(context.Context, api.Reconciler) error {
			cur := inFlight.Add(1)
			for {
				old := peak.Load()
				if cur <= old || peak.CompareAndSwap(old, cur) {
					break
				}
			}
			// 制造重叠窗口：不串行时其余三轮会落进这个睡眠里被计数。
			time.Sleep(20 * time.Millisecond)
			inFlight.Add(-1)
			return nil
		},
	}}

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a.ReconcileNow(context.Background())
		}()
	}
	wg.Wait()

	if got := peak.Load(); got != 1 {
		t.Fatalf("协调在途峰值 = %d, want 1——三条入口必须经 serialMu 串行（并发重入会造出两个在役候选）", got)
	}
}

// TestReconReplace_RefusesWhileDisposing 组件系统进入销毁后，替换必须拒绝切引用
// 且归属不被改写；停机同时清空归属表。
func TestReconReplace_RefusesWhileDisposing(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtx(app, "probe", nil)
	ctx := context.Background()

	old := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Mount(ctx, "cache", old); err != nil {
		t.Fatalf("mount old: %v", err)
	}

	// 进入停机：disposed 置位、组件 Dispose、归属表清空。
	app.disposeComponents(ctx)

	cand := &reconComp{name: "cache", log: &compLog{}}
	err := rc.Replace(ctx, "cache", cand)
	// 停机已开始：候选构建就被 MountComponent 的 disposed 拦下（更早 fail-fast），
	// 拒绝文案指向组件系统已销毁即视为正确——关键是「拒绝」而不是静默成功。
	if err == nil || !strings.Contains(err.Error(), "disposed") {
		t.Fatalf("停机后 Replace 必须拒绝并指路，got %v", err)
	}
	if _, ok := app.reconGet("probe", "cache"); ok {
		t.Error("停机后归属表必须清空——留着就是一组悬挂引用")
	}
	// 候选必须已被回滚 Dispose（MountComponent 的「挂载失败=无副作用」语义：
	// Start 已跑过故 started=true，随后回滚 Dispose 使 disposed=true）；
	// 且它不得留在停机序列里——序列已销毁，不再接受新成员。
	if _, disposed := cand.state(); !disposed {
		t.Error("停机后挂载的候选必须被回滚 Dispose——否则就是停机窗口内的资源泄漏")
	}
	if names := app.ListComponents(); len(names) != 0 {
		t.Errorf("停机序列应为空，got %v", names)
	}
}

// TestReconReplace_SwitchBarrierInsideWindow 覆盖第 3 步屏障的窗口：候选构建
// 已成功（进了停机序列）、但切引用前一刻停机进来——此时切引用必须被拒绝，
// 否则归属表会指向一个已被停机快照 Dispose 的候选。
//
// 窗口用健康检查的睡眠制造：Start → HealthCheck(20ms) → 切引用，停机插在中间。
func TestReconReplace_SwitchBarrierInsideWindow(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtx(app, "probe", nil)
	ctx := context.Background()

	oldInst := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Mount(ctx, "cache", oldInst); err != nil {
		t.Fatalf("mount old: %v", err)
	}

	// 候选的健康检查故意慢：给出「Start 完成但尚未切引用」的窗口。
	cand := &slowHealthComp{
		reconComp: &reconComp{name: "cache", log: &compLog{}},
		delay:     20 * time.Millisecond,
	}

	done := make(chan error, 1)
	go func() { done <- rc.Replace(ctx, "cache", cand) }()
	time.Sleep(5 * time.Millisecond) // 让候选 Start 完成、健康检查进行中
	app.disposeComponents(ctx)

	if err := <-done; err == nil {
		t.Fatal("切引用必须被停机屏障拒绝，got nil——归属表会指向已 Dispose 的候选")
	}
	if _, ok := app.reconGet("probe", "cache"); ok {
		t.Error("停机后归属表必须为空（屏障 + 清表共同保证）")
	}
}

// slowHealthComp 是健康检查带延迟的组件（制造切引用前的时间窗）。
type slowHealthComp struct {
	*reconComp
	delay time.Duration
}

func (c *slowHealthComp) HealthCheck(context.Context) error {
	time.Sleep(c.delay)
	return nil
}

// TestReconReplace_DuringShutdownNoDoubleDispose Replace 与停机并发压测：
// 不 panic、任一实例 Dispose 至多一次、-race 净。
func TestReconReplace_DuringShutdownNoDoubleDispose(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtx(app, "probe", nil)
	ctx := context.Background()

	log := &compLog{}
	first := &reconComp{name: "cache", log: log}
	if err := rc.Mount(ctx, "cache", first); err != nil {
		t.Fatalf("mount first: %v", err)
	}

	// 一侧连续替换，另一侧同时进入停机——两者交叠是可复现的（-race 下更有价值）。
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 8; i++ {
			_ = rc.Replace(ctx, "cache", &reconComp{name: "cache", log: log})
		}
	}()
	go func() {
		defer wg.Done()
		time.Sleep(2 * time.Millisecond)
		app.disposeComponents(ctx)
	}()
	wg.Wait()

	counts := map[string]int{}
	for _, ev := range log.snapshot() {
		counts[ev]++
	}
	for ev, n := range counts {
		if strings.HasPrefix(ev, "start:") && n > 8+1 {
			t.Errorf("%q 次数 = %d，超出 9 次（1 初始 + 8 替换）", ev, n)
		}
	}
	// 关键不变量：每个 start 至多对应一次 dispose（同实例重复 Dispose 就是泄漏补刀）。
	starts := 0
	disposes := 0
	for ev, n := range counts {
		if strings.HasPrefix(ev, "start:") {
			starts += n
		}
		if strings.HasPrefix(ev, "dispose:") {
			disposes += n
		}
	}
	if disposes > starts {
		t.Fatalf("dispose 次数 %d > start 次数 %d——同一实例被 Dispose 两次", disposes, starts)
	}
}

// 编译期：确保判据用的 api.Reconciler 表面未被方法集漂移打破。
var _ api.Reconciler = (*ReconcileCtx)(nil)
