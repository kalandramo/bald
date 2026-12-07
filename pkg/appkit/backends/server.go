// Package backends 是框架内置后端的面装配（server.http / server.grpc 段）。
//
// 独立成包（而非留在引擎或 std）：它 import 协议适配器 contract 工厂，但
// 不依赖引擎——引擎测试与 std 聚合同时可复用，无 import 环（SEG9-A4：
// 引擎本体不再认识 transport 实现）。
//
// 住在 std 包（组合层）而非引擎的原因（SEG9-A4）：引擎不 import 任何协议
// 适配器实现——「契约段 → transport.Server」的工厂归 transport/{http,grpc}/contract，
// 把它们捆绑成默认声明的是组合层。引擎只见 api.Provider 接口与
// api.StdBackend 标记（httpFaceTakenByProvider 判据）。
//
// 拆成两个面 Provider 的原因：段归属是**整 Provider** 级的末者胜，单一
// Provider 同时声明 server.http + server.grpc 时，第三方转码面想接管 HTTP
// 端口就会把 gRPC 面一起挤掉。拆开后「同端口单面的 grpc-gateway 拓扑」只
// 接管 server.http，gRPC 面留在 std。

package backends

import (
	"context"

	"github.com/kalandramo/bald/transport"

	"github.com/kalandramo/bald/pkg/appkit/api"
	grpccontract "github.com/kalandramo/bald/transport/grpc/contract"
	httpcontract "github.com/kalandramo/bald/transport/http/contract"
)

// StandardHTTPProvider 返回框架内置 HTTP 面 Provider（server.http 段）。
func StandardHTTPProvider() api.Provider { return stdHTTPProvider{} }

// StandardGRPCProvider 返回框架内置 gRPC 面 Provider（server.grpc 段）。
func StandardGRPCProvider() api.Provider { return stdGRPCProvider{} }

// stdHTTPProvider 消费 server.http 段：能力声明（WithHTTP）决定构不构面，
// 契约段驱动地址/TLS。
type stdHTTPProvider struct{}

func (stdHTTPProvider) Segments() []api.SegmentPath { return []api.SegmentPath{api.SegmentServerHTTP} }

// Apply 把自身追加进声明（Provider 即 Option，可直接作为 MustServe 变参项）。
func (stdHTTPProvider) Apply(d *api.Decl) { d.Providers = append(d.Providers, stdHTTPProvider{}) }

// Plan 声明 HTTP 服务器节点：迟后阶段（PhaseServe）——业务 BeforeStart 钩子
// 之后构造，handler 消费业务建好的运行期资源。
//
// 保持 Opaque：server 段只声明地址/TLS/driver，真正装进去的 REST 路由由
// WithHTTP 的 handler 承载，计划看不见；这里的逃逸舱是诚实标记而非待办
// （生成式路由见设计 Q5）。
func (stdHTTPProvider) Plan(context.Context, api.PlanScope) ([]api.Node, error) {
	return []api.Node{{
		Key:      "server.http",
		Kind:     "server",
		Segments: []string{"server.http"},
		Phase:    api.PhaseServe,
		Reload:   api.ReloadStatic,
		Opaque:   true,
		Origin:   api.OriginStd,
	}}, nil
}

// Build 按能力声明构造 HTTP 服务器。
//
// 健康检查默认装配在此落地：探针包在业务 handler 外层（协议实现不注册任何
// 框架路由），见《Bald 健康检查装配设计》。
func (stdHTTPProvider) Build(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
	d := s.Decl
	if d.HTTPHandler == nil {
		return api.Products{}, nil, nil // 无 HTTP 能力声明：跳过构造
	}
	handler := d.HTTPHandler
	if d.Health != nil {
		handler = api.WithProbes(handler, d.Health, d.ProbeLive.Value(), d.ProbeReady.Value())
	}
	// 探针包装在词汇层（api.WithProbes），契约段→实现的映射在 transport/http/contract。
	srv, closer, err := httpcontract.Provider(
		httpcontract.WithHandler(handler))(ctx, s.Config.GetServer())
	if err != nil {
		return api.Products{}, nil, err
	}
	var cleanup api.Cleanup
	if closer != nil {
		cleanup = func(context.Context) error { closer(); return nil }
	}
	return serverProducts(srv), cleanup, nil
}

// StdDefault 标记内置后端（api.StdBackend）：引擎的段归属判定据此区分
// 「std 默认」与「用户接管」，跨包成立（旧类型断言随搬家失效）。
func (stdHTTPProvider) StdDefault() bool { return true }

// stdGRPCProvider 消费 server.grpc 段：能力声明（WithGRPC/WithGRPCOptions）
// 决定构不构面，契约段驱动地址/TLS/reflection。
type stdGRPCProvider struct{}

func (stdGRPCProvider) Segments() []api.SegmentPath { return []api.SegmentPath{api.SegmentServerGRPC} }

// Apply 把自身追加进声明（Provider 即 Option）。
func (stdGRPCProvider) Apply(d *api.Decl) { d.Providers = append(d.Providers, stdGRPCProvider{}) }

// Plan 声明 gRPC 服务器节点（与 HTTP 面同阶段；节点序由 Priority/Key 决定，
// gRPC 排在 HTTP 前以保持既有的服务器列表序与停机聚合序）。
func (stdGRPCProvider) Plan(context.Context, api.PlanScope) ([]api.Node, error) {
	return []api.Node{{
		Key:      "server.grpc",
		Kind:     "server",
		Segments: []string{"server.grpc"},
		Phase:    api.PhaseServe,
		Priority: -1,
		Reload:   api.ReloadStatic,
		Opaque:   true,
		Origin:   api.OriginStd,
	}}, nil
}

// Build 按能力声明构造 gRPC 服务器：service 注册 + 选项工厂（按登记顺序）+
// 健康状态。
func (stdGRPCProvider) Build(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
	d := s.Decl
	if d.GRPCRegister == nil {
		return api.Products{}, nil, nil // 无 gRPC 能力声明：跳过构造
	}
	grpcOpts := []grpccontract.Option{
		grpccontract.WithRegister(d.GRPCRegister),
	}
	// 工厂在 server 构造时逐个求值（见 grpccontract.Provider），彼时
	// 业务 beforeStart 已建好认证器；登记顺序即最终链序。
	for _, fn := range d.GRPCOptionFuncs {
		grpcOpts = append(grpcOpts, grpccontract.WithUnaryFunc(fn))
	}
	if d.Health != nil {
		grpcOpts = append(grpcOpts, grpccontract.WithHealth(d.Health, d.HealthPoll.Value()))
	}
	srv, closer, err := grpccontract.Provider(grpcOpts...)(ctx, s.Config.GetServer())
	if err != nil {
		return api.Products{}, nil, err
	}
	var cleanup api.Cleanup
	if closer != nil {
		cleanup = func(context.Context) error { closer(); return nil }
	}
	return serverProducts(srv), cleanup, nil
}

// StdDefault 标记内置后端（见 stdHTTPProvider.StdDefault）。
func (stdGRPCProvider) StdDefault() bool { return true }

// serverProducts 把单个服务器产物包成 Products 的一条服务器条目（引擎
// storeServerProduct 按值类型并入服务器列表；nil server = 未声明能力，
// 零值 Products 即跳过）。
func serverProducts(srv transport.Server) api.Products {
	return api.NewProducts(api.ServersProduct(srv))
}
