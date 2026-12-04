package appkit

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kalandramo/bald/pkg/appkit/api"

	bconf "github.com/kalandramo/bald/bconf"
	"github.com/kalandramo/bald/transport"
	mcpserver "github.com/kalandramo/bald/transport/mcp"
)

// fixedEndpointServer 只改写 Endpoint()，Start/Stop 原样委托给被包装的 MCP server。
// MCP stdio 形态没有监听地址（Endpoint 为空），但 appkit 的 waitForEndpoints
// 要求每个 server 都给出可注册端点；测试用它提供固定地址，不改变生命周期语义。
type fixedEndpointServer struct {
	transport.Server
	endpoint string
}

func (f fixedEndpointServer) Endpoint() string { return f.endpoint }

// cancelObserver 记录自己是否收到 errgroup 的取消信号。
type cancelObserver struct {
	canceled chan struct{}
}

func (c *cancelObserver) Start(ctx context.Context) error {
	<-ctx.Done()
	close(c.canceled)
	return nil
}

func (*cancelObserver) Stop(context.Context) error { return nil }
func (*cancelObserver) Endpoint() string           { return "http://127.0.0.1:19999" }

// TestRun_MCPServeFailureCascades 覆盖 R-1 的编排侧：MCP 的 ServeStdio 失败必须
// 从 Start 非 nil 返回，errgroup 取消 gctx，Run 返回该错误并级联停止其他 server。
// 修复前 MCP Start 恒返回 nil，这条用例会超时（无级联信号）。
func TestRun_MCPServeFailureCascades(t *testing.T) {
	closed, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	orig := os.Stdin
	os.Stdin = closed
	t.Cleanup(func() { os.Stdin = orig })

	mcpSrv := mcpserver.NewServer(mcpserver.WithMCPServeType(mcpserver.ServerTypeStdio))
	peer := &cancelObserver{canceled: make(chan struct{})}

	a := assembleForTest(t, bconf.NewBootstrap(),
		api.WithExtraServerFunc(func(context.Context) (transport.Server, error) {
			return fixedEndpointServer{Server: mcpSrv, endpoint: "http://127.0.0.1:19998"}, nil
		}),
		api.WithExtraServerFunc(func(context.Context) (transport.Server, error) { return peer, nil }),
	)

	ctx := context.Background() // 永不从外部取消：级联只能来自 MCP 的 Start 错误
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "start MCP stdio server") {
			t.Fatalf("Run error = %v, want MCP serve failure", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after MCP serve failure (no cascade signal)")
	}

	select {
	case <-peer.canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("peer server was not cascade-stopped after MCP serve failure")
	}
}
