package appkit

// plan_run_test.go 钉住最高优先级的那条边界：**服务宣布已启动时展示的计划，
// 必须逐项对上它真实构建的业务节点**——不是「两个计划指针相等」，而是跨过 Run
// 之后的终态。
//
//	TestRun_ValueOnlyChangeKeepsPlanAndBuild   完整快照只改值（gRPC 地址）：启动照常，
//	                                          活动计划里的 server 节点 == Build 真实
//	                                          收到的节点，且 Build 读到的就是终值
//	TestRun_TopologyChangeFailsBeforeBuild     完整快照新增了一个段（预装载没有
//	                                          server.grpc）→ 装配阶段没规划它 →
//	                                          启动明确失败并点名节点，而不是
//	                                          「App 报告新计划、执行仍走旧节点表」
//
// 两条合起来才是判据：只测正向会放过「静默少建一个面」，只测反向会放过「值覆盖被
// 当成拓扑变化而误杀」。装配阶段的 TestAssembly_ConsumesDerivedPlan 断言不到这段——
// 它不调 Run，看不见 BeforeStart 里那次 installPlan(next)。

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/kalandramo/bald/api"
	bconf "github.com/kalandramo/bald/bconf"
	baldconfig "github.com/kalandramo/bald/bootstrap/config"
)

// buildRecorder 记录 Provider.Build 真实收到的节点键（跨阶段共享一份）。
type buildRecorder struct {
	mu   sync.Mutex
	keys []api.ResourceKey
	addr string
}

func (r *buildRecorder) record(key api.ResourceKey, grpcAddr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.keys = append(r.keys, key)
	r.addr = grpcAddr
}

func (r *buildRecorder) snapshot() ([]api.ResourceKey, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]api.ResourceKey(nil), r.keys...), r.addr
}

func (r *buildRecorder) count(key api.ResourceKey) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, k := range r.keys {
		if k == key {
			n++
		}
	}
	return n
}

// grpcFaceProbe 接管 server.grpc 段：不真起监听（Build 无产物），只记录收到的
// 节点与配置终值——本文件断言的是**计划与执行是否同源**，不是 gRPC 能否服务。
// StdDefault 让它是「内置身份的段接管者」，不与业务 HTTP 面抢 driver 声明。
func grpcFaceProbe(rec *buildRecorder) *countingSegProvider {
	return &countingSegProvider{inner: segProvider{
		segs: []api.SegmentPath{api.SegmentServerGRPC},
		build: func(_ context.Context, s api.ApplyScope) (api.Products, api.Cleanup, error) {
			rec.record(nodeKey([]string{"server.grpc"}), s.Config.GetServer().GetGrpc().GetAddr())
			return api.Products{}, nil, nil
		},
	}}
}

// remoteLayer 模拟「装配期还拿不到、BeforeStart 合并时才出现」的配置源层
// （flag 层同理）：契约源 Provider 产出的层只进 Store，不参与预装载契约。
func remoteLayer(t *testing.T, yaml string) segProvider {
	t.Helper()
	return stubConfigProvider([]baldconfig.Layer{{
		Name:   "remote",
		Reader: &fakeReader{data: []byte(yaml)},
	}}, nil)
}

// TestRun_ValueOnlyChangeKeepsPlanAndBuild：完整快照只改值时不得误杀。
//
// 终态核对三件事：计划里有 server.grpc、Build 真的被调了一次、Build 读到的是合并后
// 的地址（不是预装载基线的 :0）。
func TestRun_ValueOnlyChangeKeepsPlanAndBuild(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)

	rec := &buildRecorder{}
	a, err := assemble(newDecl(grpcFaceProbe(rec),
		remoteLayer(t, "server:\n  grpc:\n    addr: \"127.0.0.1:0\"\n")), cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	runThenStop(t, a, nil)

	p := planSnapshot(a)
	if p == nil {
		t.Fatal("started 之后 App 里没有计划")
	}
	// 逐项对上：活动计划里的每个 server 节点都必须真的被构建过。
	for _, n := range p.Nodes {
		if n.Kind != "server" {
			continue
		}
		if rec.count(n.Key) != 1 {
			t.Fatalf("活动计划节点 %q 的真实 Build 次数 = %d, want 1（展示的计划与实际执行的节点表不同源）",
				n.Key, rec.count(n.Key))
		}
	}
	if rec.count(nodeKey([]string{"server.grpc"})) == 0 {
		t.Fatalf("server.grpc 没被构建：built=%v", func() []string {
			ks, _ := rec.snapshot()
			out := make([]string, 0, len(ks))
			for _, k := range ks {
				out = append(out, string(k))
			}
			return out
		}())
	}
	// 值覆盖照常生效：构建消费的是合并后的活契约。
	if _, addr := rec.snapshot(); addr != "127.0.0.1:0" {
		t.Fatalf("Build 读到的 server.grpc.addr = %q, want 合并后的 127.0.0.1:0", addr)
	}
}

// TestRun_TopologyChangeFailsBeforeBuild：完整快照新增段（改变节点集）时，启动必须
// 在执行受影响的节点之前明确失败。
//
// 旧行为是静默：预装载没有 server.grpc → 装配阶段不规划它 → BeforeStart 合并出该段后
// 重算并 installPlan，App 于是**报告**一个 server.grpc 节点，而执行闭包仍走旧 entries
// → 没有任何东西构建它。运维看到计划里写着 gRPC 面，进程里根本没有监听。
func TestRun_TopologyChangeFailsBeforeBuild(t *testing.T) {
	restoreLogger(t)
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Server.Grpc = nil // 预装载基线里没有 gRPC 面（等价于文件/远程层尚未装载）

	rec := &buildRecorder{}
	a, err := assemble(newDecl(grpcFaceProbe(rec),
		remoteLayer(t, "server:\n  grpc:\n    addr: \"127.0.0.1:0\"\n")), cfg, nil)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	// 装配阶段的计划确实没有它——问题出在两阶段交接，而不是单看哪一段。
	if hasNode(planSnapshot(a), nodeKey([]string{"server.grpc"})) {
		t.Fatal("预装载快照里没有该段，装配计划却规划了它（前提失效）")
	}
	before := proto.Clone(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = a.Run(ctx)
	if err == nil {
		t.Fatal("want startup to fail when the final snapshot changes the topology")
	}
	if !strings.Contains(err.Error(), "BALD-E104") {
		t.Fatalf("失败没有挂上可引用的码（BALD-E104）：%v", err)
	}
	if !strings.Contains(err.Error(), "server.grpc") {
		t.Fatalf("报错必须点名漂移的节点，got：%v", err)
	}
	// 拒绝的那一轮不改活契约：候选合并（包括新增的 server.grpc 段）只能落在私有副本上，
	// 否则持有 cfg 的代码会在启动已失败之后看到一个没有计划支撑的面。
	if !proto.Equal(cfg, before) {
		t.Fatalf("启动被拒绝后活契约被改写了：\nbefore=%v\nafter =%v", before, cfg)
	}
	// 关键：受影响的那个节点根本没被执行到（不是「先建了再报错」）。
	if n := rec.count(nodeKey([]string{"server.grpc"})); n != 0 {
		t.Fatalf("被拒绝的拓扑仍然构建了节点（Build 次数 = %d）", n)
	}
	// 计划也没被换成那份「没人执行」的 B：拒绝的这一轮不装新计划。
	if hasNode(planSnapshot(a), nodeKey([]string{"server.grpc"})) {
		t.Fatal("启动被拒绝后仍安装了不会被执行的计划（App 展示了没构建的节点）")
	}
}
