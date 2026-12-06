// api_snapshot_test.go 是**门面 API 快照**判据（P1-6）：把 app / assembly 的
// 导出符号按签名逐行快照，任何改动都必须在 diff 里显形。
//
// 为什么用 AST 而不是 `go doc -all`：go doc 要加载整个模块（157 个包，本机实测
// 超时 300s 仍未返回），而这两个门面的契约只取决于它们自己的源码。AST + go/printer
// 是确定性的、零外部依赖的、毫秒级的，并且打印出来就是签名本身：
//
//	func MustRun(ctx context.Context, opts ...app.Option)
//	type Option = api.Option
//
// 三类破坏因此都能报：删符号（行消失）、改签名（行变）、改接口方法（接口体在
// 同一行里变）。快照里还包含**别名目标**——`type Option = api.Option` 如果把等号
// 丢了（变成新命名类型），这一行同样会变，这正是门面最怕的那种事故。
package docscheck

import (
	"bytes"
	"flag"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var updateSnapshot = flag.Bool("update-api-snapshot", false, "重写 docs/参考/门面 API 快照.txt")

// snapshotPackages 是被快照的门面包（本轮只覆盖这两个；transport 等稳定包
// 在下一季扩，理由是它们的签名面大且仍在演进）。
var snapshotPackages = []string{"app", "assembly"}

// apiSnapshotLines 渲染一个门面包的全部导出声明，按包名分节、符号名排序。
func apiSnapshotLines(t *testing.T, root, pkgDir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, pkgDir))
	if err != nil {
		t.Fatalf("读 %s: %v", pkgDir, err)
	}
	fset := token.NewFileSet()
	var lines []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(root, pkgDir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("解析 %s/%s: %v", pkgDir, name, err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil || !d.Name.IsExported() {
					continue
				}
				// 只快照签名：函数体是实现，不是 API（实现改动不该让快照变红）。
				sig := *d
				sig.Body, sig.Doc = nil, nil
				lines = append(lines, renderNode(t, fset, &sig))
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				// 按声明整体渲染一次（const/var 块里多行只算一条），且只保留
				// 导出项。注释不进快照。
				kept := &ast.GenDecl{Tok: d.Tok}
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							c := *s
							c.Doc, c.Comment = nil, nil
							kept.Specs = append(kept.Specs, &c)
						}
					case *ast.ValueSpec:
						if hasExported(s.Names) {
							c := *s
							c.Doc, c.Comment = nil, nil
							kept.Specs = append(kept.Specs, &c)
						}
					}
				}
				if len(kept.Specs) == 0 {
					continue
				}
				lines = append(lines, renderNode(t, fset, kept))
			}
		}
	}
	slices.Sort(lines)
	return lines
}

// renderNode 用 go/printer 打印一个声明节点，压成一行（多行声明用 "; " 连）。
func renderNode(t *testing.T, fset *token.FileSet, node ast.Node) string {
	t.Helper()
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, node); err != nil {
		t.Fatalf("printer.Fprint: %v", err)
	}
	text := strings.TrimSpace(buf.String())
	return strings.Join(strings.Fields(strings.ReplaceAll(text, "\n", " ")), " ")
}

func hasExported(names []*ast.Ident) bool {
	for _, n := range names {
		if n.IsExported() {
			return true
		}
	}
	return false
}

// snapshotPath 是快照文件位置。
func snapshotPath(root string) string {
	return filepath.Join(root, "docs", "参考", "门面 API 快照.txt")
}

// renderSnapshot 产出完整快照文本（含节头）。
func renderSnapshot(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("# 门面 API 快照（机器生成，勿手改）\n")
	b.WriteString("# 重生成：sh scripts/api-diff.sh --write\n")
	b.WriteString("# 判据：internal/docscheck 的 TestFacadeAPISnapshot（go test ./internal/docscheck/）\n")
	for _, pkg := range snapshotPackages {
		b.WriteString("\n[" + pkg + "]\n")
		for _, line := range apiSnapshotLines(t, root, pkg) {
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}

// TestFacadeAPISnapshot 把门面签名与仓内快照逐行对账。带 -update-api-snapshot
// 时重写快照（供 scripts/api-diff.sh --write 调用）。
func TestFacadeAPISnapshot(t *testing.T) {
	root := repoRoot(t)
	want := renderSnapshot(t, root)
	path := snapshotPath(root)

	if *updateSnapshot {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatalf("写快照: %v", err)
		}
		t.Logf("已重写 %s", path)
		return
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读门面快照 %s: %v（删掉快照不能把判据变成空转，用 sh scripts/api-diff.sh --write 重建）", path, err)
	}
	got := splitSnapshot(string(raw))
	wantLines := splitSnapshot(want)

	// 三类破坏分别点名：删除（旧有新无）、新增（新有旧无）、变更（同类同名前缀
	// 但正文不同——签名改了、接口方法改了、别名的等号丢了都落这一类）。
	removed, added := diffLines(got, wantLines)
	// removed = 快照里有、代码里没有：符号被删或改名。
	// added   = 代码里有、快照里没有：新增符号，或签名/接口方法/别名目标变了
	//           （旧行消失、新行出现，两侧都会被点名）。
	for _, l := range removed {
		t.Errorf("快照里有、代码里没有（删符号或改名）：%s", l)
	}
	for _, l := range added {
		t.Errorf("代码里有、快照里没有（新增，或签名/接口/别名目标变了）：%s——若是有意改动，跑 sh scripts/api-diff.sh --write 并让这行进评审", l)
	}
	if len(removed) == 0 && len(added) == 0 {
		return
	}
	t.Logf("提示：快照与现状差 %d 行（删/改 %d，增 %d）", len(removed)+len(added), len(removed), len(added))
}

// splitSnapshot 去掉注释与节头，只留符号行。
func splitSnapshot(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		out = append(out, line)
	}
	return out
}

// diffLines 返回 a 有而 b 无、b 有而 a 无的两组（按符号名排序输出，便于阅读）。
func diffLines(a, b []string) (onlyA, onlyB []string) {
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
