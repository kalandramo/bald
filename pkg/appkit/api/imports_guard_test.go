// imports_guard_test.go —— 词汇包依赖闭包守卫（SEG9-A1/A2 的机器闸）。
//
// pkg/appkit/api 是引擎与适配器共同的最底词汇层：它只能依赖
// bconf（契约类型）、bootstrap/config（Layer/RemoteSource 类型）、
// 稳定 SPI 根包（transport/registry/health/log/encoding）、
// kit 契约（pkg/audit、pkg/metrics）与三方库。任何「api import 引擎 /
// 适配器实现 / contrib」的边都会让分层倒挂卷土重来——本守卫在包内直接判红，
// 不依赖 archgate 仓级图。
//
// 2026-12-08 扩面（ADR-0004 一期）：`log` / `encoding` / `pkg/metrics` 进白名单，
// 因为 App 作用域运行时容器（RuntimeDeps）必须有地方写这三个类型。它们是
// **契约根/kit 契约**，不是引擎也不是适配器实现——白名单判的是「会不会倒挂」，
// 不是「词汇层能引多少东西」；真要收紧依赖面，该动的是 `.arch.json` 的 allow
// 矩阵与依赖预算，不是这里。
package api

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// apiExactAllowed 是仓内允许「整包」import 的路径（不含其子包）。
var apiExactAllowed = map[string]bool{
	"github.com/kalandramo/bald/bootstrap/config": true,
	"github.com/kalandramo/bald/transport":        true,
	"github.com/kalandramo/bald/registry":         true,
	"github.com/kalandramo/bald/health":           true,
	"github.com/kalandramo/bald/pkg/audit":        true,
	// ADR-0004 一期：容器要写 Logger / Codecs / Metrics 的类型（契约根 + kit 契约）。
	"github.com/kalandramo/bald/log":         true,
	"github.com/kalandramo/bald/encoding":    true,
	"github.com/kalandramo/bald/pkg/metrics": true,
}

// apiSubtreeAllowed 是仓内允许「连同子包」import 的根（bconf = 契约 proto 家族）。
var apiSubtreeAllowed = []string{
	"github.com/kalandramo/bald/bconf",
}

func TestAPI_ImportClosure(t *testing.T) {
	fset := token.NewFileSet()
	checked, repoImports := 0, 0
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		var f *ast.File
		f, err = parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		checked++
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if !strings.HasPrefix(p, "github.com/kalandramo/bald/") {
				continue // 仓外依赖（stdlib 之外只有 grpc/pflag/protobuf 家族）
			}
			repoImports++
			if apiExactAllowed[p] {
				continue
			}
			ok := false
			for _, root := range apiSubtreeAllowed {
				if p == root || (strings.HasPrefix(p, root+"/")) {
					ok = true
					break
				}
			}
			if !ok {
				t.Errorf("%s: import %q 越过词汇层边界（api 不得依赖引擎 pkg/appkit、适配器实现、contrib）", path, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// 验活：文件与仓内 import 都得扫到实数，否则「零违规」是假绿。
	if checked < 8 || repoImports < 8 {
		t.Fatalf("扫描退化：files=%d repoImports=%d，判据空转", checked, repoImports)
	}
}

// TestRuntimeSurfacePinned 钉住 [Runtime] 的方法集（ADR-0004 一期）。
//
// Runtime 是引擎对声明侧暴露的运行态表面：加一个方法就是扩一次公开面，减一个
// 方法是破坏。**只有一条通道**——改这里，并同步 ADR 与稳定性分级。没有这条
// 判据，扩面会以「顺手加个取值方法」的形式静默发生，而那正是 ADR-0004 一期想
// 让它显形的事。
func TestRuntimeSurfacePinned(t *testing.T) {
	// 按字母序写字面量（下面与排序后的 got 比较）：既有四项是资源/注册中心/
	// 配置快照/业务 handler，后四项来自 ADR-0004 一期。
	want := []string{
		"Auditor", "Codecs", "HTTPHandler", "Logger",
		"LookupResource", "Metrics", "Registrar", "Settings",
	}
	rt := reflect.TypeOf((*Runtime)(nil)).Elem()
	got := make([]string, 0, rt.NumMethod())
	for i := 0; i < rt.NumMethod(); i++ {
		got = append(got, rt.Method(i).Name)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("Runtime 方法集变了：got %v, want %v——扩/减公开面请同批改 ADR-0004 与稳定性分级", got, want)
	}
}
