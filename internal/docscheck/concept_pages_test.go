// concept_pages_test.go 钉住 docs/概念/ 的两条准入规则（用户把它总结成三条，
// 这里能核的是其中两条——「跨版本稳定」要靠人判断）。
//
//  1. **不写历史**：正文不出现演进叙述词与批次代号。概念页的读者查「这是什么
//     意思」，不关心它是什么时候变成这样的；变化过程属于 docs/历史/迁移/。
//     这一条与 current-architecture.md 的判据共用同一份检测逻辑，避免两套标准。
//  2. **有唯一入口**：README 的表是目录页，它必须与磁盘上的文件**双向**一致——
//     新增概念页没进表，读者就找不到它；表里列了不存在的文件，读者点进去是 404。
//     两向都要判，只判一向的话「漏登记」会静默通过。
package docscheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// conceptLinkRe 抽 README 表格里指向**同目录**概念页的链接目标。
//
// 目标名允许非 ASCII：概念页文件名是中文（`装配模型.md`），只写 [A-Za-z] 会让
// 判据永远抽到空集——那种「判据空转」比判据红更危险（它一直是绿的）。
// 排除含 `/` 的目标：那是指向别的目录，不属于本目录页的清单。
var conceptLinkRe = regexp.MustCompile(`\[[^\]]*\]\(([^/()\s]+\.md)\)`)

// TestConceptPagesHaveNoHistoryNarrative 概念页正文不出现历史叙述/批次代号。
func TestConceptPagesHaveNoHistoryNarrative(t *testing.T) {
	root := repoRoot(t)
	dir := filepath.Join(root, "docs", "概念")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读 docs/概念/: %v", err)
	}

	scanned := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || e.Name() == "README.md" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("读 %s: %v", e.Name(), err)
		}
		lines := strings.Split(string(raw), "\n")
		if len(lines) < 20 {
			t.Errorf("%s 只有 %d 行——文件被截断或分割失效，判据会漏检", e.Name(), len(lines))
		}
		scanned++
		for i, line := range lines {
			// 概念页**不豁免**历史链接行：这里就不该有指向历史层的链接。
			for _, hit := range historyNarrativeOf(line) {
				t.Errorf("docs/概念/%s:%d 出现演进叙述/批次代号 %q——概念页只写长期成立的东西，历史内容放 docs/历史/迁移/",
					e.Name(), i+1, hit)
			}
		}
	}
	if scanned < 2 {
		t.Fatalf("只扫到 %d 个概念页（want ≥ 2）——判据可能已空转", scanned)
	}
}

// TestConceptIndexMatchesFiles README 的表与磁盘文件双向一致。
func TestConceptIndexMatchesFiles(t *testing.T) {
	root := repoRoot(t)
	dir := filepath.Join(root, "docs", "概念")
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatalf("读 docs/概念/README.md: %v", err)
	}

	listed := map[string]bool{}
	for _, m := range conceptLinkRe.FindAllStringSubmatch(string(readme), -1) {
		listed[m[1]] = true
	}
	if len(listed) == 0 {
		t.Fatal("README 表格里没有一条概念页链接——判据失去意义")
	}

	// 方向一：表里的链接必须指向真实文件（点进去不是 404）。
	for name := range listed {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("docs/概念/README.md 列了 %q，但该文件不存在——目录页在指向不存在的东西", name)
		}
	}

	// 方向二：磁盘上的概念页必须进表（否则读者找不到它）。
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读 docs/概念/: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || e.Name() == "README.md" {
			continue
		}
		if !listed[e.Name()] {
			t.Errorf("docs/概念/%s 没有出现在 README 的表里——新增概念页必须同时登记，否则目录页会退化成部分清单",
				e.Name())
		}
	}
}
