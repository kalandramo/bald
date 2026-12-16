package mcp

import (
	"context"
	"net"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

// TestServer_StartBlocksUntilContextCanceled 钉住 transport.Server 契约：
// 传入可取消 ctx 时 Start 必须阻塞到 ctx 取消或 Serve 结束，而不是绑定完端口
// 就返回 nil——后者让 appkit 的 errgroup 失去级联停机的信号（R-1）。
func TestServer_StartBlocksUntilContextCanceled(t *testing.T) {
	srv := NewServer(
		WithMCPServeType(ServerTypeHTTP),
		WithMCPServeAddress("127.0.0.1:0"),
	)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	startErr := make(chan error, 1)
	go func() { startErr <- srv.Start(ctx) }()

	require.Eventually(t, func() bool { return srv.Endpoint() != "" },
		time.Second, 5*time.Millisecond, "endpoint must be bound before Start blocks")

	select {
	case err := <-startErr:
		t.Fatalf("Start returned before ctx cancellation: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	cancel()
	select {
	case err := <-startErr:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not return after ctx cancellation")
	}
	require.NoError(t, srv.Stop(context.Background()))
}

// TestServer_CancelWhileStopWaitsForLock 钉住 appkit Stop 与 Start 取消收尾
// 并发时的所有权：Stop 抢到 CAS 后等待状态锁，Start 仍须同步释放端口，
// 且这次主动 Close 不能被 Serve 误记为外部故障。
func TestServer_CancelWhileStopWaitsForLock(t *testing.T) {
	for _, kind := range []ServerType{ServerTypeHTTP, ServerTypeSSE} {
		t.Run(string(kind), func(t *testing.T) {
			srv := NewServer(WithMCPServeType(kind), WithMCPServeAddress("127.0.0.1:0"))
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			startErr := make(chan error, 1)
			go func() { startErr <- srv.Start(ctx) }()
			require.Eventually(t, func() bool { return srv.started.Load() }, time.Second, time.Millisecond)
			endpoint, err := url.Parse(srv.Endpoint())
			require.NoError(t, err)

			// 让 Stop 在抢到关闭权之后、调用 Shutdown 之前停住。
			srv.mu.RLock()
			locked := true
			defer func() {
				if locked {
					srv.mu.RUnlock()
				}
			}()
			stopErr := make(chan error, 1)
			go func() { stopErr <- srv.Stop(t.Context()) }()
			require.Eventually(t, func() bool { return !srv.started.Load() }, time.Second, time.Millisecond)
			cancel()
			select {
			case err := <-startErr:
				require.NoError(t, err)
			case <-time.After(time.Second):
				t.Fatal("Start cancellation waited for the concurrent Stop")
			}

			// 此时 Shutdown 尚未开始：只能由 Start 的清理路径标记并关闭。
			require.True(t, srv.lnClosedByStop.Load(), "Start must identify its own listener closure")
			probe, err := net.DialTimeout("tcp", endpoint.Host, 100*time.Millisecond)
			if err == nil {
				_ = probe.Close()
				t.Fatal("listener remained reachable after Start returned")
			}
			srv.mu.RUnlock()
			locked = false
			select {
			case err := <-stopErr:
				require.NoError(t, err)
			case <-time.After(time.Second):
				t.Fatal("Stop did not finish after releasing the state lock")
			}
		})
	}
}

// TestServer_ServeErrorSurfacesOnStartAndCancelsErrgroup 覆盖 R-1 的核心缺口：
// Serve 失败必须从 Start 返回，并经由 errgroup 取消其余 server，而不是只写进
// s.err 等 Stop 才读。listener 由外部关闭模拟"已监听但服务实际死亡"。
func TestServer_ServeErrorSurfacesOnStartAndCancelsErrgroup(t *testing.T) {
	srv := NewServer(
		WithMCPServeType(ServerTypeHTTP),
		WithMCPServeAddress("127.0.0.1:0"),
	)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	g, gctx := errgroup.WithContext(ctx)
	startErr := make(chan error, 1)
	g.Go(func() error {
		err := srv.Start(gctx)
		startErr <- err
		return err
	})

	peerCanceled := make(chan struct{})
	g.Go(func() error {
		<-gctx.Done()
		close(peerCanceled)
		return nil
	})

	require.Eventually(t, func() bool { return srv.Endpoint() != "" },
		time.Second, 5*time.Millisecond, "endpoint must be bound before failure")

	srv.mu.RLock()
	ln := srv.ln
	srv.mu.RUnlock()
	require.NotNil(t, ln)
	require.NoError(t, ln.Close())

	select {
	case err := <-startErr:
		require.Error(t, err)
		require.True(t, strings.Contains(err.Error(), "serve MCP"), "unexpected error: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not surface the Serve error")
	}

	select {
	case <-peerCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("errgroup peer was not canceled by MCP Start failure")
	}

	cancel()
	_ = g.Wait()
	_ = srv.Stop(context.Background())
}
