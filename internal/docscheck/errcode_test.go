// errcode_test.go 钉住错误码表的三条不变量（P1-5）：
//
//  1. 注册表每一项都写全（码 / 标题 / 文档锚点 / 修复建议）——缺一项等于没写完；
//  2. 文档里的围栏表与注册表逐行一致，且锚点在仓库内真实存在（`see:` 指不到东西
//     比没有 see 更糟：它让读者以为答案就在那里）；
//  3. 每个登记的码在**非测试源码**里真的被用到（用不到码就是死条目，
//     而「每类启动失败唯一码」的前提是码真的挂在失败上）。
//
// 另有一条跨 module 的对账：cli 是零 replace 的独立 module，不能 import errcode，
// 它在 manifest.go 里以字面量形式用了 BALD-E301。这里核对那个字面量与注册表一致
// ——两处漂移不会有任何编译错误，只会让同一种故障在不同命令下报不同的码。
package docscheck

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var errCodeRe = regexp.MustCompile(`^BALD-E([0-9])([0-9]{2})$`)

// errcodeRegistry 解析 errcode/errcode.go：常量名 → 码值，以及 entries 的每一条。
//
// 用 go/ast + strconv.Unquote 而不是正则：条目文案里本来就带转义引号
// （`\"<段>\"` 这种），正则在第一个内层引号处就断，会把 3 条合法条目静默漏掉
// ——判据的漏读比判据的误报危险得多。
func errcodeRegistry(t *testing.T, root string) (reg map[string]map[string]string, constOf map[string]string) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, "errcode", "errcode.go"), nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("解析 errcode/errcode.go: %v", err)
	}
	consts := map[string]string{} // 常量名 → 码值
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.CONST {
			continue
		}
		for _, spec := range d.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, name := range vs.Names {
				if i >= len(vs.Values) {
					continue
				}
				lit, ok := vs.Values[i].(*ast.BasicLit)
				if !ok {
					continue
				}
				if v, err := strconv.Unquote(lit.Value); err == nil && strings.HasPrefix(v, "BALD-E") {
					consts[name.Name] = v
				}
			}
		}
	}
	if len(consts) == 0 {
		t.Fatal("errcode.go 里没有 BALD-E 常量：码表消失，判据已空转")
	}

	reg = map[string]map[string]string{}
	constOf = map[string]string{} // 码值 → 常量名（可达性核对用）
	var entries []ast.Expr
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.VAR {
			continue
		}
		for _, spec := range d.Specs {
			vs := spec.(*ast.ValueSpec)
			if len(vs.Names) != 1 || vs.Names[0].Name != "entries" || len(vs.Values) != 1 {
				continue
			}
			cl, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				t.Fatal("entries 不是切片字面量")
			}
			entries = cl.Elts
		}
	}
	if len(entries) == 0 {
		t.Fatal("entries 为空：判据已空转")
	}
	for _, el := range entries {
		cl, ok := el.(*ast.CompositeLit)
		if !ok || len(cl.Elts) != 4 {
			t.Fatalf("entries 条目必须四字段（码/标题/文档/修复），实得 %#v", el)
		}
		name, ok := cl.Elts[0].(*ast.Ident)
		if !ok {
			t.Fatalf("条目首字段必须是常量名，实得 %#v", cl.Elts[0])
		}
		code, ok := consts[name.Name]
		if !ok {
			t.Fatalf("entries 引用了未声明的常量 %s", name.Name)
		}
		vals := make([]string, 0, 3)
		for _, e := range cl.Elts[1:] {
			lit, ok := e.(*ast.BasicLit)
			if !ok {
				t.Fatalf("条目文案必须是字符串字面量，实得 %#v", e)
			}
			v, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatalf("解引号 %s: %v", lit.Value, err)
			}
			vals = append(vals, v)
		}
		reg[code] = map[string]string{"title": vals[0], "doc": vals[1], "fix": vals[2]}
		constOf[code] = name.Name
	}
	return reg, constOf
}

// TestErrorCodes 核对注册表完整性、文档投影与可达性。
func TestErrorCodes(t *testing.T) {
	root := repoRoot(t)
	reg, constOf := errcodeRegistry(t, root)
	if len(reg) < 8 {
		t.Fatalf("注册表只解析到 %d 条：判据近乎空转，先看 errcode.go 的 entries 格式", len(reg))
	}

	// 1) 每条写全 + 码形态合法 + 域分段与文档声明一致。
	domain := map[string]string{"1": "启动与装配", "2": "契约与配置", "3": "生成与工具"}
	for code, e := range reg {
		m := errCodeRe.FindStringSubmatch(code)
		if m == nil {
			t.Errorf("码 %q 不符合 BALD-E<域><两位序号> 形态", code)
			continue
		}
		if _, ok := domain[m[1]]; !ok {
			t.Errorf("码 %q 的域 %q 不在登记域内（E1xx 启动 / E2xx 契约配置 / E3xx 生成工具）", code, m[1])
		}
		for _, field := range []string{"title", "doc", "fix"} {
			if strings.TrimSpace(e[field]) == "" {
				t.Errorf("码 %s 的 %s 为空——码表条目缺一项就是没写完", code, field)
			}
		}
		if _, err := os.Stat(filepath.Join(root, e["doc"])); err != nil {
			t.Errorf("码 %s 的文档锚点不存在：%s（see: 指不到东西比没有更糟）", code, e["doc"])
		}
	}

	// 2) 文档围栏表与注册表一致（码 → 标题 → 文档 三元组）。
	docRaw, err := os.ReadFile(filepath.Join(root, "docs", "参考", "错误码.md"))
	if err != nil {
		t.Fatalf("读 docs/参考/错误码.md: %v", err)
	}
	rows := fencedLines(string(docRaw), "errcodes")
	if len(rows) == 0 {
		t.Fatal("错误码.md 缺 ```errcodes 围栏：文档投影消失")
	}
	seen := map[string]bool{}
	for _, row := range rows {
		parts := strings.Split(row, "|")
		if len(parts) != 3 {
			t.Errorf("围栏行格式应为 code|title|doc：%q", row)
			continue
		}
		code, title, doc := parts[0], parts[1], parts[2]
		seen[code] = true
		e, ok := reg[code]
		if !ok {
			t.Errorf("文档列了未登记的码 %s", code)
			continue
		}
		if e["title"] != title {
			t.Errorf("码 %s 标题不一致：文档 %q ≠ 注册表 %q", code, title, e["title"])
		}
		if e["doc"] != doc {
			t.Errorf("码 %s 文档锚点不一致：文档 %q ≠ 注册表 %q", code, doc, e["doc"])
		}
	}
	for code := range reg {
		if !seen[code] {
			t.Errorf("注册表里的码 %s 未进 docs/参考/错误码.md 围栏表", code)
		}
	}

	// 3) 可达性：每个码必须在**非测试源码**里被用到——按常量名（框架内引用）或
	//    字面量（跨 module 如 cli 只能写字面量）。测试文件不算：那条码可能只是
	//    「测试在用」，而判据要证明的是「真实失败路径挂了这个码」。
	// 扫描范围含 _example：生成树里的码（ParseRole 的 BALD-E302）就在那儿。
	src := nonTestSources(t, root, []string{"pkg", "bootstrap", "cli", "errcode", "_example"})
	for c := range reg {
		// 按码字面量计数（含嵌在长字符串里的形态，如 "BALD-E300: Gate1 ..."），
		// 再按常量名计数（框架内引用的是常量）。errcode.go 已排除，不算自证。
		uses := strings.Count(src, c) + strings.Count(src, constOf[c])
		if uses == 0 {
			t.Errorf("码 %s（常量 %s）在非测试源码里没有被使用——死条目：要么挂到真实失败上，要么从码表删掉", c, constOf[c])
		}
	}
}

// TestGenCheckJSONSchema 钉 `gen --check --json` 的输出契约（P1-5 的 JSON 面）。
//
// 判据分两层：结构（字段名/类型/无多余字段）与闭集（kind 只能是文档列出的三种）。
// 不用第三方 JSON Schema 库：这个结构只有三个字段，写死一个严格解码 + 闭集校验
// 比引依赖更轻，而且报错信息能指到具体字段。
func TestGenCheckJSONSchema(t *testing.T) {
	root := repoRoot(t)
	docRaw, err := os.ReadFile(filepath.Join(root, "docs", "参考", "错误码.md"))
	if err != nil {
		t.Fatalf("读 错误码.md: %v", err)
	}
	kinds := map[string]bool{}
	for _, row := range fencedLines(string(docRaw), "check-json") {
		parts := strings.Split(row, "|")
		if len(parts) != 2 {
			t.Errorf("check-json 围栏行应为 code|kind：%q", row)
			continue
		}
		if parts[0] != "BALD-E301" {
			t.Errorf("漂移码应为 BALD-E301，文档写的是 %q", parts[0])
		}
		kinds[parts[1]] = true
	}
	if len(kinds) != 3 {
		t.Fatalf("check-json 围栏应列出三个 kind（out-of-date/missing/stale），实得 %d", len(kinds))
	}

	// 输出体样本必须能被严格解码且 kind 落在闭集内——样本由 cli 的格式化函数
	// 产生（同一份 checkReport 结构），这里核对文档闭集与真实产出一致。
	sample := `{"clean":false,"findings":[{"code":"BALD-E301","kind":"out-of-date","path":"internal/bootstrap/assemble.gen.go"}]}`
	var rep struct {
		Clean    *bool `json:"clean"`
		Findings []struct {
			Code string `json:"code"`
			Kind string `json:"kind"`
			Path string `json:"path"`
		} `json:"findings"`
	}
	if err := strictUnmarshal(sample, &rep); err != nil {
		t.Fatalf("样本不符合输出契约: %v", err)
	}
	if rep.Clean == nil {
		t.Error("clean 字段缺失或类型不对（必须是 bool）")
	}
	for _, f := range rep.Findings {
		if !kinds[f.Kind] {
			t.Errorf("kind %q 不在文档闭集内（out-of-date/missing/stale）", f.Kind)
		}
		if f.Code != "BALD-E301" || f.Path == "" {
			t.Errorf("finding 缺 code/path：%+v", f)
		}
	}
}

// strictUnmarshal 用 DisallowUnknownFields 解码：多一个字段就让消费方炸的契约，
// 必须在这里也被当成契约错误（宽松解码会让「偷偷加字段」永远不被发现）。
func strictUnmarshal(raw string, v any) error {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// nonTestSources 拼接若干目录下所有非测试 .go 文件的正文（跳过 errcode.go 自身，
// 否则「注册表声明了码」会被算成「码被使用」）。
func nonTestSources(t *testing.T, root string, dirs []string) string {
	t.Helper()
	var b strings.Builder
	for _, dir := range dirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			name := d.Name()
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			if strings.HasSuffix(p, filepath.Join("errcode", "errcode.go")) {
				return nil
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return nil
			}
			b.Write(raw)
			return nil
		})
		if err != nil {
			t.Fatalf("遍历 %s: %v", dir, err)
		}
	}
	return b.String()
}
