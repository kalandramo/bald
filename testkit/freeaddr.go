// Package testkit 提供跨项目复用的测试工具（见 docs/devel/zh-CN/测试工具设计.md）。
//
// freeAddr 供新 e2e 直接 import。
package testkit

import (
	"net"
	"testing"
)

// FreeAddr 分配一个当前空闲的 TCP 端口，返回 "127.0.0.1:port"。
//
// 用途：「先拿地址、再启动监听」的 e2e 场景。典型坑是 GatewayServer 的后端
// gRPC 地址不能用 ":0"（转码转发时无从得知真实端口），必须用确定端口。
//
// 做法：监听 :0 拿到内核分配的端口后立刻关闭，再用该端口。这不是 100% 可靠
// （两次调用间端口可能被抢占），但对测试足够，且比硬编码端口安全得多。
//
// 若被测应用**自己**还会做 ":0" 绑定（示例契约里 sse / websocket 就是
// 127.0.0.1:0），探测到的端口有概率立刻被那次 bind 拿走——2026-12-13 的
// example 作业实测：websocket 抢到 http 刚探测释放的 39499，http 自己
// `bind: address already in use` 启动失败。所以 e2e 的正确用法是「每个面向外的
// addr 都显式分配」，别让应用内部还留着 ":0" 竞争者（范式见 _example/bald 的
// assignPortEnv）。
//
// 带 127.0.0.1 是刻意的：裸 ":port" 会被 gRPC 客户端解析成 [::1]:port（IPv6），
// 与监听在 IPv4 的服务不匹配，导致 "connection refused"。
// listen 抽成变量以便注入监听失败（资源耗尽等环境分支 otherwise 无法稳定触达）。
var listen = net.Listen

func FreeAddr(tb testing.TB) string {
	tb.Helper()
	ln, err := listen("tcp", "127.0.0.1:0")
	if err != nil {
		tb.Fatalf("testkit.FreeAddr: listen 127.0.0.1:0: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}
