package bootstrap

// e2e_ports_test.go 钉住「测试分配的端口就是应用真正监听的端口」。
//
// 背景：testkit.FreeAddr 是「bind :0 → 读端口 → 立刻关闭」。若应用里还有
// `:0` 绑定的服务器，紧接其后的那次 bind 可能拿到刚释放的同一个端口——
// 2026-12-13 的 example 作业就是这么红的：websocket 拿到 http 刚探测释放的
// 39499，http 自己 `bind: address already in use`，启动失败；随后 MCP 的
// 固定 :9092 又留在进程里，把后面 5 条用例连坐。
//
// 修复是让 e2e 里每个面向外的 addr 都由测试显式分配（startRoleEndpoints），
// 进程内不再有 `:0` 绑定。本判据防的是「修复被悄悄走回去」：
//   - 五个面（grpc / http / mcp / sse / websocket）都必须连得上；
//   - 连的必须是测试分配的那个地址——任何一段 env 覆盖失效（比如契约改了
//     字段名或层级），该面就会退回配置里的 ":0"/":9092"，这条当场红。

import (
	"testing"
	"time"

	"github.com/kalandramo/bald/api"
	"github.com/kalandramo/bald/registry/inmemory"
)

func TestStartRole_AllFacesLandOnAssignedPorts(t *testing.T) {
	eps, stop := startRoleEndpoints(t, string(RoleApi), "", api.Registrar(inmemory.New()))
	defer stop()

	for _, face := range []struct{ name, addr string }{
		{"grpc", eps.grpc},
		{"http", eps.http},
		{"mcp", eps.mcp},
		{"sse", eps.sse},
		{"websocket", eps.ws},
	} {
		if face.addr == "" {
			t.Fatalf("%s: 测试没有为这个面分配端口（进程内 `:0` 绑定又回来了？）", face.name)
		}
		if !waitForReady(t, face.addr, 5*time.Second) {
			t.Errorf("%s 面没有绑在测试分配的地址 %s 上——env 覆盖没到达该 server 段，它退回了配置里的地址",
				face.name, face.addr)
		}
	}
}
