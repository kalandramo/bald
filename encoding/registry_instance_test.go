// registry_instance_test.go 钉住 ADR-0004 一期第 1 步的两条判据：
//
//  1. 实例表相隔离，且与包级默认表也隔离——否则「每 App 一套 codec」无从成立，
//     并行测试仍会互相污染；
//  2. 包级函数与实例方法是**同一份语义**（同一套大小写折叠、同一套 panic 文案），
//     因为包级函数只是默认表的转发；两套文案会让同一类编程错误在不同入口显示
//     不同身份。
package encoding

import (
	"strings"
	"testing"
)

// instCodec 是本文件专用的最小 codec（名称由调用方给，避免与其它测试撞名）。
type instCodec struct{ name string }

func (c instCodec) Marshal(v any) ([]byte, error)      { return []byte("inst:" + c.name), nil }
func (c instCodec) Unmarshal(data []byte, v any) error { return nil }
func (c instCodec) Name() string                       { return c.name }

// TestRegistryInstanceIsolation 两张实例表互不可见，也都不影响包级默认表。
func TestRegistryInstanceIsolation(t *testing.T) {
	r1, r2 := NewRegistry(), NewRegistry()

	r1.MustRegister(instCodec{name: "iso-alpha"})
	if r1.Get("iso-alpha") == nil {
		t.Fatal("r1 应能取到自己注册的 codec")
	}
	if r2.Get("iso-alpha") != nil {
		t.Error("r2 不该看见 r1 的注册——实例表必须相隔离")
	}
	if GetCodec("iso-alpha") != nil {
		t.Error("包级默认表不该看见实例表的注册——否则就是隐式写入全局面")
	}

	MustRegister(instCodec{name: "iso-beta"})
	if DefaultRegistry().Get("iso-beta") == nil {
		t.Error("包级 MustRegister 必须落到默认表上（DefaultRegistry 是它的作用对象）")
	}
	if r1.Get("iso-beta") != nil {
		t.Error("实例表不该看见包级注册")
	}

	// Names 同样按表隔离且升序。
	r1.MustRegister(instCodec{name: "iso-gamma"})
	gotR1 := r1.Names()
	want := []string{"iso-alpha", "iso-gamma"}
	if len(gotR1) != len(want) || gotR1[0] != want[0] || gotR1[1] != want[1] {
		t.Errorf("r1.Names() = %v, want %v（升序且只含本表）", gotR1, want)
	}
	if names := r2.Names(); len(names) != 0 {
		t.Errorf("空的实例表 Names() = %v, want 空", names)
	}
}

// TestRegistryParityWithPackageFuncs 实例方法与包级函数在同一份语义上：
// 大小写折叠、空名称查表返回 nil、三类注册期 panic 的文案一致。
func TestRegistryParityWithPackageFuncs(t *testing.T) {
	r := NewRegistry()
	r.MustRegister(instCodec{name: "Parity-Mixed"})
	if r.Get("parity-mixed") == nil || r.Get("PARITY-MIXED") == nil {
		t.Error("实例表必须与包级同样做大小写折叠")
	}
	if r.Get("") != nil {
		t.Error("空名称查表应返回 nil（不是 panic——查表是运行期路径）")
	}

	cases := []struct {
		name    string
		do      func()
		wantMsg string
	}{
		{"nil codec", func() { r.MustRegister(nil) }, "encoding: codec cannot be nil"},
		{"empty name", func() { r.MustRegister(instCodec{}) }, "encoding: codec name cannot be empty"},
		{"duplicate", func() { r.MustRegister(instCodec{name: "parity-mixed"}) }, "encoding: codec already registered: parity-mixed"},
	}
	for _, c := range cases {
		func() {
			defer func() {
				rec := recover()
				if rec == nil {
					t.Errorf("%s: 应 panic（注册期编程错误 fail-fast）", c.name)
					return
				}
				if got, ok := rec.(string); !ok || !strings.Contains(got, c.wantMsg) {
					t.Errorf("%s: panic 文案 = %v, want 含 %q（与包级同一判据）", c.name, rec, c.wantMsg)
				}
			}()
			c.do()
		}()
	}
}