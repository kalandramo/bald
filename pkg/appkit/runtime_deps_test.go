// runtime_deps_test.go 钉住 ADR-0004 一期容器（RuntimeDeps）的四条判据：
//
//  1. 未配置时四个取值都回退既有默认，且**恒非 nil**——「不配置」必须与
//     「按旧口径用全局表」逐项等价，否则一期就成了行为变更；
//  2. 显式 WithCodecs 生效，且**不污染**默认表（显式配置不写全局）；
//  3. Logger 读的是本 App 的槽（不是全局表）——这是「一进程多 App」的结构前提；
//  4. 两个 App 的容器互不可见，并发读写容器不产生数据竞争（-race 腿）。
package appkit

import (
	"context"
	"sync"
	"testing"

	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// loggerProbe 是可比较身份的最小 Logger（判据只关心「容器读的是哪一个实例」）。
type loggerProbe struct{ id string }

func (*loggerProbe) Debug(context.Context, string, ...any) {}
func (*loggerProbe) Info(context.Context, string, ...any)  {}
func (*loggerProbe) Warn(context.Context, string, ...any)  {}
func (*loggerProbe) Error(context.Context, string, ...any) {}
func (*loggerProbe) Enabled(log.Level) bool                { return false }
func (l *loggerProbe) With(...any) log.Logger              { return l }

// depsCodec 是容器判据用的最小 codec（名称带前缀避免与其它测试撞名）。
type depsCodec struct{ name string }

func (c depsCodec) Marshal(v any) ([]byte, error)      { return nil, nil }
func (c depsCodec) Unmarshal(data []byte, v any) error { return nil }
func (c depsCodec) Name() string                       { return c.name }

// TestRuntimeDeps_Defaults 未配置的 App：四项都非 nil，且 Codecs 就是默认表。
func TestRuntimeDeps_Defaults(t *testing.T) {
	var a *App = NewApp()
	if got := a.Codecs(); got != encoding.DefaultRegistry() {
		t.Errorf("未配置时 Codecs() 应是 encoding.DefaultRegistry()（同一实例），got %p vs %p", got, encoding.DefaultRegistry())
	}
	if a.Logger() == nil {
		t.Error("Logger() 恒非 nil（全局表有 nop 兜底）")
	}
	if a.Auditor() == nil {
		t.Error("Auditor() 恒非 nil（resolveAuditor 的解析序以 Nop 收尾）")
	}
	if a.Metrics() == nil {
		t.Error("Metrics() 恒非 nil（构造期已创建 recorder）")
	}
	// 容器快照与逐项取值同源。
	d := a.deps()
	if d.Codecs != a.Codecs() || d.Logger != a.Logger() || d.Auditor != a.Auditor() || d.Metrics != a.Metrics() {
		t.Error("deps() 快照与逐项取值不同源")
	}
}

// TestRuntimeDeps_CodecsOverride 显式 WithCodecs 生效，且不写回默认表。
func TestRuntimeDeps_CodecsOverride(t *testing.T) {
	r := encoding.NewRegistry()
	r.MustRegister(depsCodec{name: "deps-only-codec"})

	a := NewApp(api.WithCodecs(r))
	if a.Codecs() != r {
		t.Error("WithCodecs 的实例必须原样出现在容器里")
	}
	if r.Get("deps-only-codec") == nil {
		t.Error("实例表应能取到自己注册的 codec")
	}
	if encoding.GetCodec("deps-only-codec") != nil {
		t.Error("显式配置不得污染默认表（框架不把实例表写回全局）")
	}
	if encoding.DefaultRegistry().Get("deps-only-codec") != nil {
		t.Error("默认表接口同样不该看见实例表的注册")
	}
}

// TestRuntimeDeps_LoggerFollowsSlot Logger 读本 App 的槽，而不是全局表。
func TestRuntimeDeps_LoggerFollowsSlot(t *testing.T) {
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })

	a := NewApp()
	slot := &loggerSlot{}
	a.logSlot = slot
	appLogger := &loggerProbe{id: "app"}
	other := &loggerProbe{id: "global"}

	// 槽未装：回退全局表。
	log.SetLogger(other)
	if a.Logger() != log.Logger(other) {
		t.Fatal("空槽时应回退全局表")
	}

	// 装槽：从此读槽（此时全局表也被 install 写成 app——但取值路径是槽）。
	slot.install(appLogger, nil)
	if a.Logger() != log.Logger(appLogger) {
		t.Error("装了槽之后 Logger() 必须读槽里的实例")
	}

	// 旁路改动全局表：槽仍在，Logger() 不受全局表影响——这正是多 App 的结构前提。
	log.SetLogger(other)
	if a.Logger() != log.Logger(appLogger) {
		t.Error("全局表被第三方改写后，App 的 Logger() 仍应读自己的槽")
	}

	// restore 后槽里是装配前的全局值。
	slot.restore()
	if a.Logger() == nil {
		t.Error("restore 之后也应非 nil")
	}
}

// TestRuntimeDeps_TwoAppsIsolated 两个 App 的容器互不可见（并发读 + 换芯，-race 腿）。
func TestRuntimeDeps_TwoAppsIsolated(t *testing.T) {
	r1, r2 := encoding.NewRegistry(), encoding.NewRegistry()
	r1.MustRegister(depsCodec{name: "a-only"})
	r2.MustRegister(depsCodec{name: "b-only"})

	a1 := NewApp(api.WithCodecs(r1))
	a2 := NewApp(api.WithCodecs(r2))

	if a1.Codecs().Get("b-only") != nil || a2.Codecs().Get("a-only") != nil {
		t.Fatal("两个 App 的编码表必须互不可见")
	}

	// 并发：读者循环取四项依赖，写侧并发换 logger 槽——容器读侧不得出现半态或竞争。
	slot := &loggerSlot{}
	a1.logSlot = slot
	slot.install(&loggerProbe{id: "v0"}, nil)

	var wg sync.WaitGroup
	stop := make(chan struct{})
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				for _, a := range []*App{a1, a2} {
					if a.Logger() == nil || a.Codecs() == nil || a.Auditor() == nil || a.Metrics() == nil {
						t.Error("并发读容器不得返回 nil")
						return
					}
				}
			}
		}()
	}
	for i := 0; i < 20; i++ {
		slot.swap(&loggerProbe{id: "v"}, nil)
	}
	close(stop)
	wg.Wait()
}

// TestDeps_HarnessContext 容器可在域钩子语境里使用（api.Runtime 已含四方法）。
func TestDeps_HarnessContext(t *testing.T) {
	a := NewHarness()
	var rt api.Runtime = a
	if rt.Logger() == nil || rt.Codecs() == nil || rt.Auditor() == nil || rt.Metrics() == nil {
		t.Fatal("api.Runtime 视图下四项同样非 nil")
	}
	_ = context.Background()
}