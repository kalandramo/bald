package appkit

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// stubbornServer 是「忽略 ctx」的反契约 server：Stop 只在测试释放后返回。
type stubbornServer struct {
	entered chan struct{}
	release chan struct{}
	once    bool
}

func (s *stubbornServer) Start(ctx context.Context) error {
	<-ctx.Done()
	return nil
}

func (s *stubbornServer) Stop(context.Context) error {
	if !s.once {
		s.once = true
		close(s.entered)
	}
	<-s.release
	return nil
}

func (*stubbornServer) Endpoint() string { return "" }

// TestStopAll_StubbornServerCannotBlockLaterPhases 钉 R-5 关闭判据第一条：
// 自定义 server 忽略 stopCtx 时，stopAll 必须在 stopTimeout 内返回，阶段
// 3（AfterStop）/4（Dispose）/5（deferred cleanup）仍执行。
func TestStopAll_StubbornServerCannotBlockLaterPhases(t *testing.T) {
	rec := &stopRecorder{}
	srv := &stubbornServer{entered: make(chan struct{}), release: make(chan struct{})}
	app := NewApp(
		api.Servers(srv),
		componentsOpt(&orderComp{rec: rec}),
		deferredEffectOpt("r5:cleanup", func(context.Context) error {
			rec.add("deferred.undo")
			return nil
		}),
		api.AfterStop(func(context.Context) error {
			rec.add("afterStop")
			return nil
		}),
		api.StopTimeout(60*time.Millisecond),
		effectTimeoutOpt(2*time.Second),    // 放宽阶段 5 单条预算，避免高负载调度假红
		componentTimeoutOpt(2*time.Second), // 同上：阶段 4 Dispose 不因调度迟到被跳过
	)
	// 直接调 stopAll 绕过了 Run，需先让组件进入 started 列表，阶段 4 才会 Dispose。
	if err := app.startComponents(context.Background()); err != nil {
		t.Fatalf("start components: %v", err)
	}

	start := time.Now()
	done := make(chan struct{})
	go func() { defer close(done); app.stopAll(context.Background()) }()
	select {
	case <-srv.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("stubborn server Stop was never called")
	}
	select {
	case <-done:
		if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
			t.Errorf("stopAll took %v, want bounded by stopTimeout=60ms (+scheduling slack)", elapsed)
		}
	case <-time.After(2 * time.Second):
		close(srv.release)
		t.Fatal("stopAll blocked on a server that ignores ctx (no enforced budget)")
	}
	close(srv.release)

	want := []string{"afterStop", "component.dispose", "deferred.undo"}
	got := rec.snapshot()
	if len(got) != len(want) {
		t.Fatalf("later phases = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("later phase order = %v, want %v", got, want)
		}
	}
}

// TestRunHook_IgnoresCtxIsBounded 钉 R-5 关闭判据第二条：钩子不理 ctx 时
// runHook 必须按预算返回可读超时错误；超时后释放钩子，避免 goroutine 泄漏。
func TestRunHook_IgnoresCtxIsBounded(t *testing.T) {
	app := NewApp(api.StopTimeout(200 * time.Millisecond))
	release := make(chan struct{})
	start := time.Now()
	done := make(chan error, 1)
	go func() {
		done <- app.runHook(context.Background(), 60*time.Millisecond, "stubborn", func(context.Context) error {
			<-release
			return nil
		})
	}()
	select {
	case err := <-done:
		if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
			t.Errorf("runHook took %v, want bounded by 60ms (+scheduling slack)", elapsed)
		}
		if err == nil || !strings.Contains(err.Error(), "timed out") {
			t.Fatalf("runHook error = %v, want timeout error", err)
		}
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("runHook blocked on a hook that ignores ctx")
	}
	close(release)
}

// TestRunHook_PanicStillIsolated 防止强制超时改造破坏既有 panic 隔离语义。
func TestRunHook_PanicStillIsolated(t *testing.T) {
	app := NewApp()
	err := app.runHook(context.Background(), time.Second, "panic", func(context.Context) error {
		panic("boom")
	})
	if err == nil || !strings.Contains(err.Error(), "panicked") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("runHook panic error = %v, want wrapped panic", err)
	}
}

// TestStopAll_StubbornHookCannotBlockLaterPhases 让恶意钩子落在 BeforeStop
// 阶段：超时后阶段 2/3/4/5 仍需执行（server Stop、AfterStop、Dispose、
// deferred cleanup 全数记录）。
func TestStopAll_StubbornHookCannotBlockLaterPhases(t *testing.T) {
	rec := &stopRecorder{}
	release := make(chan struct{})
	app := NewApp(
		api.Servers(&orderServer{rec: rec}),
		componentsOpt(&orderComp{rec: rec}),
		deferredEffectOpt("r5:hook-cleanup", func(context.Context) error {
			rec.add("deferred.undo")
			return nil
		}),
		api.BeforeStop(func(context.Context) error {
			<-release // 忽略 ctx，靠测试释放
			return nil
		}),
		api.AfterStop(func(context.Context) error {
			rec.add("afterStop")
			return nil
		}),
		api.StopTimeout(200*time.Millisecond), // 阶段预算 100ms
		effectTimeoutOpt(2*time.Second),
		componentTimeoutOpt(2*time.Second),
	)
	if err := app.startComponents(context.Background()); err != nil {
		t.Fatalf("start components: %v", err)
	}

	start := time.Now()
	done := make(chan struct{})
	go func() { defer close(done); app.stopAll(context.Background()) }()
	select {
	case <-done:
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Errorf("stopAll took %v, want bounded by stopTimeout=200ms (+scheduling slack)", elapsed)
		}
	case <-time.After(3 * time.Second):
		close(release)
		t.Fatal("stopAll blocked on a hook that ignores ctx")
	}
	close(release)

	for _, want := range []string{"server.stop", "afterStop", "component.dispose", "deferred.undo"} {
		found := false
		for _, got := range rec.snapshot() {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("later phase %q missing after stubborn hook timeout, events = %v", want, rec.snapshot())
		}
	}
}
