// bundle_option_catalog_test.go 钉住「选项语义体检」的清单与代码一致。
//
// 立规因由（2026-12-10）：两处静默缺陷（授权缺省、Logging 后写失效）都在
// 「docscheck 全绿 + build/vet 全绿 + 单测全绿」下存活很久——判据守的是已知
// 规格，而漏掉的是「没有被写成规格的静默」。这类问题的防线只有一条：**新增
// Option 时必须回答那三个问题**。本判据把这个要求变成机械可查的：
//
//	代码里有 func X(...) Option 而体检清单没登记 → 红（新增未体检）
//	清单里登记了但代码没有这个 Option       → 红（表承诺不存在的东西）
//
// 只比对**名字集合**，不比对结论文案：结论允许随理解加深而改写（那是人读的），
// 但「有没有体检过」是事实，不能漏。
package docscheck

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// bundleOptionFuncRe 匹配返回 Option 的构造函数签名（bundle 里全部单行）。
var bundleOptionFuncRe = regexp.MustCompile(`^func ([A-Z][A-Za-z0-9]*)\([^)]*\) Option \{`)

// bundleOptionNames 从源码收集全部返回 Option 的导出构造函数名。
func bundleOptionNames(t *testing.T, root string) []string {
	t.Helper()
	dir := filepath.Join(root, "pkg", "middleware", "bundle")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读 bundle 目录: %v", err)
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("读 %s: %v", name, err)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if m := bundleOptionFuncRe.FindStringSubmatch(line); m != nil {
				out = append(out, m[1])
			}
		}
	}
	sort.Strings(out)
	return out
}

// catalogNames 解析文档围栏 bundle-option-catalog 的第一列。
func catalogNames(t *testing.T, doc string) []string {
	t.Helper()
	var out []string
	for _, line := range fencedLines(doc, "bundle-option-catalog") {
		name, _, ok := strings.Cut(line, "|")
		if !ok {
			t.Fatalf("围栏行缺少 `Option|分组|结论` 结构: %q", line)
		}
		out = append(out, strings.TrimSpace(name))
	}
	sort.Strings(out)
	return out
}

// TestBundleOptionCatalogCoversCode 双向对账：代码的 Option 集合 == 清单。
func TestBundleOptionCatalogCoversCode(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "docs", "devel", "zh-CN", "选项语义体检.md"))
	if err != nil {
		t.Fatalf("读 选项语义体检.md: %v", err)
	}
	doc := string(raw)

	code := bundleOptionNames(t, root)
	inDoc := catalogNames(t, doc)

	// 防空转：bundle 现役 23 个 Option；派生失效时本判据会「全绿而什么都不判」。
	if len(code) < 20 {
		t.Fatalf("从 bundle 源码只派生到 %d 个 Option（%s）——小于 20 视为派生失效",
			len(code), strings.Join(code, " "))
	}

	inDocSet := make(map[string]bool, len(inDoc))
	for _, n := range inDoc {
		inDocSet[n] = true
	}
	codeSet := make(map[string]bool, len(code))
	for _, n := range code {
		codeSet[n] = true
	}

	for _, n := range code {
		if !inDocSet[n] {
			t.Errorf("bundle 导出了 %s(...) Option，但体检清单没有登记——新增 Option 必须回答"+
				"「配了会不会不生效 / 缺省会怎样 / 与相近的会不会混」，并把结论写进清单（见该文档「三个问题」）", n)
		}
	}
	for _, n := range inDoc {
		if !codeSet[n] {
			t.Errorf("体检清单登记了 %s，但 bundle 里没有返回 Option 的同名构造函数——"+
				"要么它被删/改名了（同步清单），要么清单写错了", n)
		}
	}
}
