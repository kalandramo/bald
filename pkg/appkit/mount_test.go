package appkit

import (
	"context"
	"errors"
	"testing"

	"github.com/kalandramo/bald/pkg/appkit/api"

	"github.com/kalandramo/bald/pkg/audit"
)

// ---- App.MountComponent / UnmountComponent ----

// TestMountComponent_NotRunning 契约：Run 之前调用报 ErrNotRunning。
func TestMountComponent_NotRunning(t *testing.T) {
	app := NewApp()
	err := app.MountComponent(context.Background(), testDisposeComp{"x", nil})
	if !errors.Is(err, ErrNotRunning) {
		t.Fatalf("want ErrNotRunning, got %v", err)
	}
	if err := app.UnmountComponent(context.Background(), "x"); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("unmount want ErrNotRunning, got %v", err)
	}
}

// TestMountComponent_Lifecycle 契约：运行期挂载即时 Start 并纳入停机序列；
// 卸载即时 Dispose 且停机不再触碰（LIFO 移除）；ListComponents 反映现状。
func TestMountComponent_Lifecycle(t *testing.T) {
	l := &compLog{}
	dyn := &fakeComp{name: "dyn", log: l}
	var mountErr, unmountErr, reUnmountErr error
	var app *App

	app = NewApp(
		componentsOpt(&fakeComp{name: "base", log: l}),
		api.AfterStart(func(ctx context.Context) error {
			mountErr = app.MountComponent(ctx, dyn)
			names := app.ListComponents()
			if len(names) != 2 || names[0] != "base" || names[1] != "dyn" {
				t.Errorf("ListComponents after mount = %v, want [base dyn]", names)
			}
			unmountErr = app.UnmountComponent(ctx, "dyn")
			reUnmountErr = app.UnmountComponent(ctx, "dyn") // 未挂载 → 报错
			if names := app.ListComponents(); len(names) != 1 || names[0] != "base" {
				t.Errorf("ListComponents after unmount = %v, want [base]", names)
			}
			return nil
		}),
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() { _ = app.Run(ctx) }()
	cancel()
	<-app.Done()

	if mountErr != nil {
		t.Fatalf("mount: %v", mountErr)
	}
	if unmountErr != nil {
		t.Fatalf("unmount: %v", unmountErr)
	}
	if reUnmountErr == nil {
		t.Fatal("second unmount should fail with not mounted")
	}

	// 顺序：base 启动 → dyn 挂载启动 → dyn 即时销毁（unmount）→ 停机仅销毁 base。
	want := []string{"start:base", "start:dyn", "dispose:dyn", "dispose:base"}
	if got := l.snapshot(); !equalStrings(got, want) {
		t.Fatalf("lifecycle order = %v, want %v", got, want)
	}
}

// TestMountComponent_MountFailureRollback 契约：挂载的组件 Start 失败 →
// 返回错误、不进入停机序列（后续 stopAll 不会触碰它）。
func TestMountComponent_MountFailureRollback(t *testing.T) {
	l := &compLog{}
	var app *App
	app = NewApp(
		componentsOpt(&fakeComp{name: "base", log: l}),
		api.AfterStart(func(ctx context.Context) error {
			return app.MountComponent(ctx, &fakeComp{name: "boom", log: l, startErr: errors.New("no resource")})
		}),
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() { _ = app.Run(ctx) }()
	cancel()
	<-app.Done()

	// boom Start 失败：无 dispose（未入列）；停机仅销毁 base。
	want := []string{"start:base", "start:boom", "dispose:base"}
	if got := l.snapshot(); !equalStrings(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

// ---- 运行时重组审计（§6.2） ----

// mountAuditMem 捕获审计事件的内存 Auditor。
type mountAuditMem struct{ events []audit.AuditEvent }

func (m *mountAuditMem) Record(_ context.Context, ev audit.AuditEvent) {
	m.events = append(m.events, ev)
}

// testIdentityKey 是身份端口的测试 ctx 标记（模拟应用侧 1 行 lambda 的适配）。
type testIdentityKey struct{}

// TestAuditComponent_EventShape 契约：重组审计事件三元组 + Meta + Subject
// （经身份端口取 ctx 业务身份；未声明 Identity 的匿名 ctx 为空）。
func TestAuditComponent_EventShape(t *testing.T) {
	am := &mountAuditMem{}
	app := NewApp(
		auditorOpt(am),
		// 应用侧适配的形状：1 行 lambda 从自己的 ctx 约定取身份。
		api.Identity(func(ctx context.Context) (string, string) {
			v, _ := ctx.Value(testIdentityKey{}).(string)
			return v, "t-1"
		}),
	)
	ctx := context.WithValue(context.Background(), testIdentityKey{}, "u-admin")
	app.auditComponent(ctx, "mount", "tool.echo")
	app.auditComponent(context.Background(), "unmount", "tool.echo") // 无标记：Subject 空

	if len(am.events) != 2 {
		t.Fatalf("want 2 events, got %d", len(am.events))
	}
	ev := am.events[0]
	if ev.Subject != "u-admin" || ev.Object != "component" || ev.Action != "mount" || ev.Result != audit.ResultAllow {
		t.Errorf("mount event mismatch: %+v", ev)
	}
	if ev.Meta["component"] != "tool.echo" {
		t.Errorf("meta component = %v, want tool.echo", ev.Meta["component"])
	}
	if am.events[1].Subject != "" || am.events[1].Action != "unmount" {
		t.Errorf("unmount event mismatch: %+v", am.events[1])
	}
}

// TestAuditComponent_PanicIsolated 契约：Auditor panic 被隔离，不影响调用方。
func TestAuditComponent_PanicIsolated(t *testing.T) {
	app := NewApp(auditorOpt(auditorFunc(func(context.Context, audit.AuditEvent) { panic("boom") })))
	done := make(chan struct{})
	go func() {
		defer close(done)
		app.auditComponent(context.Background(), "mount", "x") // 不应向调用方传播 panic
	}()
	<-done
}

// auditorFunc 函数适配器（测试用）。
type auditorFunc func(context.Context, audit.AuditEvent)

func (f auditorFunc) Record(ctx context.Context, ev audit.AuditEvent) { f(ctx, ev) }

// TestResolveAuditor_InjectedOverridesContractProduct 契约：显式注入（auditorOpt）
// 优先于契约 audit 段产物（storeProduct 兜底写入不覆盖已注入值）——split-brain
// sink 从结构上消除；零注入时回退 Nop（无全局兜底），永不返回 nil。
func TestResolveAuditor_InjectedOverridesContractProduct(t *testing.T) {
	injected := &mountAuditMem{}
	app := NewApp(auditorOpt(injected))
	if app.resolveAuditor() != injected {
		t.Fatal("explicit injection must win")
	}
	// 契约产物兜底写入（storeProduct 语义）：未注入时填入，已注入不覆盖。
	a2 := NewApp()
	probe := &mountAuditMem{}
	a2.installContractAuditor(probe)
	if a2.resolveAuditor() != probe {
		t.Fatal("contract product should become the fallback sink")
	}
	// 空身份缺省：无 Identity 声明时 Subject/Tenant 恒空（与今日 claims 为 nil 一致）。
	blank := &mountAuditMem{}
	a3 := NewApp(auditorOpt(blank))
	a3.auditComponent(context.Background(), "mount", "x")
	if len(blank.events) != 1 || blank.events[0].Subject != "" || blank.events[0].TenantID != "" {
		t.Fatalf("default identity must be empty, got %+v", blank.events)
	}
	// 最终兜底 Nop。
	if NewApp().resolveAuditor() == nil {
		t.Fatal("resolveAuditor must never return nil")
	}
}
