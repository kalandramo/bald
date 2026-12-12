// facade_test.go 钉住两个公开门面的**表面**：导出集合是逐项列出的清单，
// 不是「现在恰好有这些」。
//
// 立规的因由（P1-1/P1-2）：门面的价值全在「这里的名字不会因为内部重构而变」。
// 只要允许任何一次「顺手也导出一个」，门面会缓慢长回一个 api 包，而改写它的人
// 通常没有恶意——只是本地需要。所以导出面的单一真相是 docs/参考/公开门面.md 的
// 围栏表：本文件把包里的真实导出与那张表逐项对账。加一个名字必须同时动文档，
// 那一步就是设计评审；只想在测试里「顺手补一行」而不改文档，同样会红。
package docscheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// facadeSurface 解析一个包目录里的非测试文件，返回导入路径集合与导出名集合。
func facadeSurface(t *testing.T, root, dir string) (imports, exports []string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if err != nil {
		t.Fatalf("读 %s: %v", dir, err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(root, dir, name), nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("解析 %s/%s: %v", dir, name, err)
		}
		for _, spec := range f.Imports {
			p := strings.Trim(spec.Path.Value, `"`)
			imports = append(imports, p)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					exports = append(exports, d.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							exports = append(exports, s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								exports = append(exports, n.Name)
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(imports)
	slices.Sort(exports)
	return imports, exports
}

// TestAppFacadeSurface 锁住 app 的导出集合，并防止它把高级面拉进第一跳。
func TestAppFacadeSurface(t *testing.T) {
	root := repoRoot(t)
	imports, exports := facadeSurface(t, root, "app")

	// 第一跳不得出现高级面：mech（机制）与 backends（后端选择）。
	for _, banned := range []string{
		"github.com/kalandramo/bald/mech",
		"github.com/kalandramo/bald/internal/appkit/backends",
	} {
		if slices.Contains(imports, banned) {
			t.Errorf("app 门面 import 了 %s——它属于读懂框架之后的第二跳，不该出现在第一跳", banned)
		}
	}

	assertSurfaceMatchesDoc(t, root, "app", "facade-surface app", exports)
}

// TestAssemblyFacadeSurface 同样锁住适配器门面的导出面。
func TestAssemblyFacadeSurface(t *testing.T) {
	root := repoRoot(t)
	imports, exports := facadeSurface(t, root, "assembly")

	// 适配器门面只允许依赖词汇层：一旦它 import 引擎，门面就成了第二个引擎入口。
	for _, imp := range imports {
		// ADR-0009：词汇层在顶层 `api`，引擎在 `internal/appkit`。门面只许碰词汇，
		// 不许碰引擎——前缀判定因此直接对准引擎路径。
		if strings.HasPrefix(imp, "github.com/kalandramo/bald/internal/appkit") {
			t.Errorf("assembly 门面 import 了 %s——适配器作者不该被迫认识引擎内部", imp)
		}
	}

	assertSurfaceMatchesDoc(t, root, "assembly", "facade-surface assembly", exports)
}

// assertSurfaceMatchesDoc 把包的真实导出与 docs/参考/公开门面.md 的围栏表逐项比对。
// 围栏缺失即红——删掉那张表不能把判据变成「随便导出都行」。
func assertSurfaceMatchesDoc(t *testing.T, root, pkgDir, fenceTag string, exports []string) {
	t.Helper()
	doc, err := os.ReadFile(filepath.Join(root, "docs", "参考", "公开门面.md"))
	if err != nil {
		t.Fatalf("读 公开门面.md: %v", err)
	}
	want := fencedLines(string(doc), fenceTag)
	if len(want) == 0 {
		t.Fatalf("公开门面.md 缺 ```%s 围栏：门面的承诺没有清单，判据已空转", fenceTag)
	}
	slices.Sort(want)
	if !slices.Equal(exports, want) {
		onlyCode, onlyDoc := diffStrings(exports, want)
		t.Errorf("%s 导出面与文档表不一致。\n 代码多出（文档缺）: %v\n 文档多出（代码缺）: %v\n 先改包、再改 docs/参考/公开门面.md，两者必须一起动", pkgDir, onlyCode, onlyDoc)
	}
}

// diffStrings 返回 a 有而 b 没有的、b 有而 a 没有的两组。
func diffStrings(a, b []string) (onlyA, onlyB []string) {
	for _, x := range a {
		if !slices.Contains(b, x) {
			onlyA = append(onlyA, x)
		}
	}
	for _, x := range b {
		if !slices.Contains(a, x) {
			onlyB = append(onlyB, x)
		}
	}
	return onlyA, onlyB
}
