// imports_guard_test.go —— 词汇包依赖闭包守卫（SEG9-A1/A2 的机器闸）。
//
// pkg/appkit/api 是引擎与适配器共同的最底词汇层：它只能依赖
// bconf（契约类型）、bootstrap/config（Layer/RemoteSource 类型）、
// 稳定 SPI 根包（transport/registry/health）、pkg/audit（Auditor 值语义）
// 与三方库。任何「api import 引擎 / 适配器实现 / contrib」的边都会让
// 分层倒挂卷土重来——本守卫在包内直接判红，不依赖 archgate 仓级图。
package api

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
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
