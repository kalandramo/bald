// contract_faces.go 把 [WithHTTPContract] / [WithGRPCOptionsContract] 声明的
// 契约钩子求值成 Decl 里的具体装配声明（handler / 选项工厂）。
//
// 动机：契约 server.http.middleware 与 server.grpc.middleware 两段此前没有任何
// 框架消费者——bundle 的两座桥（FromMiddleware / FromGRPCMiddleware）翻译得对，
// 但没有任何组件在启动时读那两个段，「配置文件里写了限流」与「限流生效」之间
// 缺一次调用。本文件把这次调用做成装配的固定环节，同时把认证姿态留在业务代码里
// （契约没有 authn 段，框架不代替业务宣布「本服务公开」）。
//
// 求值时点 = **构建阶段**（计划推导之后、Provider.Build 之前）：
//   - 计划推导只认声明（HasHTTPFace），不执行钩子——所以 --plan / doctor 能在
//     零副作用的前提下看到真实拓扑；
//   - 钩子产物写进**构建视图**（derivePlan 产出的声明的副本），调用方的原始声明
//     自始至终不被写回：计划输入与运行期产物是两份东西；
//   - HTTP handler 必须在此定型——域接线（wireDomains 把 dom.Routes 挂到 handler）
//     在 BeforeStart 链末尾、迟后阶段（server 构造）之前，那个窗口要求 handler
//     已经存在；
//   - gRPC 侧与它同点求值，为了「两面的链都由同一份契约段驱动」只有一个实现点。
//   - 钩子声明字段（HTTPContract / GRPCOptionContractFns）求值后**不清空**：计划
//     投影据此认面，清空会让 --plan 与热更重算得到不同计划（I2）。
//
// 变体补丁与钩子的先后：补丁在钩子之前重放（derivePlan 内），若补丁改了钩子要读
// 的 middleware 段，derivePlan 已经报错——所以本轮钩子读到的段与补丁前一致，
// 「改了配置却不改变链」的静默被挡在计划期。
//
// 求值恰一次：热更新重算走 planFrom（不调本文件），middleware 段与 server 段
// 同为静态面——改了要重启，不假装能热更。
//
// 而「改了要重启」在时点上是分两头说的：补丁改段在计划期就报错（同进程、早于求值），
// 源层 / 热更改段则在求值之后——那两处由 contract_segments.go 兜住（`BALD-E207`
// 冷启动失败、热更拒绝 `BALD-E206`）。三者合起来才是「链所依据的那份配置」的完整
// 所有权：没有哪条路径能让链与契约静默分叉。

package appkit

import (
	"errors"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	"github.com/kalandramo/bald/api"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// hasHTTPFace 判定 HTTP 面是否已声明（两条口任一即算；[api.Decl.HasHTTPFace]
// 的包内别名）。存在性判据必须走本函数而不是直接读 Decl.HTTPHandler：契约
// 钩子形态在 --plan 路径上不执行用户代码（计划期无副作用），此时只有声明、
// 还没有 handler。域在 Declare 阶段判「要不要声明路由节点」必须走
// Decl.HasHTTPFace——直读字段会让 --plan 漏掉路由节点而真实启动装上它
// （计划与执行必须同源）。
func hasHTTPFace(d *api.Decl) bool { return d.HasHTTPFace() }

// hasGRPCChain 判定 gRPC 是否登记了服务端选项工厂（两条口任一即算）。
func hasGRPCChain(d *api.Decl) bool {
	return len(d.GRPCOptionFuncs) > 0 || len(d.GRPCOptionContractFns) > 0
}

// contractFaces 是求值产物：close 是钩子构造的资源的释放函数（停机 Effect 用）。
//
// 「钩子读到的段没被变体改过」的核验不在这里：它只依赖契约数据（补丁前后的
// middleware 克隆），已在 derivePlan 内完成——计划期就把会静默失效的补丁拦下，
// 而不是等资源建出来再回滚。
type contractFaces struct {
	close func() error
}

// resolveContractFaces 求值全部契约钩子并写回 Decl。未声明钩子时返回零值
// contractFaces（不调用、不核验），调用方可以无条件使用返回值的字段。
//
// 交接点：钩子**成功返回**（err == nil）时随返回值交还的 closeFn 立刻进入本函数的
// 批次，之后无论 handler 是否合法、后续钩子是否报错，都由本函数负责释放。
//
// 资源所有权（批次语义）：钩子是**一批**，只有整批成功才把已取得的清理函数
// 一次性交给 faces.close（由停机 Effect / 装配失败的兜底路径兑现）。中途任一
// 钩子失败时，**已成功返回的资源仍由本函数持有并负责释放**——否则先成功的
// 资源会因为下一个钩子报错而失去所有者（既没执行、也没随返回值交出去）。
// 释放期间产生的错误与原始错误用 errors.Join 合并，保证调用方仍能用
// errors.Is 认出钩子返回的原始错误。
func resolveContractFaces(d *api.Decl, cfg *bootstrapv1.BootstrapConfig) (out contractFaces, err error) {
	var faces contractFaces
	if d.HTTPContract == nil && len(d.GRPCOptionContractFns) == 0 {
		return faces, nil
	}
	srv := cfg.GetServer()
	httpMW, grpcMW := srv.GetHttp().GetMiddleware(), srv.GetGrpc().GetMiddleware()
	var closes []func() error
	// 批次所有权：整批成功前，已取得的资源归本函数管。失败时释放并交还零值，
	// 调用方（assemble 的兜底 defer）因此不会拿到一份「部分所有权」的句柄。
	defer func() {
		if err == nil {
			return
		}
		out = contractFaces{}
		if cerr := closeAll(closes); cerr != nil {
			err = errors.Join(err, fmt.Errorf("appkit: close partially-resolved contract hooks: %w", cerr))
		}
	}()
	faces.close = func() error { return closeAll(closes) }

	if fn := d.HTTPContract; fn != nil {
		if d.HTTPHandler != nil {
			return contractFaces{}, fmt.Errorf(
				"appkit: the HTTP face is declared twice (WithHTTP and WithHTTPContract); keep one")
		}
		handler, closeFn, err := fn(httpMW)
		if err != nil {
			return contractFaces{}, fmt.Errorf("appkit: WithHTTPContract: %w", err)
		}
		// **先接管 closeFn，再校验 handler**：钩子成功返回（err == nil）就意味着资源
		// 已经造出来了，交接点在「成功返回」这一刻，不在「handler 合法」那一刻。
		// 反过来排会让 `(nil, closeFn, nil)`（资源建好、接线写错）这条路径把 closeFn
		// 连同拒绝一起丢掉——限流器桶之类就此泄漏，而框架报的是一句「handler is nil」。
		// 钩子自己返回错误时不在本函数所有权内（见文件头的批次语义），故上面的 err 分支
		// 不接管；正常停机序也不受本改动影响。
		if closeFn != nil {
			closes = append(closes, closeFn)
		}
		if handler == nil {
			return contractFaces{}, fmt.Errorf("appkit: WithHTTPContract: handler is nil (declare the face with WithHTTP instead)")
		}
		d.HTTPHandler = handler
	}

	for _, fn := range d.GRPCOptionContractFns {
		opts, closeFn, err := fn(grpcMW)
		if err != nil {
			return contractFaces{}, fmt.Errorf("appkit: WithGRPCOptionsContract: %w", err)
		}
		chain := opts
		d.GRPCOptionFuncs = append(d.GRPCOptionFuncs, func() []grpc.ServerOption { return chain })
		if closeFn != nil {
			closes = append(closes, closeFn)
		}
	}
	return faces, nil
}

// chainSegmentSnapshot 记下「静态链所依据的 middleware 段」（proto.Clone 深拷贝，之后的
// 原地补丁不会改到它）。
//
// 两个用途：① 变体补丁在钩子求值前重放，补丁改了钩子将读的段就是「链按补丁前的值造」；
// ② 冷启动 / 热更合并后加载层时，被钩子读过的那一段不能变。
//
// **逐面记**（httpConsumed / grpcConsumed）：没有钩子的一面由面自己的构造路径在迟后阶段读终值，
// 后加载层改它照常生效。标记不能由「段值是否为 nil」代替：钩子读到 nil 与「根本没有这一面的
// 钩子」是两件事，前者从 nil 变有值仍要拒。
type chainSegmentSnapshot struct {
	http, grpc                 proto.Message
	httpConsumed, grpcConsumed bool
}

// verify 校验变体补丁没有改变「钩子将消费的那一面」的 middleware 段。
//
// 文案不能说「链已经建好了」：预检跑在 derivePlan 内，那一时刻钩子还没求值（计划期
// 无副作用），链并不存在——准确的后果是「链将按补丁前的值造」。
func (s *chainSegmentSnapshot) verify(cfg *bootstrapv1.BootstrapConfig) error {
	srv := cfg.GetServer()
	if s.httpConsumed && !proto.Equal(s.http, srv.GetHttp().GetMiddleware()) {
		return fmt.Errorf("appkit: a build variant patched server.http.middleware, which the HTTP contract hook reads as its middleware chain: " +
			"patches are replayed after the segment was snapshotted, so the chain would be built from the pre-patch value (drop the patch, or build the chain outside the variant)")
	}
	if s.grpcConsumed && !proto.Equal(s.grpc, srv.GetGrpc().GetMiddleware()) {
		return fmt.Errorf("appkit: a build variant patched server.grpc.middleware, which the gRPC contract hook reads as its option chain: " +
			"patches are replayed after the segment was snapshotted, so the chain would be built from the pre-patch value (drop the patch, or build the chain outside the variant)")
	}
	return nil
}

// closeAll 正序释放钩子资源，返回首个错误（限流器等资源的 Close 幂等，启动
// 失败回滚与停机回放共用本函数）。
func closeAll(closes []func() error) error {
	var firstErr error
	for _, c := range closes {
		if e := c(); e != nil && firstErr == nil {
			firstErr = e
		}
	}
	return firstErr
}
