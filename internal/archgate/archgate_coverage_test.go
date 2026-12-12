// R-8：补 archgate 的覆盖与触发面判据。既有 archgate_test.go 证明「图内判定
// 有效」，本文件证明「宣称的三条 forbid 条条能触发 + 覆盖边界成文」——两者
// 不同轴，不复用同一判据函数互相背书。
package archgate

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// forbidMutationErrors 对三条 forbid 各注入一条合成违规边，逐条断言判红并
// 点名对应规则。刻意不复用 TestMutationKernelToConcreteTransportFails 的注入
// 表：每条规则的 from 形态不同（层名 vs 包前缀），注入点必须各自选。
//
// 注入边刻意落在 allow 放行的目标层（engine→families）或无层目标（bconf），
// 否则 evaluate 的 allow 越界分支会先 `continue` 吞掉 forbid 检查，红的原因
// 就变成 allow 回退而非规则失效。改 allow 矩阵时须同步检查这三条注入边。
//
// 返回未判红的规则编号，供元验证用例检验判据本身不是空转。
func forbidMutationErrors(cfg archConfig, mod string) []string {
	cases := []struct {
		rule int
		src  string
		imp  string
		want string
	}{
		{0, mod + "/bootstrap", mod + "/transport/http", "显式禁止: kernel"},
		{1, mod + "/pkg/appkit", mod + "/contrib/store-gorm", "显式禁止: " + mod + "/pkg"},
		{2, mod + "/berrors", mod + "/bconf/gen/go/bootstrap/v1", "显式禁止: leaf"},
	}
	var errs []string
	for _, c := range cases {
		nodes := []pkgNode{{path: c.src, imports: []string{c.imp}}}
		vs := evaluate(cfg, nodes)
		hit := false
		for _, v := range vs {
			if v.pkg == c.src && v.imp == c.imp && strings.Contains(v.rule, c.want) {
				hit = true
			}
		}
		if !hit {
			errs = append(errs, fmt.Sprintf("forbid[%d] 变异边 %s -> %s 未判红（want 含 %q，实际 %v）",
				c.rule, c.src, c.imp, c.want, vs))
		}
	}
	return errs
}

// TestAllForbidRulesFireOnMutation 钉三条 forbid 的触发能力：每条注入一条
// 合成边，evaluate 必须判红并点名规则。当前基线只覆盖 rule1，rule2/rule3
// 过去只有「from 有源/to 在真实 import 中出现」的存在性检查。
func TestAllForbidRulesFireOnMutation(t *testing.T) {
	cfg, mod := loadContract(t)
	if len(cfg.Forbid) != 3 {
		t.Fatalf("forbid 规则数 = %d，want 3（新增规则须同步补变异注入）", len(cfg.Forbid))
	}
	for _, err := range forbidMutationErrors(cfg, mod) {
		t.Error(err)
	}
}

// TestForbidMutationGuardIsNotVacuous 是上一条的元验证：把第 i 条（0-based）
// forbid 的 to 逐条改成永不匹配的模式（模拟规则写错/被静默摘除），判据必须
// 精确报出 forbid[i]。只查「整体非空」会让 allow 回退串味时假绿，故逐条核对
// 报错编号。若判据对失效规则仍绿，说明它只是摆设。
func TestForbidMutationGuardIsNotVacuous(t *testing.T) {
	cfg, mod := loadContract(t)
	if len(cfg.Forbid) < 3 {
		t.Fatalf("forbid 规则数 = %d，元验证需要至少 3 条", len(cfg.Forbid))
	}
	for i := range cfg.Forbid {
		broken := cfg
		broken.Forbid = slices.Clone(cfg.Forbid)
		broken.Forbid[i].To = []string{mod + "/never/matched/path"}
		got := forbidMutationErrors(broken, mod)
		found := false
		for _, err := range got {
			if strings.Contains(err, fmt.Sprintf("forbid[%d]", i)) {
				found = true
			}
		}
		if !found {
			t.Errorf("篡改 forbid[%d] 后判据未报该编号（实际 %v）——变异注入判据空转", i, got)
		}
	}
}

// TestGlobMatchSegmentBoundary 钉 globMatch 的 `*` 结尾分支必须有段边界：
// `contrib*` 只命中 contrib 子树，不命中 contribfoo；`transport/http*` 同理。
// 无界 HasPrefix 会让「规则不空转」判据（复用同一函数）跟着一起偏松。
func TestGlobMatchSegmentBoundary(t *testing.T) {
	mod := "github.com/kalandramo/bald"
	for _, c := range []struct {
		pattern string
		path    string
		want    bool
	}{
		{mod + "/contrib*", mod + "/contrib/store-gorm", true},
		{mod + "/contrib*", mod + "/contrib", true},
		{mod + "/contrib*", mod + "/contribfoo", false},
		{mod + "/transport/http*", mod + "/transport/http/contract", true},
		{mod + "/transport/http*", mod + "/transport/httpfoo", false},
		{mod + "/transport/http/*", mod + "/transport/http/contract", true},
	} {
		if got := globMatch(c.path, c.pattern); got != c.want {
			t.Errorf("globMatch(%q, %q) = %v, want %v", c.path, c.pattern, got, c.want)
		}
	}
}

// archMeta 是 .arch.json 的显式口径声明：scope 钉包图范围，excluded_modules
// 列出 go list ./... 不会进入的独立 module，tooling_exempt 记录元层豁免。
type archMeta struct {
	Scope           string   `json:"scope"`
	Excluded        []string `json:"excluded_modules"`
	ToolingExempt   bool     `json:"tooling_exempt"`
	ToolingReason   string   `json:"tooling_exempt_reason"`
	ForbidMutations string   `json:"forbid_mutations"`
	GlobMatch       string   `json:"glob_match"`
	IgnoreHook      string   `json:"ignore_hook"`
}

func readArchMeta(t *testing.T) archMeta {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".arch.json"))
	if err != nil {
		t.Fatalf("读 .arch.json: %v", err)
	}
	var doc struct {
		Meta archMeta `json:"meta"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("解析 .arch.json meta: %v", err)
	}
	return doc.Meta
}

// submoduleDirs 从磁盘现采所有含 go.mod 的子目录（相对仓库根），不用手写
// 第二份名单——新增 module 若未登记，判据应自动报红。
func submoduleDirs(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if d.Name() == ".git" {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(root, path)
		if rel == "." {
			return nil
		}
		if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
			out = append(out, filepath.ToSlash(rel))
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatalf("扫描子 module: %v", err)
	}
	return out
}

// TestSubmoduleScopeExplicit 钉「strict 名义覆盖全 bald 前缀，但包图只含根
// module」的名实不符：所有独立 module 必须在 .arch.json 显式标外，且不得
// 出现在根模块包图里。
func TestSubmoduleScopeExplicit(t *testing.T) {
	meta := readArchMeta(t)
	if meta.Scope != "root-module-only" {
		t.Errorf("meta.scope = %q，want root-module-only（strict 的覆盖范围须成文）", meta.Scope)
	}
	root := repoRoot(t)
	mods := submoduleDirs(t, root)
	if len(mods) < 3 {
		t.Fatalf("磁盘只扫到 %d 个子 module（%v），WalkDir 退化会让标外判据空转", len(mods), mods)
	}
	for _, dir := range mods {
		if !slices.Contains(meta.Excluded, dir) {
			t.Errorf("子 module %q 未在 .arch.json meta.excluded_modules 显式标外", dir)
		}
	}
	// 反向核对：清单里的每一项都必须真实存在，否则陈旧条目会掩盖漂移。
	for _, dir := range meta.Excluded {
		if !slices.Contains(mods, dir) {
			t.Errorf("meta.excluded_modules 的 %q 不是磁盘上的子 module（陈旧条目）", dir)
		}
	}
	// 4 项标外清单只需取一次包图（140+ 包，重复 go list 纯浪费）。
	nodes := graph(t, root)
	mod := "github.com/kalandramo/bald"
	for _, dir := range meta.Excluded {
		for _, node := range nodes {
			if inPrefix(node.path, mod+"/"+dir) {
				t.Errorf("标外 module %q 的包 %s 混入根模块包图", dir, node.path)
			}
		}
	}
}

// TestToolingExemptionDeclared 钉 tooling 层豁免的机器口径：配置显式声明 +
// allow.tooling 全放行 + forbid.from 不含 tooling + 文档成文。四者缺一即报红，
// 防止「文档说豁免、配置偷偷约束」或反向漂移。
func TestToolingExemptionDeclared(t *testing.T) {
	meta := readArchMeta(t)
	if !meta.ToolingExempt || meta.ToolingReason == "" {
		t.Errorf("tooling 豁免未在 .arch.json 显式声明（tooling_exempt / reason 缺失）")
	}
	cfg, _ := loadContract(t)
	for layer := range cfg.Layers {
		if layer == "tooling" {
			continue
		}
		if !slices.Contains(cfg.Allow["tooling"], layer) {
			t.Errorf("allow.tooling 未覆盖层 %q，与「元层全放行」声明不一致", layer)
		}
		// 反向闸：生产层不得把 tooling 列入 allow，否则生产包能 import
		// internal/* 绕过分层，与文档「豁免不构成绕过通道」口径冲突。
		if slices.Contains(cfg.Allow[layer], "tooling") {
			t.Errorf("allow.%s 含 tooling——生产层可绕过分层门禁", layer)
		}
	}
	for _, rule := range cfg.Forbid {
		if rule.From == "tooling" {
			t.Errorf("forbid.from = tooling，与豁免声明冲突")
		}
		// 路径前缀形态（如 github.com/kalandramo/bald/internal/...）同样
		// 等价于 tooling 层，不能只按层名字面量放行。
		for _, prefix := range cfg.Layers["tooling"] {
			if inPrefix(rule.From, prefix) {
				t.Errorf("forbid.from = %q 落在 tooling 层前缀 %q，与豁免声明冲突", rule.From, prefix)
			}
		}
	}
	doc, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "architecture", "current-architecture.md"))
	if err != nil {
		t.Fatalf("读 current-architecture.md: %v", err)
	}
	// 锚定 R-8 段落：两个词必须同段出现，避免文档别处零散字样拼出假绿。
	const anchor = "**`tooling` 层豁免**"
	pos := strings.Index(string(doc), anchor)
	if pos < 0 {
		t.Fatalf("current-architecture.md 缺 R-8 的 tooling 豁免段落（锚点 %q）", anchor)
	}
	para := string(doc)[pos:]
	if end := strings.Index(para, "\n\n"); end >= 0 {
		para = para[:end]
	}
	if !strings.Contains(para, "tooling") || !strings.Contains(para, "豁免") || !strings.Contains(para, "allow") {
		t.Error("R-8 tooling 豁免段落未同时写明 tooling / 豁免 / allow 口径")
	}
}

// ignoreHookErrors 是 Ignore 钩子的使用约束：若 .arch.json 填入 ignore 条目，
// 每条必须在 current-architecture.md 逐条登记，否则整体豁免会静默吞掉违规。
// J1 判据下不删除未调用的钩子，改为给未来使用加闸。
func ignoreHookErrors(cfg archConfig, doc string) []string {
	var errs []string
	for _, p := range cfg.Ignore {
		if !strings.Contains(doc, p) {
			errs = append(errs, "ignore 条目 "+p+" 未在 current-architecture.md 登记")
		}
	}
	return errs
}

// TestIgnoreHookRequiresDocumentation 钉住 `.arch.json` 的 ignore 钩子不得静默：
// 每个被 ignore 掉的路径都必须在 current-architecture.md 里写明为什么豁免——
// 没有理由的豁免是「门禁悄悄放行一处」，比报错更难发现。
func TestIgnoreHookRequiresDocumentation(t *testing.T) {
	// 判据验活：空夹具必须报红，否则后面的实仓断言是空转。
	probe := archConfig{Ignore: []string{"github.com/kalandramo/bald/probe/escape"}}
	if got := ignoreHookErrors(probe, ""); len(got) != 1 {
		t.Fatalf("ignoreHookErrors 空夹具命中 %v，want 1 项——判据失效", got)
	}
	cfg, _ := loadContract(t)
	doc, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "architecture", "current-architecture.md"))
	if err != nil {
		t.Fatalf("读 current-architecture.md: %v", err)
	}
	for _, err := range ignoreHookErrors(cfg, string(doc)) {
		t.Error(err)
	}
}

// TestMetaDeclarationsNameLiveTests 钉住 .arch.json 的 meta 三条文字声明不空转：
// 声明中点名的 Test* 用例必须真实存在于本包（用 AST 扫源码，不靠字符串自证）。
// 删掉或改名任一被点名的用例，声明就失去背书，本用例报红。
func TestMetaDeclarationsNameLiveTests(t *testing.T) {
	meta := readArchMeta(t)
	declared := map[string]string{
		"forbid_mutations": meta.ForbidMutations,
		"glob_match":       meta.GlobMatch,
		"ignore_hook":      meta.IgnoreHook,
	}

	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("读取本包目录: %v", err)
	}
	live := map[string]bool{}
	for _, entry := range entries {
		// 逐文件解析本包测试源码。不用 parser.ParseDir：它自 Go 1.25 起弃用，
		// 而它按 package 归组的能力对本判据没有用处——这里只要各文件里的 Test* 声明。
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, entry.Name(), nil, 0)
		if err != nil {
			t.Fatalf("解析本包测试源码: %v", err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && strings.HasPrefix(fn.Name.Name, "Test") {
				live[fn.Name.Name] = true
			}
		}
	}
	if len(live) < 5 {
		t.Fatalf("本包只发现 %d 个 Test* 函数，AST 扫描退化会让声明核对空转", len(live))
	}
	for field, text := range declared {
		if text == "" {
			t.Errorf("meta.%s 为空——声明缺失", field)
			continue
		}
		// 从声明文本中抽出形如 TestXxx 的标识符（中英文标点/路径都可能相邻）。
		start := 0
		found := 0
		for {
			i := strings.Index(text[start:], "Test")
			if i < 0 {
				break
			}
			i += start
			// 左边界：Test 前不能紧接标识符字符，避免 XTestRealName 这类
			// 假名内嵌真名骗过核对；右侧同样要求 Test 后至少有一个标识符字符。
			isIdent := func(c byte) bool {
				return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_'
			}
			if i > 0 && isIdent(text[i-1]) {
				start = i + 4
				continue
			}
			j := i + 4
			for j < len(text) && isIdent(text[j]) {
				j++
			}
			name := text[i:j]
			if j > i+4 && live[name] {
				found++
			}
			start = j
		}
		if found == 0 {
			t.Errorf("meta.%s 声明 %q 未点名任何真实存在的 Test* 用例（本包发现 %d 个）", field, text, len(live))
		}
	}
}
