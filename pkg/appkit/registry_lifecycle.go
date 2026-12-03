// registry_lifecycle.go 收敛服务端点就绪等待、实例构造与注册/反注册生命周期。
package appkit

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/registry"
)

// buildInstance 聚合所有 Server 的 Endpoint 构造 ServiceInstance。
//
// 只收集**可注册**的 endpoint（有 scheme 且 host 含端口）。
// 进程内组件（如 cron 定时调度器）的 `Endpoint()` 返回描述性字符串
// （`cron://scheduler`）——非空但**无端口**，注册中心 `net.SplitHostPort`
// 会直接报错并致**启动失败**。故「非空」不足以过滤，须收紧为「可注册」。
func (a *App) buildInstance() *registry.ServiceInstance {
	var eps []string
	for _, s := range a.servers {
		if ep := s.Endpoint(); ep != "" && registrableEndpoint(ep) {
			eps = append(eps, ep)
		}
	}
	kind := "mixed"
	if len(a.servers) == 1 {
		kind = "single"
	}
	return &registry.ServiceInstance{
		ID:        a.id,
		Name:      a.name,
		Version:   a.version,
		Kind:      kind,
		Metadata:  map[string]string{"scheme": kind},
		Endpoints: eps,
	}
}

// registrableEndpoint 判断 endpoint 是否为可注册地址（host 含端口）。
//
// 注册中心（nacos/etcd 等）对 endpoint 取 `url.Parse(ep).Host` 后调
// `net.SplitHostPort`——无端口的地址（如 `cron://scheduler`）会返回
// "missing port in address" 并中止注册。此处提前过滤，避免把进程内组件的
// 描述性字符串当作服务地址注册。
func registrableEndpoint(ep string) bool {
	u, err := url.Parse(ep)
	if err != nil || u.Host == "" {
		return false
	}
	_, _, err = net.SplitHostPort(u.Host)
	return err == nil
}

// waitForEndpoints 轮询直到所有 server 的 Endpoint 解析出真实端口（非 ":0"），
// 或 ctx 取消/超时。这避免了把 ":0" 这样的未绑定地址注册到服务发现。
// 对于显式绑定固定端口的 server，Endpoint 一开始就非 ":0"，会立即通过。
//
// 上界：调用方 ctx 带截止期时按它计（框架既不缩短调用方给的预算，也不越过它
// 等待——更早的 ctx.Done 仍会立刻结束轮询）；无截止期时用阶段预算
// （= stopTimeout/2，见 phaseBudgetFor）。
func (a *App) waitForEndpoints(ctx context.Context) error {
	const pollInterval = 10 * time.Millisecond
	timeout := phaseBudgetFor(a.stopTimeout)
	if dl, ok := ctx.Deadline(); ok {
		if remain := time.Until(dl); remain > 0 {
			timeout = remain
		}
	}
	deadline := time.Now().Add(timeout)
	for {
		ready := true
		for _, s := range a.servers {
			ep := s.Endpoint()
			// 未启动的 server 返回 "scheme://:0" 或空，视为未就绪。
			if ep == "" || strings.HasSuffix(ep, ":0") {
				ready = false
				break
			}
		}
		if ready {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("appkit: servers not ready within %s (dynamic port not bound)", timeout)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("appkit: wait for endpoints canceled: %w", ctx.Err())
		case <-time.After(pollInterval):
		}
	}
}

// register 将实例注册到服务发现（若有 Registrar）。
func (a *App) register(ctx context.Context) error {
	r := a.registrarValue()
	if r == nil {
		return nil
	}
	return r.Register(ctx, a.buildInstance())
}

// deregister 从服务发现注销实例（优先调用，避免流量打到已停服务）。
func (a *App) deregister(ctx context.Context) error {
	r := a.registrarValue()
	if r == nil {
		return nil
	}
	return r.Deregister(ctx, a.buildInstance())
}

// logDeregister 记录反注册失败：注册中心留有条目 = 流量继续打到已停实例，
// 这正是反注册想避免的事。停机路径不改返回语义（失败不阻断停机），但必须可见。
func logDeregister(ctx context.Context, err error) {
	if err != nil {
		log.Error(ctx, "appkit deregister failed", "error", err)
	}
}
