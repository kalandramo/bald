// Package docscheck 守卫文档里相对链接的目标必须存在：文档漂移（引用了已
// 删除的文件/错误的相对路径）在 `go test ./...` 里直接暴露，而不是等读者
// 点开才发现 404。
package docscheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// linkRe 匹配内联 Markdown 链接 `[text](target)`。目标里的空格按 Markdown
// 约定应写作 %20，因此这里不接受裸空格。
var linkRe = regexp.MustCompile(`\[[^\]]*\]\(\s*([^)\s]+)\s*\)`)

// TestDocsLocalLinksExist 检查仓库内所有 Markdown 的相对链接目标存在。
func TestDocsLocalLinksExist(t *testing.T) {
	root := repoRoot(t)
	broken, err := brokenLinks(root)
	if err != nil {
		t.Fatalf("scan docs: %v", err)
	}
	for _, b := range broken {
		t.Errorf("broken link: %s", b)
	}
}

// goDocRefRe 匹配 Go 注释里指向仓库文档的路径。文档名可含空格（如
// "Bald 中间件设计.md"），因此以 ".md" 作右边界而非按空白切词。
var goDocRefRe = regexp.MustCompile(`docs/[^\n]*?\.md`)

// docRef 是 Go 注释里对仓库文档的一次引用。
type docRef struct {
	line int
	path string
}

// goCommentDocRefs 返回 Go 源码注释里引用的 docs/ 路径（行号从 1 起）；
// 外链里的 docs/ 段不算本地引用。
func goCommentDocRefs(src string) []docRef {
	var refs []docRef
	for i, line := range strings.Split(src, "\n") {
		slash := strings.Index(line, "//")
		if slash < 0 {
			continue
		}
		comment := line[slash:]
		for _, loc := range goDocRefRe.FindAllStringIndex(comment, -1) {
			start := strings.LastIndexAny(comment[:loc[0]], " \t(") + 1
			if strings.Contains(comment[start:loc[1]], "://") {
				continue
			}
			refs = append(refs, docRef{line: i + 1, path: comment[loc[0]:loc[1]]})
		}
	}
	return refs
}

// TestGoCommentsReferenceExistingDocs 校验 Go 注释里引用的 docs/ 路径存在：
// 代码注释是文档的第二入口，路径漂移同样会让读者扑空。
func TestGoCommentsReferenceExistingDocs(t *testing.T) {
	root := repoRoot(t)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		src, err := readText(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		for _, ref := range goCommentDocRefs(string(src)) {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(ref.path))); err != nil {
				t.Errorf("%s:%d -> %s", rel, ref.line, ref.path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan go comments: %v", err)
	}
}

// TestGoCommentDocRefs 锚定提取规则：多词文件名、中文名与外链都要按预期处理。
func TestGoCommentDocRefs(t *testing.T) {
	src := strings.Join([]string{
		"// 见 docs/devel/zh-CN/Bald 中间件设计.md 与 docs/devel/zh-CN/应用框架设计.md。",
		"// 外链 https://example.com/docs/README.md 不算本地引用。",
		`x := "docs/not-a-comment.md"`,
	}, "\n")
	refs := goCommentDocRefs(src)
	want := []docRef{
		{line: 1, path: "docs/devel/zh-CN/Bald 中间件设计.md"},
		{line: 1, path: "docs/devel/zh-CN/应用框架设计.md"},
	}
	if len(refs) != len(want) {
		t.Fatalf("got %v, want %v", refs, want)
	}
	for i := range want {
		if refs[i] != want[i] {
			t.Errorf("ref[%d] = %v, want %v", i, refs[i], want[i])
		}
	}
}

// TestBrokenLinksDetectsMissingTarget 用临时目录锚定检查器本身：缺目标必须
// 报错、外链/锚点/代码块必须放行，避免检查器退化成永远通过或误报。
func TestBrokenLinksDetectsMissingTarget(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("docs/ok.md", "exists\n")
	write("docs/README.md", strings.Join([]string{
		"[ok](./ok.md)",
		"[space](./ok%20space.md)",
		"[anchor](#local-heading)",
		"[external](https://example.com/doc.md)",
		"[mail](mailto:dev@example.com)",
		"```",
		"[in fence](./missing-in-fence.md)",
		"```",
		"[missing](./missing.md)",
	}, "\n"))
	write("docs/ok space.md", "exists\n")

	broken, err := brokenLinks(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(broken) != 1 || !strings.Contains(broken[0], "missing.md") {
		t.Fatalf("want exactly the missing target reported, got %v", broken)
	}
}

// brokenLinks 遍历 root 下全部 Markdown（跳过版本库/依赖目录），返回不可
// 解析的相对链接清单（`文件:行 -> 目标`）。外链、纯锚点、站点绝对路径与
// 代码围栏内的示例一律跳过。
func brokenLinks(root string) ([]string, error) {
	var broken []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".md" {
			return nil
		}
		src, err := readText(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		broken = append(broken, checkFile(path, filepath.ToSlash(rel), string(src))...)
		return nil
	})
	return broken, err
}

// checkFile 返回单个 Markdown 文件里的坏链接（`rel:line -> target`）；相对
// 目标以 absPath 所在目录为基准解析。
func checkFile(absPath, rel, src string) []string {
	var broken []string
	inFence := false
	for i, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		for _, m := range linkRe.FindAllStringSubmatchIndex(line, -1) {
			// 排除 Go 泛型调用的误匹配：`Key[T](args)` 里的 `[T](`。
			if m[0] > 0 && isIdentChar(line[m[0]-1]) {
				continue
			}
			target := line[m[2]:m[3]]
			if !localLink(target) {
				continue
			}
			pathPart := target
			if j := strings.IndexByte(pathPart, '#'); j >= 0 {
				pathPart = pathPart[:j]
			}
			if pathPart == "" {
				continue // 纯锚点
			}
			decoded, err := url.PathUnescape(pathPart)
			if err != nil {
				broken = append(broken, rel+":"+strconv.Itoa(i+1)+" -> "+target+" (bad escape)")
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(absPath), filepath.FromSlash(decoded))); err != nil {
				broken = append(broken, rel+":"+strconv.Itoa(i+1)+" -> "+target)
			}
		}
	}
	return broken
}

// localLink 报告链接目标是否需要按相对路径解析到本地文件。只接受「像路径」
// 的目标（含 "/" 或文件扩展名），避免把正文里的 `[T](args)` / 裸标识符当
// 链接。
func localLink(target string) bool {
	switch {
	case target == "", strings.HasPrefix(target, "#"), strings.HasPrefix(target, "/"):
		return false
	case strings.Contains(target, "://"), strings.HasPrefix(target, "mailto:"):
		return false
	case strings.ContainsAny(target, "\"'`<>"):
		return false // 代码示例/占位符，不是真实链接
	case !strings.ContainsAny(target, "./"), strings.HasSuffix(target, "..."):
		return false
	}
	u, err := url.Parse(target)
	return err == nil && u.Scheme == ""
}

// isIdentChar 判断字节是否属于 Go/Markdown 文本里的标识符字符。
func isIdentChar(b byte) bool {
	return b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// moduleLine 取 go.mod 的 module 声明路径（无声明返回空串）。
// 按行解析而不是匹配 `"module <path>\n"`：Windows runner 的检出默认
// core.autocrlf=true，go.mod 落盘成 CRLF 时精确换行匹配会让仓库根
// 「找不到」，三条用例一起红（2026-11-02 ci-windows schedule 实测）。
func moduleLine(raw []byte) string {
	for _, line := range strings.Split(string(raw), "\n") {
		if f := strings.Fields(line); len(f) >= 2 && f[0] == "module" {
			return f[1]
		}
	}
	return ""
}

// readText 读文本文件并把 CRLF 归一成 LF。Windows runner 的检出默认
// core.autocrlf=true，正文带 CR 会让 module-list 围栏正则与链接目标判定
// 失真（2026-11-02 ci-windows schedule 实测「清单消失」）。
func readText(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n")), nil
}

// repoRoot 从测试工作目录（包目录）上溯到含主 module go.mod 的仓库根。
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if b, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil &&
			moduleLine(b) == "github.com/kalandramo/bald" {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repo root (go.mod with module github.com/kalandramo/bald) not found")
		}
		dir = parent
	}
}

// moduleListRe 抓取 Markdown 里以 ```module-list 开栏的代码块——文档中的
// module 清单与派生结果的接缝（见 current-architecture.md §2）。
var moduleListRe = regexp.MustCompile("(?ms)^```module-list\n(.*?)\n```")

// derivedModules 复刻 scripts/list-modules.sh 的谓词：仓库内含 go.mod 的目录，
// 排除 .git/ 与 _example*，根模块记作 "."，字典序返回（相对根、slash 分隔）。
func derivedModules(root string) []string {
	var mods []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		slash := filepath.ToSlash(rel)
		if d.IsDir() {
			if slash == ".git" || d.Name() == ".git" || d.Name() == "node_modules" || d.Name() == "vendor" {
				return filepath.SkipDir
			}
			if strings.HasPrefix(slash, "_example") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "go.mod" {
			dir, relErr := filepath.Rel(root, filepath.Dir(path))
			if relErr != nil {
				return relErr
			}
			if dir == "." {
				mods = append(mods, ".")
			} else {
				mods = append(mods, filepath.ToSlash(dir))
			}
		}
		return nil
	})
	if err != nil {
		return nil
	}
	sort.Strings(mods)
	return mods
}

// documentedModules 返回全部 Markdown 里 module-list 代码块声明的模块集合。
func documentedModules(t *testing.T, root string) map[string]string {
	t.Helper()
	doc := map[string]string{}
	err := filepath.WalkDir(filepath.Join(root, "docs"), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		src, err := readText(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		for _, m := range moduleListRe.FindAllStringSubmatch(string(src), -1) {
			for _, line := range strings.Split(m[1], "\n") {
				if name := strings.TrimSpace(line); name != "" {
					doc[name] = filepath.ToSlash(rel)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan module-list blocks: %v", err)
	}
	return doc
}

// minReleaseUnits 是 S2 扁平化（2026-11-28）后的模块数下限：发布单元恰为
// . / bconf / cobramcp / cli 四个。各闸门的「防空转」守卫原阈值 50 是给
// 多模块形态定的，扁平后失去含义；4 是新的判别线——清单谓词被改坏只会让
// 派生**缩水**（find 失效、目录改名漏统计），低于 4 即谓词已死。
const minReleaseUnits = 4

// TestModuleListMatchesDerivation 把文档里的 module 清单钉在真实派生结果上：
// 「新增模块没进文档」这类漂移光靠链接检查测不出来，此处逐条比对两个方向。
func TestModuleListMatchesDerivation(t *testing.T) {
	root := repoRoot(t)
	mods := derivedModules(root)
	if len(mods) < minReleaseUnits {
		t.Fatalf("派生到 %d 个 module，连扁平形态的 4 个发布单元都不全——谓词失效，本闸门已空转", len(mods))
	}
	doc := documentedModules(t, root)
	if len(doc) == 0 {
		t.Fatal("没有任何 ```module-list 代码块：清单消失，闸门已空转")
	}
	for _, m := range mods {
		if _, ok := doc[m]; !ok {
			t.Errorf("module %s 未出现在文档清单里", m)
		}
	}
	for m, where := range doc {
		if !slices.Contains(mods, m) {
			t.Errorf("文档清单里的 %s（%s）在仓库中不是 module", m, where)
		}
	}
}

// TestModuleDerivationMatchesScript 用真实脚本给上面的复刻背书：Go 侧谓词必须
// 与 scripts/list-modules.sh（CI 与 Taskfile 唯一的清单来源）逐行一致。
// Windows 无 POSIX sh，跳过。
func TestModuleDerivationMatchesScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("scripts/list-modules.sh 需要 POSIX sh")
	}
	root := repoRoot(t)
	out, err := exec.Command("sh", filepath.Join(root, "scripts", "list-modules.sh")).Output()
	if err != nil {
		t.Fatalf("run scripts/list-modules.sh: %v", err)
	}
	var want []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			want = append(want, strings.TrimPrefix(line, "./"))
		}
	}
	sort.Strings(want)
	got := derivedModules(root)
	if len(got) != len(want) {
		t.Fatalf("Go 派生 %d 个，脚本派生 %d 个", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("derivation[%d] = %s, want %s", i, got[i], want[i])
		}
	}
}

// rootModulePath 是聚合根的 module 声明路径。
const rootModulePath = "github.com/kalandramo/bald"

// moduleOfImport 按最长前缀把 import 路径归到属主 module（返回其在仓库里的
// 目录，根 module 为 "."）；不属于本仓任何 module 的外部导入返回 ""。
func moduleOfImport(importPath string, mods []string) string {
	bestDir, bestLen := "", -1
	for _, dir := range mods {
		mp := rootModulePath
		if dir != "." {
			mp += "/" + dir
		}
		if importPath == mp || strings.HasPrefix(importPath, mp+"/") {
			if len(mp) > bestLen {
				bestDir, bestLen = dir, len(mp)
			}
		}
	}
	return bestDir
}

// importPathsFromGoSource / singleImportRe 等辅助曾服务于已退役的
// TestPkgDoesNotImportRepoTools（ADR-0009：pkg/ 已物理迁移，该判据由 archgate
// 的 tooling 层接管）。它们随之删除——保留未使用的辅助函数是 J2 的反面（死代码）。

// moduleOfDir 按最长前缀把仓库内目录（slash 相对根）归到属主 module；没有更长的
// module 前缀命中时归根 module（"."）。与 moduleOfImport 同源，只是输入是目录。
func moduleOfDir(dirSlash string, mods []string) string {
	bestDir, bestLen := ".", -1
	for _, m := range mods {
		if m == "." {
			continue
		}
		if dirSlash == m || strings.HasPrefix(dirSlash, m+"/") {
			if len(m) > bestLen {
				bestDir, bestLen = m, len(m)
			}
		}
	}
	return bestDir
}

// packagesByModule 把仓库里每个 .go 文件所在目录归到属主 module，返回
// module → 包目录集合（slash 相对根）。仓库根目录本身不参与（根不是包目录）。
func packagesByModule(root string, mods []string) (map[string]map[string]bool, error) {
	pkgs := map[string]map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".qoder", "node_modules", "vendor":
				return filepath.SkipDir
			}
			if strings.HasPrefix(filepath.Base(path), "_example") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		dir, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(dir)
		if slash == "." {
			return nil
		}
		owner := moduleOfDir(slash, mods)
		if pkgs[owner] == nil {
			pkgs[owner] = map[string]bool{}
		}
		pkgs[owner][slash] = true
		return nil
	})
	return pkgs, err
}

// diffPkgs 比对包集合：返回预期外的（extra）与不见了的（missing），各自字典序。
func diffPkgs(got map[string]bool, want []string) (extra, missing []string) {
	for p := range got {
		if !slices.Contains(want, p) {
			extra = append(extra, p)
		}
	}
	for _, p := range want {
		if !got[p] {
			missing = append(missing, p)
		}
	}
	sort.Strings(extra)
	sort.Strings(missing)
	return extra, missing
}

// TestModulePackageSets 钉住 S2 扁平化（2026-11-28）后的归属契约：
// 聚合根 = 框架全部（contract/kernel/kit/adapter + 本仓工具包），独立单元只剩
// bconf / cobramcp / cli，CLI 继续住自己的 module（§3.4 不变）。形态判据从
// 「根只剩工具」的逐字全集比对改为三面：cli 包集合仍逐字钉死（它的边界就是
// 零 replace 的发布承诺）；根模块必须承接代表抽样包（absorb 没做全当场红）；
// 目录归属必须落进 4 单元（吸收目录若还派生出独立 module，扁平化即失败）。
func TestModulePackageSets(t *testing.T) {
	root := repoRoot(t)
	mods := derivedModules(root)
	pkgs, err := packagesByModule(root, mods)
	if err != nil {
		t.Fatalf("scan packages: %v", err)
	}
	totalPkgs := 0
	for _, set := range pkgs {
		totalPkgs += len(set)
	}
	if totalPkgs < 100 {
		t.Fatalf("只归集到 %d 个包目录，明显低于仓库实际数量——遍历失效，本闸门已空转", totalPkgs)
	}
	wantPkgs := map[string][]string{
		"cli": {"cli/cmd/bald", "cli/internal/codegen", "cli/internal/compose", "cli/internal/convention", "cli/internal/fsatomic", "cli/internal/ide", "cli/internal/prd", "cli/internal/release"},
	}
	for mod, want := range wantPkgs {
		if !slices.Contains(mods, mod) {
			t.Fatalf("派生清单里没有 module %s：包集合无从比对", mod)
		}
		extra, missing := diffPkgs(pkgs[mod], want)
		if len(extra) > 0 {
			t.Errorf("module %s 里出现了预期外的包 %v：应归属哪个 module？（risk-review.md §3.1/§3.4）", mod, extra)
		}
		if len(missing) > 0 {
			t.Errorf("module %s 里预期的包不见了 %v：判据已过期，请核对 §3.1/§3.4 后更新本清单", mod, missing)
		}
	}
	// 聚合根承接抽样：contract（pkg/appkit）、kit（bootstrap）、adapter
	// （transport/http、cache/redis、registry/etcd、transport/cron/contract）、
	// 源适配（bconfig/nacos）、工具（internal/docscheck、tools/coverage-merge）。
	for _, p := range []string{
		"internal/appkit", "bootstrap", "transport/http", "cache/redis",
		"registry/etcd", "transport/cron/contract", "bconfig/nacos",
		"internal/docscheck", "tools/coverage-merge",
	} {
		if !pkgs["."][p] {
			t.Errorf("包 %s 未归属聚合根（根包数=%d）：S2「合并后 import 路径逐字不变」的形态被破坏", p, len(pkgs["."]))
		}
	}
	// 独立单元抽样 + 被吸收目录必须仍归根（出现独立 module 即回潮）。
	for dir, wantMod := range map[string]string{
		"bconf":                  "bconf",
		"bconf/tlsconf":          "bconf",
		"cobramcp":               "cobramcp",
		"cobramcp/examples/task": "cobramcp",
		"cli/cmd/bald":           "cli",
		"transport/http":         ".",
		"contrib/store-gorm":     ".",
		"workflow/argo":          ".",
	} {
		if got := moduleOfDir(dir, mods); got != wantMod {
			t.Errorf("目录 %s 应归属 module %q，实际归属 %q", dir, wantMod, got)
		}
	}
}

// TestPkgDoesNotImportRepoTools 已退役（ADR-0009）。
//
// 原语义：`pkg/`（契约/内核层）不得依赖本仓工具层（`internal/`、`tools/`）。
// 物理迁移后 `pkg/` 不复存在，而这条语义已被 `.arch.json` 的 tooling 层**完整接管**：
// tooling 层 allow 全部层，但其余各层（leaf/spi/api/kernel/kit/engine/families/compose）
// 的 allow **都不含 tooling**——任何非工具包 import `internal/archgate`、
// `internal/docscheck`、`tools/*` 都会在 `TestNoLayerViolations` 里红。
// 保留本条只会与 archgate 重复（J2 重复税），故删除；判据索引随重生成自动更新。

// TestModuleOfImport 锚定归属判定本身：嵌套 module 必须按最长前缀胜出，
// 否则上面的叶子判据会把 `pkg/...` 误判成根依赖（或反过来漏判）。
// 第二组故意把长前缀排在短前缀之前——只靠「后到的匹配覆盖」的实现会在这组上红，
// 从而证明长度比较真的在起作用。
func TestModuleOfImport(t *testing.T) {
	cases := []struct {
		imp, want string
	}{
		{"github.com/kalandramo/bald/internal/appkit", "."},
		{"github.com/kalandramo/bald/transport/grpc", "transport/grpc"},
		{"github.com/kalandramo/bald/transport", "transport"},
		{"github.com/kalandramo/bald/log", "log"},
		{"github.com/kalandramo/bald/cli/internal/codegen", "cli"},
		{"github.com/kalandramo/bald/cli", "cli"},
		{"github.com/kalandramo/bald/internal/docscheck", "."},
		{"github.com/you/other", ""},
	}
	for _, mods := range [][]string{
		{".", "cli", "log", "transport", "transport/grpc"},
		{"transport/grpc", ".", "cli", "transport", "log"},
	} {
		for _, c := range cases {
			if got := moduleOfImport(c.imp, mods); got != c.want {
				t.Errorf("moduleOfImport(%q, %v) = %q, want %q", c.imp, mods, got, c.want)
			}
		}
	}
}

// requiresModulePathDirectly 判断 go.mod 是否**直接** require 了指定 module：
// 命中且该行不带 `// indirect` 标记。indirect 行是裁剪图对传递依赖的显式登记
// （tidy 会自动补删），不构成 import 耦合；入边判定只数直接行——把「构建图里有」
// 与「import 耦合」分开，是 2026-11-30 cli 幽灵 require 清除后的口径（此前
// requiresModulePath 连 indirect 一起数，把 cobramcp 传递依赖的记账行误判成入边）。
func requiresModulePathDirectly(raw []byte, mod string) bool {
	inBlock := false
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if f[0] == "require" {
			if len(f) == 3 && f[1] == mod {
				return true // 单行 `require mod version`：无注释即直接
			}
			inBlock = f[len(f)-1] == "("
			continue
		}
		if inBlock {
			if f[0] == ")" {
				inBlock = false
				continue
			}
			if f[0] == mod && len(f) == 2 {
				return true // 块内 `mod version`：无注释即直接
			}
		}
	}
	return false
}

// TestAggregateRootRequiresAreIntentional 钉住 S2 扁平化后的入边契约：聚合根是
// 框架唯一发布单元，目标拓扑刻意只留一条入边——cobramcp → 根（它 import 的
// log 与 transport/mcp 已并入根）。bconf 是根的下层（require 即成环）；cli 依赖
// 瘦身要求它对框架面只经 cobramcp 传递、不直接 require 根。入边按 **import 耦合**
// 判定：直接 require（无 // indirect）= 潜在 import 边，硬失败；// indirect 记账行
// 是 tidy 对 cobramcp 传递依赖的如实登记（cobramcp v0.5.0 import 根包 ⇒ cli 构建图
// 必含根），不构成入边，放行。这条必须硬失败——本地 `replace` 让违反它的代码照样
// 编译通过，CI 的 build/vet/test 全绿，拓扑回潮只有到发版才显现。
func TestAggregateRootRequiresAreIntentional(t *testing.T) {
	root := repoRoot(t)
	allowed := map[string]bool{"cobramcp": true}
	checked := 0
	for _, m := range derivedModules(root) {
		if m == "." {
			continue
		}
		raw, err := readText(filepath.Join(root, filepath.FromSlash(m), "go.mod"))
		if err != nil {
			t.Fatalf("read %s/go.mod: %v", m, err)
		}
		checked++
		if requiresModulePathDirectly(raw, rootModulePath) && !allowed[m] {
			t.Errorf("module %s 直接 require 了聚合根 %s：S2 目标拓扑里对根的合法入边只有 cobramcp（risk-review.md §3.1 四单元口径）；// indirect 记账行不算入边",
				m, rootModulePath)
		}
	}
	if checked < minReleaseUnits-1 {
		t.Fatalf("只检查了 %d 个非根 module，扁平形态的 3 个独立单元都不全——派生已空转", checked)
	}
}

// goInstallRe 匹配代码围栏内的 `go install <path>@<version>` 行。围栏是文档承诺
// 「复制即可跑」的边界：正文里用内联 code 引用同一条命令往往是在说明它失败
// （《用 bald CLI 起步新服务》§2 正是这么写的），那种不算承诺。
var goInstallRe = regexp.MustCompile(`^[ \t]*go[ \t]+install[ \t]+(\S+@\S+)`)

// goModReplaceCount 数 go.mod 里的 replace 指令条数：单行 `replace a => b` 与
// `replace ( … )` 块内每一行都算。Go 的判据只看条数是否大于 0，与某条 replace
// 是否真被 build 用到无关，所以这里也只数不筛。
func goModReplaceCount(raw []byte) int {
	inBlock, n := false, 0
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if inBlock {
			if f[0] == ")" {
				inBlock = false
				continue
			}
			n++
			continue
		}
		if f[0] != "replace" {
			continue
		}
		if f[len(f)-1] == "(" {
			inBlock = true
			continue
		}
		n++
	}
	return n
}

// installViolations 返回全部 Markdown 代码围栏里「指向本仓 module、而该 module 的
// go.mod 含 replace」的 `go install <path>@<ver>` 行。Go 安装命名包时会抓取目标
// module 的**已发布** go.mod，只要有任何 replace 指令就直接拒绝（本机 Go 1.27.1 的
// cmd/go/internal/load/pkg.go：`if len(f.Replace) > 0`），因此这种命令永远装不上。
// 根模块因 19 条同仓 replace 中招的实况见 risk-review.md §3.4。
func installViolations(root string) ([]string, error) {
	mods := derivedModules(root)
	counts := make(map[string]int, len(mods))
	var out []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".qoder", "node_modules", "vendor":
				// .qoder/ 是知识中心的导出物，已 gitignore、随时重生成，
				// 闸门管不到它，也不能让它把仓库自己的文档判红。
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".md" {
			return nil
		}
		src, err := readText(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)
		inFence := false
		for i, line := range strings.Split(string(src), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inFence = !inFence
				continue
			}
			if !inFence {
				continue
			}
			m := goInstallRe.FindStringSubmatch(trimmed)
			if m == nil {
				continue
			}
			dir := moduleOfImport(strings.SplitN(m[1], "@", 2)[0], mods)
			if dir == "" {
				continue // 外部 module，不在本闸范围
			}
			if _, ok := counts[dir]; !ok {
				raw, err := readText(filepath.Join(root, filepath.FromSlash(dir), "go.mod"))
				if err != nil {
					return err
				}
				counts[dir] = goModReplaceCount(raw)
			}
			if counts[dir] > 0 {
				out = append(out, fmt.Sprintf("%s:%d: go install %s → 本仓 module %s（其 go.mod 有 %d 条 replace，Go 拒绝为它安装命名包，见 risk-review.md §3.4）",
					rel, i+1, m[1], dir, counts[dir]))
			}
		}
		return nil
	})
	return out, err
}

// TestDocsInstallsAreReplaceFree 钉住「文档给的安装命令真的装得上」：仓库 Markdown
// 的围栏里不得出现指向含 replace 之本仓 module 的 go install。
func TestDocsInstallsAreReplaceFree(t *testing.T) {
	violations, err := installViolations(repoRoot(t))
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	for _, v := range violations {
		t.Errorf("%s", v)
	}
}

// TestInstallGateJudgesReplacesNotPaths 锚定判据本身，两个方向都要有：含 replace 的
// 目标必须红（把命令改成合法路径、但 module 仍带 replace 也不行）、零 replace 的
// 目标必须绿、外部 module 与围栏外的命令不参与。缺了后半，这条闸会退化成
// 「凡本仓 module 一律红」；缺了前半，它会在扫描器失效时空转。
func TestInstallGateJudgesReplacesNotPaths(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module github.com/kalandramo/bald\n\ngo 1.27.1\n\nreplace github.com/kalandramo/bald/bconf => ./bconf\n")
	write("bconf/go.mod", "module github.com/kalandramo/bald/bconf\n\ngo 1.27.1\n")
	write("docs/guide.md", strings.Join([]string{
		// 围栏外的裸命令与内联 code 一样只是正文引用，不构成「复制即可跑」的承诺。
		"go install github.com/kalandramo/bald/cmd/bald@v0.36.0",
		"正文里的 `go install github.com/kalandramo/bald/cmd/bald@v1.0.0` 是在说明它装不上，不算承诺。",
		"```bash",
		"go install github.com/kalandramo/bald/cmd/bald@v1.0.0",
		"go install github.com/kalandramo/bald/bconf@v0.17.0",
		"go install github.com/hibiken/asynq/tools/asynq@latest",
		"go install ./cmd/bald",
		"```",
	}, "\n"))

	violations, err := installViolations(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("want exactly 1 violation, got %v", violations)
	}
	if !strings.Contains(violations[0], "docs/guide.md:4") || !strings.Contains(violations[0], "cmd/bald@v1.0.0") {
		t.Fatalf("violation should name the fenced root-module target, got %q", violations[0])
	}
}

// TestCliModuleIsReplaceFree 是 §3.4 走 B（CLI 拆成独立 module）的机器保证。
// Go 为命名包安装某个版本时抓取目标 module 的**已发布** go.mod，只要里面有任意一条
// replace 就直接拒绝（本机 Go 1.27.1 的 cmd/go/internal/load/pkg.go：
// `if len(f.Replace) > 0`），与这条 replace 是否被 build 用到无关。
// 「零 replace」是 cli 唯一的卖点，所以必须钉死：日后顺手加一条
// `replace github.com/kalandramo/bald/bconf => ../bconf` 能让本地 build、task test
// 与 CI 全绿，同时把 go install @tag 永久变红。
func TestCliModuleIsReplaceFree(t *testing.T) {
	root := repoRoot(t)
	if !slices.Contains(derivedModules(root), "cli") {
		t.Fatal("派生清单里没有 cli/：CLI 还没独立成 module（risk-review.md §3.4 走 B）")
	}
	raw, err := readText(filepath.Join(root, "cli", "go.mod"))
	if err != nil {
		t.Fatalf("read cli/go.mod: %v", err)
	}
	if n := goModReplaceCount(raw); n > 0 {
		t.Errorf("cli/go.mod 含 %d 条 replace：Go 会拒绝为它安装命名包，"+
			"go install github.com/kalandramo/bald/cli/cmd/bald@<tag> 永远装不上（§3.4）", n)
	}
	// 入口得真的存在，否则「零 replace 的 module」是空的，装机承诺无从谈起。
	if _, err := os.Stat(filepath.Join(root, "cli", "cmd", "bald", "main.go")); err != nil {
		t.Errorf("cli/cmd/bald/main.go 缺失：闸门失去判定对象（%v）", err)
	}
}

// goWorkTracked 从文件名清单里挑出 go.work / go.work.sum（按 basename，子目录也算）。
func goWorkTracked(files []string) []string {
	var out []string
	for _, f := range files {
		switch filepath.Base(f) {
		case "go.work", "go.work.sum":
			out = append(out, filepath.ToSlash(f))
		}
	}
	return out
}

// TestGoWorkIsNotTracked 钉住 B-iii 的联合开发姿势：go.work 只存在于本机，绝不进
// 版本库。一旦提交，CI 的逐模块 go mod tidy -diff / build / vet 会优先吃到磁盘上的
// 同仓代码，「已发布形态」的判据静默退化成「本机形态」。
func TestGoWorkIsNotTracked(t *testing.T) {
	// 判据本身先验活：夹具命中数不对，后面的实仓断言就是空转。
	if got := goWorkTracked([]string{"README.md", "go.work", "cli/go.work.sum"}); len(got) != 2 {
		t.Fatalf("goWorkTracked 夹具命中 %v，want 2 项——判据失效", got)
	}
	root := repoRoot(t)
	// 无版本库检出（如 verify-published 的 git archive 副本）跳过：本判据在
	// CI 主 test 作业的真实检出里照常执法，副本里失败不代表发布形态有问题。
	if _, err := exec.Command("git", "-C", root, "rev-parse", "--git-dir").Output(); err != nil {
		t.Skip("无 git 检出（发布形态副本）：go.work 跟踪判据在有版本库的作业中执行")
	}
	out, err := exec.Command("git", "-C", root, "ls-files").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var files []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			files = append(files, line)
		}
	}
	if len(files) < 100 {
		t.Fatalf("git ls-files 只返回 %d 个文件——清单异常，本闸门已空转", len(files))
	}
	if got := goWorkTracked(files); len(got) > 0 {
		t.Errorf("go.work 进了版本库 %v：应删掉并加进 .gitignore，否则 CI 的逐模块判据不再是发布形态（§3.4）", got)
	}
}

// TestTaskfileNoPerCommandDir 钉住 Taskfile.yml 的形状：`dir` 只有写在**任务级**
// 才生效，go-task 会静默忽略 `cmds` 条目里的 `dir`（实测 3.52.0：`- cmd: pwd` 配
// `dir: sub` 打印的仍是任务目录）。被忽略时不报错也不失败，于是跨目录的
// `go test ./...` 退化成「把根 module 再跑一遍」——覆盖面凭空消失而结果全绿，
// 正是 §8 那一类假绿。跨目录一律拆成带任务级 dir 的 internal 子任务。
func TestTaskfileNoPerCommandDir(t *testing.T) {
	root := repoRoot(t)
	raw, err := readText(filepath.Join(root, "Taskfile.yml"))
	if err != nil {
		t.Fatalf("read Taskfile.yml: %v", err)
	}
	var perCmd, taskLevel []int
	for i, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		if !strings.HasPrefix(trimmed, "dir:") {
			continue
		}
		lineNo := i + 1
		if len(line)-len(trimmed) > 4 {
			perCmd = append(perCmd, lineNo)
		} else {
			taskLevel = append(taskLevel, lineNo)
		}
	}
	// 防空转：任务级 dir 是这条判据的对照物，一个都没有说明解析没落到形状上。
	if len(taskLevel) == 0 {
		t.Fatal("Taskfile.yml 里没有一条任务级 dir——判据失去对照，本闸门在空转")
	}
	for _, lineNo := range perCmd {
		t.Errorf("Taskfile.yml:%d 在 cmds 条目里写了 dir，go-task 会忽略它；把这条腿拆成带任务级 dir 的 internal 子任务再用 task: 调用", lineNo)
	}
}

// TestTaskfileNoTaskLevelPlatforms 钉住「不要用任务级 platforms 做平台分叉」。
//
// go-task 遇到平台不匹配时是**整任务不执行、退出码 0、零输出**——与「跑过并通过」
// 在 CI 日志里完全无法区分。2026-11-12 核查时 race / ci-workflow-lint /
// deps-multi-major 三条都是这个写法，直接后果是本地 race 覆盖 0 条腿（98 个 module
// 一个没跑），而 `task race` 报的是成功。
//
// 需要按平台分叉时，把判断写进 cmds：一条 `platforms: [windows]` 做显式失败或提示，
// 另一条跑真正的逻辑。这样「不跑」这件事本身是可见的。
func TestTaskfileNoTaskLevelPlatforms(t *testing.T) {
	root := repoRoot(t)
	raw, err := readText(filepath.Join(root, "Taskfile.yml"))
	if err != nil {
		t.Fatalf("read Taskfile.yml: %v", err)
	}
	var taskLevel []int
	tasks := 0
	for i, line := range strings.Split(string(raw), "\n") {
		// 任务定义行：两空格缩进 + 名字 + 冒号（`  race:` / `  tools-golangci-lint:`）。
		if t := strings.TrimLeft(line, " \t"); len(line)-len(t) == 2 && strings.HasSuffix(t, ":") &&
			!strings.HasPrefix(t, "#") && !strings.Contains(t, " ") {
			tasks++
		}
		trimmed := strings.TrimLeft(line, " \t")
		// 注释行不算：本文件头部就用文字解释过这条判据。
		if strings.HasPrefix(trimmed, "#") || !strings.HasPrefix(trimmed, "platforms:") {
			continue
		}
		indent := len(line) - len(trimmed)
		// 任务键缩进 2，其属性 4；`- cmd:` 缩进 6，其属性 8。
		if indent <= 4 {
			taskLevel = append(taskLevel, i+1)
		}
	}
	// 防空转：先证明解析确实落到了这份文件的形状上。否则「一条任务级 platforms 都
	// 没找到」可能只是解析失效，而不是文件干净——那正是本闸门要防的假绿。
	if tasks < 30 {
		t.Fatalf("只解析到 %d 个任务定义（Taskfile.yml 现有 40+）——解析没落到形状上，本闸门在空转", tasks)
	}
	for _, lineNo := range taskLevel {
		t.Errorf("Taskfile.yml:%d 用了任务级 platforms：go-task 会静默跳过整任务并 exit 0（假绿）。改成 cmds 里按平台分叉，或干脆不按平台分叉", lineNo)
	}
}

// TestTaskfileNoCmdExeSyntax 钉住「Taskfile 的命令一律按 POSIX sh 写」。
//
// 实测（go-task 3.52 + Git Bash，Windows）：`platforms: [windows]` 的命令同样由 sh
// 执行——`$HOME` 会展开、`%OS%` 不会。于是 cmd.exe 语法会静默产生副作用或直接失败：
//   - `where x >nul 2>nul`：sh 把 `>nul` 当重定向，在当前目录落一个名为 `nul` 的
//     垃圾文件（已复现），而且存在性判断照样返回 0；
//   - `exit /b 0`：sh 的 exit 不接受两个参数，直接非零退出——「允许失败」变成
//     「必定失败」（proto-example 的 Windows 腿曾如此）。
//
// 两处都已按 sh 改写，这条测试防止再写回去。
func TestTaskfileNoCmdExeSyntax(t *testing.T) {
	root := repoRoot(t)
	raw, err := readText(filepath.Join(root, "Taskfile.yml"))
	if err != nil {
		t.Fatalf("read Taskfile.yml: %v", err)
	}
	patterns := []string{">nul", "exit /b", "2>nul"}
	for i, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "#") {
			continue // 注释里可以提到这些写法（本节就是在解释它们）
		}
		for _, p := range patterns {
			if strings.Contains(line, p) {
				t.Errorf("Taskfile.yml:%d 出现 cmd.exe 语法 %q：命令由 go-task 的 shell 执行，这会在当前目录落垃圾文件或直接失败。改写成 POSIX 形式（`command -v` / `>/dev/null 2>&1` / `|| true`）", i+1, p)
				break // 一行只报一次：`2>nul` 里也含 `>nul`，重复报是噪音
			}
		}
	}
}

// TestWorkflowGoVersionsAgree 钉住「所有作业文件用同一个 Go 补丁版本」。
// 漂移是真实发生过的：`ci-windows` 建出来时 pin 1.27.1，主 ci 后来升到 1.27.3，
// 周界作业继续在不发布的那个工具链上取证（登记册 §7.5「刻意没做 ②」）。
// 只比对 pin 了的文件——`publish-bconf.yml` 不跑 Go 测试，没有这一维。
func TestWorkflowGoVersionsAgree(t *testing.T) {
	root := repoRoot(t)
	dir := filepath.Join(root, ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read .github/workflows: %v", err)
	}
	pinned := 0
	byValue := map[string][]string{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yml") {
			continue
		}
		raw, err := readText(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			value, ok := strings.CutPrefix(trimmed, "go-version:")
			if !ok {
				continue
			}
			value = strings.Trim(strings.TrimSpace(value), `"'`)
			if value == "" {
				t.Errorf("%s:%d go-version 的值为空", e.Name(), i+1)
				continue
			}
			byValue[value] = append(byValue[value], fmt.Sprintf("%s:%d", e.Name(), i+1))
			pinned++
		}
	}
	// 防空转：仓库现在至少有 ci.yml 与 windows.yml 两条 pin，一条都没有说明
	// 匹配没落到形状上（比如 pin 换成了 setup-go 的 `go-version-file`）。
	if pinned < 2 {
		t.Fatalf("只找到 %d 处 go-version pin——判据失去对照，本闸门已空转", pinned)
	}
	if len(byValue) > 1 {
		t.Errorf("作业文件 pin 了 %d 个不同的 Go 版本 %v——周界/发布取证必须用同一个工具链", len(byValue), byValue)
	}
}

// ---- §7.2：有逻辑的 module 必须有测试 ----

// moduleGoFiles 返回 modDir 内**属于该 module** 的 .go 文件（slash 相对路径）。
// 嵌套 module 各自统计（否则根 module 会把全仓吞进来）；`_example*` 与 CI 的
// 清单同源地排除；testdata/.git/vendor/node_modules 不参与编译，也不算覆盖。
func moduleGoFiles(root, modDir string, all map[string]bool) ([]string, error) {
	var files []string
	err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(modDir)), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(rel)
		if d.IsDir() {
			switch d.Name() {
			case ".git", "vendor", "node_modules", "testdata":
				return filepath.SkipDir
			}
			if strings.HasPrefix(slash, "_example") {
				return filepath.SkipDir
			}
			if slash != modDir && all[slash] {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(slash, ".go") {
			files = append(files, slash)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

// topLevelFuncBodies 数出文件里**带函数体**的顶层 func 声明。接口方法没有 Body，
// 所以「只有 interface/type/const 的契约包」天然是 0——这正是闸门不向纯声明包
// 索要测试的依据，而不是一份需要人工维护的豁免名单。
func topLevelFuncBodies(root string, files []string) (int, error) {
	var n int
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(root, filepath.FromSlash(f)), nil, parser.SkipObjectResolution)
		if err != nil {
			return 0, fmt.Errorf("parse %s: %w", f, err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Body != nil {
				n++
			}
		}
	}
	return n, nil
}

// TestModulesWithLogicHaveTests 是风险登记册 §7.2 的闸门。「一个 module 有没有测试」
// 原先只能靠人评审时数文件点数出来——§1.3 那两个零测试适配器（broker/kafka、
// broker/rabbitmq）就是这么发现的，而不是任何闸门响出来的；修完之后这条判据第一次
// 能自己响。
//
// 谓词分两面：
//   - 有可执行逻辑（非测试文件里存在顶层带体 func）的 module 必须有测试文件；
//   - 纯声明 module 不作要求。实测豁免的只有 metrics（两个接口）与
//     transport/subscribe（两个类型），为它们写「断言接口存在」的用例只会让闸门
//     变绿，属假覆盖而不是覆盖。
//
// 百分比阈值刻意没做，且 2026-11-04 把 94 个 module 的基线实测出来之后仍然不做，
// 理由换了：分母不是质量的函数。实测里「每 module ≥ X%」会当场判红 `.`、`cache`、
// `ratelimit` 三个 0.0% —— 它们的 module 根零可执行语句，`go test` 直接报
// `coverage: [no statements]`；而 `registry/nacos` 同一个 module 在 `-short` 是
// 29.3%、去掉 `-short`（真 nacos 在场）是 45.7%。要先给它一条阈值，就得先裁决
// 「零语句 module 算不算分母、生成码算不算、`-short` 算不算」——那是口径裁决而不是
// 覆盖率问题。两条分布与推导见风险登记册 §7.2「7.2 补」；本闸门管的是那条不会随
// 口径漂移的缺口：有可执行逻辑却没有一个测试文件。
func TestModulesWithLogicHaveTests(t *testing.T) {
	root := repoRoot(t)
	mods := derivedModules(root)
	if len(mods) < minReleaseUnits {
		t.Fatalf("派生到 %d 个 module，连扁平形态的 4 个发布单元都不全——谓词失效，本闸门已空转", len(mods))
	}
	set := make(map[string]bool, len(mods))
	for _, m := range mods {
		set[m] = true
	}
	var withLogic, tested int
	for _, m := range mods {
		files, err := moduleGoFiles(root, m, set)
		if err != nil {
			t.Fatalf("scan %s: %v", m, err)
		}
		bodies, err := topLevelFuncBodies(root, files)
		if err != nil {
			t.Fatalf("count func bodies in %s: %v", m, err)
		}
		var tests int
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				tests++
			}
		}
		if tests > 0 {
			tested++
		}
		if bodies == 0 {
			t.Logf("纯声明 module（顶层带体 func=0，测试文件=%d）：%s", tests, m)
			continue
		}
		withLogic++
		if tests == 0 {
			t.Errorf("module %s 有 %d 个顶层函数却一个测试文件都没有——§7.2 的口径是每个有逻辑的 module 都要被执行证据覆盖", m, bodies)
		}
	}
	// 防空转：两面判据各自都要有量，否则「零违规」只是遍历没落到文件上。
	// S2 扁平后基数是 4 个 module（有逻辑的恰是这 4 个），下限取 3 防「全灰」。
	if withLogic < 3 {
		t.Fatalf("只识别到 %d 个有逻辑的 module，低于 4 单元形态的下限——函数体统计失效，本闸门已空转", withLogic)
	}
	if tested < 3 {
		t.Fatalf("只识别到 %d 个含测试文件的 module，低于 4 单元形态的下限——测试文件发现失效，本闸门已空转", tested)
	}
	t.Logf("有逻辑的 module=%d，含测试的 module=%d，总 module=%d", withLogic, tested, len(mods))
}

// acceptanceTabSep 是 scripts/acceptance-gate.sh 里 $'...' 行的 TAB 字面量——
// 文件里写的是「反斜杠 + t」两个字符，不是真空白，所以按这两字节切列。
const acceptanceTabSep = `\t`

// acceptanceLeg 是判据表里的一条腿（列序与脚本文件头一致，tags 恒在最后）。
type acceptanceLeg struct {
	scope, dir, pkg, regex string
}

// acceptanceLegs 从脚本里解析判据表。表与执行在同一个文件里，所以闸门读的是
// 真跑的那张表，不是文档里抄的第二份。
func acceptanceLegs(t *testing.T, root string) []acceptanceLeg {
	t.Helper()
	raw, err := readText(filepath.Join(root, "scripts", "acceptance-gate.sh"))
	if err != nil {
		t.Fatalf("读 acceptance 脚本: %v", err)
	}
	lines := strings.Split(string(raw), "\n")
	// 表必须是 `printf '%s\n' \` 之后一串连续的 $'...' 行：续行链一旦被注释或
	// 空行截断，后面的腿会变成一条独立的「命令找不到」语句——脚本照旧打印
	// 「全部通过」，而表尾那些腿根本没跑。
	inRows := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "rows() {" {
			inRows = true
			continue
		}
		if !inRows {
			continue
		}
		if trimmed == "}" {
			inRows = false
			continue
		}
		if strings.HasPrefix(trimmed, "printf '%s") {
			continue
		}
		if !strings.HasPrefix(trimmed, "$'") {
			t.Fatalf("acceptance-gate.sh:%d 判据表里出现了非判据行（%q）——printf 的续行链会被截断，后面的腿不会执行但脚本仍报绿", i+1, trimmed)
		}
	}
	var legs []acceptanceLeg
	for i, line := range lines {
		// 表在 `printf '%s\n' \` 的续行里，行尾的反斜杠在引号外面。
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "$'") {
			continue
		}
		trimmed = strings.TrimSuffix(trimmed, `\`)
		trimmed = strings.TrimSpace(trimmed)
		if !strings.HasSuffix(trimmed, "'") {
			continue
		}
		cols := strings.Split(strings.TrimSuffix(strings.TrimPrefix(trimmed, "$'"), "'"), acceptanceTabSep)
		if len(cols) != 5 {
			t.Fatalf("acceptance-gate.sh:%d 判据行不是 5 列（%q）——列序是 <ci|no>\\t<模块>\\t<包>\\t<-run 正则>\\t<tags>，改了形状要同步本闸门", i+1, trimmed)
		}
		if cols[0] != "ci" && cols[0] != "no" {
			t.Fatalf("acceptance-gate.sh:%d 的 scope 是 %q，只认 ci/no", i+1, cols[0])
		}
		legs = append(legs, acceptanceLeg{scope: cols[0], dir: cols[1], pkg: cols[2], regex: cols[3]})
	}
	return legs
}

// shortGatedTests 返回 pkgDir 里在 `-short` 下会跳过的顶层测试名。归因做一层：
// 守卫写在 helper 里（示例的 etcdDiscovery / nacosDiscovery）也算——「测试函数自己
// 没调 testing.Short()」不代表它在 -short 下会跑。两层以上不追，仓库里没有那种形状。
func shortGatedTests(t *testing.T, pkgDir string) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	entries, err := os.ReadDir(pkgDir)
	if err != nil {
		t.Fatalf("读包目录 %s: %v", pkgDir, err)
	}
	guarded := map[string]bool{}
	calls := map[string][]string{}
	tests := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(pkgDir, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("解析 %s: %v", e.Name(), err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				continue
			}
			name := fn.Name.Name
			if strings.HasPrefix(name, "Test") {
				tests[name] = true
			}
			var called []string
			hasShort := false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				ce, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch f := ce.Fun.(type) {
				case *ast.SelectorExpr:
					if recv, ok := f.X.(*ast.Ident); ok && recv.Name == "testing" && f.Sel.Name == "Short" {
						hasShort = true
					}
					called = append(called, f.Sel.Name)
				case *ast.Ident:
					called = append(called, f.Name)
				}
				return true
			})
			guarded[name] = hasShort
			calls[name] = called
		}
	}
	out := map[string]bool{}
	for name := range tests {
		if guarded[name] {
			out[name] = true
			continue
		}
		for _, c := range calls[name] {
			if guarded[c] {
				out[name] = true
				break
			}
		}
	}
	return out
}

// shortSkipExemptions 是「既不在判据表里、也没被任何 CI 作业点名」的 -short 跳过
// 用例。每条都带具体理由，且下面会验它**仍然成立**——用例改名、被重新排进表或排进
// CI，这条豁免就变成红，名单不会烂在那里。
//
// 现在为空，而且**空本身是判据**：这四条示例用例此前靠豁免存续，理由都写着「示例
// module 不在 CI（见 §7.1）」；ci.yml 的 `example` 作业把那句话变成假话之后，把它们
// 留在名单里就是拿一条死条目把判据关掉——`seen` 那侧的过期检查正是为此存在。
// 要重新加条目，先确认这条腿真的没有任何作业点名它（第 2 判据只查名字在
// .github/workflows/*.yml 里出现过，方向是误报红，不是误报绿）。
var shortSkipExemptions = map[string]string{}

// TestAcceptanceTableCoversShortSkippedTests 是风险登记册 §8 那条「未闭合的形状」的
// 闸门。acceptance 判据按 `-run` 正则挑用例，而 CI 的 test/race 作业跑的是
// `go test -short`——两条口径之间没有任何东西保证「-short 跳过的用例」真被某条
// 腿接住。原先只能靠人对着包数：本轮实测 appkit 269 个顶层测试里一个都不调
// testing.Short()（所以那五条 appkit 腿不存在这类洞），洞只可能开在 codegen 与
// 示例包上；这条闸门把「有没有开」变成机器判。
//
// 判据：判据表覆盖的每个包里，-short 下会跳过的顶层测试必须满足三者之一——
//  1. 被同包的某条腿的正则命中（= 进表）；
//  2. 名字出现在 .github/workflows/ 里（= 有别的作业点名跑它，比如 ci.yml 的
//     非 -short 步骤）；
//  3. 在 shortSkipExemptions 里有理由。
//
// 第 2 条故意只查「名字出现过」：换掉那一步的标题或整步删掉都会让它消失，方向是
// 误报红而不是误报绿。
func TestAcceptanceTableCoversShortSkippedTests(t *testing.T) {
	root := repoRoot(t)
	legs := acceptanceLegs(t, root)
	// 防空转①：表读不出腿，后面「零违规」就只是没遍历到东西。
	if len(legs) < 6 {
		t.Fatalf("只解析出 %d 条判据腿，明显低于表里现有的条数——表格式漂了，本闸门已空转", len(legs))
	}

	pkgRegexes := map[string][]*regexp.Regexp{}
	pkgDirs := map[string]string{}
	for _, l := range legs {
		key := l.dir + "|" + l.pkg
		if _, ok := pkgDirs[key]; !ok {
			pkgDirs[key] = filepath.Join(root, filepath.FromSlash(l.dir), filepath.FromSlash(strings.TrimPrefix(l.pkg, "./")))
			pkgRegexes[key] = nil
		}
		re, err := regexp.Compile(l.regex)
		if err != nil {
			t.Fatalf("判据腿 %s 的正则编译失败: %v", key, err)
		}
		pkgRegexes[key] = append(pkgRegexes[key], re)
	}

	workflows := ""
	err := filepath.WalkDir(filepath.Join(root, ".github", "workflows"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".yml") {
			return err
		}
		b, err := readText(p)
		if err != nil {
			return err
		}
		workflows += string(b)
		return nil
	})
	if err != nil {
		t.Fatalf("读 workflows: %v", err)
	}
	// 防空转②：CI 文本读空了，第 2 条判据会退化成「全部违规」；更要紧的是它可能
	// 被误当成闸门坏了而被反向放宽。
	if !strings.Contains(workflows, "go test") {
		t.Fatal("没读到任何含 go test 的 CI 文本——第 2 条判据失去依据")
	}

	var candidates, inTable, scheduled, exempt int
	var problems []string
	keys := make([]string, 0, len(pkgDirs))
	for k := range pkgDirs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	seen := map[string]bool{}
	for _, key := range keys {
		gated := shortGatedTests(t, pkgDirs[key])
		names := make([]string, 0, len(gated))
		for n := range gated {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, name := range names {
			candidates++
			seen[key+"|"+name] = true
			matched := false
			for _, re := range pkgRegexes[key] {
				if re.MatchString(name) {
					matched = true
					break
				}
			}
			switch {
			case matched:
				inTable++
			case strings.Contains(workflows, name):
				scheduled++
			case shortSkipExemptions[key+"|"+name] != "":
				exempt++
			default:
				problems = append(problems, fmt.Sprintf("%s：这条在 -short 下会跳过，既没进判据表也没有 CI 作业点名——它现在没有任何执行证据", key+"|"+name))
			}
		}
	}
	// 防空转③：一个候选都没扫到，说明归因逻辑没落到文件上。
	if candidates < 3 {
		t.Fatalf("只扫到 %d 个 -short 跳过的用例（实测 6：codegen 2 + 示例 4），归因逻辑失效，本闸门已空转", candidates)
	}
	// 豁免必须是活的：用例改名/重新排进 CI 后，留在名单里的豁免等于把判据悄悄关掉。
	var stale []string
	for k, reason := range shortSkipExemptions {
		if !seen[k] {
			stale = append(stale, fmt.Sprintf("%s（理由：%s）", k, reason))
		}
	}
	if len(stale) > 0 {
		sort.Strings(stale)
		t.Errorf("shortSkipExemptions 里有 %d 条已经不再是要豁免的用例，请删掉：\n  %s", len(stale), strings.Join(stale, "\n  "))
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		t.Errorf("-short 跳过的用例落在两条口径之间（表覆盖包=%d，候选=%d，进表=%d，CI点名=%d，豁免=%d）：\n  %s",
			len(pkgDirs), candidates, inTable, scheduled, exempt, strings.Join(problems, "\n  "))
	}
	t.Logf("判据腿=%d 覆盖包=%d 候选=%d 进表=%d CI点名=%d 豁免=%d", len(legs), len(pkgDirs), candidates, inTable, scheduled, exempt)
}

// ---- §7.31：全局 MeterProvider 写入方必须与闸门表同条数 ----

// otelGlobalImport 是进程全局 MeterProvider 的写入口所在包。
const otelGlobalImport = "go.opentelemetry.io/otel"

// globalMeterGateKeys 从 internal/appkit/provider.go 解析 globalMeterSegments 的字面量键。
// 读源码而不是 import：appkit 与两个适配器分属不同 module，import 即成模块环，
// 而这个变量是非导出的——计划期互斥闸门的「表」因此只能按文本派生。
func globalMeterGateKeys(t *testing.T, root string) map[string]bool {
	t.Helper()
	path := filepath.Join(root, "internal", "appkit", "provider.go")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	keys := map[string]bool{}
	var found bool
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "globalMeterSegments" || len(spec.Values) != 1 {
			return true
		}
		lit, ok := spec.Values[0].(*ast.CompositeLit)
		if !ok {
			t.Errorf("%s: globalMeterSegments 不是复合字面量——本闸门的派生姿势需跟着改", path)
			return false
		}
		found = true
		for _, e := range lit.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				t.Errorf("%s: globalMeterSegments 里有非键值元素", path)
				continue
			}
			lit, ok := kv.Key.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				t.Errorf("%s: globalMeterSegments 的键不是字符串字面量", path)
				continue
			}
			key, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Errorf("%s: 键 %s 解引用失败: %v", path, lit.Value, err)
				continue
			}
			if keys[key] {
				t.Errorf("%s: globalMeterSegments 里 %s 出现了两次", path, key)
			}
			keys[key] = true
		}
		return false
	})
	if !found {
		t.Fatalf("%s 里派生不到 globalMeterSegments——闸门表被改名或删掉时，本条判据必须响而不是空转", path)
	}
	if len(keys) == 0 {
		t.Fatalf("globalMeterSegments 为空——§7.31 的互斥闸门已失效")
	}
	return keys
}

// globalSymbolWriterDirs 派生「在进程全局位上动手」的包目录：非测试源码里以指向
// importPath 的包名（含 import alias）引用 symbol 的文件，按其所在包目录去重。
// wantCall=true 只认调用（`otel.SetMeterProvider(...)`），false 认任何取值
// （`prometheus.DefaultRegisterer` 是变量，传给 Register 才是那条路径）。
// 判 AST 而不是文本命中：仓里有三处注释也写着 SetMeterProvider，按 grep 计数会把
// 注释算成写入方（§7.28 那两条「不要按名字/目录猜」的判据卫生问题在这里同样成立）。
func globalSymbolWriterDirs(t *testing.T, root, importPath, symbol string, wantCall bool) map[string]bool {
	t.Helper()
	mods := derivedModules(root)
	if len(mods) < minReleaseUnits {
		t.Fatalf("派生到 %d 个 module，连扁平形态的 4 个发布单元都不全——谓词失效，本闸门已空转", len(mods))
	}
	all := make(map[string]bool, len(mods))
	for _, m := range mods {
		all[m] = true
	}
	fset := token.NewFileSet()
	dirs := map[string]bool{}
	for _, m := range mods {
		files, err := moduleGoFiles(root, m, all)
		if err != nil {
			t.Fatalf("scan %s: %v", m, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(fset, filepath.Join(root, filepath.FromSlash(f)), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatalf("parse %s: %v", f, err)
			}
			// 该文件里指向 importPath 的包名（无 alias 时按 Go 规则取路径末段）。
			pkgNames := map[string]bool{}
			for _, imp := range file.Imports {
				path, err := strconv.Unquote(imp.Path.Value)
				if err != nil || path != importPath {
					continue
				}
				if imp.Name != nil {
					pkgNames[imp.Name.Name] = true
					continue
				}
				pkgNames[filepath.Base(path)] = true
			}
			if len(pkgNames) == 0 {
				continue
			}
			ast.Inspect(file, func(n ast.Node) bool {
				var expr *ast.SelectorExpr
				switch {
				case wantCall:
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					expr, ok = call.Fun.(*ast.SelectorExpr)
					if !ok {
						return true
					}
				default:
					sel, ok := n.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					expr = sel
				}
				if expr.Sel.Name != symbol {
					return true
				}
				pkgIdent, ok := expr.X.(*ast.Ident)
				if !ok || !pkgNames[pkgIdent.Name] {
					return true
				}
				dirs[filepath.ToSlash(filepath.Dir(f))] = true
				return true
			})
		}
	}
	return dirs
}

// prometheusClientImport 是 client_golang 的包路径，进程默认注册表位在这个包上。
const prometheusClientImport = "github.com/prometheus/client_golang/prometheus"

// globalMeterWriterDirs 派生「把进程全局 OTel MeterProvider 换成自己那一个」的包目录。
func globalMeterWriterDirs(t *testing.T, root string) map[string]bool {
	t.Helper()
	return globalSymbolWriterDirs(t, root, otelGlobalImport, "SetMeterProvider", true)
}

// TestGlobalMeterWritersAreInGateTable 是 §7.31 残余①「表按段路径点名，新写入方
// 不会自动进表」的闸门。
//
// 判的是条数而不是身份映射，这是如实的边界：段路径（metrics、instrumentation.otlp）
// 与包目录（metrics/otel、contrib/observability-otlp/metrics）之间没有可派生的联系，
// 所以「第三个写入方出现但没进表」和「进了表但配错段」这两种情形里，前者必红、后者判不出。
// 加它的理由是形状而非概率：§7.27 的契约化让「谁写全局」从业务侧手工调用变成了配置能
// 点亮的分支，而这个表是手写的——没有闸门时，它只会在新写入方**恰好被人想起来**时才更新。
func TestGlobalMeterWritersAreInGateTable(t *testing.T) {
	root := repoRoot(t)
	keys := globalMeterGateKeys(t, root)
	dirs := globalMeterWriterDirs(t, root)
	// 防空转：写入方一条都没派生到，说明遍历或调用识别没落到文件上，
	// 此时「条数相等」会因为 0==0 而恒绿。
	if len(dirs) < 2 {
		t.Fatalf("只派生到 %d 个全局 MeterProvider 写入方（实测 2 个）——谓词失效，本闸门已空转", len(dirs))
	}
	var writerList, keyList []string
	for d := range dirs {
		writerList = append(writerList, d)
	}
	for k := range keys {
		keyList = append(keyList, k)
	}
	sort.Strings(writerList)
	sort.Strings(keyList)
	if len(dirs) != len(keys) {
		t.Errorf("全局 MeterProvider 写入方有 %d 个 %v，但 internal/appkit 的互斥闸门表只点名 %d 个段 %v——条数不等意味着新写入方没进表，两侧同时被契约装配点亮时仍然按顺序谁赢，§7.31 的缺陷形状回来了",
			len(dirs), writerList, len(keys), keyList)
	}
	t.Logf("写入方=%d %v，闸门表=%d %v", len(dirs), writerList, len(keys), keyList)
}

// TestDefaultRegistryWriterCountIsOne 把 §7.31 残余②「prometheus 默认注册表没有对偶闸门」
// 从一句话变成实测判据：仓内引用 `prometheus.DefaultRegisterer` 的非测试包**恰好一个**
// （现值 `metrics/prometheus`，由 `use_default_registry=true` 点亮）。
// 之所以不建互斥闸门，是因为根本没有第二个写入方可撞——这句话原来是断言，这条判据让它
// 变成会被机器复跑的断言。计数为 0 也判红而不是放行：那意味着这条能力被删了或 import
// 路径漂移，两者都要求同步登记册 §7.31 与 `metrics/prometheus` 的文档，而不是让它静默失效。
func TestDefaultRegistryWriterCountIsOne(t *testing.T) {
	root := repoRoot(t)
	dirs := globalSymbolWriterDirs(t, root, prometheusClientImport, "DefaultRegisterer", false)
	if len(dirs) != 1 {
		var list []string
		for d := range dirs {
			list = append(list, d)
		}
		sort.Strings(list)
		t.Fatalf("进程默认 Prometheus 注册表的仓内写入方数到 %d 个 %v（实测现值 1：`metrics/prometheus`）——为 0 说明这条能力或 import 路径已漂移，需要同步 §7.31 口径；≥2 说明出现了真正的第二个写入方，此时必须像 `globalMeterSegments` 那样给它建按段互斥闸门，而不是继续判红", len(dirs), list)
	}
	for d := range dirs {
		t.Logf("默认注册表写入方=%s（仓内唯一，无可撞对偶 ⇒ 不需要互斥闸门）", d)
	}
}

// markdownCells 按 GFM 的规则切一行表格：竖线前的反斜杠是转义（`\|` 属于单元格内容，
// 不是列分隔符）。用 strings.Split 直接切会把 `.name:1\|c`、`a \| b` 这类代码块里的
// 竖线读成列边界，从而把一行的列数算多——判据自己就复刻它要防的缺陷。
func markdownCells(line string) []string {
	var cells []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '\\' && i+1 < len(line) && line[i+1] == '|':
			cur.WriteByte('|')
			i++
		case line[i] == '|':
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(line[i])
		}
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	return cells
}

// TestRiskRegisterTableIsWellFormed 钉住风险登记册主表的列形状：每行的列数必须与
// 表头一致。缺陷形状是真实出现过的——登记册在写「状态」时把两列并成一列（内容整段
// 落到「置信度」下面，「状态」渲染成空白），以及把带竖线的字面量（如 datadog statsd
// 的 `.name:1|c`、shell 的 `cmd | wc -l`）写进单元格却没转义，于是那一列之后整体右移。
// 这张表是「哪些缺陷已修」的唯一交付面，列一错就会把「已修」读成没读、把证据读成状态，
// 而正文一个字都没变——所以只判形状，不判内容。
func TestRiskRegisterTableIsWellFormed(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, "docs", "architecture", "risk-review.md")
	raw, err := readText(path)
	if err != nil {
		t.Fatalf("read risk-review.md: %v", err)
	}
	lines := strings.Split(string(raw), "\n")

	header := -1
	for i, line := range lines {
		if strings.HasPrefix(line, "| #") && strings.Contains(line, "状态") {
			header = i
			break
		}
	}
	if header < 0 {
		t.Fatal("risk-review.md 里找不到主风险表的表头（`| # … 状态 |`）——判据失去对照，本闸门在空转")
	}
	headerCells := len(markdownCells(lines[header])) - 2
	sep := header + 1
	if sep >= len(lines) || !strings.HasPrefix(lines[sep], "|--") {
		t.Fatalf("risk-review.md:%d 表头下一行不是分隔行（`|--`）——表格形状已不是本判据假定的 GFM 管道表", sep+1)
	}

	rows, escaped := 0, 0
	for i := sep + 1; i < len(lines); i++ {
		line := lines[i]
		if !strings.HasPrefix(line, "|") {
			break // 表格到此结束
		}
		cells := markdownCells(line)
		id := ""
		if len(cells) > 1 {
			id = cells[1]
		}
		if strings.TrimSpace(id) == "" {
			t.Fatalf("risk-review.md:%d 主表数据行的编号单元格为空——表格断裂", i+1)
		}
		rows++
		if len(cells)-2 != headerCells {
			t.Errorf("risk-review.md:%d 行 %q 有 %d 列，表头有 %d 列——列数不一致会让「状态」列错位或留空", i+1, id, len(cells)-2, headerCells)
		}
		if strings.Contains(line, `\|`) {
			escaped++
		}
	}
	if rows == 0 {
		t.Fatalf("主风险表一条数据行都没有（表头 %d 列）——判据在空转", headerCells)
	}
	// 对照物：转义竖线判据只有表里真有一条 `\|` 时才被检验过。
	if escaped == 0 {
		t.Fatal("主表里一条转义竖线都没有 ⇒ 「\\| 不算列边界」这条规则没被执行过，判据在空转")
	}
	t.Logf("主表 %d 列 × %d 行，其中 %d 行含转义竖线", headerCells, rows, escaped)
}

// envImportPath 是「直接读进程环境变量」的唯一入口包。
const envImportPath = "os"

// TestEnvironmentVariableRoutesAreRegistered 是 §7.38 的闸门：bald 的配置取值面只允许
// 一条环境变量通道——契约驱动的 env 层（bconfig/env，键名由 BootstrapConfig 描述符派生，
// 见 §7.7）。除此以外的每一处 os.Getenv/os.LookupEnv 都是「链外的第二条 env 路由」：
// 它能在配置文件、契约 env 层、flag 三层之外改写取值，却不出现在契约里、`--plan` 看不见、
// 热更新不重算，因此必须逐处登记「为什么允许」而不是靠人想起来审计。
//
// 两侧都不抄清单：写入方用 go/ast 在全仓非测试源码里派生（与 §7.31 那条同一谓词，
// 只查真正的调用点，注释里提到 os.Getenv 不算——`cobramcp/config.go:53` 那行被注释掉的
// os.Getenv("PATH") 就是实测过的反例），登记表键即结果集。
//
// 符号集合必须含 Environ：链路上有两条 env 读取**形状**不同——按名查（Getenv/LookupEnv）
// 与全量枚举（os.Environ）。契约 env 层的本体 `bootstrap/config/merge.go:103` 走的是后者
// （遍历全部键、按前缀切点路径），只判前两个符号会把那条正路整个漏掉，而漏掉正路的后果不是
// 「少一条记录」而是**把旁路当唯一路径**：登记表里少一个「这是正路」的锚，将来真旁路进来时
// 无从对照。
func TestEnvironmentVariableRoutesAreRegistered(t *testing.T) {
	root := repoRoot(t)
	dirs := map[string]bool{}
	for _, sym := range []string{"Getenv", "LookupEnv", "Environ"} {
		for d := range globalSymbolWriterDirs(t, root, envImportPath, sym, true) {
			dirs[d] = true
		}
	}
	// 防空转：一条都没派生到说明谓词失效（bconfig/env 本体必定命中 LookupEnv）。
	if len(dirs) == 0 {
		t.Fatal("没有派生到任何读环境变量的包目录 ⇒ 谓词失效，本闸门在空转")
	}
	if !dirs["bconfig/env"] {
		t.Fatal("派生结果里没有 bconfig/env —— 契约 env 层本体必须在集合内，否则谓词已漏掉真路径")
	}
	if !dirs["bootstrap/config"] {
		t.Fatal("派生结果里没有 bootstrap/config —— 全量枚举那条形状（os.Environ）没被读到，" +
			"说明符号集合退化成只按名查，登记表会漏掉正路本体")
	}

	var unknown, stale []string
	for d := range dirs {
		if _, ok := envRouteExceptions[d]; !ok {
			unknown = append(unknown, d)
		}
	}
	for d, why := range envRouteExceptions {
		if !dirs[d] {
			stale = append(stale, d)
		} else if strings.TrimSpace(why) == "" {
			t.Errorf("%s 登记为空理由 ⇒ 每条旁路必须写清为什么允许", d)
		}
	}
	slices.Sort(unknown)
	slices.Sort(stale)
	if len(unknown) > 0 {
		t.Errorf("这些包在未登记的情况下直接读环境变量：%v\n"+
			"要么把它接进契约（配置取值只有 bconfig/env 一条 env 通道），要么进 envRouteExceptions 写清理由", unknown)
	}
	if len(stale) > 0 {
		t.Errorf("envRouteExceptions 里这些目录已经不再读环境变量：%v（删掉条目，不要留死登记）", stale)
	}
	if len(unknown) == 0 {
		t.Logf("读环境变量的包目录 %d 个，逐条有理由：%v", len(dirs), sortedKeys(dirs))
	}
}

// envRouteExceptions 是 §7.38 的登记表：键＝包目录，值＝为什么允许它存在。
// 四条理由都实测过，不是按包名猜的；其中 contrib/store-gorm
// 两条是**在役**的链外 env 输入，属未裁决的口径问题，不是无害豁免。
var envRouteExceptions = map[string]string{
	// 正路本身：键名由 BootstrapConfig 描述符派生（§7.7），三层合并链的一环。
	"bconfig/env": "契约 env 层本体，它不是旁路而是那条正路",
	// 同为正路，但形状是**全量枚举**而非按名查：merge.go:103 遍历 os.Environ() 按前缀切点路径。
	// 两层各判一种形状，缺任何一层的符号，登记表就只剩「按名查」这一条可见的正路。
	"bootstrap/config": "契约 env 层的前缀枚举本体（BALD_<APP>_ 前缀 → 点路径），三层合并链的一环",
	// 独立 CLI 产品面：只用于定位 IDE 配置文件路径（USER/USERPROFILE），
	// 不参与 bald 的取值链；grep 实测两处分别在 *_darwin/*_linux/*_windows.go 里拼路径。
	"cobramcp/internal/cfgmgr/manager/cursor": "拼 IDE 配置文件路径（$USER/$USERPROFILE），不读配置值",
	"cobramcp/internal/cfgmgr/manager/vscode": "同上，VSCode 侧",
	// ↓ 两条是在役的链外输入，§7.38 登记为待 owner 裁决，不是「已豁免即已解决」。
	"contrib/store-gorm": "已知旁路：WithEnv(任意名) 覆盖 database.sql.source 且优先级高于契约段，" +
		"bald-admin 生产代码在用（backend/internal/bootstrap/bootstrap.go:874）；§7.38",
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

var (
	// 锚定到真正的调用行，避免注释或 desc 里出现名字就骗过判据。
	publishedCIRunRe   = regexp.MustCompile(`(?m)^[[:space:]]*run:[[:space:]]*(?:python3 scripts/release-candidate\.py -- )?sh scripts/verify-published\.sh[[:space:]]*$`)
	publishedTaskRunRe = regexp.MustCompile(`(?m)^[[:space:]]*- sh scripts/verify-published\.sh[[:space:]]*$`)
)

// publishedGateMissing 列出「发布形态」门禁链上缺失的环节。R-4 前 CI 只设
// GOWORK=off，入库的 4 条同仓 replace 仍生效——CI 全绿只证明本机形态可编译。
// 三处缺一不可：脚本本体、CI run 调用、Taskfile cmds 调用（本地与 CI 同源）。
func publishedGateMissing(ci, taskfile string, scriptExists bool) []string {
	var missing []string
	if !scriptExists {
		missing = append(missing, "scripts/verify-published.sh")
	}
	if !publishedCIRunRe.MatchString(ci) {
		missing = append(missing, ".github/workflows/ci.yml 用 run 调用 verify-published")
	}
	if !publishedTaskRunRe.MatchString(taskfile) {
		missing = append(missing, "Taskfile.yml 用 cmds 调用 verify-published")
	}
	return missing
}

// TestPublishedShapeGateWired 钉住 R-4：发布形态脚本必须存在且被 CI 与
// Taskfile 同时挂接，防止再次只剩「GOWORK=off + 文档承诺」的空壳门禁。
func TestPublishedShapeGateWired(t *testing.T) {
	// 判据验活：空夹具必须报全三项，否则后面的实仓断言是空转。
	if got := publishedGateMissing("", "", false); len(got) != 3 {
		t.Fatalf("publishedGateMissing 空夹具命中 %v，want 3 项——判据失效", got)
	}
	for _, tc := range []struct {
		line string
		want bool
	}{
		{"run: sh scripts/verify-published.sh", true},
		{"run: python3 scripts/release-candidate.py -- sh scripts/verify-published.sh", true},
		{"# run: sh scripts/verify-published.sh", false},
		{"run: echo sh scripts/verify-published.sh", false},
		{"run: sh scripts/verify-published.sh || true", false},
	} {
		if got := publishedCIRunRe.MatchString(tc.line); got != tc.want {
			t.Errorf("published CI invocation %q: got %t, want %t", tc.line, got, tc.want)
		}
	}
	root := repoRoot(t)
	_, statErr := os.Stat(filepath.Join(root, "scripts", "verify-published.sh"))
	ci, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("读 ci.yml: %v", err)
	}
	tf, err := os.ReadFile(filepath.Join(root, "Taskfile.yml"))
	if err != nil {
		t.Fatalf("读 Taskfile.yml: %v", err)
	}
	if got := publishedGateMissing(string(ci), string(tf), statErr == nil); len(got) > 0 {
		t.Errorf("发布形态门禁链不完整: %s", strings.Join(got, "; "))
	}
}

// raceGapMissing 列出 race 差额清单的缺项：race-skip.txt 的每条整包豁免
// 必须在人读清单里逐条登记（包前缀），且四类运行形态差额缺一不可。
// 与 R-9 的治理判据不同轴：这里只钉「豁免与差额可枚举」，不重复检查文档链接。
func raceGapMissing(skipFile, coverage string) []string {
	var missing []string
	for _, line := range strings.Split(skipFile, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !strings.Contains(coverage, line) {
			missing = append(missing, "整包豁免未登记: "+line)
		}
	}
	for _, want := range []string{"integration", "example", "TestTree_", "proto"} {
		if !strings.Contains(coverage, want) {
			missing = append(missing, "差额类别缺失: "+want)
		}
	}
	return missing
}

// TestRaceCoverageGapEnumeration 钉 R-7 关闭判据：差额清单缺失或空壳时判红，
// 用例级豁免与 .github/race-skip.txt 必须同源。
func TestRaceCoverageGapEnumeration(t *testing.T) {
	if got := raceGapMissing("./x", ""); len(got) != 5 {
		t.Fatalf("raceGapMissing 空夹具命中 %v，want 5 项——判据失效", got)
	}
	root := repoRoot(t)
	skip, err := os.ReadFile(filepath.Join(root, ".github", "race-skip.txt"))
	if err != nil {
		t.Fatalf("读 race-skip.txt: %v", err)
	}
	coverage, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "race-coverage.md"))
	if err != nil {
		t.Fatalf("读 race-coverage.md: %v", err)
	}
	if got := raceGapMissing(string(skip), string(coverage)); len(got) > 0 {
		t.Errorf("race 差额清单不完整: %s", strings.Join(got, "; "))
	}
}

// citesGateMissing 列出「引用核对」门禁链上的缺项。R-9 前 check_cites.py
// 用 p.split('/') 解析 Windows relpath 的反斜杠结果，跨平台口径不一致；
// 且脚本只打印不设退出码、不在 Taskfile/CI 中，矛盾快照可以长期并存。
func citesGateMissing(script, taskfile, ci string) []string {
	var missing []string
	for _, want := range []string{"replace(os.sep, '/')", "--strict", "sys.exit", "doc_path",
		"if STRICT and blocking_problems > 0", "MISSING DOC"} {
		if !strings.Contains(script, want) {
			missing = append(missing, "check_cites.py 缺 "+want)
		}
	}
	if !strings.Contains(taskfile, "check-cites") {
		missing = append(missing, "Taskfile.yml 未暴露 check-cites")
	}
	if !strings.Contains(ci, "check-cites") {
		missing = append(missing, ".github/workflows/ci.yml 未调用 check-cites")
	}
	return missing
}

// TestCitesGateWired 钉住 R-9：引用核对脚本必须跨平台归一化、支持严格退出码，
// 并被 Taskfile 与 CI 同时挂接，防止四个矛盾快照再次长期并存。
func TestCitesGateWired(t *testing.T) {
	if got := citesGateMissing("", "", ""); len(got) != 8 {
		t.Fatalf("citesGateMissing 空夹具命中 %v，want 8 项——判据失效", got)
	}
	root := repoRoot(t)
	read := func(parts ...string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(append([]string{root}, parts...)...))
		if err != nil {
			t.Fatalf("读 %v: %v", parts, err)
		}
		return string(b)
	}
	script := read("docs", "architecture", "tools", "check_cites.py")
	taskfile := read("Taskfile.yml")
	ci := read(".github", "workflows", "ci.yml")
	if got := citesGateMissing(script, taskfile, ci); len(got) > 0 {
		t.Errorf("引用核对门禁链不完整: %s", strings.Join(got, "; "))
	}
}

// proseCitesSnapshots 返回 README 正文区（口径说明到「校验工具与命令」之间）
// 的散文数字快照。R-9 前同一文件并存四处矛盾的 checked cites 值；收敛后
// 正文只保留「指向脚本的唯一口径」，历史数字留在下方修订史账目里。
func proseCitesSnapshots(readme string) []string {
	start := strings.Index(readme, "**引用核对的唯一口径**")
	if start < 0 {
		return []string{"缺「引用核对的唯一口径」锚点"}
	}
	head := readme[start:]
	end := strings.Index(head, "## 校验工具与命令")
	if end >= 0 {
		head = head[:end]
	}
	var out []string
	for _, line := range strings.Split(head, "\n") {
		if strings.Contains(line, "checked cites:") || strings.Contains(line, "problems:") {
			out = append(out, strings.TrimSpace(line))
		}
	}
	return out
}

// TestReadmeHasNoProseCitesSnapshot 钉住「引用核对只有快照一个口径」：架构 README
// 正文不得再手写 `checked cites: N` 这类散文快照——它与生成物会各自漂移，读者
// 无从判断哪个是真的。正文要引用就指 `docs/参考/门面 API 快照.txt` 这类受判据
// 守护的文件。
func TestReadmeHasNoProseCitesSnapshot(t *testing.T) {
	if got := proseCitesSnapshots("**引用核对的唯一口径** x"); len(got) != 0 {
		t.Fatalf("proseCitesSnapshots 空夹具命中 %v，want 0 项——判据失效", got)
	}
	if got := proseCitesSnapshots("**引用核对的唯一口径**\nchecked cites: 1\n"); len(got) != 1 {
		t.Fatalf("proseCitesSnapshots 未检出散文快照: %v", got)
	}
	root := repoRoot(t)
	readme, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "README.md"))
	if err != nil {
		t.Fatalf("读 README.md: %v", err)
	}
	for _, line := range proseCitesSnapshots(string(readme)) {
		t.Errorf("README 正文仍有散文引用快照: %s", line)
	}
}

// changelogRealDuplication 精确统计「有害冗余」：同一版本节内的重复 commit
// 条目、重复版本标题、重复日期标题。刻意排除空行（统计口径噪声）与跨版本节
// 的同一 commit（「每个模块一节」的设计下，跨模块共享提交属预期，不是缺陷）。
// R-9 前用 `sort | uniq -c` 把这两类都算进去，得出 67.9% 的虚高冗余。
func changelogRealDuplication(text string) []string {
	var errs []string
	var date, version string
	seenDates, seenVersions := map[string]bool{}, map[string]bool{}
	commitsInSection := map[string]bool{}
	flush := func() { commitsInSection = map[string]bool{} }
	for _, line := range strings.Split(text, "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "## ") {
			date = s
			flush()
			if seenDates[s] {
				errs = append(errs, "重复日期标题: "+s)
			}
			seenDates[s] = true
			continue
		}
		if strings.HasPrefix(s, "### ") {
			version = s
			flush()
			if seenVersions[s] {
				errs = append(errs, "重复版本标题: "+s)
			}
			seenVersions[s] = true
			continue
		}
		if strings.HasPrefix(s, "- `") {
			key := version + "|" + s
			if commitsInSection[key] {
				errs = append(errs, "同版本节内重复条目: "+version+" § "+s)
			}
			commitsInSection[key] = true
			_ = date
		}
	}
	return errs
}

// TestChangelogHasNoRealDuplication 区分「有害冗余」与「设计性重复」：同版本节内
// 重复的 commit 条目、重复的版本标题、重复的日期标题是有害的（工具或手改出错）；
// 跨模块节共享同一提交是每个模块各一节的设计，不得误报。R-9 前用 `sort | uniq -c`
// 把两类都算进去，得出 67.9% 的虚高冗余。
func TestChangelogHasNoRealDuplication(t *testing.T) {
	// 判据验活：三类有害重复各注入一次，必须全部报红；设计性重复不得误报。
	fake := "# 变更日志\n## 2026-01-01\n\n### a v1\n\n- `abc` feat: x\n- `abc` feat: x\n" +
		"### a v1\n\n- `def` fix: y\n\n## 2026-01-01\n\n### b v2\n\n- `ghi` fix: z\n"
	if got := changelogRealDuplication(fake); len(got) != 3 {
		t.Fatalf("changelogRealDuplication 注入夹具命中 %v，want 3 项（节内重复/版本重复/日期重复各一）——判据失效", got)
	}
	// 跨版本节的同一 commit 是设计性共享，不得报红。
	crossSection := "## d\n### a v1\n- `abc` feat: x\n### b v2\n- `abc` feat: x\n"
	if got := changelogRealDuplication(crossSection); len(got) != 0 {
		t.Fatalf("跨版本节共享提交被误判为冗余: %v", got)
	}
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		t.Fatalf("读 CHANGELOG.md: %v", err)
	}
	for _, err := range changelogRealDuplication(string(b)) {
		t.Errorf("CHANGELOG 有害冗余: %s", err)
	}
}

// TestDevFilesDeclareTrackedStatus 钉：.dev 的交接与诊断文件已入库，文首必须声明
// 入库事实并给出可复跑的验活命令；且不得残留「不入库」这类已被事实推翻的陈述
// （保留「当时计划」式注解同样是误导，直接清理即可）。
func TestDevFilesDeclareTrackedStatus(t *testing.T) {
	root := repoRoot(t)
	for _, name := range []string{"HANDOVER.md", "smell.md"} {
		b, err := os.ReadFile(filepath.Join(root, ".dev", name))
		if err != nil {
			t.Fatalf("读 .dev/%s: %v", name, err)
		}
		for _, prob := range devTrackedStatusProblems(string(b)) {
			t.Errorf(".dev/%s: %s", name, prob)
		}
	}
}

// TestDevTrackedStatusProblems 用合成夹具验活：空文本必须同时报缺两条声明
// （否则文件级用例可能因判据空转而假绿），含失效陈述必须点名到行号。
func TestDevTrackedStatusProblems(t *testing.T) {
	if got := devTrackedStatusProblems(""); len(got) != 2 {
		t.Fatalf("空文本应报 2 条缺声明，got %v", got)
	}
	clean := "> 本文件已入库（`git ls-files .dev/x.md` 可验）。\n"
	if got := devTrackedStatusProblems(clean); len(got) != 0 {
		t.Errorf("合规文本不应报问题，got %v", got)
	}
	got := devTrackedStatusProblems(clean + "> 该文件不入库，仅本机。\n")
	if len(got) != 1 || !strings.Contains(got[0], "不入库") || !strings.Contains(got[0], "第 2 行") {
		t.Errorf("失效陈述应被点名到行号，got %v", got)
	}
}

// devTrackedStatusProblems 返回 .dev 文件在「入库声明」上的问题。
func devTrackedStatusProblems(text string) []string {
	var probs []string
	if !strings.Contains(text, "已入库") {
		probs = append(probs, "缺「已入库」声明")
	}
	if !strings.Contains(text, "git ls-files") {
		probs = append(probs, "入库声明未给可复跑的验活命令（git ls-files）")
	}
	for i, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "不入库") {
			probs = append(probs, fmt.Sprintf("第 %d 行残留「不入库」陈述，与入库事实矛盾", i+1))
		}
	}
	return probs
}

// TestOpenItemsClosedVocabulary 钉 R-9 的开放项清单：状态只能取闭集四值，
// 每行必须有来源与关闭判据；空表则必须在正文显式声明「当前无开放项」。
//
// 为什么下限从「非空」再退一步到「空表可但须声明」（2026-12-12）：债真的清空时，
// 逼着往表里凑数是造假；而静默空表又和「入口失效（表格被删/解析失效）」在文档上
// 同形。区分两者的唯一办法是要求一句显式声明——空表 + 声明 = 债清空，空表 + 无声明
// = 判红。这与 ADR-6 待裁表的「空表即到位」是同一条原则。
func TestOpenItemsClosedVocabulary(t *testing.T) {
	closed := map[string]bool{"待修": true, "进行中": true, "挂账": true, "待同步": true}
	// parse 抽出四列表的数据行，同时收集闭集/缺列问题。
	parse := func(text string) (rows [][4]string, bad []string) {
		inTable := false
		for _, line := range strings.Split(text, "\n") {
			s := strings.TrimSpace(line)
			if !strings.HasPrefix(s, "|") {
				inTable = false
				continue
			}
			cells := strings.Split(strings.Trim(s, "|"), "|")
			for i := range cells {
				cells[i] = strings.TrimSpace(cells[i])
			}
			if len(cells) == 4 && cells[0] == "ID" {
				inTable = true
				continue
			}
			if !inTable || len(cells) != 4 || strings.HasPrefix(cells[0], "---") {
				continue
			}
			if !closed[cells[2]] {
				bad = append(bad, "闭集外状态 "+cells[2]+" @ "+cells[0])
			}
			if cells[3] == "" || cells[1] == "" {
				bad = append(bad, "缺项名/来源与关闭判据 @ "+cells[0])
			}
			rows = append(rows, [4]string{cells[0], cells[1], cells[2], cells[3]})
		}
		return rows, bad
	}
	// openItemsProblems 是判据本体（夹具可直接验活，不必读真实文件）。
	emptyMarker := "当前无开放项"
	openItemsProblems := func(text string) []string {
		rows, bad := parse(text)
		if len(rows) > 0 {
			return bad
		}
		if !strings.Contains(text, emptyMarker) {
			bad = append(bad, "表为空却没有「"+emptyMarker+"」声明——空表可能是被误删，而不是债清空")
		}
		return bad
	}

	// 判据验活：闭集外状态 / 空判据 / 空表无声明，三者必须各自报红。
	if got := openItemsProblems("| ID | 项 | 状态 | 来源与关闭判据 |\n|---|---|---|---|\n| X | x | 已修 | 源 |\n"); len(got) == 0 {
		t.Fatal("闭集外状态未被检出——判据失效")
	}
	if got := openItemsProblems("| ID | 项 | 状态 | 来源与关闭判据 |\n|---|---|---|---|\n| X | x | 待修 |  |\n"); len(got) == 0 {
		t.Fatal("空判据未被检出——判据失效")
	}
	if got := openItemsProblems("| ID | 项 | 状态 | 来源与关闭判据 |\n|---|---|---|---|\n"); len(got) == 0 {
		t.Fatal("空表且无声明未被检出——判据失效（静默空表会与「债清空」混同）")
	}
	if got := openItemsProblems("| ID | 项 | 状态 | 来源与关闭判据 |\n|---|---|---|---|\n\n" + emptyMarker + "。\n"); len(got) != 0 {
		t.Fatalf("空表 + 声明应通过，got %v", got)
	}

	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "open-items.md"))
	if err != nil {
		t.Fatalf("读 open-items.md: %v", err)
	}
	// 防空转：真文件必须能解析出「表头存在」——表格被改坏时 parse 会静默返回 0 行，
	// 那条路径由「空表须声明」兜底，此处再确认文件本身没退化成别的东西。
	if !strings.Contains(string(b), "| ID | 项 | 状态 | 来源与关闭判据 |") {
		t.Fatalf("open-items.md 的四列表头不见了——本文的机器可读入口已失效")
	}
	for _, err := range openItemsProblems(string(b)) {
		t.Error(err)
	}
}

// riskStatusCellsBold 统计风险册「严重度概览」表里状态格不以 ** 开头的数据行。
// R-9 的历史状态列有 55 种自由文本，按「只追加不改写」不能逐条归一化；改为
// 结构闭集：每个状态必须以 ** 粗体标签开头（已修 / 口径已定 / 部分收口 /
// 登记为量化事实 …），自由文本只作标签后的备注。新增条目忘记加标签即报红。
func riskStatusCellsBold(text string) (bad []string, examined int) {
	inTable := false
	for lineno, line := range strings.Split(text, "\n") {
		s := strings.TrimSpace(line)
		if !strings.HasPrefix(s, "|") {
			inTable = false
			continue
		}
		// 支持转义竖 \|：按未转义的分隔符切列。
		cells := splitMarkdownRow(s)
		if len(cells) == 5 && strings.TrimSpace(cells[0]) == "#" {
			inTable = true
			continue
		}
		if !inTable || len(cells) != 5 || strings.HasPrefix(strings.TrimSpace(cells[0]), "---") {
			continue
		}
		examined++
		status := strings.TrimSpace(cells[4])
		if status == "" {
			bad = append(bad, fmt.Sprintf("L%d 空状态格", lineno))
			continue
		}
		if !strings.HasPrefix(status, "**") {
			bad = append(bad, fmt.Sprintf("L%d 状态格缺粗体闭集标签: %s", lineno, status[:min(len(status), 40)]))
		}
	}
	return bad, examined
}

// splitMarkdownRow 按未转义的 | 切一行 Markdown 表格。
func splitMarkdownRow(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	var out []string
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			b.WriteByte(s[i])
			b.WriteByte(s[i+1])
			i++
			continue
		}
		if s[i] == '|' {
			out = append(out, b.String())
			b.Reset()
			continue
		}
		b.WriteByte(s[i])
	}
	out = append(out, b.String())
	return out
}

// TestRiskStatusHasClosedLabel 钉住风险册「严重度概览」表的状态格必须**以粗体标签
// 开头**（`**已修**` / `**口径已定**` …）。历史状态列有 55 种自由文本，按「只追加
// 不改写」不能逐条归一化，于是改判结构：标签是闭集，自由文本只能作标签后的备注。
// 新增条目忘了加标签即判红。
func TestRiskStatusHasClosedLabel(t *testing.T) {
	// 判据验活：缺标签必须报红；带标签不误伤；转义竖 \| 不切列也要能报红。
	header := "| # | 风险 | 严重度 | 置信度 | 状态 |\n|---|---|---|---|---|\n"
	if got, n := riskStatusCellsBold(header + "| 1 | x | 中 | ✅ | 已修 |\n"); len(got) != 1 || n != 1 {
		t.Fatalf("riskStatusCellsBold 缺标签夹具命中 %v/%d，want 1/1——判据失效", got, n)
	}
	if got, n := riskStatusCellsBold(header + "| 1 | x | 中 | ✅ | **已修**：细节 |\n"); len(got) != 0 || n != 1 {
		t.Fatalf("带粗体标签的状态格被误判: %v/%d", got, n)
	}
	// 风险册正文确有含 \| 的 5 列行；若切列退化成 strings.Split 会静默跳过这些行。
	esc := header + "| 2 | a \\| b | 中 | ✅ | 缺标签 |\n"
	if got, n := riskStatusCellsBold(esc); len(got) != 1 || n != 1 {
		t.Fatalf("转义竖夹具命中 %v/%d，want 1/1——splitMarkdownRow 退化", got, n)
	}
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "risk-review.md"))
	if err != nil {
		t.Fatalf("读 risk-review.md: %v", err)
	}
	bad, examined := riskStatusCellsBold(string(b))
	if examined < 50 {
		t.Fatalf("只检查了 %d 行状态格（现役 60 行），判据空转", examined)
	}
	for _, err := range bad {
		t.Error(err)
	}
}

// TestCitesStrictExemptBoundary 钉 R-9：check_cites.py 的 STRICT_EXEMPT 只能含
// 历史账目，现役制品（现状/流/图/门禁清单）进入豁免集合即判红，防止把失效
// 引用挪进豁免文件绕过门禁。豁免集合从脚本源码派生，不写第二份名单。
func TestCitesStrictExemptBoundary(t *testing.T) {
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "tools", "check_cites.py"))
	if err != nil {
		t.Fatalf("读 check_cites.py: %v", err)
	}
	src := string(b)
	start := strings.Index(src, "STRICT_EXEMPT = {")
	if start < 0 {
		t.Fatal("脚本缺 STRICT_EXEMPT 声明")
	}
	body := src[start:]
	end := strings.Index(body, "\n}")
	if end < 0 {
		t.Fatal("STRICT_EXEMPT 声明无闭括号")
	}
	block := body[:end]
	// 硬约束：现役制品不得出现在豁免集合里。
	for _, active := range []string{
		"current-architecture.md", "flows.md", "flows.dot", "module-deps.dot",
		"bald-c4.dsl", "README.md", "open-items.md", "race-coverage.md",
	} {
		if strings.Contains(block, active) {
			t.Errorf("STRICT_EXEMPT 含现役制品 %s——失效引用可借此绕过门禁", active)
		}
	}
	// 验活：历史账目必须仍在集合内，空集合会让上面断言空转。
	for _, historical := range []string{"risk-review.md", "architecture-review-20261130.md", "onexai-gap-review.md"} {
		if !strings.Contains(block, historical) {
			t.Errorf("STRICT_EXEMPT 缺历史账目 %s——豁免边界退化", historical)
		}
	}
}

// phantomHistorical 是必须逐字保留问题陈述的历史账目：评审原文记录「当时
// 引用了什么」，排期账本记录「要修什么」。两者出现幻影符号名是记录事实，
// 不是失效引用——这与 check_cites.py 的 STRICT_EXEMPT 同一纪律：只豁免
// 历史账目，现役制品一律不豁免。
//
// 豁免不是整文件放行：只有同一行里还带 phantomStatementMarkers 措辞的才算
// 问题陈述，往这些文件新增「现役引用」式的句子仍会判红（见 TestNoPhantom…）。
// 若陈述被清理干净，下方断言会报错要求同步删除豁免，不留空壳。
var phantomHistorical = []string{
	"docs/历史/评审/architecture-review-20261130.md",
	"docs/历史/评审/architecture-review-20261130-remediation.md",
}

// phantomStatementMarkers 是「记录问题」而非「引用 API」的措辞标记。历史账目
// 中的幻影符号必须与其中之一同行，才认定为陈述；这条约束把文件级豁免收窄
// 成事实上的行级豁免。
var phantomStatementMarkers = []string{"幻影", "不存在", "误引", "修正"}

// phantomTextExts 是可能承载注释/文档的文本载体。只扫 .go/.md 会漏掉 CI 配置、
// 脚本与契约文件里的同类误引（符号名是 Go 形状，写在哪都同样误导读者）。
var phantomTextExts = []string{".go", ".md", ".yml", ".yaml", ".sh", ".json", ".proto"}

// TestNoPhantomFailureSymbolRefs 钉 R-10c：熔断失败口径的幻影符号（历史上
// 只存在于注释、实际包内从未定义）不得再被引用。三处曾被误引的符号在
// circuitbreaker/failure.go 统一为 IsFailureCode/IsFailureError，注释与文档
// 若再指回幻影符号，读者会照着找不存在的 API。
//
// 作用面是现行语料：本判据自身的符号表与 phantomHistorical 的陈述行以外。
func TestNoPhantomFailureSymbolRefs(t *testing.T) {
	root := repoRoot(t)
	phantoms := []string{"grpcmw.IsFailureStatus", "pkg/middleware/grpc.failureCodes"}

	// 判据不能扫自己的符号表，否则规则一写就红。用调用点定位，不硬编码相对路径。
	self := ""
	if _, file, _, ok := runtime.Caller(0); ok {
		self = filepath.Clean(file)
	}

	// 历史账目先自校验：豁免语句必须仍在，且每条命中都带陈述措辞。
	exempt := make(map[string]bool, len(phantomHistorical))
	exemptStatements := 0
	for _, rel := range phantomHistorical {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		b, err := os.ReadFile(abs)
		if err != nil {
			t.Fatalf("历史账目 %s 不可读，豁免项失效: %v", rel, err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if !containsAnyPhantom(line, phantoms) {
				continue
			}
			if !containsAnyMarker(line, phantomStatementMarkers) {
				t.Errorf("%s:%d 在豁免文件里引用幻影符号却无陈述措辞——豁免只覆盖问题陈述，不覆盖现役引用", rel, i+1)
				continue
			}
			exemptStatements++
		}
		exempt[filepath.Clean(abs)] = true
	}
	// 验活：豁免项若一条陈述都不剩，说明账目被改写，豁免应删除。
	if exemptStatements == 0 {
		t.Fatal("历史账目里没有任何幻影符号陈述，phantomHistorical 应清空")
	}

	var hits []string
	counts := make(map[string]int, len(phantomTextExts))
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// .workbuddy 是本机未追踪的作业目录，不出现在 CI 检出里；
			// 一并跳过以保证本地与 CI 判定同源（否则本地笔记可造出假红）。
			if d.Name() == ".git" || d.Name() == ".workbuddy" ||
				d.Name() == "node_modules" || d.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(d.Name())
		if !slices.Contains(phantomTextExts, ext) {
			return nil
		}
		clean := filepath.Clean(path)
		if clean == self || exempt[clean] {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		counts[ext]++
		rel, _ := filepath.Rel(root, path)
		for _, phantom := range phantoms {
			for i, line := range strings.Split(string(b), "\n") {
				if strings.Contains(line, phantom) {
					hits = append(hits, fmt.Sprintf("%s:%d 引用幻影符号 %s", filepath.ToSlash(rel), i+1, phantom))
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("扫描幻影符号: %v", err)
	}
	// 验活分扩展名判定：只查总量会被 1100 余份 .go 稀释，把 .md 过滤写丢
	// 也仍然过线，那正是幻影符号最常出现的载体。
	if counts[".go"] < 500 {
		t.Fatalf("只扫描了 %d 份 .go，判据空转", counts[".go"])
	}
	if counts[".md"] < 80 {
		t.Fatalf("只扫描了 %d 份 .md，文档腿失效（量级约 113 份）", counts[".md"])
	}
	for _, hit := range hits {
		t.Error(hit)
	}
}

// containsAnyPhantom 报告文本是否含任一幻影符号。
func containsAnyPhantom(text string, phantoms []string) bool {
	for _, p := range phantoms {
		if strings.Contains(text, p) {
			return true
		}
	}
	return false
}

// containsAnyMarker 报告文本是否含任一措辞标记。
func containsAnyMarker(text string, markers []string) bool {
	for _, m := range markers {
		if strings.Contains(text, m) {
			return true
		}
	}
	return false
}

// historyNarrativeMarkers 是「演进叙述」词——它们只在描述「为什么会变成现在
// 这样」时出现，而现状视图（current-architecture.md）只回答「现在是什么样」。
// 这类叙述属于 docs/历史/迁移/，混进现状文档会让读者无法判断哪句还成立。
var historyNarrativeMarkers = []string{
	"曾经", "迁移前", "上一轮", "扁平化前", "S2 扁平化", "SEG9", "dx-flatten", "archive/pre-flatten",
}

// batchIdRe 匹配内部批次/评审代号（N-1、R-8、AR-12）。它们是维护者的账目编号，
// 对读者没有信息量；要引用就引用落地结果或 open-items 条目。
var batchIdRe = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])(?:N|R|AR)-\d+`)

// TestCurrentArchitectureHasNoHistoryNarrative 钉 P0-5：现状视图只写当前状态。
// 豁免只给「指向历史层」的链接行——那些行必须同时出现 `](../历史/` 或
// `历史-分层前全文快照`，靠一个泛泛的「历史」二字不算，否则这条判据会被
// 一句「这不是历史」绕过去。
func TestCurrentArchitectureHasNoHistoryNarrative(t *testing.T) {
	// 验活：两类命中各自必须能被检出，判据不能是空转的。
	if got := historyNarrativeOf("这个环曾经存在"); len(got) != 1 {
		t.Fatalf("叙述词夹具命中 %v，want 1——判据失效", got)
	}
	if got := historyNarrativeOf("见 N-1 的收敛规格"); len(got) != 1 {
		t.Fatalf("批次代号夹具命中 %v，want 1——判据失效", got)
	}
	// 豁免行夹具：指向历史层的链接行要被豁免识别出来，而没有相对路径的
	// 自证式措辞不算——否则「本行不是历史」就能绕过整条判据。
	if !exemptHistoryLink("[快照](../历史/迁移/x.md) 记录了曾经") {
		t.Fatal("指向历史层的链接行未被豁免")
	}
	if exemptHistoryLink("本行不是历史，曾经存在") {
		t.Fatal("无路径的自证措辞被误豁免")
	}

	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "current-architecture.md"))
	if err != nil {
		t.Fatalf("读 current-architecture.md: %v", err)
	}
	lines := strings.Split(string(raw), "\n")
	if len(lines) < 50 {
		t.Fatalf("正文只有 %d 行——分割失效，判据会漏检到空集", len(lines))
	}
	for i, line := range lines {
		if exemptHistoryLink(line) {
			continue
		}
		for _, hit := range historyNarrativeOf(line) {
			t.Errorf("docs/architecture/current-architecture.md:%d 出现演进叙述/批次代号 %q——现状视图只写当前事实，历史内容放 docs/历史/迁移/", i+1, hit)
		}
	}
}

// historyNarrativeOf 返回该行命中的演进叙述词与批次代号。只用于判据与夹具
// 共用同一份逻辑，避免判据本身和验活夹具各写一套标准。
func historyNarrativeOf(line string) []string {
	var hits []string
	for _, w := range historyNarrativeMarkers {
		if strings.Contains(line, w) {
			hits = append(hits, w)
		}
	}
	if m := batchIdRe.FindString(line); m != "" {
		hits = append(hits, strings.TrimSpace(m))
	}
	return hits
}

// exemptHistoryLink 认定「指向历史层」的行：必须带明确的相对路径，不给
// 「本行不是历史」这类自证留口子。
func exemptHistoryLink(line string) bool {
	return strings.Contains(line, "](../历史/") || strings.Contains(line, "历史-分层前全文快照")
}

// userDocBatchIdRe 匹配维护者内部的批次/评审/设计编号：S1、S3、Q5、I12、
// N-1、R-8、AR-3、SEG9-A3、ADR-6。这些编号在一份账目里自洽，但出现在用户
// 文档（README 与 docs/guide/）里，读者既不知道指什么、也没处查。
// 例外：对象存储的「S3」是协议名不是批次号，由 s3ProtocolContext 行级豁免。
var userDocBatchIdRe = regexp.MustCompile(`\b(?:S[123]|Q\d|I\d{1,2}|N-\d+|R-\d+|AR-\d+|SEG\d+(?:-[A-Z]\d)?|ADR-\d+)\b`)

// s3ProtocolContext 判定该行说的是对象存储协议而非批次号。
func s3ProtocolContext(line string) bool {
	for _, ctx := range []string{"S3 兼容", "S3 API", "S3 协议", "oss/s3", "OSS minio 段"} {
		if strings.Contains(line, ctx) {
			return true
		}
	}
	return false
}

// TestUserDocsHaveNoBatchIds 钉 P0-6：用户文档不出现内部批次/评审编号。
// 范围是 README 与 docs/guide/ 全部 markdown——docs/devel/ 与 docs/architecture/
// 是维护者面，编号在那里是合法坐标。
//
// 判据有意不判 L1–L5 与 Gate1/2/3：前者是对外能力等级，后者是 `bald gen app`
// 报错里真实印出的前缀（`Gate1 (spec schema): ...`），删掉会让用户对不上报错。
func TestUserDocsHaveNoBatchIds(t *testing.T) {
	// 验活：批次号必须被检出；S3 协议语境必须豁免。
	if got := userDocBatchReHits("见 S3 归位与 N-7 的结论"); len(got) == 0 {
		t.Fatal("批次号夹具未命中——判据失效")
	}
	if got := userDocBatchReHits("`oss/minio`（S3 兼容面由 `oss/s3` 覆盖）"); len(got) != 0 {
		t.Fatalf("S3 协议语境被误判: %v", got)
	}

	root := repoRoot(t)
	paths := []string{"README.md"}
	err := filepath.WalkDir(filepath.Join(root, "docs", "guide"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return relErr
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 docs/guide: %v", err)
	}
	if len(paths) < 8 {
		t.Fatalf("只扫到 %d 份用户文档——遍历范围被改坏，判据会空转", len(paths))
	}
	for _, rel := range paths {
		raw, readErr := os.ReadFile(filepath.Join(root, rel))
		if readErr != nil {
			t.Fatalf("读 %s: %v", rel, readErr)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			for _, hit := range userDocBatchReHits(line) {
				t.Errorf("%s:%d 出现内部编号 %q——用户文档不写批次/评审号，改写成它指代的行为或链接到账目", rel, i+1, hit)
			}
		}
	}
}

func userDocBatchReHits(line string) []string {
	if s3ProtocolContext(line) {
		return nil
	}
	return userDocBatchIdRe.FindAllString(line, -1)
}

// fencedLines 取出 ```<tag> 围栏里的非空、非注释行（CLI 与依赖两份清单共用
// 同一套解析，避免两处各写一份标准）。
func fencedLines(text, tag string) []string {
	open := "```" + tag
	var out []string
	in := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if !in {
			if trimmed == open {
				in = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			break
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}

// rootDirectDeps 从根 go.mod 派生 direct（非 indirect）require 的模块路径。
// 用 `go mod edit -json` 而不是手解析文本：require 块可出现多处、带注释与
// indirect 标记，正则解析会在下一次格式变化时静默漏项。
func rootDirectDeps(t *testing.T, root string) []string {
	t.Helper()
	cmd := exec.Command("go", "mod", "edit", "-json")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go mod edit -json: %v", err)
	}
	var mod struct {
		Require []struct {
			Path     string
			Indirect bool
		}
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		t.Fatalf("解析 go.mod JSON: %v", err)
	}
	var deps []string
	for _, r := range mod.Require {
		if !r.Indirect {
			deps = append(deps, r.Path)
		}
	}
	slices.Sort(deps)
	return deps
}

// TestDirectDepsMatchSnapshot 钉 P0-7：直接依赖只有一份清单，住在
// docs/参考/直接依赖.md 的 ```direct-deps 围栏里，由本测试与 go.mod 对账。
// 判据的用意不是「依赖少」，而是「每加一条都有人表态」——依赖悄悄膨胀是
// 开源框架最常见的隐性债，而 go.mod 本身不记录理由。
func TestDirectDepsMatchSnapshot(t *testing.T) {
	// 验活：两条清单的对称差必须能报出来。
	if got := depSetDiff([]string{"a", "b"}, []string{"b", "c"}); len(got) != 2 {
		t.Fatalf("depSetDiff 命中 %v，want 2——判据失效", got)
	}

	root := repoRoot(t)
	got := rootDirectDeps(t, root)
	if len(got) < 40 {
		t.Fatalf("只派生到 %d 条直接依赖——解析失效，判据会空转", len(got))
	}

	docPath := filepath.Join(root, "docs", "参考", "直接依赖.md")
	raw, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("读 %s: %v", docPath, err)
	}
	want := fencedLines(string(raw), "direct-deps")
	if len(want) == 0 {
		t.Fatal("文档里没有 direct-deps 围栏——清单消失，判据已空转")
	}
	slices.Sort(want)
	for _, d := range depSetDiff(want, got) {
		if slices.Contains(got, d) {
			t.Errorf("直接依赖 %q 不在 docs/参考/直接依赖.md 的清单里——新增依赖要在 PR 里写清它服务哪个包，并更新本文件", d)
			continue
		}
		t.Errorf("文档列了已不存在的直接依赖 %q——该行应随 go.mod 删除", d)
	}
}

// depSetDiff 返回两个集合的对称差（任一侧独有的元素），已排序。
func depSetDiff(a, b []string) []string {
	set := func(xs []string) map[string]bool {
		m := map[string]bool{}
		for _, x := range xs {
			m[x] = true
		}
		return m
	}
	ma, mb := set(a), set(b)
	var out []string
	for _, x := range a {
		if !mb[x] {
			out = append(out, x)
		}
	}
	for _, x := range b {
		if !ma[x] {
			out = append(out, x)
		}
	}
	slices.Sort(out)
	return out
}

// adrRequiredSections 是 ADR 的最小结构：缺一段就等于只记了结论没记过程，
// 半年后没人能判断该不该推翻它。
var adrRequiredSections = []string{"## 背景", "## 决定", "## 备选", "## 迁移", "## 关闭判据", "## 回滚"}

// TestADRsHaveRequiredSections 钉 P0-8：docs/架构决策/ 下每份 ADR（README 除外）
// 六段齐全。判据刻意只查标题存在，不查内容质量——内容质量没有机器判据，
// 但「有没有写回滚方案」是可以判的，而它恰好是最容易被跳过的一段。
func TestADRsHaveRequiredSections(t *testing.T) {
	// 验活：缺一段必须能被检出。
	if got := missingADRSections("# x\n\n## 背景\n## 决定\n"); len(got) != len(adrRequiredSections)-2 {
		t.Fatalf("ma 缺段检出 %d 个，want %d——判据失效", len(got), len(adrRequiredSections)-2)
	}

	root := repoRoot(t)
	dir := filepath.Join(root, "docs", "架构决策")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读 docs/架构决策: %v", err)
	}
	checked := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "ADR-") || !strings.HasSuffix(name, ".md") {
			continue
		}
		checked++
		raw, readErr := os.ReadFile(filepath.Join(dir, name))
		if readErr != nil {
			t.Fatalf("读 %s: %v", name, readErr)
		}
		for _, missing := range missingADRSections(string(raw)) {
			t.Errorf("docs/架构决策/%s 缺 %q 段——ADR 六段齐全才算写完", name, missing)
		}
	}
	if checked == 0 {
		t.Fatal("docs/架构决策/ 下没有任何 ADR——判据空转（首份应为 ADR-0001）")
	}
}

func missingADRSections(text string) []string {
	var missing []string
	for _, h := range adrRequiredSections {
		if !strings.Contains(text, h) {
			missing = append(missing, h)
		}
	}
	return missing
}

// depBudgetSnapshot 按 scripts/dep-budget.sh --stable 的同一口径采集依赖面。
// 刻意在 Go 侧重算而不是读脚本输出：读输出等于信任它，重算才能发现「脚本被改坏」
// 与「文档过期」两种不同的故障。
func depBudgetSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	graph := exec.Command("go", "mod", "graph")
	graph.Dir = root
	out, err := graph.Output()
	if err != nil {
		t.Fatalf("go mod graph 失败（依赖未下载？先 go mod download）：%v", err)
	}
	nodes := map[string]struct{}{}
	edges := 0
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		edges++
		fields := strings.Fields(line)
		for _, f := range fields {
			nodes[f] = struct{}{}
		}
	}

	edit := exec.Command("go", "mod", "edit", "-json")
	edit.Dir = root
	raw, err := edit.Output()
	if err != nil {
		t.Fatalf("go mod edit -json: %v", err)
	}
	var mod struct {
		Require []struct {
			Indirect bool `json:"Indirect"`
		} `json:"Require"`
	}
	if err := json.Unmarshal(raw, &mod); err != nil {
		t.Fatalf("parse go.mod json: %v", err)
	}
	direct := 0
	for _, r := range mod.Require {
		if !r.Indirect {
			direct++
		}
	}

	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatalf("read go.sum: %v", err)
	}
	sumLines := 0
	for _, line := range strings.Split(string(sum), "\n") {
		if strings.TrimSpace(line) != "" {
			sumLines++
		}
	}

	return map[string]string{
		"module-graph-nodes": strconv.Itoa(len(nodes)),
		"module-graph-edges": strconv.Itoa(edges),
		"require-direct":     strconv.Itoa(direct),
		"require-indirect":   strconv.Itoa(len(mod.Require) - direct),
		"go.sum-lines":       strconv.Itoa(sumLines),
	}
}

// TestDependencyBudgetMatchesSnapshot 钉 P0-10：docs/architecture/dependency-budget.md
// 的 ```dep-budget 围栏必须与当前依赖面一致。
//
// 为什么值得占一条闸门：这份文档的全部价值在「可比」。它一旦允许漂移，下一个人
// 做 diff 时比的是两个不同提交的数——那比没有基线更坏，因为它看起来有据可依。
func TestDependencyBudgetMatchesSnapshot(t *testing.T) {
	root := repoRoot(t)
	// 无版本库检出（verify-published 的 git archive 副本）跳过：那份副本里同仓
	// replace 已被移除、go.sum 由 `go mod tidy` 按代理重新解析生成，行数与仓内
	// replace 形态天然差几行（实测 1750 vs 1748），而每一行都是合法的发布形态。
	// 拿它判「文档与基线不一致」是把形态差异当成漂移。本判据在主 test 作业的
	// 真实检出里照常执法。
	if _, err := exec.Command("git", "-C", root, "rev-parse", "--git-dir").Output(); err != nil {
		t.Skip("无 git 检出（发布形态副本）：依赖面基线与 replace 形态绑定，副本里 go.sum 由 tidy 重新生成")
	}
	doc, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "dependency-budget.md"))
	if err != nil {
		t.Fatalf("read dependency-budget.md: %v", err)
	}
	lines := fencedLines(string(doc), "dep-budget")
	if len(lines) == 0 {
		t.Fatal("dependency-budget.md 缺 ```dep-budget 围栏：快照消失，闸门已空转")
	}
	got := depBudgetSnapshot(t, root)

	seen := map[string]bool{}
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			t.Errorf("围栏行格式应为 `key value`：%q", line)
			continue
		}
		key, want := fields[0], fields[1]
		seen[key] = true
		if key == "commit" || key == "go" {
			continue // 随提交/工具链变化，不判
		}
		if have, ok := got[key]; ok && have != want {
			t.Errorf("依赖面 %s：文档写 %s，实测 %s——跑 `sh scripts/dep-budget.sh --stable` 刷新", key, want, have)
		}
	}
	// 防空转：五个可比指标少一个，说明围栏被人删空了。
	for _, key := range []string{"module-graph-nodes", "module-graph-edges", "require-direct", "require-indirect", "go.sum-lines"} {
		if !seen[key] {
			t.Errorf("围栏缺指标 %s：少一项就少一层可见性", key)
		}
	}
}

// TestReadmeFirstRunMatchesConsumerSmoke 钉住「纸面路径 == 判据路径」。
//
// README 的「第一步」与 scripts/consumer-smoke.sh 必须给**同一串命令**：前者是
// 陌生人的第一步，后者是 CI 每轮真跑的那条路。两者一分叉，README 就退回成承诺
// ——2026-12-06 之前正是如此（README 教 `go mod tidy`，而它当时必失败）。
//
// 同步源是脚本里的 `# README-CMD <命令>` 注释行：加一条命令只需在那处补一行，
// 判据自动跟着走，不需要在两侧各维护一份清单。
func TestReadmeFirstRunMatchesConsumerSmoke(t *testing.T) {
	root := repoRoot(t)
	script, err := os.ReadFile(filepath.Join(root, "scripts", "consumer-smoke.sh"))
	if err != nil {
		t.Fatalf("read consumer-smoke.sh: %v", err)
	}
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	const mark = "# README-CMD "
	var cmds []string
	for _, line := range strings.Split(string(script), "\n") {
		if i := strings.Index(line, mark); i >= 0 {
			cmds = append(cmds, strings.TrimSpace(line[i+len(mark):]))
		}
	}
	// 防空转：同步块被删掉时本判据什么都不判，必须报红。
	if len(cmds) < 5 {
		t.Fatalf("consumer-smoke.sh 的 README-CMD 同步块只有 %d 条命令——判据已空转", len(cmds))
	}
	body := string(readme)
	for _, cmd := range cmds {
		if !strings.Contains(body, cmd) {
			t.Errorf("README 第一步缺命令 %q（与 scripts/consumer-smoke.sh 逐字不一致）", cmd)
		}
	}
}
