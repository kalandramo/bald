//go:build grpcgw

package bootstrap

import (
	"context"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	gatewaycontract "github.com/kalandramo/bald/transport/gateway/contract"

	"github.com/kalandramo/bald/pkg/appkit/api"

	baldv1 "github.com/kalandramo/bald/example/bald/api/gen"
)

// grpcgw 变体：API 角色让出 gin 面（WithHTTP(nil)），由 grpc-gateway 转码
// 服务 server.http 端口。它接管 std.Standard() 打包的 server.http 段，所以
// v0.64.0 起必须显式授权（同段双声明默认是编译错误，见架构决策目录）——
// 此前靠「声明在 std.Standard() 之后」静默生效。契约 server.http.driver 留空即可。
func init() {
	variantOpts["grpcgw"] = []api.Option{
		api.OnRole(string(RoleApi),
			api.OverrideSegment(api.SegmentServerHTTP, "grpc-gateway 转码面接管 HTTP 端口，替换 gin 面"),
			api.WithHTTP(nil),
			gatewaycontract.HTTPProvider(registerGateway),
		),
	}
}

func registerGateway(ctx context.Context, conn *grpc.ClientConn) (http.Handler, error) {
	mux := runtime.NewServeMux()
	if err := baldv1.RegisterGreetServiceHandler(ctx, mux, conn); err != nil {
		return nil, err
	}
	return mux, nil
}
