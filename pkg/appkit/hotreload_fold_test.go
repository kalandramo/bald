// hotreload_fold_test.go 钉住 ADR-0003 未做项 3 的两条语义：
//
//  1. 连续变更折叠到最新快照：闸门未开时多次推送只留最后一朵（全量快照重建
//     下中间态覆盖无损），开门后 replay 一次且用的是最新一份；
//  2. Reject 与连续变更：每轮变更到达都重新拒绝该节点，但**不阻塞同轮其他
//     节点**——拒绝是该节点的重算，不是整次配置变更。
package appkit

import (
	"context"
	"strings"
	"testing"

	"github.com/kalandramo/bald/bconf"
	"github.com/kalandramo/bald/log"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// TestHotReloadGate_FoldsToLatestSnapshot 闸门未开时折叠，开门后补跑最新一份，
// 此后推送直接执行（不再折叠）。
func TestHotReloadGate_FoldsToLatestSnapshot(t *testing.T) {
	a := NewHarness()

	var calls int
	var got map[string]any
	a.hotReload.replay = func(m map[string]any) {
		calls++
		got = m
	}

	// 闸门未开：推三朵，pending 只有最后一朵，且一次都没 replay。
	for i := 1; i <= 3; i++ {
		a.dispatchFrameworkReload(map[string]any{"n": i})
	}
	if calls != 0 {
		t.Fatalf("闸门未开时不应 replay，calls = %d", calls)
	}
	a.hotReload.mu.Lock()
	pending := a.hotReload.pending
	open := a.hotReload.open
	a.hotReload.mu.Unlock()
	if open {
		t.Fatal("dispatchFrameworkReload 不应自行开门")
	}
	if pending == nil || pending["n"] != 3 {
		t.Fatalf("pending 必须是最后一朵（n=3），got = %v", pending)
	}

	// 开门：补跑一次，用的是最新快照；pending 清空。
	a.openHotReloadGate(context.Background())
	if calls != 1 || got["n"] != 3 {
		t.Fatalf("开门补跑应恰好一次且 m 为最新：calls=%d m=%v", calls, got)
	}
	a.hotReload.mu.Lock()
	left := a.hotReload.pending
	a.hotReload.mu.Unlock()
	if left != nil {
		t.Fatalf("开门后 pending 必须清空，got = %v", left)
	}

	// 开门后推送：直接 replay，不折叠。
	a.dispatchFrameworkReload(map[string]any{"n": 4})
	if calls != 2 || got["n"] != 4 {
		t.Fatalf("开门后推送应直接 replay：calls=%d m=%v", calls, got)
	}
}

// TestApplyPlanChange_RejectDoesNotBlockSiblings Reject 每轮重新拒绝该节点，
// 同轮其他可协调节点照常协调；连续变更下拒绝持续生效（不会因「被拒绝过」
// 而静默放行）。
func TestApplyPlanChange_RejectDoesNotBlockSiblings(t *testing.T) {
	ctx := context.Background()
	a := NewHarness()

	planned := func(reconciledHash, rejectedHash string) *api.Plan {
		return &api.Plan{
			Nodes: []api.Node{
				{Key: "x.reconciled", Kind: "k", Phase: api.PhaseBootstrap,
					Reload: api.ReloadReconcile, DesiredHash: reconciledHash},
				{Key: "x.rejected", Kind: "k", Phase: api.PhaseBootstrap,
					Reload: api.ReloadReject, DesiredHash: rejectedHash},
			},
		}
	}

	var reconciled int
	a.installPlan(planned("h1", "j1"))
	a.plan.nodeReconcilers["x.reconciled"] = func(context.Context, *api.Plan) error {
		reconciled++
		return nil
	}

	// 第 1 轮变更：reconciled 协调一次，rejected 被拒绝。
	change := a.applyPlanChange(ctx, planned("h2", "j2"), nil)
	if reconciled != 1 {
		t.Fatalf("同轮可协调节点应照常协调：reconciled = %d", reconciled)
	}
	if !hasChange(change, "x.rejected") {
		t.Fatal("rejected 节点应出现在变更清单里（拒绝不隐身）")
	}

	// 第 2 轮变更：拒绝持续生效——rejected 的值变了但仍不协调；同轮其他节点继续。
	change2 := a.applyPlanChange(ctx, planned("h3", "j3"), nil)
	if reconciled != 2 {
		t.Fatalf("第二轮同轮其他节点仍应协调：reconciled = %d", reconciled)
	}
	if !hasChange(change2, "x.rejected") {
		t.Fatal("第二轮 rejected 仍需显式出现在变更清单里")
	}
	if n := len(change2.Restart); n != 0 {
		t.Fatalf("Reject 不是重启诉求：Restart = %v", change2.Restart)
	}
}

// hasChange 报告变更清单里是否含该 key。
func hasChange(c PlanChange, key api.ResourceKey) bool {
	for _, ch := range c.Changes {
		if ch.Key == key {
			return true
		}
	}
	return false
}

// TestHotReload_RejectedIsVisibleInDrift 钉住 ADR-0003 的可观测性不变量：
// 整次热更被拒绝时，旧契约仍生效（所以节点级判据都报「一致」），必须有一条
// reload-rejected 行回答「我刚改的配置为什么没生效」，且带错误码。
//
// 为什么重要：没有这一行，运维看到的是「改了配置、没生效、日志一行 error」，
// 而 `bald doctor` 说基线一致——这正是「静默失效」在热更路径上的形态。
func TestHotReload_RejectedIsVisibleInDrift(t *testing.T) {
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })

	app := NewHarness()
	app.installPlan(&api.Plan{})
	cfg := bconf.NewBootstrap()
	cf := &countingLogSrc{}
	var slot loggerSlot
	lg, cleanup, err := cf.bootstrapLogger(context.Background())
	if err != nil {
		t.Fatalf("phase A: %v", err)
	}
	slot.install(lg, cleanup)

	// 非法快照：app 段不是对象 → Unmarshal 失败 → 整次热更被拒。
	hotReload(app, cfg, &api.Decl{}, cf, &slot, map[string]any{"app": "boom"})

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
	if !strings.Contains(found.Message, "BALD-E206") {
		t.Errorf("拒绝原因必须带错误码 BALD-E206，got %q", found.Message)
	}
	if found.Key != "config" {
		t.Errorf("拒绝行的 Key = %q, want config", found.Key)
	}

	// 成功一轮 → 记录清空（否则 doctor 会一直报一条过期的拒绝）。
	hotReload(app, cfg, &api.Decl{}, cf, &slot, map[string]any{
		"logger": map[string]any{
			"backends": []any{
				map[string]any{"type": "slog", "slog": map[string]any{"level": "warn", "format": "json", "output_path": "stdout"}},
			},
		},
	})
	drifts, derr = app.Drift(context.Background())
	if derr != nil {
		t.Fatalf("Drift after success: %v", derr)
	}
	for _, d := range drifts {
		if d.Kind == DriftReloadRejected {
			t.Errorf("热更成功后必须清空拒绝记录，仍见 %+v", d)
		}
	}
}
