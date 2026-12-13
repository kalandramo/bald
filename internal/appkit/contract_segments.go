package appkit

// contract_segments.go 守住「静态链所读的配置」这一侧：契约钩子
// （WithHTTPContract / WithGRPCOptionsContract）在**构建阶段**把
// server.http.middleware / server.grpc.middleware 求值成中间件链，链造好之后
// 不会再重造。
//
// 而构建阶段拿到的只是**预装载快照**（本地配置文件 + env 层）：配置源层（远程
// 配置中心，由 config 段 Provider 产出）与 flag 层要到 BeforeStart 的
// syncBootstrap 才合并，热更更晚。于是「后加载的层改写了这两个段」只有两种结局
// ——要么链跟着变（需要重造），要么值静默失效（配置里写了限流、进程里没有链）。
// 本文件选第三条：**明确失败**，与《启动拓扑定型》（plan_topology.go）同一条
// 哲学，理由也一样——把构造整体挪到最终装载之后会撞上「配置源本身要靠 Provider
// 构建」的循环。
//
// 范围刻意收窄两层：
//   - **段维度**：只有钩子真正读过的 middleware 段被冻住，其它段被后加载层改写不在
//     这里失败——迟后阶段的 builder 读的是终值，计划也不对它们做判断（server.grpc.addr
//     这类就是）。
//   - **面维度**：只有「真有钩子」的那一面被冻住。没有钩子的一面，它的 middleware 段
//     由面自己的构造路径在迟后阶段读取终值，后加载层改它照常生效；把这一面也冻住就是
//     误拒（只注册 HTTP 钩子的服务，远程层调 server.grpc.middleware 会被当成「HTTP 链
//     已定型」而拒绝启动）。
//   - 变体补丁改写这两段由 derivePlan 自己的 before/after 校验挡住（补丁在钩子之前
//     重放，同一进程内，早于本文件），按同一套「面选择」逻辑取快照。
//
// 为什么必须是「记下读到的那份」而不是「再读一次」：钩子求值之后，链已经定型；
// 此后再读契约只会读到新值，拿不出「链是按哪份值造的」这个事实。快照是唯一能把
// 那个时点固定下来的东西。

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/kalandramo/bald/api"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// contractFaceConsumption 报告哪一面的 middleware 段会被静态契约钩子读成链。
//
// 冷启动比较、热更比较、变体预检三处共用这一份判断——三处各写一遍迟早漂成
// 「预检宽、热更窄」这类不一致。
func contractFaceConsumption(d *api.Decl) (httpFace, grpcFace bool) {
	return d.HTTPContract != nil, len(d.GRPCOptionContractFns) > 0
}

// snapshotContractSegments 深拷贝钩子即将读的那一面（或两面）middleware 段。
//
// 没声明任何契约钩子时返回 nil：没有静态链，就没有「已消费」可言（比较一律通过）。
// 只记真有钩子的面——见 chainSegmentSnapshot 注释：标记不能由「段值是否为 nil」代替，
// 钩子读到 nil 与「根本没有这一面的钩子」是两件事。
//
// 必须在 resolveContractFaces 之前取：钩子求值本身不改契约，但把它放在求值之前
// 能保证「记下的就是钩子读到的」，而不是依赖「求值无副作用」这个约定。
func snapshotContractSegments(cfg *bootstrapv1.BootstrapConfig, d *api.Decl) *chainSegmentSnapshot {
	httpFace, grpcFace := contractFaceConsumption(d)
	if !httpFace && !grpcFace {
		return nil
	}
	srv := cfg.GetServer()
	snap := &chainSegmentSnapshot{httpConsumed: httpFace, grpcConsumed: grpcFace}
	if httpFace {
		snap.http = proto.Clone(srv.GetHttp().GetMiddleware())
	}
	if grpcFace {
		snap.grpc = proto.Clone(srv.GetGrpc().GetMiddleware())
	}
	return snap
}

// consumedContractSegmentsDrift 比较「链所依据的段」与「当前契约里的段」。
//
// 三种差异要分开说，因为修法不同：段从有到无（后加载层把它删了）、从无到有
// （后加载层加了限流，链里却没有）、值变了（参数不生效）。报错里必须点名是哪一段、
// 哪种差异——只说「配置变了」等于没说，用户拿不到下一步。
//
// consumed 为 nil（没声明契约钩子）时永远通过：没有静态链，就没有「已消费」。
// 只比较真有钩子的那一面：没有钩子的一面由面自己的构造路径读终值，冻结它就误拒。
func consumedContractSegmentsDrift(consumed *chainSegmentSnapshot, cfg *bootstrapv1.BootstrapConfig) error {
	if consumed == nil {
		return nil
	}
	srv := cfg.GetServer()
	for _, seg := range []struct {
		path     string
		consumed bool
		was      proto.Message
		now      proto.Message
	}{
		{"server.http.middleware", consumed.httpConsumed, consumed.http, srv.GetHttp().GetMiddleware()},
		{"server.grpc.middleware", consumed.grpcConsumed, consumed.grpc, srv.GetGrpc().GetMiddleware()},
	} {
		if !seg.consumed || proto.Equal(seg.was, seg.now) {
			continue
		}
		return fmt.Errorf("appkit: %s changed after the middleware chain was built: "+
			"the chain was derived from the preload snapshot (config file + env) at assembly time, "+
			"but a later layer (config source / hot reload) supplied %s; "+
			"the chain is not rebuilt, so this value would take effect nowhere. "+
			"Put the segment in a preload-visible layer, or build the chain outside the contract hook",
			seg.path, describeSegmentChange(seg.was, seg.now))
	}
	return nil
}

// describeSegmentChange 把「怎么个变法」说成人话（有→无 / 无→有 / 值不同）。
func describeSegmentChange(was, now proto.Message) string {
	switch {
	case was == nil || !isSetMiddleware(was):
		return "a value where the chain had none"
	case now == nil || !isSetMiddleware(now):
		return "nothing where the chain had a value"
	default:
		return "a different value"
	}
}

// isSetMiddleware 判断段是否为「实质存在」（逐字段比默认值，而不是看指针——protobuf
// 反序列化出来的空消息与 nil 在语义上都是「没配」）。
func isSetMiddleware(m proto.Message) bool {
	return m != nil && !proto.Equal(m, m.ProtoReflect().Type().New().Interface())
}
