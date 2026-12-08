// stability_test.go 钉住稳定性分级清单（P1-7）：档位表里的条目必须真实存在，
// 且三档各自的**定义样本**不能掉队。
//
// 立规的因由：分级文档最常见的腐烂方式不是写错档位，而是「条目早就删了/改名了，
// 表还写着」。这种表读起来毫无症状，却让「Stable」这个词失去可核对性。所以判据
// 做三件事：每个代码路径在仓库里找得到；能定位到包的「包.符号」条目，符号必须
// 真的导出；每一档必须出现它承诺覆盖的那几项。
package docscheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stabilitySection 截取文档中某个二级标题到下一个二级标题之间的正文。
func stabilitySection(t *testing.T, doc, heading string) string {
	t.Helper()
	start := strings.Index(doc, "## "+heading)
	if start < 0 {
		t.Fatalf("稳定性分级缺「## %s」一节——档位消失，判据已空转", heading)
	}
	rest := doc[start+len("## "+heading):]
	if next := strings.Index(rest, "\n## "); next >= 0 {
		rest = rest[:next]
	}
	return rest
}

// backtickedPaths 抽出正文里反引号包的包路径形条目（含 / 的才当路径）。
func backtickedPaths(section string) []string {
	var out []string
	for _, chunk := range strings.Split(section, "`") {
		if strings.Contains(chunk, "/") && !strings.ContainsAny(chunk, " \t（），。") {
			out = append(out, chunk)
		}
	}
	return out
}

// TestStabilityTiers 核对三件事：三档齐全、Stable/Experimental 覆盖承诺样本、
// 且条目里写的代码路径在仓库中真实存在。
func TestStabilityTiers(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "docs", "参考", "稳定性分级.md"))
	if err != nil {
		t.Fatalf("读 稳定性分级.md: %v", err)
	}
	doc := string(raw)

	// 1) 每档必须出现的「定义样本」：这些条目是档位的证据，删了档位就名不副实。
	samples := map[string][]string{
		"Stable":       {"app", "assembly", "transport.Server", "api.Cleanup"},
		"Experimental": {"Reconcile", "MCP", "MountComponent", "encoding.Registry"},
		"Internal":     {"internal/docscheck", "plan-cache.json"},
	}
	for heading, wants := range samples {
		section := stabilitySection(t, doc, heading)
		for _, want := range wants {
			if !strings.Contains(section, want) {
				t.Errorf("「%s」档缺样本 %q——这一档没有覆盖它承诺的面", heading, want)
			}
		}
	}

	// 2) 条目里的包路径必须在仓库中存在（目录或同名 .go 文件）。
	//    只看 Stable 与 Experimental：Internal 档刻意写的是「不该进你代码」的东西，
	//    其中计划缓存、批次代号本来就不是包。
	for _, heading := range []string{"Stable", "Experimental"} {
		for _, p := range backtickedPaths(stabilitySection(t, doc, heading)) {
			if strings.Contains(p, "*") {
				continue // 通配形（workflow/*）由目录存在性代表
			}
			if !pathExistsInRepo(root, p) {
				t.Errorf("「%s」档写了不存在的路径 %q——条目已经腐烂，请改档位表或改仓库", heading, p)
			}
		}
	}

	// 3) 弃用流程必须在文里：分级没有流程就只是标签。
	for _, want := range []string{"## 弃用流程", "Deprecated:", "reserved"} {
		if !strings.Contains(doc, want) {
			t.Errorf("缺弃用流程要素 %q", want)
		}
	}
}

// backtickedDottedSymbols 抽出正文里反引号包的「包.符号」形条目（形如 encoding.Registry）。
//
// 为什么要单独的抽取器：backtickedPaths 只收**含 / 的路径形**，符号形条目从来
// 不在它视野里——这正是 J8 边那个洞（表写了代码没有的符号，判据仍是绿的）。
//
// 三重收紧避免误报：只收单级点分（不带第二只点）、只收**首字母大写**的目标
// （Go 导出符号必大写，于是 app.stop_timeout 这类配置字段名自然不入列）、
// 包名部分必须是标识符形。
func backtickedDottedSymbols(section string) []string {
	var out []string
	for _, chunk := range strings.Split(section, "`") {
		if chunk == "" || strings.ContainsAny(chunk, " \t（），。/*") {
			continue
		}
		i := strings.IndexByte(chunk, '.')
		if i <= 0 || i == len(chunk)-1 {
			continue
		}
		pkg, sym := chunk[:i], chunk[i+1:]
		if strings.Contains(sym, ".") || sym[0] < 'A' || sym[0] > 'Z' {
			continue // 多级条目（api.Node.Strategy）与非导出名（配置字段）都不是符号条目
		}
		if !isIdentLike(pkg) || !isIdentLike(sym) {
			continue
		}
		out = append(out, chunk)
	}
	return out
}

// isIdentLike 判定字符串是否形如 Go 标识符（字母/下划线开头、后续字母数字下划线）。
func isIdentLike(s string) bool {
	for i, r := range s {
		ok := r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (i > 0 && r >= '0' && r <= '9')
		if !ok {
			return false
		}
	}
	return s != ""
}

// TestStabilityTierSymbolsExist 钉住「表里写的符号必须在代码里真的导出」。
//
// 为什么单独一条：pathExistsInRepo 只核包路径——“encoding.Registry”这类
// 「包.符号」条目即使符号被删或改名，路径那条判据仍然是绿的，表就成了承诺
// 代码没有的东西（J8）。能定位到包的条目在这里逐符号核对；定位不到
// （如 api.RuntimeDeps 的 api 不是包目录）跳过，不误报。
func TestStabilityTierSymbolsExist(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "docs", "参考", "稳定性分级.md"))
	if err != nil {
		t.Fatalf("读 稳定性分级.md: %v", err)
	}
	doc := string(raw)

	checked := 0
	for _, heading := range []string{"Stable", "Experimental"} {
		for _, p := range backtickedDottedSymbols(stabilitySection(t, doc, heading)) {
			i := strings.IndexByte(p, '.')
			pkgDir, sym := p[:i], p[i+1:]
			names := exportedNamesInPkg(root, pkgDir)
			if names == nil {
				continue // 不是仓库里的包目录（api 等），跳过
			}
			checked++
			if !names[sym] {
				t.Errorf("「%s」档写了 %q，但 %s 包里没有导出符号 %q——表在承诺代码没有的东西（J8）", heading, p, pkgDir, sym)
			}
		}
	}
	// 防空转：能定位的符号条目太少说明表结构变了（或条目被挪去了不可核形式），
	// 这条判据随即失去意义。
	if checked < 3 {
		t.Fatalf("只核到 %d 个符号条目，want ≥ 3——判据可能已空转", checked)
	}
}

// exportedNamesInPkg 返回仓库内某包（非测试源码）的导出名集合；目录不存在或没有
// 非测试源码时返回 nil（表示「这不是仓库里的包」，调用方据此跳过而不是报错）。
//
// 逐文件 parser.ParseFile 而不用 parser.ParseDir：后者自 Go 1.25 起被标记弃用
// （不考虑 build tag 的归属推断不可靠），而本条判据只要「这个包里有没有这个
// 导出名」，逐文件解析已经够了。
func exportedNamesInPkg(root, dir string) map[string]bool {
	full := filepath.Join(root, dir)
	fi, err := os.Stat(full)
	if err != nil || !fi.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		return nil
	}
	out := map[string]bool{}
	parsed := 0
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(full, name), nil, 0)
		if err != nil {
			continue
		}
		parsed++
		for _, d := range f.Decls {
			switch decl := d.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil && decl.Name.IsExported() {
					out[decl.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							out[s.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								out[n.Name] = true
							}
						}
					}
				}
			}
		}
	}
	if parsed == 0 {
		return nil
	}
	return out
}

// pathExistsInRepo 判定包路径是否在仓库中真实存在（目录存在，或通配形去掉 /* 后存在）。
//
// 输入只来自 backtickedPaths，它只收**含 / 的路径形**——“transport.Server”这类
// 「包.符号」条目根本不入列（它们由 backtickedDottedSymbols + 符号判据单独处理）。
// 先前这里有一个「形如 pkg.Symbol 直接放过」的分支，在新判据到位后已彻底不可达，
// 留着只会让人误以为符号条目被这兜住了。
func pathExistsInRepo(root, p string) bool {
	candidates := []string{p, strings.TrimSuffix(p, "/*")}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if fi, err := os.Stat(filepath.Join(root, c)); err == nil && fi.IsDir() {
			return true
		}
	}
	return false
}
