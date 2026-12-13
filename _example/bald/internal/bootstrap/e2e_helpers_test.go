// 端到端测试的启动辅助（两种构建形态共用：默认 gin 面与 -tags grpcgw 的
// 转码面）。
package bootstrap

import (
	"context"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/pflag"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/kalandramo/bald/api"
	"github.com/kalandramo/bald/internal/appkit"
	"github.com/kalandramo/bald/registry/inmemory"
	"github.com/kalandramo/bald/testkit"

	baldv1 "github.com/kalandramo/bald/example/bald/api/gen"
)

func startRole(t *testing.T, role string) (grpcAddr, httpAddr string, stop func()) {
	t.Helper()
	return startRoleWithConfig(t, role, "")
}

// startRoleWithConfig 与 startRole 同构，额外接受一份契约文件覆盖
// （api.ConfigFile 追加在 Options(role) 之后：同名单值字段末者胜）；
// cfg 为空则用角色自己的 configs/<app>-<role>.yaml。
func startRoleWithConfig(t *testing.T, role, cfg string) (grpcAddr, httpAddr string, stop func()) {
	t.Helper()
	// 这批端到端断的是绑定/路由/限流/发现接线，不是某个后端的语义，所以把注册
	// 中心显式钉回进程内实例（末者胜）。-tags nacos 的构建里装配本会按契约接真
	// nacos，那是 [TestNacosAssemblyRegistersIntoBackend] 专门判的事；把每条用例
	// 都变成「要一个活的 nacos」既测错了对象，也让共用本机 nacos 的用例互相留残渣。
	// 后端语义本身由 discovery_registry_e2e_test.go 那三条按契约段构造的用例覆盖。
	return startRoleWithOptions(t, role, cfg, api.Registrar(inmemory.New()))
}

// startRoleWithOptions 是上面两个入口的共同实现，追加一个覆盖项
// （ConfigFile 之后，同名单值字段末者胜）；extra 为 nil 表示**不覆盖**，
// 按 Options(role) 的实际构建形态装配。
//
// 为什么要「不覆盖」这条腿：注册中心到底按不按契约接后端，只有在不钉显式实例
// 时才判得出来——钉一次，该构建形态的后端接线就再没有用例覆盖（§7.10 的空洞
// 正是这样形成的）。
func startRoleWithOptions(t *testing.T, role, cfg string, extra api.Option) (grpcAddr, httpAddr string, stop func()) {
	t.Helper()
	eps, stop := startRoleEndpoints(t, role, cfg, extra)
	return eps.grpc, eps.http, stop
}

// assignPortEnv 把 role 里每个**面向外**的监听地址显式钉在 env 层，返回分配结果。
//
// 为什么必须覆盖全部面：testkit.FreeAddr 是「bind :0 → 读端口 → 立刻关闭」，
// 而示例契约里 sse / websocket 写的是 127.0.0.1:0。进程内任何一次 ":0" bind
// 都可能拿到刚释放的那个端口——2026-12-13 的 example 作业实测：websocket 拿到
// http 刚探测释放的 39499，http 自己 bind: address already in use 启动失败。
// 所以凡是 e2e 起应用，就把所有面向外的面都分配掉，进程内不留竞争者。
// 带 127.0.0.1 避免客户端把裸 ":port" 解析成 IPv6。
func assignPortEnv(t *testing.T, role string) roleEndpoints {
	t.Helper()
	eps := roleEndpoints{grpc: testkit.FreeAddr(t)}
	t.Setenv("BALD_DEMO_SERVER_GRPC_ADDR", eps.grpc)
	if Role(role) == RoleApi {
		eps.http = testkit.FreeAddr(t)
		t.Setenv("BALD_DEMO_SERVER_HTTP_ADDR", eps.http)
		eps.mcp = testkit.FreeAddr(t)
		t.Setenv("BALD_DEMO_SERVER_MCP_ADDRESS", eps.mcp)
		eps.sse = testkit.FreeAddr(t)
		t.Setenv("BALD_DEMO_SERVER_SSE_ADDR", eps.sse)
		eps.ws = testkit.FreeAddr(t)
		t.Setenv("BALD_DEMO_SERVER_WEBSOCKET_ADDR", eps.ws)
	}
	return eps
}

// roleEndpoints 记录测试**显式分配**给各面向外面的地址（worker 角色只用到 grpc）。
type roleEndpoints struct {
	grpc, http, mcp, sse, ws string
}

// startRoleEndpoints 是真正的启动实现，额外把分配的五个面地址交给调用方。
//
// 端口所有权：面向外的每个面都必须由测试显式分配，**进程内不允许残留 ":0"
// 绑定**。理由不是洁癖——testkit.FreeAddr 是「bind :0 → 读端口 → 立刻关闭」，
// 而紧接其后的任何一次 ":0" bind 都可能拿到刚释放的那个端口：2026-12-13 的
// example 作业实测 websocket 拿到 http 刚探测释放的 39499，http 自己
// `bind: address already in use` 启动失败，随后 MCP 的 :9092 留在进程里把
// 后面 5 条用例连坐。把 mcp / sse / websocket 也显式分配之后，进程内没有
// 竞争者，这个窗口在本套件里就不存在了。
//
// 判据：TestStartRole_AllFacesLandOnAssignedPorts（五个面必须都连得上，
// 且就是分配的地址——哪一段 env 覆盖失效，那条当场红）。
func startRoleEndpoints(t *testing.T, role, cfg string, extra api.Option) (eps roleEndpoints, stop func()) {
	t.Helper()

	t.Chdir(filepath.Join("..", ".."))

	oldFlags := pflag.CommandLine
	pflag.CommandLine = pflag.NewFlagSet("e2e", pflag.ContinueOnError)
	defer func() { pflag.CommandLine = oldFlags }()

	eps = assignPortEnv(t, role)
	// 业务值同样钉在 env 层：-tags nacos 构建带配置中心源层，那份 dataID 里的
	// biz.greet.greeting 会真实进到 Settings()——这里断的是接线，不是「本机正好
	// 连着的那个 nacos 里写了什么」。env 在声明式源之上（优先级 flag > env >
	// 本地文件 > 源层 > 远程桥），所以这一钉对两种构建形态都成立；无 tag 时它等于
	// 域内默认值，断言文案不变。
	t.Setenv("BALD_DEMO_BIZ_GREET_GREETING", "hello")

	opts := Options(Role(role))
	if cfg != "" {
		opts = append(opts, api.ConfigFile(cfg))
	}
	if extra != nil {
		opts = append(opts, extra)
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- appkit.Serve(ctx, opts...) }()

	stop = func() {
		cancel()
		select {
		case <-errCh:
		case <-time.After(10 * time.Second):
			t.Error("app did not stop within timeout")
		}
	}

	if !waitForReady(t, eps.grpc, 5*time.Second) {
		var runErr error
		select {
		case runErr = <-errCh:
		default:
		}
		cancel()
		t.Fatalf("gRPC server not ready at %s; app.Run err = %v", eps.grpc, runErr)
	}
	if eps.http != "" && !waitForReady(t, eps.http, 5*time.Second) {
		cancel()
		t.Fatalf("HTTP face not ready at %s", eps.http)
	}
	return eps, stop
}

func startApp(t *testing.T) (grpcAddr, httpAddr string, stop func()) {
	t.Helper()
	return startRole(t, string(RoleApi))
}

func waitForReady(t *testing.T, addr string, timeout time.Duration) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = c.Close()
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

func newClient(t *testing.T, target string) baldv1.GreetServiceClient {
	t.Helper()
	target = strings.TrimPrefix(target, "grpc://")
	target = strings.TrimPrefix(target, "http://")

	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return baldv1.NewGreetServiceClient(conn)
}
