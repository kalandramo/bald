package appkit

// plan_snapshot_test.go 钉住「快照 → 推导 → 构建」里**配置**这一侧的所有权：
//
//	TestDerivePlan_InputSnapshotImmutable   同一份快照连续推导两次——原始 protobuf
//	                                       与调用前 proto.Equal，两次的计划与诊断一致
//	TestDerivePlan_FailureLeavesSnapshotIntact
//	                                       补丁已应用、后续校验故意失败时，调用方的
//	                                       原始配置仍不变（推导不是半写入）
//	TestAssembly_BuildConsumesPatchedConfig 成功路径：构建阶段看到的就是补丁后的有效
//	                                       配置
//
// 为什么值得单独钉：变体补丁用 protobuf 反射原地写契约字段（applyVariantPatches
// 的 m.Set）。旧实现把调用方的快照直接交给这段代码，于是「覆盖了 app.env: dev」
// 这条诊断只有第一次推导会给——第二次起点已是 prod，同值改写被当成幂等跳过；
// 而装配失败后调用方手里剩下的是一份被改过一半的配置。
//
// 活契约仍由**构建阶段**显式装载（buildFromPlan 的 adoptEffectiveConfig）：它是
// flag 绑定与 Provider ApplyScope 共同持有的那一份。推导侧对快照无损，这才是要
// 被断言的性质——预检（Compile / --plan / doctor）根本不构建。

import (
	"context"
	"reflect"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/kalandramo/bald/api"
	bconf "github.com/kalandramo/bald/bconf"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// patchProdEnv 是一条会覆盖非空值的补丁：给了 Reason 才成立，并产 variant-patch
// 诊断——「诊断在第二次推导是否还在」正好是快照有没有被改写的探针。
func patchProdEnv() api.Option {
	return api.WithVariantDecls(api.VariantDecl{
		Name: "prod-env",
		Effects: api.VariantEffect{
			Patches: []api.VariantPatch{{Path: "app.env", Value: "prod", Reason: "prod rollout"}},
		},
	})
}

// snapshotCfg 造一份 app.env=dev 的契约（仓库既有形状，不需要极端输入）。
func snapshotCfg() *bootstrapv1.BootstrapConfig {
	cfg := bconf.NewBootstrap()
	cfg.GetApp().Env = "dev"
	return cfg
}

// patchWarnings 挑出计划里的 variant-patch 诊断（顺序无关，只比内容）。
func patchWarnings(p *api.Plan) []string {
	var out []string
	for _, w := range p.Warnings {
		if w.Code == "variant-patch" {
			out = append(out, w.Subject+"|"+w.Message)
		}
	}
	return out
}

// TestDerivePlan_InputSnapshotImmutable 盯住：对同一个输入对象连续推导两次，原始
// protobuf 始终与调用前 proto.Equal，且两次的计划与诊断一致。
//
// 两条断言各管一半：`proto.Equal` 管「没改写调用方的东西」（旧实现红：快照里的
// env 变成 prod）；诊断一致管「第二次仍是从 dev 出发」（旧实现红：第二次同值改写
// 被跳过，variant-patch 告警凭空消失）。
func TestDerivePlan_InputSnapshotImmutable(t *testing.T) {
	cfg := snapshotCfg()
	before := proto.Clone(cfg).(*bootstrapv1.BootstrapConfig)
	d := newDecl(patchProdEnv())
	in := planInputs{decl: d, cfg: cfg}

	first, err := derivePlan(context.Background(), in)
	if err != nil {
		t.Fatalf("derivePlan (1): %v", err)
	}
	if got := cfg.GetApp().GetEnv(); got != "dev" {
		t.Fatalf("推导改写了调用方的配置快照：app.env = %q, want dev", got)
	}
	if !proto.Equal(cfg, before) {
		t.Fatalf("推导前后原始 protobuf 不等价：\n before %v\n after  %v", before, cfg)
	}
	if got := first.cfg.GetApp().GetEnv(); got != "prod" {
		t.Fatalf("有效配置应带补丁值，got %q", got)
	}
	if got := first.plan.App.Env; got != "prod" {
		t.Fatalf("计划里的 app.env = %q, want prod（补丁必须进计划）", got)
	}

	second, err := derivePlan(context.Background(), in)
	if err != nil {
		t.Fatalf("derivePlan (2): %v", err)
	}
	if !proto.Equal(cfg, before) {
		t.Fatalf("第二次推导后原始 protobuf 仍被改写：\n before %v\n after  %v", before, cfg)
	}
	// 同一份输入必须得同一份计划与同一批诊断——否则「反复推导」这件事本身不可信。
	if second.plan.App.Env != first.plan.App.Env {
		t.Fatalf("两次推导的 app.env 不一致：%q vs %q", first.plan.App.Env, second.plan.App.Env)
	}
	if !reflect.DeepEqual(patchWarnings(first.plan), patchWarnings(second.plan)) {
		t.Fatalf("两次推导的变体补丁诊断不一致（第一次 %v / 第二次 %v）——第二次已不是从 dev 出发",
			patchWarnings(first.plan), patchWarnings(second.plan))
	}
	if len(patchWarnings(first.plan)) != 1 {
		t.Fatalf("覆盖非空值必须产一条可见诊断，got %v", patchWarnings(first.plan))
	}
}

// TestDerivePlan_FailureLeavesSnapshotIntact 盯住：补丁已经应用、后续校验故意失败时，
// 调用方的原始配置仍不变。失效点在 applyVariantEffects 之后（这里是同段多声明裁决），
// 所以旧实现会把「补丁已落地、计划没出来」的半成品留在调用方手里。
func TestDerivePlan_FailureLeavesSnapshotIntact(t *testing.T) {
	cfg := snapshotCfg()
	dynamicAddr(cfg)
	before := proto.Clone(cfg).(*bootstrapv1.BootstrapConfig)

	// 两个 Provider 抢同一段且没有 OverrideSegment：newProviderPlan 报错（I4）。
	dupA := segProvider{segs: []api.SegmentPath{api.SegmentServerHTTP}, build: emptyBuild}
	dupB := segProvider{segs: []api.SegmentPath{api.SegmentServerHTTP}, build: emptyBuild}
	d := newDecl(patchProdEnv(), dupA, dupB)

	if _, err := derivePlan(context.Background(), planInputs{decl: d, cfg: cfg}); err == nil {
		t.Fatal("want duplicate-segment failure after the patch was applied")
	}
	if got := cfg.GetApp().GetEnv(); got != "dev" {
		t.Fatalf("推导失败后调用方的快照被改了：app.env = %q, want dev", got)
	}
	if !proto.Equal(cfg, before) {
		t.Fatalf("失败的推导给调用方留下了半应用的配置：\n before %v\n after  %v", before, cfg)
	}
}

// TestAssembly_BuildConsumesPatchedConfig 盯住成功路径的另一半：构建阶段（这里是
// 构造期 config 段 Provider 的 Build）看到的必须是补丁后的有效配置。
//
// 只把 derivePlan 改成「克隆后再打补丁」而忘了让构建消费那份有效配置，就会出现
// 计划按 prod 排、Provider 拿到 dev 的新分叉——本条专抓这个。
func TestAssembly_BuildConsumesPatchedConfig(t *testing.T) {
	restoreLogger(t)
	cfg := snapshotCfg()
	dynamicAddr(cfg)

	var seenEnv string
	// config 段 Provider 在构造期被构建（buildConfigLayers），是「Build 收到的那份
	// 配置」最短的探针位；段族 → 阶段映射由 segProvider 默认给出。
	probe := segProvider{segs: []api.SegmentPath{api.SegmentPath("config")}, build: func(_ context.Context, s api.ApplyScope) (api.Products, api.Cleanup, error) {
		seenEnv = s.Config.GetApp().GetEnv()
		return api.Products{}, nil, nil
	}}

	if _, err := assemble(newDecl(patchProdEnv(), probe), cfg, nil); err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if seenEnv != "prod" {
		t.Fatalf("Provider.Build 收到的 app.env = %q, want prod（构建必须消费补丁后的有效配置）", seenEnv)
	}
	// 活契约与计划同源：调用方那个对象被构建阶段显式装回了有效值（不是推导顺手改的）。
	if got := cfg.GetApp().GetEnv(); got != "prod" {
		t.Fatalf("构建后活契约 app.env = %q, want prod", got)
	}
}
