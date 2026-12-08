// adapter_catalog_test.go 钉住公开门面里「可用适配器清单」与代码的双向一致。
//
// 立规的因由：这张清单是使用者「接一个后端该 import 哪」的唯一入口。表最常见的
// 腐烂方式与稳定性分级同款——条目早就改名/删了，表还写着（J8：表不承诺代码没有
// 的东西）；另一种同样静默的腐烂是**新增适配器没进表**，于是清单从「清单」退化
// 成「部分清单」，读者会以为没列出来的就是不存在。
//
// 两条方向各一条判据：
//
//	正向  表里每行的 import 目录存在、入口符号真实导出、段路径在该目录源码里出现；
//	反向  仓库里每个导出 AppProvider 的包（白名单除外）都必须出现在表里。
//
// 白名单只有一个：transport/client（它是出站客户端的装配面，不是段驱动 Provider
// ——它的 AppProvider 不消费契约段）。
package docscheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// catalogRow 是清单表的一行。
type catalogRow struct {
	Seg string // 契约段路径，如 broker.kafka
	Imp string // import 路径（相对仓库根），如 broker/kafka/contract
	Sym string // 入口符号，如 AppProvider
	Key string // 产物键，如 broker.kafka.kafka（可为 —）
}

var catalogRowRe = regexp.MustCompile("^\\| `([a-z0-9._-]+)` \\| `([a-z0-9/._-]+)` \\| `([A-Z]\\w+)` \\| `([^`]*)` \\|$")

// parseAdapterCatalog 从公开门面文档的「可用适配器清单」一节抽出表行。
func parseAdapterCatalog(t *testing.T, doc string) []catalogRow {
	t.Helper()
	heading := "## 可用适配器清单"
	start := strings.Index(doc, heading)
	if start < 0 {
		t.Fatalf("公开门面缺「%s」一节——清单消失，反向判据会退化成空转", heading)
	}
	section := doc[start:]
	if next := strings.Index(section[len(heading):], "\n## "); next >= 0 {
		section = section[:len(heading)+next]
	}
	var rows []catalogRow
	for _, line := range strings.Split(section, "\n") {
		m := catalogRowRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		rows = append(rows, catalogRow{Seg: m[1], Imp: m[2], Sym: m[3], Key: m[4]})
	}
	if len(rows) < 10 {
		t.Fatalf("只解析到 %d 行清单（want ≥ 10）——表格式变了会让本判据静默空转", len(rows))
	}
	return rows
}

// pkgExportsFunc 报告目录下非测试源码是否导出该函数。
func pkgExportsFunc(dir, sym string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	re := regexp.MustCompile(`(?m)^func ` + regexp.QuoteMeta(sym) + `\b`)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		if re.Match(src) {
			return true
		}
	}
	return false
}

// pkgMentions 报告目录下非测试源码里是否出现某个字符串字面量形。
func pkgMentions(dir, lit string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		if strings.Contains(string(src), `"`+lit+`"`) {
			return true
		}
	}
	return false
}

// TestAdapterCatalogMatchesCode 正向：表里每行都得在代码里成立。
func TestAdapterCatalogMatchesCode(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "docs", "参考", "公开门面.md"))
	if err != nil {
		t.Fatalf("读 公开门面.md: %v", err)
	}
	for _, row := range parseAdapterCatalog(t, string(raw)) {
		dir := filepath.Join(root, row.Imp)
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			t.Errorf("清单写了 import `%s`，目录不存在（J8：表不能承诺代码没有的东西）", row.Imp)
			continue
		}
		if !pkgExportsFunc(dir, row.Sym) {
			t.Errorf("清单写了 `%s` 包的 `%s`，但该包没有导出这个函数", row.Imp, row.Sym)
		}
		if !pkgMentions(dir, row.Seg) {
			t.Errorf("清单写了段 `%s`，但 `%s` 的非测试源码里没有这个段路径字面量——要么段改了名，要么入口搬了家", row.Seg, row.Imp)
		}
	}
}

// TestAdapterCatalogCoversAllProviders 反向：仓库里每个段驱动 AppProvider 都得进表。
//
// 这条防的是「清单变部分清单」——新增适配器不进表时，读者会把「没列出来」读成
// 「不存在」，比没有清单更误导。
func TestAdapterCatalogCoversAllProviders(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "docs", "参考", "公开门面.md"))
	if err != nil {
		t.Fatalf("读 公开门面.md: %v", err)
	}
	inTable := map[string]bool{}
	for _, row := range parseAdapterCatalog(t, string(raw)) {
		inTable[row.Imp] = true
	}
	// 白名单：出站客户端装配面，不消费契约段，不属这张表。
	exempt := map[string]string{
		"transport/client/contract": "出站客户端的装配面，不消费契约段",
	}

	var missing []string
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "_example" || name == "tools" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if !regexp.MustCompile(`(?m)^func AppProvider\(`).Match(src) {
			return nil
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if inTable[rel] {
			return nil
		}
		if _, ok := exempt[rel]; ok {
			return nil
		}
		missing = append(missing, rel)
		return nil
	})
	if err != nil {
		t.Fatalf("遍历仓库: %v", err)
	}
	for _, p := range missing {
		t.Errorf("`%s` 导出了 AppProvider，但公开门面的适配器清单里没有它——新增适配器必须同时进表，否则清单变「部分清单」", p)
	}
}
