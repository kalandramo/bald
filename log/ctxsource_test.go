// ctxsource_test.go 钉住「框架内部读侧」的两条不变量（ADR-0004 一期第 2 步）：
//
//  1. 解析序：ctx 来源优先于全局表；没有来源（含 nil ctx）回退全局表；
//  2. **换芯可见**：来源是解析器不是实例——换芯之后同一个旧 ctx 必须读到新后端
//     （把实例冻进 ctx 会让带缓冲后端在热更时丢尾批，那是这条设计的存在理由）。
package log

import (
	"context"
	"testing"
)

// srcProbe 是最小 Logger + 可换芯的来源。
type srcProbe struct {
	id  string
	cur Logger
}

func (p *srcProbe) CurrentLogger() Logger { return p.cur }

func (p *srcProbe) Debug(context.Context, string, ...any) {}
func (p *srcProbe) Info(context.Context, string, ...any)  {}
func (p *srcProbe) Warn(context.Context, string, ...any)  {}
func (p *srcProbe) Error(context.Context, string, ...any) {}
func (p *srcProbe) Enabled(Level) bool                    { return false }
func (p *srcProbe) With(...any) Logger                    { return p }

// TestFromContext_Precedence ctx 来源优先，无来源回退全局表。
func TestFromContext_Precedence(t *testing.T) {
	old := GetLogger()
	t.Cleanup(func() { SetLogger(old) })

	global := &srcProbe{id: "global"}
	SetLogger(global)

	if got := FromContext(nil); got != Logger(global) {
		t.Error("nil ctx 应回退全局表")
	}
	if got := FromContext(context.Background()); got != Logger(global) {
		t.Error("无来源的 ctx 应回退全局表")
	}

	app := &srcProbe{id: "app", cur: &srcProbe{id: "app.v1"}}
	ctx := WithLoggerSource(context.Background(), app)
	if got := FromContext(ctx); got != app.cur {
		t.Error("挂了来源的 ctx 应读来源指向的后端")
	}
}

// TestFromContext_FollowsSwap 换芯后旧 ctx 读到新后端（来源是解析器）。
func TestFromContext_FollowsSwap(t *testing.T) {
	old := GetLogger()
	t.Cleanup(func() { SetLogger(old) })

	app := &srcProbe{id: "app", cur: &srcProbe{id: "app.v1"}}
	ctx := WithLoggerSource(context.Background(), app)
	if got := FromContext(ctx); got != app.cur {
		t.Fatal("初始应读 v1")
	}
	v2 := &srcProbe{id: "app.v2"}
	app.cur = v2
	if got := FromContext(ctx); got != Logger(v2) {
		t.Error("换芯之后同一个旧 ctx 必须读到新后端——来源是解析器，不是冻结的实例")
	}
}

// TestPackageHelpersUseContext 包级 Info 等经 ctx 来源输出（不是只读全局表）。
func TestPackageHelpersUseContext(t *testing.T) {
	old := GetLogger()
	t.Cleanup(func() { SetLogger(old) })

	var hit string
	rec := &recordLogger{onInfo: func() { hit = "app" }}
	SetLogger(&recordLogger{onInfo: func() { hit = "global" }})

	ctx := WithLoggerSource(context.Background(), &srcProbe{id: "app", cur: rec})
	Info(ctx, "hello")
	if hit != "app" {
		t.Errorf("Info(ctx) 走了 %q 后端，want app（ctx 来源优先）", hit)
	}
	Info(context.Background(), "hello")
	if hit != "global" {
		t.Errorf("无来源的 Info 走了 %q 后端，want global", hit)
	}
}

// recordLogger 只在 Info 被调用时回报一次。
type recordLogger struct{ onInfo func() }

func (*recordLogger) Debug(context.Context, string, ...any) {}
func (l *recordLogger) Info(context.Context, string, ...any) { l.onInfo() }
func (*recordLogger) Warn(context.Context, string, ...any)  {}
func (*recordLogger) Error(context.Context, string, ...any) {}
func (*recordLogger) Enabled(Level) bool                    { return true }
func (l *recordLogger) With(...any) Logger                   { return l }
