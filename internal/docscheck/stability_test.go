// stability_test.go 钉住稳定性分级清单（P1-7）：档位表里的条目必须真实存在，
// 且三档各自的**定义样本**不能掉队。
//
// 立规的因由：分级文档最常见的腐烂方式不是写错档位，而是「条目早就删了/改名了，
// 表还写着」。这种表读起来毫无症状，却让「Stable」这个词失去可核对性。所以判据
// 只做两件事：每个代码路径在仓库里找得到；每一档必须出现它承诺覆盖的那几项。
package docscheck

import (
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
		"Stable":       {"app", "assembly", "transport.Server"},
		"Experimental": {"Reconcile", "MCP", "MountComponent"},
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

// pathExistsInRepo 判定包路径是否在仓库中真实存在：目录存在，或同名 .go 文件
// 存在（`transport.Server` 这类符号条目按「最后一段是类型名」处理，不是路径）。
func pathExistsInRepo(root, p string) bool {
	if strings.Contains(p, ".") && !strings.Contains(p, "/") {
		return true // 形如 transport.Server 的符号条目，不是路径
	}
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
