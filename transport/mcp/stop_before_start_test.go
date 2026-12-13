package mcp

// stop_before_start_test.go 钉住「取消先于绑定」的所有权归属。
//
// appkit 的启动失败路径是 cancel → stopAll → 等 Start 收敛（appkit.go：
// abortStartup 里的 g.Wait）。于是 Stop 完全可能先于 Start 完成监听到达：
// 那一刻 started 还是 false，Stop 只打一句 already stopped 就返回。若 Start
// 随后绑定了端口却不自己关，监听器就留在了进程里——同端口的下一次启动
// （下一个用例、或进程内的重试）全部 bind: address already in use。
//
// 这条不是理论：2026-12-13 的 example 作业就是这样级联红的——HTTP 面端口
// 被抢导致一次启动失败，MCP 的 :9092 留在进程里，后面 5 条用例连坐。

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

// freeTCPAddr 取一个空闲的 127.0.0.1 地址（探测即关闭）。
//
// 本用例里「探测到关闭」与「Start 绑定」之间没有第三个 bind 竞争者（同进程
// 只有这两个动作），所以不复现 testkit.FreeAddr 的那个窗口问题。
func freeTCPAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}

// TestServer_StopBeforeStartLeavesNoListener：Stop 先到、Start 后，Start 必须
// 自己把已绑定的监听器关掉再返回。
//
// 判据取「端口可再次 bind」，而不是查内部字段：这是外部可观察的后果，也正是
// 失败时会以 bind: address already in use 显形的那个后果。
func TestServer_StopBeforeStartLeavesNoListener(t *testing.T) {
	addr := freeTCPAddr(t)

	srv := NewServer(
		WithMCPServeType(ServerTypeHTTP),
		WithMCPServeAddress(addr),
	)
	// 1) 停机先到（appkit 先 cancel 再 stopAll 的形状）。
	require.NoError(t, srv.Stop(context.Background()))

	// 2) Start 拿到的是已取消的 ctx（同一个形状）。
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.NoError(t, srv.Start(ctx))

	// 3) 监听器必须已经释放。
	ln, err := net.Listen("tcp", addr)
	require.NoError(t, err, "Start 在 Stop 之后绑定，必须自己关掉监听器（否则端口留在进程里）")
	require.NoError(t, ln.Close())
}