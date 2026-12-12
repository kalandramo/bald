// pkg_retired_test.go 钉住 ADR-0009 的两条终态判据。
//
// 迁移做完之后，「`pkg/` 还在」这件事必须变成**编译期/判据期**的硬约束，而不是
// 靠人记得。两条判据各挡一种回潮：
//
//	TestPkgDirIsGone   目录本身（有人重新 mkdir 一个 pkg/ 放新包）
//	TestNoPkgImports   任何 import 行（有人把旧路径写回代码，或生成物里带出来）
//
// 第二条用 go/parser 的 ImportsOnly 解析，**只认 import 声明**——bconf 的 proto
// 注释里还留着 `"github.com/kalandramo/bald/pkg/store"` 这样的历史示例（生成物，
// 不手改），字符串匹配会误报，AST 不会。
package docscheck

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPkgDirIsGone ADR-0009 关闭判据 1：`pkg/` 目录不存在。
func TestPkgDirIsGone(t *testing.T) {
	root := repoRoot(t)
	dir := filepath.Join(root, "pkg")
	if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
		t.Fatalf("`pkg/` 目录仍存在（ADR-0009 已把全部包迁到顶层）：新聚合请放顶层具名目录，" +
			"不要复活 `pkg/`——它的名字不表达任何领域含义（judgments-r10）")
	}
}

// TestNoPkgImports ADR-0009 关闭判据 2：全仓（含 cli / _example / bconf）的
// import 声明里不得再出现 `github.com/kalandramo/bald/pkg/`。
func TestNoPkgImports(t *testing.T) {
	root := repoRoot(t)
	const oldPrefix = "github.com/kalandramo/bald/pkg/"

	scanned := 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor", ".qoder":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		scanned++
		fset := token.NewFileSet()
		f, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			return nil // 语法错误归 go build 管，本判据不越界
		}
		rel, _ := filepath.Rel(root, path)
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if strings.HasPrefix(p, oldPrefix) {
				t.Errorf("%s imports %s——`pkg/` 已物理迁移（ADR-0009），改用 `github.com/kalandramo/bald/%s`",
					filepath.ToSlash(rel), p, strings.TrimPrefix(p, oldPrefix))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("遍历仓库: %v", err)
	}
	// 防空转：仓内 .go 文件数以千计，扫到太少说明遍历坏了。
	if scanned < 300 {
		t.Fatalf("只扫到 %d 个 .go 文件——遍历失效，本判据已空转", scanned)
	}
}
