package docscheck

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// 本文件把「docscheck 的镜像注册表」与「cli 侧真实注册表」的同步从注释约定
// 变成机器判定。
//
// 为什么需要这份重复：根 module 不能 import cli module（cli 是零 replace 的
// 独立 module，install 语义决定的），所以 docscheck 不得不镜像一份
// checkerRule。镜像的固有风险是漂移——cli 侧加了 checker 而这边没跟上，卡声明
// 会在闸门里被误判为「未知 checker」；反过来镜像里留着一个已不存在的 checker
// 则会让卡声明假装被机器守住了。TestCheckerRuleRegistryMatchesCLI 直接解析
// check.go 的 map 字面量逐项对账，两个方向都判。

// cliCheckerRulePath 是 cli 侧注册表的唯一真相源（相对仓库根）。
var cliCheckerRulePath = filepath.Join("cli", "internal", "convention", "check.go")

// checkerRuleAnchor 是 map 字面量的起始锚点。
const checkerRuleAnchor = "var checkerRule = map[string]string{"

// checkerRuleEntryRe 匹配 map 字面量里的一条 "name": "rule-id"。
var checkerRuleEntryRe = regexp.MustCompile(`"([^"]+)"\s*:\s*"([^"]+)"`)

// errAnchorMissing 表示 check.go 的结构变了、锚点找不到（重构时同步本文件）。
var errAnchorMissing = errors.New(checkerRuleAnchor + " not found in " + cliCheckerRulePath)

// TestCheckerRuleRegistryMatchesCLI 双向对账镜像注册表与 cli 的 checkerRule。
func TestCheckerRuleRegistryMatchesCLI(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, cliCheckerRulePath))
	if err != nil {
		t.Fatalf("read %s: %v", cliCheckerRulePath, err)
	}
	parsed, err := parseCheckerRuleMap(string(raw))
	if err != nil {
		t.Fatalf("parse checkerRule: %v", err)
	}
	// G1 的收口线：检查器族只许增不许减，防止「覆盖率悄悄退步」。
	if len(parsed) < 17 {
		t.Fatalf("checkerRule has %d entries, want >= 17", len(parsed))
	}

	// 「条目必须有实现」对账（adv-checkers G3 的防稀释关）：checkerRule 里每个
	// 名字必须在 registry 里有函数、registry 里每个实现必须绑了规则。没有这道
	// 对账，「删真 checker + 凑假条目」保持 len>=17 且 coverage 不变——门禁的
	// 数量线就是空头支票。cli 侧运行时守卫（runCheck 开头）同源。
	impls, err := parseRegistryMap(string(raw))
	if err != nil {
		t.Fatalf("parse registry: %v", err)
	}
	for name := range parsed {
		if !impls[name] {
			t.Errorf("checkerRule has %q but registry has no implementation — pad entry (deletes nothing, adds nothing)", name)
		}
	}
	for name := range impls {
		if _, ok := parsed[name]; !ok {
			t.Errorf("registry has implementation %q but checkerRule does not bind it to a rule", name)
		}
	}

	for name, rule := range parsed {
		mirrored, ok := checkerRuleRegistry[name]
		if !ok {
			t.Errorf("cli 注册表有 checker %q（%s），docscheck 镜像缺它——同步 checkerRuleRegistry", name, rule)
			continue
		}
		if mirrored != rule {
			t.Errorf("checker %q 绑定的规则不一致：cli=%s docscheck=%s", name, rule, mirrored)
		}
	}
	for name := range checkerRuleRegistry {
		if _, ok := parsed[name]; !ok {
			t.Errorf("docscheck 镜像有 checker %q，cli 注册表已无——镜像过期", name)
		}
	}
}

// parseCheckerRuleMap 抽出 check.go 里 checkerRule 的 map 字面量并逐条解析。
// 行注释先剥掉：注释里出现的引号不该被当成条目。
func parseCheckerRuleMap(src string) (map[string]string, error) {
	start := strings.Index(src, checkerRuleAnchor)
	if start < 0 {
		return nil, errAnchorMissing
	}
	rest := src[start+len(checkerRuleAnchor):]
	end := strings.Index(rest, "\n}")
	if end < 0 {
		return nil, errAnchorMissing
	}
	out := map[string]string{}
	for _, line := range strings.Split(rest[:end], "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		for _, m := range checkerRuleEntryRe.FindAllStringSubmatch(line, -1) {
			out[m[1]] = m[2]
		}
	}
	if len(out) == 0 {
		return nil, errAnchorMissing
	}
	return out, nil
}

// registryAnchor / registryEntryRe 解析 check.go 的 registry（checker 名 → 实现
// 函数）表：值必须是 check 开头的标识符，借形状把注释与字符串值天然挡掉。
const registryAnchor = "var registry = map[string]checker{"

var registryEntryRe = regexp.MustCompile(`"([^"]+)"\s*:\s*(check\w+)`)

// parseRegistryMap 抽出 registry 的 map 字面量并逐条解析。
func parseRegistryMap(src string) (map[string]bool, error) {
	start := strings.Index(src, registryAnchor)
	if start < 0 {
		return nil, errors.New(registryAnchor + " not found in " + cliCheckerRulePath)
	}
	rest := src[start+len(registryAnchor):]
	end := strings.Index(rest, "\n}")
	if end < 0 {
		return nil, errors.New(registryAnchor + " closing brace not found")
	}
	out := map[string]bool{}
	for _, line := range strings.Split(rest[:end], "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		for _, m := range registryEntryRe.FindAllStringSubmatch(line, -1) {
			out[m[1]] = true
		}
	}
	if len(out) == 0 {
		return nil, errors.New(registryAnchor + " parsed empty")
	}
	return out, nil
}

// TestCheckerRulesAreDeclaredByCards 钉住「registry 里的 checker 必须被某张卡
// 声明」这条设计约束（checkers.go 头注释原话：runCheck 遍历 cards → 卡的 checks
// 列表，注册了但没人声明的 checker 是死代码）。
//
// 为什么需要它（2026-12-11 判据可信度体检实测）：既有 TestCheckerRuleRegistryMatchesCLI
// 只对账 check.go ↔ registry ↔ docscheck 镜像**三者内部**，完全不读卡文件。于是
// 删掉一张带 `checks:` 的卡时，没有一条判据会红——那张卡声明的 checker 就此成为
// 死代码，约定里说的「卡闸门会暴露漂移」并不存在。TestConventionCards 也守不住：
// 它的防空转下限写的是「至少 6 张」，而实际有 26 张，删十几张照样绿。
//
// 反向在这里：每个 checker 的 key 必须能在某张卡的 checks 列表里找到。少一张卡，
// 它声明的那条 checker 立刻无处安放 → 红。
func TestCheckerRulesAreDeclaredByCards(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, cliCheckerRulePath))
	if err != nil {
		t.Fatalf("read %s: %v", cliCheckerRulePath, err)
	}
	rules, err := parseCheckerRuleMap(string(raw))
	if err != nil {
		t.Fatalf("parse checkerRule: %v", err)
	}
	// 防空转：解析逻辑坏掉时这里是 0，不能让它变成「全部通过」。
	if len(rules) < 17 {
		t.Fatalf("checkerRule 只解析到 %d 条（want ≥ 17）——解析失效，本判据会空转", len(rules))
	}

	dir := filepath.Join(root, "cli", "internal", "convention", "cards")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read cards dir: %v", err)
	}
	declared := map[string]string{} // checker 名 → 声明它的卡
	cards := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".md") {
			continue
		}
		cards++
		cardRaw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read card %s: %v", name, err)
		}
		_, checks := parseCardFrontMatter(t, string(cardRaw))
		for _, c := range checks {
			declared[c] = name
		}
	}
	if cards < 20 {
		t.Fatalf("只读到 %d 张卡（want ≥ 20）——卡目录被误删或遍历失效", cards)
	}

	for name := range rules {
		if _, ok := declared[name]; !ok {
			t.Errorf("checker %q 已注册（check.go 的 checkerRule）但没有任何卡在 checks: 里声明它——"+
				"runCheck 遍历卡才会跑到它，无人声明即死代码；补一张卡的 checks 项，或删掉这条注册", name)
		}
	}
}
