// Package health defines health-checking abstractions for the bald framework.
//
// It provides a minimal, composable interface for liveness and readiness probes
// suitable for Kubernetes, load balancers, and orchestration platforms.
//
// Core concepts:
//   - [Status]   — the health state of a component (up / down / unknown).
//   - [Checker]  — a named health-check function returning a [Result].
//   - [Result]   — the outcome of a single check (status + message + details).
//   - [Health]   — an aggregator that runs multiple [Checker]s and produces a
//     combined [Result] with per-check breakdowns.
//
// The [Handler] in this package exposes the aggregated health status as a JSON
// HTTP endpoint suitable for Kubernetes liveness/readiness probes.
//
// Example:
//
//	h := health.New()
//	h.Register("redis", health.PingFunc(redisClient.Ping))
//	h.Register("tcp-db", health.TCP("db.internal:5432", 2*time.Second))
//
//	srv.GET("/healthz", health.NewHandler(h).ServeHTTP)
package health

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

// Status 表示组件的健康状态。
type Status int

const (
	// StatusUnknown 是默认零值，表示尚未检查或检查结果不确定。
	StatusUnknown Status = iota
	// StatusUp 表示组件正常运行。
	StatusUp
	// StatusDown 表示组件不可用。
	StatusDown
)

// String 返回状态的可读字符串。
func (s Status) String() string {
	switch s {
	case StatusUp:
		return "up"
	case StatusDown:
		return "down"
	default:
		return "unknown"
	}
}

// Result 是单次健康检查的结果。
type Result struct {
	// Status 是检查结果状态。
	Status Status `json:"status"`
	// Message 是可选的人类可读消息（例如错误描述）。
	Message string `json:"message,omitempty"`
	// Details 是可选的键值对详情，用于传递额外的检查信息。
	Details map[string]any `json:"details,omitempty"`
}

// Checker 是健康检查的统一接口。
//
// 实现可以是：
//   - [PingFunc] — 任意返回 error 的函数。
//   - [TCPChecker] — TCP 端口拨号检查。
//   - 用户自定义的任何实现了 Check 方法的类型。
type Checker interface {
	// Check 执行健康检查并返回结果。
	//
	// **契约要求：实现必须尊重 ctx**——ctx 到期即返回。框架用超时保证
	// [Health.Check] 按时返回，但无法强制回收忽略 ctx 的实现：那样的
	// Checker 会变成一个滞留 goroutine（见 [Health.Stuck]）。框架的兜底是
	// 不再重入已滞留的名字——同一名字最多一个滞留 goroutine，不会随探测频率累积。
	//
	// 实现应尽快返回，通常使用 ctx 来控制超时。
	Check(ctx context.Context) Result
}

// PingFunc 是返回 error 的简单检查函数，适配为 Checker。
//
// 返回 nil error 表示 StatusUp，返回非 nil error 表示 StatusDown。
type PingFunc func(ctx context.Context) error

// Check 实现 Checker 接口。
func (f PingFunc) Check(ctx context.Context) Result {
	if f == nil {
		return Result{Status: StatusUnknown, Message: "checker is nil"}
	}
	if err := f(ctx); err != nil {
		return Result{Status: StatusDown, Message: err.Error()}
	}
	return Result{Status: StatusUp}
}

// Health 是健康检查聚合器，管理多个命名检查器并聚合结果。
//
// Health 是并发安全的。Register 可在运行时调用（动态添加检查器），
// 但通常在应用初始化阶段完成所有注册。
type Health struct {
	mu       sync.RWMutex
	checkers map[string]Checker
	timeout  time.Duration
	// running 记录每个名字当前的执行数：并发的正常探测各自执行一次（与
	// 改造前语义一致），只有「已超预算仍未返回」的执行才会阻止重入（见 stuck）。
	running map[string]int
	// stuck 记录超预算仍未返回的检查器，供 [Health.Stuck] 暴露，并作为
	// 拒绝对该名字重入的唯一依据。忽略 ctx 的检查器让这次执行永不结束，
	// 标记因此长期有效——后续探测不再为它叠加新 goroutine（否则每次
	// /healthz 泄漏一个）。
	stuck map[string]struct{}
}

// Option 配置 Health 聚合器。
type Option func(*Health)

// WithTimeout 设置每次健康检查的全局超时时间。
// 默认 5 秒。每次 Check 调用时，每个检查器都会被此超时约束。
func WithTimeout(d time.Duration) Option {
	return func(h *Health) { h.timeout = d }
}

// New 创建一个 Health 聚合器实例。
func New(opts ...Option) *Health {
	h := &Health{
		checkers: make(map[string]Checker),
		timeout:  5 * time.Second,
		running:  make(map[string]int),
		stuck:    make(map[string]struct{}),
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// Register 注册或替换一个命名健康检查器。
// 如果 name 已存在，其检查器将被替换。
func (h *Health) Register(name string, c Checker) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checkers[name] = c
}

// Deregister 移除一个命名健康检查器。
// 如果 name 不存在则为空操作。
func (h *Health) Deregister(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.checkers, name)
}

// Check 执行所有已注册的检查器，返回聚合结果。
//
// 聚合规则：
//   - 如果任一检查器返回 StatusDown，整体状态为 StatusDown。
//   - 否则如果任一检查器返回 StatusUnknown，整体状态为 StatusUnknown。
//   - 否则（全部 StatusUp）整体状态为 StatusUp。
//
// 每个检查器在独立的 goroutine 中执行，受 [Health.timeout] 约束。
//
// 超预算仍未返回的检查器按 StatusDown 计入，并由 [Health.Stuck] 暴露；
// 在它真正返回前，对该名字的后续探测不再起新 goroutine（只报 Down 说明原因），
// 因此滞留 goroutine 的数量上界是注册的检查器数，与探测频率无关。正常并发
// 探测不受影响——各探测仍各自执行检查器，与 [Health.timeout] 之外的行为一致。
func (h *Health) Check(ctx context.Context) Result {
	h.mu.RLock()
	names := make([]string, 0, len(h.checkers))
	snapshot := make(map[string]Checker, len(h.checkers))
	for name, c := range h.checkers {
		names = append(names, name)
		snapshot[name] = c
	}
	timeout := h.timeout
	h.mu.RUnlock()

	if len(names) == 0 {
		return Result{Status: StatusUp, Message: "no checkers registered"}
	}

	type checkResult struct {
		name string
		res  Result
	}

	// 为每次 Check 创建带超时的子 context。
	checkCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	resultCh := make(chan checkResult, len(names))
	for _, name := range names {
		c := snapshot[name]
		if !h.claim(name) {
			// 该名字已有一次执行超预算仍未返回：不再叠加 goroutine，直接判
			// 不健康并说明原因（用户据此能区分「检查真的失败」与「检查器卡住」）。
			resultCh <- checkResult{name, Result{
				Status:  StatusDown,
				Message: fmt.Sprintf("checker %q still running from a previous check", name),
			}}
			continue
		}
		go func(n string, c Checker) {
			done := make(chan Result, 1)
			go func() {
				defer h.release(n)
				done <- c.Check(checkCtx)
			}()
			select {
			case res := <-done:
				resultCh <- checkResult{n, res}
			case <-checkCtx.Done():
				h.markStuck(n)
				resultCh <- checkResult{n, Result{
					Status:  StatusDown,
					Message: fmt.Sprintf("checker %q timed out", n),
				}}
			}
		}(name, c)
	}

	overall := StatusUp
	details := make(map[string]any, len(names))
	for i := 0; i < len(names); i++ {
		cr := <-resultCh
		// 使用 map 结构，方便 JSON 序列化
		details[cr.name] = map[string]any{
			"status":  cr.res.Status.String(),
			"message": cr.res.Message,
		}
		// 合并 cr.res.Details
		for k, v := range cr.res.Details {
			details[cr.name].(map[string]any)[k] = v
		}
		if cr.res.Status == StatusDown {
			overall = StatusDown
		} else if cr.res.Status == StatusUnknown && overall != StatusDown {
			overall = StatusUnknown
		}
	}

	return Result{
		Status:  overall,
		Details: details,
	}
}

// Names 返回所有已注册检查器的名称。
func (h *Health) Names() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	names := make([]string, 0, len(h.checkers))
	for name := range h.checkers {
		names = append(names, name)
	}
	return names
}

// Stuck 返回超过检查预算、至今仍未返回的检查器名（升序）。
//
// 这些检查器的 goroutine 由实现自己持有，框架无法强制回收——正常实现应当
// 尊重 ctx 并在到期时返回，本方法暴露的是违约实现。滞留期间该名字不再被
// 重新执行（见 Check），因此每个名字最多滞留一个 goroutine，不随探测频率增长。
//
// 检查器真正返回后，其名字会从这里消失。
func (h *Health) Stuck() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	names := make([]string, 0, len(h.stuck))
	for name := range h.stuck {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// claim 尝试为该名字起一次执行。仅当它已有「超预算仍未返回」的执行时拒绝：
// 那种执行会永久占用 goroutine，再起一个只是把泄漏翻倍（探测频率越高漏得越快）。
// 正常并发探测（HTTP /readyz 与 gRPC 健康轮询共用同一 Health，重叠是结构性的）
// 各自执行一次，与改造前语义一致——不能因为并发就报 Down。
func (h *Health) claim(name string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, stuck := h.stuck[name]; stuck {
		return false
	}
	h.running[name]++
	return true
}

// release 结束一次执行并清掉滞留标记（检查器返回时调用）。计数归零才清
// stuck：一个名字可能同时有「已滞留」与「正常在飞」两次执行，正常那次返回
// 不能替滞留那次销账。
func (h *Health) release(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if n := h.running[name] - 1; n > 0 {
		h.running[name] = n
		return
	}
	delete(h.running, name)
	delete(h.stuck, name)
}

// markStuck 记录某检查器已超预算仍未返回。
func (h *Health) markStuck(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stuck[name] = struct{}{}
}
