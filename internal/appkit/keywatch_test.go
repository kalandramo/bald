package appkit

import (
	"context"
	"encoding/json"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kalandramo/bald/bootstrap/config"

	"github.com/kalandramo/bald/api"
)

// kwMemSource 内存 RemoteSource（同 config module 测试模式），用于驱动远程变更。
type kwMemSource struct {
	mu      sync.Mutex
	data    []byte
	format  string
	watchCh chan struct{}
}

func newKWSource(data string) *kwMemSource {
	return &kwMemSource{data: []byte(data), format: "yaml", watchCh: make(chan struct{}, 1)}
}

func (s *kwMemSource) Read(context.Context) ([]byte, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data, s.format, nil
}

func (s *kwMemSource) Watch(_ context.Context, onChange func([]byte, string)) error {
	go func() {
		for range s.watchCh {
			s.mu.Lock()
			d, f := s.data, s.format
			s.mu.Unlock()
			onChange(d, f)
		}
	}()
	return nil
}

func (s *kwMemSource) update(data string) {
	s.mu.Lock()
	s.data = []byte(data)
	s.mu.Unlock()
	select {
	case s.watchCh <- struct{}{}:
	default:
	}
}

// kwEvent 记录一次 key 触发。
type kwEvent struct{ old, new string }

// kwCollector 收集触发事件（线程安全，测试等待用）。
type kwCollector struct {
	mu     sync.Mutex
	events []kwEvent
}

func (c *kwCollector) record(old, new string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, kwEvent{old, new})
}

func (c *kwCollector) snapshot() []kwEvent {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]kwEvent(nil), c.events...)
}

func (c *kwCollector) waitN(t *testing.T, n int, timeout time.Duration) []kwEvent {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if evs := c.snapshot(); len(evs) >= n {
			return evs
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("wait %d events timeout, got %v", n, c.snapshot())
	return nil
}

// TestOnKeyChange_TriggersOnDiff 契约：key 值变化触发，old/new 正确。
func TestOnKeyChange_TriggersOnDiff(t *testing.T) {
	src := newKWSource("http:\n  addr: \":8080\"\n")
	col := &kwCollector{}
	app := NewApp(
		api.RemoteConfig(src),
		onKeyChangeOpt("http.addr", col.record),
	)
	if err := app.loadConfig(); err != nil {
		t.Fatalf("loadConfig: %v", err)
	}

	src.update("http:\n  addr: \":9090\"\n")
	evs := col.waitN(t, 1, 2*time.Second)
	if len(evs) != 1 || evs[0].old != ":8080" || evs[0].new != ":9090" {
		t.Fatalf("events = %v, want [{:8080 :9090}]", evs)
	}
}

// TestOnKeyChange_NoTriggerOnSame 契约：同值刷新不触发（增量语义核心）。
func TestOnKeyChange_NoTriggerOnSame(t *testing.T) {
	src := newKWSource("http:\n  addr: \":8080\"\n")
	col := &kwCollector{}
	app := NewApp(
		api.RemoteConfig(src),
		onKeyChangeOpt("http.addr", col.record),
	)
	if err := app.loadConfig(); err != nil {
		t.Fatalf("loadConfig: %v", err)
	}

	// 变更文件但 addr 值不变（新增其他 key）。
	src.update("http:\n  addr: \":8080\"\n  timeout: \"5s\"\n")
	time.Sleep(300 * time.Millisecond) // 给分发留窗口
	if evs := col.snapshot(); len(evs) != 0 {
		t.Fatalf("same value must not trigger, got %v", evs)
	}
}

// TestOnKeyChange_MultipleKeys 独立订阅：变更 keyB 不波及 keyA 的 watcher。
func TestOnKeyChange_MultipleKeys(t *testing.T) {
	src := newKWSource("http:\n  addr: \":8080\"\ngrpc:\n  addr: \":9080\"\n")
	colA, colB := &kwCollector{}, &kwCollector{}
	app := NewApp(
		api.RemoteConfig(src),
		onKeyChangeOpt("http.addr", colA.record),
		onKeyChangeOpt("grpc.addr", colB.record),
	)
	if err := app.loadConfig(); err != nil {
		t.Fatalf("loadConfig: %v", err)
	}

	src.update("http:\n  addr: \":8081\"\ngrpc:\n  addr: \":9080\"\n") // 仅 http.addr 变
	colA.waitN(t, 1, 2*time.Second)
	if evs := colB.snapshot(); len(evs) != 0 {
		t.Fatalf("grpc.addr watcher must not fire, got %v", evs)
	}
}

// TestOnKeyChange_WithUserOnChange 契约：全量 OnConfigChange 与 key 订阅共存
// （先全量后分发），全量行为不受影响。
func TestOnKeyChange_WithUserOnChange(t *testing.T) {
	src := newKWSource("http:\n  addr: \":8080\"\n")
	col := &kwCollector{}
	fullRuns := 0
	var mu sync.Mutex
	app := NewApp(
		api.RemoteConfig(src),
		onKeyChangeOpt("http.addr", col.record),
		api.OnConfigChange(func(map[string]any) {
			mu.Lock()
			fullRuns++
			mu.Unlock()
		}),
	)
	if err := app.loadConfig(); err != nil {
		t.Fatalf("loadConfig: %v", err)
	}

	src.update("http:\n  addr: \":9090\"\n")
	col.waitN(t, 1, 2*time.Second)
	mu.Lock()
	runs := fullRuns
	mu.Unlock()
	if runs != 1 {
		t.Fatalf("user OnChange runs = %d, want 1", runs)
	}
}

// TestOnKeyChange_MultiUpdate 契约：连续多次变更按序分发，每次 old 是上次新值。
func TestOnKeyChange_MultiUpdate(t *testing.T) {
	src := newKWSource("http:\n  addr: \":8080\"\n")
	col := &kwCollector{}
	app := NewApp(
		api.RemoteConfig(src),
		onKeyChangeOpt("http.addr", col.record),
	)
	if err := app.loadConfig(); err != nil {
		t.Fatalf("loadConfig: %v", err)
	}

	src.update("http:\n  addr: \":9090\"\n")
	col.waitN(t, 1, 2*time.Second)
	src.update("http:\n  addr: \":7070\"\n")
	evs := col.waitN(t, 2, 2*time.Second)
	if evs[1].old != ":9090" || evs[1].new != ":7070" {
		t.Fatalf("second event = %+v, want old=:9090 new=:7070", evs[1])
	}
}

// TestKeyWatchDispatch_ReentrantSubscriptionNoDeadlock 回调重入订阅面不得死锁：
// dispatchKeyWatch 此前持 keyWatchMu 调 fn——回调里触碰任何持同一把锁的订阅面
// （armKeyWatchers）就在 Unlock 上自死锁，config 变更分发链永久挂起。修复后
// 状态提交在锁内完成、分发在锁外进行。
func TestKeyWatchDispatch_ReentrantSubscriptionNoDeadlock(t *testing.T) {
	src := newKWSource("http:\n  addr: \":8080\"\n")
	var app *App
	reentered := make(chan struct{}, 1)
	app = NewApp(
		api.RemoteConfig(src),
		onKeyChangeOpt("http.addr", func(old, new string) {
			app.armKeyWatchers() // 重入订阅面（修复前与 dispatchKeyWatch 的锁自死锁）
			select {
			case reentered <- struct{}{}:
			default:
			}
		}),
	)
	if err := app.loadConfig(); err != nil {
		t.Fatalf("loadConfig: %v", err)
	}

	src.update("http:\n  addr: \":9090\"\n")
	select {
	case <-reentered:
	case <-time.After(2 * time.Second):
		t.Fatal("回调未在 2s 内返回（重入死锁）")
	}
}

// TestKeyWatchDispatch_ReArmMidDispatch_NoDupNoMiss per-fire 复核语义：回调里
// 重入 armKeyWatchers 后再来的变更要恰好触发一次（重置基线不丢触发、不双触发）。
func TestKeyWatchDispatch_ReArmMidDispatch_NoDupNoMiss(t *testing.T) {
	src := newKWSource("http:\n  addr: \":8080\"\n")
	col := &kwCollector{}
	var app *App
	app = NewApp(
		api.RemoteConfig(src),
		onKeyChangeOpt("http.addr", func(old, new string) {
			app.armKeyWatchers() // 重入：基线重置为当前值（== 本次 new，notifyMu 串行下收敛）
			col.record(old, new)
		}),
	)
	if err := app.loadConfig(); err != nil {
		t.Fatalf("loadConfig: %v", err)
	}

	src.update("http:\n  addr: \":9090\"\n")
	col.waitN(t, 1, 2*time.Second)
	src.update("http:\n  addr: \":7070\"\n")
	evs := col.waitN(t, 2, 2*time.Second)
	if len(evs) != 2 || evs[0].old != ":8080" || evs[0].new != ":9090" || evs[1].old != ":9090" || evs[1].new != ":7070" {
		t.Fatalf("events = %+v, want [{:8080 :9090} {:9090 :7070}]（恰好一次、无陈旧）", evs)
	}
}

func TestKeyWatchDispatch_NilAndDuplicateCallbacks(t *testing.T) {
	doc, err := json.Marshal(map[string]any{"k": "1"})
	if err != nil {
		t.Fatal(err)
	}
	st, err := config.Load(config.Options{
		Name:   "kw-nil-duplicate",
		Layers: []config.Layer{{Name: "fixture", Reader: benchConfigReader{data: doc}, Format: "json"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	var callbacks atomic.Int32
	a := &App{cfg: appConfig{store: st}}
	a.keyWatch.watchers = []keyWatcher{
		{key: "k", armed: true, last: "0", fn: func(old, new string) {
			if old != "0" || new != "1" {
				t.Errorf("first callback = (%q, %q), want (0, 1)", old, new)
			}
			callbacks.Add(1)
		}},
		{key: "k", armed: true, last: "0"}, // nil callback must not panic or steal the duplicate event
		{key: "k", armed: true, last: "0", fn: func(old, new string) {
			if old != "0" || new != "1" {
				t.Errorf("duplicate callback = (%q, %q), want (0, 1)", old, new)
			}
			callbacks.Add(1)
		}},
	}
	a.dispatchKeyWatch()
	if got := callbacks.Load(); got != 2 {
		t.Fatalf("callbacks = %d, want 2", got)
	}
	for i, w := range a.keyWatch.watchers {
		if w.last != "1" {
			t.Errorf("watcher %d last = %q, want 1", i, w.last)
		}
	}
}

// dispatchMu 显式保证——直接并发调 dispatchKeyWatch（模拟上游不再持
// notifyMu 跨回调的场景），回调绝不交错。
func TestDispatchKeyWatch_SerializedInLayer(t *testing.T) {
	doc, err := json.Marshal(map[string]any{"k": "1"})
	if err != nil {
		t.Fatal(err)
	}
	st, err := config.Load(config.Options{
		Name:   "kw-serial",
		Layers: []config.Layer{{Name: "fixture", Reader: benchConfigReader{data: doc}, Format: "json"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	var inside, maxInside atomic.Int32
	a := &App{cfg: appConfig{store: st}}
	a.keyWatch.watchers = []keyWatcher{{key: "k", armed: true, last: "0", fn: func(old, new string) {
		cur := inside.Add(1)
		for {
			m := maxInside.Load()
			if cur <= m || maxInside.CompareAndSwap(m, cur) {
				break
			}
		}
		runtime.Gosched()
		inside.Add(-1)
	}}}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a.dispatchKeyWatch()
		}()
	}
	wg.Wait()
	// 首轮回灌 last 后其余轮 no-op——并发下至多一轮 fire；判据是「从不交叠」。
	if n := maxInside.Load(); n > 1 {
		t.Fatalf("并发 dispatch 交错：max inside = %d, want <=1（dispatchMu 串行化失效）", n)
	}
	if inside.Load() != 0 {
		t.Fatalf("回调泄漏计数 inside = %d, want 0", inside.Load())
	}
}
