package codegen

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestGuardWithinRoot 钉住写侧防御纵深（R-2）：即使上游形状校验被绕过，
// 单条生成路径也不得越出产出根。
func TestGuardWithinRoot(t *testing.T) {
	root := t.TempDir()

	if err := guardWithinRoot(root, filepath.Join("internal", "apiserver", "greetv1", "x.go")); err != nil {
		t.Fatalf("合法相对路径被拒绝: %v", err)
	}
	if err := guardWithinRoot(root, "."); err != nil {
		t.Fatalf("产出根自身应合法: %v", err)
	}

	for _, bad := range []string{
		"../escape.go",
		filepath.Join("a", "..", "..", "escape.go"),
		`..\..\escape.go`,   // Windows 分隔符不得绕过
		`a\..\..\escape.go`, // 混合分隔符同样归一后判越界
	} {
		if err := guardWithinRoot(root, bad); err == nil || !strings.Contains(err.Error(), "escapes output root") {
			t.Fatalf("越界路径 %q 应被拒绝，got: %v", bad, err)
		}
	}
}
