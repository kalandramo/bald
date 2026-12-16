// option_catalog_test.go 钉住两份「选项语义体检」清单与代码一致。
//
// 立规因由（2026-12-10）：两处静默缺陷（授权缺省、Logging 后写失效）都在
// 「docscheck 全绿 + build/vet 全绿 + 单测全绿」下存活很久——判据守的是已知
// 规格，而漏掉的是「没有被写成规格的静默」。第三处（OnRole 注册序）是同一轮
// 体检在 api 层命中的。这类问题的防线只有一条：**新增 Option 时必须回答那三个
// 问题**。本判据把这个要求变成机械可查的：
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

// optionFuncRe 匹配返回 Option 的构造函数签名。
//
// 不能用 `\([^)]*\)`：参数里带函数类型时（`BeforeStart(fn func(context.Context) error)`）
// 嵌套括号会让它漏匹配——api 层的 39 个里有 8 个是这种形状，用窄正则会把它们
// 当成「不存在」。贪婪版配合行尾锚点 ` Option {` 是安全的（Option 构造都是单行签名）。
var optionFuncRe = regexp.MustCompile(`^func ([A-Z][A-Za-z0-9]*)\(.*\) Option \{`)

// optionNamesIn 从目录下的非测试源码收集全部返回 Option 的导出构造函数名。
func optionNamesIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读 %s: %v", dir, err)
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
			if m := optionFuncRe.FindStringSubmatch(line); m != nil {
				out = append(out, m[1])
			}
		}
	}
	sort.Strings(out)
	return out
}

// optionNamesInDirs aggregates compatibility and lightweight implementation
// packages so the semantic catalog covers the bundle API family after a split.
func optionNamesInDirs(t *testing.T, dirs ...string) []string {
	t.Helper()
	set := make(map[string]bool)
	for _, dir := range dirs {
		for _, name := range optionNamesIn(t, dir) {
			set[name] = true
		}
	}
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// catalogNames 解析文档围栏的第一列（`Option|分组|结论`）。
func catalogNames(t *testing.T, doc, fence string) []string {
	t.Helper()
	var out []string
	for _, line := range fencedLines(doc, fence) {
		name, _, ok := strings.Cut(line, "|")
		if !ok {
			t.Fatalf("围栏 %s 的行缺少 `Option|分组|结论` 结构: %q", fence, line)
		}
		out = append(out, strings.TrimSpace(name))
	}
	sort.Strings(out)
	return out
}

// assertCatalogMatches 双向对账，并做防空转下限。
func assertCatalogMatches(t *testing.T, code, inDoc []string, minCount int, dir string) {
	t.Helper()
	if len(code) < minCount {
		t.Fatalf("从 %s 只派生到 %d 个 Option（%s）——小于 %d 视为派生失效",
			dir, len(code), strings.Join(code, " "), minCount)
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
			t.Errorf("%s 导出了配置入口 %s(...)，但体检清单没有登记——新增 Option/构造器必须回答"+
				"「配了会不会不生效 / 缺省会怎样 / 与相近的会不会混」，并把结论写进清单（见该文档「三个问题」）", dir, n)
		}
	}
	for _, n := range inDoc {
		if !codeSet[n] {
			t.Errorf("体检清单登记了 %s，但 %s 里没有返回 Option 的同名构造函数——"+
				"要么它被删/改名了（同步清单），要么清单写错了", n, dir)
		}
	}
}

// readChecklistDoc 读「选项语义体检」全文（两份清单同一份文档）。
func readChecklistDoc(t *testing.T, root string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "docs", "devel", "zh-CN", "选项语义体检.md"))
	if err != nil {
		t.Fatalf("读 选项语义体检.md: %v", err)
	}
	return string(raw)
}

// TestBundleOptionCatalogCoversCode bundle 层：23 个横切链 Option 与清单一致。
func TestBundleOptionCatalogCoversCode(t *testing.T) {
	root := repoRoot(t)
	doc := readChecklistDoc(t, root)
	dirs := []string{filepath.Join(root, "middleware", "bundle"), filepath.Join(root, "middleware", "bundle", "standard")}
	assertCatalogMatches(t, optionNamesInDirs(t, dirs...), catalogNames(t, doc, "bundle-option-catalog"), 20, strings.Join(dirs, ", "))
}

// TestApiOptionCatalogCoversCode api 层：39 个声明面 Option 与清单一致。
func TestApiOptionCatalogCoversCode(t *testing.T) {
	root := repoRoot(t)
	doc := readChecklistDoc(t, root)
	dir := filepath.Join(root, "api")
	assertCatalogMatches(t, optionNamesIn(t, dir), catalogNames(t, doc, "api-option-catalog"), 35, dir)
}

// retryConfigRe 匹配 retry 族的配置入口：Option / HedgeOption 构造器与三个
// 带配置语义的构造函数（New / NewHedger / NewBulkhead）。FixedBackoff 之类
// 是策略构造（返回 Backoff），不改变 Retrier 行为，不入清单。
var retryConfigRe = regexp.MustCompile(`^func ([A-Z]\w*)\(.*\) (?:Option|HedgeOption) \{`)

// retryCtorRe 匹配带配置语义的构造函数。
var retryCtorRe = regexp.MustCompile(`^func (New|NewHedger|NewBulkhead)\(`)

// retryConfigNames 收集 retry 族全部配置入口。
func retryConfigNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读 %s: %v", dir, err)
	}
	seen := map[string]bool{}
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
			if m := retryConfigRe.FindStringSubmatch(line); m != nil {
				seen[m[1]] = true
			}
			if m := retryCtorRe.FindStringSubmatch(line); m != nil {
				seen[m[1]] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// TestRetryCatalogCoversCode retry 层：12 个配置入口（9 Option/HedgeOption +
// 3 构造器）与清单一致。
func TestRetryCatalogCoversCode(t *testing.T) {
	root := repoRoot(t)
	doc := readChecklistDoc(t, root)
	dir := filepath.Join(root, "retry")
	assertCatalogMatches(t, retryConfigNames(t, dir), catalogNames(t, doc, "retry-option-catalog"), 10, dir)
}
