// app_test.go 钉住门面的两件事：名字是别名（不是新类型），以及它真的能把一个
// 服务跑起来——门面如果只是「看起来像入口」而跑不通，它比没有更糟。
package app_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kalandramo/bald/app"
	"github.com/kalandramo/bald/health"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// TestFacadeTypesAreIdentical 暴露「少写一个等号」的别名事故：`type Option
// api.Option` 编译期完全合法，但会变成新命名类型，使用者的 Option 再也传不
// 进装配变参。
func TestFacadeTypesAreIdentical(t *testing.T) {
	cases := []struct {
		name      string
		facade    reflect.Type
		canonical reflect.Type
	}{
		{"Option", reflect.TypeOf((*app.Option)(nil)).Elem(), reflect.TypeOf((*api.Option)(nil)).Elem()},
		{"Domain", reflect.TypeOf(app.Domain{}), reflect.TypeOf(api.Domain{})},
	}
	for _, c := range cases {
		if c.facade != c.canonical {
			t.Errorf("%s 不是别名：门面 %v ≠ 词汇层 %v", c.name, c.facade, c.canonical)
		}
	}
}

// TestRunServesAndStops 用门面起的服务真跑一轮：探针 200 → 取消 → 干净返回。
//
// 只 import app 与 api（域值这一层仍来自词汇包，业务项目里它来自自己的域包），
// 这正是 P1-2 想要的形状：普通应用不需要认识 pkg/appkit 的内部结构。
func TestRunServesAndStops(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	cfg := writeConfig(t, dir, addr)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- app.Run(ctx,
			app.Standard(),
			app.ConfigFile(cfg),
			app.WithHTTP(http.NewServeMux()),
			// 健康探针要显式装配：门面不替使用者偷偷装东西（这正是 Standard()
			// 存在的理由）。不装就没有 /healthz——不是 404 之外的隐式魔法。
			app.WithHealth(health.New()),
			app.Domain(greetDomain),
		)
	}()

	// 探针：门面起的服务必须真的在 addr 上答 200。
	deadline := time.Now().Add(10 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://" + addr + "/healthz")
		if err == nil {
			code := resp.StatusCode
			_ = resp.Body.Close()
			if code == http.StatusOK {
				cancel()
				select {
				case err := <-done:
					if err != nil {
						t.Fatalf("取消后 Run 返回错误: %v", err)
					}
					return
				case <-time.After(10 * time.Second):
					t.Fatal("取消后 10s 内没有停机")
				}
			}
			lastErr = fmt.Errorf("status %d", code)
		} else {
			lastErr = err
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("/healthz 在 10s 内没有返回 200（最后一次: %v）", lastErr)
}

// greetDomain 是一个最小业务域：只声明一条 REST 路由，不碰任何装配机制。
var greetDomain = api.Domain{
	Name: "greet",
	Routes: func(h http.Handler) error {
		mux, ok := h.(*http.ServeMux)
		if !ok {
			return fmt.Errorf("want *http.ServeMux, got %T", h)
		}
		mux.HandleFunc("/v1/greet", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("hello"))
		})
		return nil
	},
	RouteTable: []api.Route{{Method: http.MethodGet, Path: "/v1/greet"}},
}

// freeAddr 取一个当前空闲的端口（起一个临时 listener 再放开）。
func freeAddr(t *testing.T) string {
	t.Helper()
	srv := httptest.NewUnstartedServer(nil)
	srv.Start()
	addr := strings.TrimPrefix(srv.Listener.Addr().String(), "http://")
	srv.Close()
	return addr
}

// writeConfig 写一份最小契约：只开 HTTP 面，日志走 stderr（测试里不落盘）。
func writeConfig(t *testing.T, dir, addr string) string {
	t.Helper()
	cfg := fmt.Sprintf(`app:
  name: facade-test
server:
  http:
    addr: %q
logger:
  backends:
    - type: slog
      slog:
        level: info
        format: console
        outputPath: stderr
`, addr)
	p := filepath.Join(dir, "app.yaml")
	if err := os.WriteFile(p, []byte(cfg), 0o644); err != nil {
		t.Fatalf("写配置: %v", err)
	}
	return p
}

// TestOverrideForwards 钉住 app.Override 的转发语义（别名与常量必须与 api 同源）。
func TestOverrideForwards(t *testing.T) {
	d := &api.Decl{}
	opt := app.Override(app.SegmentLogger, "替换 std 默认 logger")
	if opt == nil {
		t.Fatal("Override returned nil option")
	}
	// Option 是 api.Option 接口，Apply 把声明写进 Decl（与 MustServe 同一条路径）。
	opt.Apply(d)
	if len(d.SegmentOverrides) != 1 {
		t.Fatalf("Override 未落进声明：%+v", d.SegmentOverrides)
	}
	got := d.SegmentOverrides[0]
	if got.Path != api.SegmentLogger || got.Reason != "替换 std 默认 logger" {
		t.Errorf("Override 转发不正确：%+v", got)
	}
	// 四个常量必须是同一实体（别名/转发，不是副本）。
	if app.SegmentServerHTTP != api.SegmentServerHTTP ||
		app.SegmentServerGRPC != api.SegmentServerGRPC ||
		app.SegmentLogger != api.SegmentLogger ||
		app.SegmentRegistry != api.SegmentRegistry {
		t.Error("app 段常量必须与 api 同值同型")
	}
}
