// recon_replace_test.go 钉住 ADR-0003 的可执行判据：
//
//  1. Replace 五步的成功路径（候选接管、旧实例 Dispose、归属表单点切换）；
//  2. 候选构建失败：旧实例继续服务（关键不变式）；
//  3. 候选健康检查失败：候选完整 Dispose、旧实例继续服务；
//  4. Reject 档的 Drift 显式行（不冒充 missing，也不冒充成功）；
//  5. Strategy 与 Reload 混轴在计划期 fail-fast。
package appkit

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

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