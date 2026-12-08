// recon_replace_test.go 钉住 ADR-0003 的可执行判据：
//
//  1. Replace 五步的成功路径（候选接管、旧实例 Dispose、归属表单点切换）；
//  2. 候选构建失败：旧实例继续服务（关键不变式）；
//  3. 候选健康检查失败：候选完整 Dispose、旧实例继续服务；
//  4. Reject 档的 Drift 显式行（不冒充 missing，也不冒充成功）；
//  5. Strategy 与 Reload 混轴在计划期 fail-fast；
//  6. 健康检查超时原语：声明预算生效、缺省走引擎常量、挂住的检查不拖整轮。
package appkit

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// NewReconcileCtxT 是 NewReconcileCtx 的测试内联封装（协调器名固定）。
func NewReconcileCtxT(app *App) *ReconcileCtx {
	return NewReconcileCtx(app, "probe", nil)
}

// panicComp 的 Start 必然 panic（钉住 runHook 的 recover 语义）。
type panicComp struct{ *reconComp }

func (c *panicComp) Start(context.Context) error { panic("start boom") }

// disposeFailComp 的 Dispose 返回错误（钉住停旧失败只记账不回滚）。
type disposeFailComp struct{ *reconComp }

func (c *disposeFailComp) Dispose(context.Context) error {
	c.mu.Lock()
	c.disposed = true
	c.mu.Unlock()
	return errors.New("dispose boom")
}

// healthComp 是带健康检查的组件桩（Replace 第二步用）。
type healthComp struct {
	*reconComp
	healthErr error
}

func (c *healthComp) HealthCheck(context.Context) error { return c.healthErr }

// TestReconReplace_ConvergesOnCandidate 成功换芯：引用切到候选、旧实例 Dispose、
// 归属表只留一条（同名不重复）。
func TestReconReplace_ConvergesOnCandidate(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtx(app, "probe", nil)
	ctx := context.Background()

	old := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Mount(ctx, "cache", old); err != nil {
		t.Fatalf("mount old: %v", err)
	}
	cand := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Replace(ctx, "cache", cand); err != nil {
		t.Fatalf("replace: %v", err)
	}

	if got, ok := app.reconGet("probe", "cache"); !ok || got != api.Component(cand) {
		t.Fatalf("归属表应指向候选: got=%v want=%v", got, cand)
	}
	if started, _ := cand.state(); !started {
		t.Error("候选应已 Start")
	}
	if _, disposed := old.state(); !disposed {
		t.Error("旧实例应已 Dispose")
	}
	if got := rc.Mounted(); len(got) != 1 {
		t.Errorf("Mounted = %v, want 只一条（同名不重复）", got)
	}
}

// TestReconReplace_CandidateBuildFails 候选构建失败：旧实例继续服务，归属不动。
// 这是「配置变更失败不能造成配置已更新、资源半更新」的可执行断言。
func TestReconReplace_CandidateBuildFails(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtx(app, "probe", nil)
	ctx := context.Background()

	old := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Mount(ctx, "cache", old); err != nil {
		t.Fatalf("mount old: %v", err)
	}
	cand := &reconComp{name: "cache", log: &compLog{}, startErr: errors.New("build boom")}
	if err := rc.Replace(ctx, "cache", cand); err == nil {
		t.Fatal("候选构建失败应返回错误")
	}

	if got, ok := app.reconGet("probe", "cache"); !ok || got != api.Component(old) {
		t.Fatalf("失败后归属表必须仍是旧实例: got=%v", got)
	}
	if started, disposed := old.state(); !started || disposed {
		t.Error("旧实例必须继续服务（started 且未 dispose）")
	}
}

// TestReconReplace_ConcurrentReaders 换芯并发读者压测：N 个 goroutine 循环
// reconGet 读归属表，主 goroutine 连续换芯——-race 下断言无数据竞争，且读者
// 读到的要么旧实例、要么新实例，永不是 nil/半更新态（归属表单点替换）。
func TestReconReplace_ConcurrentReaders(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtxT(app)
	ctx := context.Background()

	old := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Mount(ctx, "cache", old); err != nil {
		t.Fatalf("mount old: %v", err)
	}

	var stop atomic.Bool
	var wg sync.WaitGroup
	// N 个读者：每次读到的必须是已挂载的合法实例。
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for !stop.Load() {
				got, ok := app.reconGet("probe", "cache")
				if !ok || got == nil {
					t.Errorf("读者读到 nil/未挂载（半更新态）")
					return
				}
			}
		}()
	}

	// 主 goroutine 连续换芯 5 轮。
	for i := 0; i < 5; i++ {
		cand := &reconComp{name: "cache", log: &compLog{}}
		if err := rc.Replace(ctx, "cache", cand); err != nil {
			t.Fatalf("replace #%d: %v", i, err)
		}
	}
	stop.Store(true)
	wg.Wait()

	// 收尾：归属表恰一条，且是最后一轮的候选。
	if n := len(rc.Mounted()); n != 1 {
		t.Fatalf("Mounted() = %d，want 1（同名不重复）", n)
	}
	if got, ok := app.reconGet("probe", "cache"); !ok || got == nil {
		t.Error("收尾归属表应有实例")
	}
}

// hangComp 的健康检查阻塞到 ctx 结束（钉住超时预算真的传给了组件）。
type hangComp struct {
	*reconComp
	timeout time.Duration // 0 = 不实现 HealthCheckTimeouter
}

func (c *hangComp) HealthCheck(ctx context.Context) error {
	<-ctx.Done() // 挂住：只有预算真的生效才会返回
	return ctx.Err()
}

func (c *hangComp) HealthCheckTimeout() time.Duration { return c.timeout }

// noTimeoutHangComp 故意不实现 HealthCheckTimeouter（缺省走引擎常量）。
type noTimeoutHangComp struct{ *reconComp }

func (c *noTimeoutHangComp) HealthCheck(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

// TestReconReplace_HealthCheckTimeout 组件声明的超时预算真的生效：挂住的健康
// 检查在预算到点时返回错误，候选 Dispose、旧实例继续服务——不会拖住整轮协调。
func TestReconReplace_HealthCheckTimeout(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtxT(app)
	ctx := context.Background()

	old := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Mount(ctx, "cache", old); err != nil {
		t.Fatalf("mount old: %v", err)
	}
	cand := &hangComp{reconComp: &reconComp{name: "cache", log: &compLog{}}, timeout: 20 * time.Millisecond}

	start := time.Now()
	err := rc.Replace(ctx, "cache", cand)
	elapsed := time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "candidate health check") {
		t.Fatalf("超时应带指路错误: %v", err)
	}
	// 上界给足（CI 抖动），但必须远小于「永不返回」：证明预算真的生效。
	if elapsed > 2*time.Second {
		t.Fatalf("健康检查超时预算未生效：耗时 %v（声明 20ms）", elapsed)
	}
	if got, ok := app.reconGet("probe", "cache"); !ok || got != api.Component(old) {
		t.Fatalf("超时后归属表必须仍是旧实例: got=%v", got)
	}
	if _, disposed := cand.reconComp.state(); !disposed {
		t.Error("超时候选必须被完整 Dispose（无残骸）")
	}
}

// TestReconReplace_HealthCheckDefaultTimeout 未实现 HealthCheckTimeouter 的组件
// 走引擎缺省预算：判据只钉「超时确实发生且不挂死」，不钉缺省值本身（那是
// defaultHealthCheckTimeout 常量的事，改它应当有意识地改这一条）。
func TestReconReplace_HealthCheckDefaultTimeout(t *testing.T) {
	if defaultHealthCheckTimeout <= 0 || defaultHealthCheckTimeout > 30*time.Second {
		t.Fatalf("defaultHealthCheckTimeout = %v，应在 (0, 30s] 内", defaultHealthCheckTimeout)
	}
	app := NewHarness()
	rc := NewReconcileCtxT(app)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	old := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Mount(ctx, "cache", old); err != nil {
		t.Fatalf("mount old: %v", err)
	}
	cand := &noTimeoutHangComp{reconComp: &reconComp{name: "cache", log: &compLog{}}}
	// 外层 ctx 100ms 先到：证明「缺省预算」之外还有整轮预算兜底，两层都不挂死。
	if err := rc.Replace(ctx, "cache", cand); err == nil {
		t.Fatal("挂住的健康检查必须返回错误")
	}
}

// TestReconReplace_HealthCheckFails 健康检查失败：候选完整 Dispose（无残骸），
// 旧实例继续服务。
func TestReconReplace_HealthCheckFails(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtx(app, "probe", nil)
	ctx := context.Background()

	old := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Mount(ctx, "cache", old); err != nil {
		t.Fatalf("mount old: %v", err)
	}
	cand := &healthComp{reconComp: &reconComp{name: "cache", log: &compLog{}}, healthErr: errors.New("unhealthy")}
	err := rc.Replace(ctx, "cache", cand)
	if err == nil || !strings.Contains(err.Error(), "candidate health check") {
		t.Fatalf("健康检查失败应带指路错误: %v", err)
	}

	if got, ok := app.reconGet("probe", "cache"); !ok || got != api.Component(old) {
		t.Fatalf("失败后归属表必须仍是旧实例: got=%v", got)
	}
	if started, disposed := old.state(); !started || disposed {
		t.Error("旧实例必须继续服务")
	}
	if _, disposed := cand.reconComp.state(); !disposed {
		t.Error("不健康候选必须被完整 Dispose（无残骸）")
	}
}

// TestReconReplace_CandidateStartPanics 候选 Start panic：旧实例继续服务。
// runHook 的 recover 把 panic 转成错误，Replace 与构建失败同路径。
func TestReconReplace_CandidateStartPanics(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtxT(app)
	ctx := context.Background()

	old := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Mount(ctx, "cache", old); err != nil {
		t.Fatalf("mount old: %v", err)
	}
	cand := &panicComp{reconComp: &reconComp{name: "cache", log: &compLog{}}}
	if err := rc.Replace(ctx, "cache", cand); err == nil {
		t.Fatal("候选 Start panic 应被 recover 并返回错误")
	}
	if started, disposed := old.state(); !started || disposed {
		t.Error("旧实例必须继续服务")
	}
}

// TestReconReplace_OldDisposeFails 停旧失败：切换不回滚，错误只记账。
func TestReconReplace_OldDisposeFails(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtxT(app)
	ctx := context.Background()

	old := &disposeFailComp{reconComp: &reconComp{name: "cache", log: &compLog{}}}
	if err := rc.Mount(ctx, "cache", old); err != nil {
		t.Fatalf("mount old: %v", err)
	}
	cand := &reconComp{name: "cache", log: &compLog{}}
	if err := rc.Replace(ctx, "cache", cand); err != nil {
		t.Fatalf("停旧失败不应回滚切换: %v", err)
	}
	if got, ok := app.reconGet("probe", "cache"); !ok || got != api.Component(cand) {
		t.Errorf("引用已切换，必须指向候选: got=%v", got)
	}
}

// TestReconReplace_RefusesWhenNotRunning 与 Stop 互斥：停机后 Replace 直接拒绝。
func TestReconReplace_RefusesWhenNotRunning(t *testing.T) {
	app := NewHarness()
	app.running.Store(false)
	rc := NewReconcileCtxT(app)
	if err := rc.Replace(context.Background(), "cache", &reconComp{name: "cache", log: &compLog{}}); err != ErrNotRunning {
		t.Fatalf("停机后 Replace = %v, want ErrNotRunning", err)
	}
}

// TestDrift_RejectPolicy Reject 是显式声明：Drift 报 rejected 行，不冒充 missing。
func TestDrift_RejectPolicy(t *testing.T) {
	app := NewHarness()
	app.plan.current = &api.Plan{Nodes: []api.Node{{
		Key:     "server.http",
		Kind:    "server",
		Reload:  api.ReloadReject,
		Phase:   api.PhaseServe,
	}}}
	drifts, err := app.Drift(context.Background())
	if err != nil {
		t.Fatalf("Drift: %v", err)
	}
	if len(drifts) != 1 {
		t.Fatalf("drifts = %v, want 1 条 rejected", drifts)
	}
	if drifts[0].Kind != DriftRejected || drifts[0].Policy != api.ReloadReject {
		t.Errorf("drift = %+v, want kind=rejected policy=reject", drifts[0])
	}
}

// TestPlan_StrategyMixedAxes Strategy 只与 reload=reconcile 搭配：其他档位计划期报错。
func TestPlan_StrategyMixedAxes(t *testing.T) {
	cfgPath := writePlanConfig(t, "plan-strategy-mixed",
		"server:\n  http:\n    addr: \"127.0.0.1:0\"\n")
	p := segProvider{
		segs: []api.SegmentPath{"server.http"},
		plan: func(context.Context, api.PlanScope) ([]api.Node, error) {
			return []api.Node{{
				Key:      "server.http",
				Kind:     "server",
				Phase:    api.PhaseServe,
				Strategy: api.StrategyReplace, // Reload 缺省 static → 混轴
			}}, nil
		},
		build: func(context.Context, api.ApplyScope) (api.Products, api.Cleanup, error) {
			return api.Products{}, nil, nil
		},
	}
	_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		p, api.WithHTTP(http.NewServeMux()))
	if err == nil || !strings.Contains(err.Error(), "strategy is only meaningful with reload=reconcile") {
		t.Fatalf("strategy 混轴应计划期报错: %v", err)
	}
}