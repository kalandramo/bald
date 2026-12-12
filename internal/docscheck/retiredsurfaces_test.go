// 本文件守卫「文档不得把已删除的包当现役能力介绍」：断链有
// TestDocsLocalLinksExist 兜住，文字层面的假路径此前没有闸门。
// （包注释见 docscheck_test.go，此处不重复声明。）

package docscheck

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestDocsRetiredSurfacesAreMarked 判据：文档里以**代码体**（反引号）写出的
// 「一级能力目录 / 后端」二级路径（如 `oss/minio`、`transport/http3`）必须在
// 仓内真实存在——同名目录或同名 .go 文件；不存在时，同一行要带退役措辞，
// 或该文档前 10 行有一条以 `>` 开栏的整篇口径注记（登记册类文档用这条）。
//
// 立规的因由（2026-11-29 收尾轮实测）：2026-11 精简下线一批后端、S2 扁平化
// 收掉模块边界之后，文档层仍有十余处把已不存在的包当现役能力介绍——最重的一处
// 是 guide《Provider 接入》§2.1 教业务侧接 `transport/tcp` 的
// contract.AppProvider()，而该面早已被 Gate2 判「declared but not implemented」。
//
// 判据刻意**不硬编码退役清单**：只问「这条路径现在还在不在仓里」，将来再下线
// 后端时自动生效。已知保守偏向（方向是漏报、不是误报，故可接受）：
// 段名含大写下划线或点号的路径（`pkg/appkit.MustServe`）与版本形状
// （`bconf/v0.18.0`）不判；一层以上子路径只按前两段取意。
func TestDocsRetiredSurfacesAreMarked(t *testing.T) {
	root := repoRoot(t)
	segs := capabilityDirs(t, root)
	// 防空转：派生失效时本判据会「全绿而什么都不判」，因此把派生结果的下限钉住。
	if len(segs) < 10 {
		t.Fatalf("派生到的一级能力目录只有 %d 个（%s）——少于 10 个视为派生失效", len(segs), strings.Join(segs, " "))
	}

	docs := scopedMarkdownDocs(t, root, segs)
	if len(docs) < 40 {
		t.Fatalf("扫到的 markdown 文档只有 %d 份——疑似遍历范围被改坏", len(docs))
	}

	// 生成树是本仓文档大量描述的「消费者形态」（internal/bootstrap 等），
	// 以 _example/bald 作为第二存在性根。
	//
	// 注意这个根**部分被 gitignore**（`_example/bald/api/gen` 是 buf 产物）：于是
	// 「跑过 codegen 的本地」与「干净检出」会对同一条路径给出不同判定。规避方式
	// 是写法约定而非判据放宽——文档里指生成目录时从仓库根锚定（写
	// `_example/bald/api/gen`，不写 `api/gen`），首段不是能力目录，判定就不再依赖
	// 本机是否生成过产物（2026-12-12 CI 红：本地绿、干净检出两条 `api/gen` 判红）。
	appRoot := filepath.Join(root, "_example", "bald")

	var problems []string
	for _, rel := range docs {
		raw, err := readText(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("读 %s: %v", rel, err)
		}
		lines := strings.Split(string(raw), "\n")
		if hasScopeNote(lines) {
			continue // 整篇已声明口径换算，行级不再判
		}
		for i, line := range lines {
			if hasRetirementMark(line) {
				continue
			}
			for _, surface := range phantomSurfaces(line, segs, root, appRoot) {
				problems = append(problems, fmt.Sprintf("%s:%d `%s`", rel, i+1, surface))
			}
		}
	}

	slices.Sort(problems)
	if len(problems) > 0 {
		t.Errorf("文档把已不存在的包路径当现役能力写：%d 处\n  %s",
			len(problems), strings.Join(problems[:min(len(problems), 25)], "\n  "))
		t.Log("修法三选一：① 改成现役路径；② 该行补退役措辞（已退役/已下线/不在仓内…）；③ 文档前 10 行加一条以 `>` 开栏的整篇口径注记（登记册类用这条，须含「现状注记/模块口径/退役注记/精简注记/外部项目口径/发布口径」之一）")
	}
}

// nonCapabilityDirs 是形态像能力面、实则不是包树的顶层目录。
var nonCapabilityDirs = []string{"docs", "vendor", "node_modules"}

// capabilityDirs 派生一级能力目录：非 . / _ 开头、含 go.mod 或（递归）含 .go 的顶层目录。
func capabilityDirs(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("读仓库根: %v", err)
	}
	var segs []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
			slices.Contains(nonCapabilityDirs, name) {
			continue
		}
		if isGoTree(filepath.Join(root, name)) {
			segs = append(segs, name)
		}
	}
	slices.Sort(segs)
	return segs
}

// isGoTree 报告目录自身带 go.mod，或子树里存在 .go 文件（跳过依赖目录）。
func isGoTree(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		return true
	}
	found := false
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return err
		}
		if d.IsDir() {
			if slices.Contains(nonCapabilityDirs, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".go") {
			found = true
		}
		return nil
	})
	return found
}

// scopedMarkdownDocs 返回本判据的扫描范围（相对根、slash 分隔）：docs/ 全量、
// 根 README 与 AGENTS、各能力目录自己的 README。
func scopedMarkdownDocs(t *testing.T, root string, segs []string) []string {
	t.Helper()
	scoped := []string{"README.md", "AGENTS.md"}
	for _, seg := range segs {
		if _, err := os.Stat(filepath.Join(root, seg, "README.md")); err == nil {
			scoped = append(scoped, seg+"/README.md")
		}
	}
	err := filepath.WalkDir(filepath.Join(root, "docs"), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		relSlash := filepath.ToSlash(rel)
		// 历史层豁免（与 scripts/check_cites.py 的 historical exempt 同口径）：
		// docs/历史/ 按「只追加不改写」保留当时事实——里面出现的包路径反映的是
		// 评审当时的布局，改它等于篡改历史。ADR-0009 的 pkg/ 迁移让这类旧路径
		// 真的消失之后，这条豁免才变得必要。
		if strings.HasPrefix(relSlash, "docs/历史/") {
			return nil
		}
		scoped = append(scoped, relSlash)
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 docs/: %v", err)
	}
	slices.Sort(scoped)
	return slices.Compact(scoped)
}

var (
	// codeSpanRE 抓行内代码体（不跨行）。
	codeSpanRE = regexp.MustCompile("`([^`\n]+)`")
	// pathTokenRE 抓代码体里的路径形状（至少一段斜杠）。
	pathTokenRE = regexp.MustCompile(`[A-Za-z0-9._-]+(?:/[A-Za-z0-9._-]+)+`)
	// backendNameRE 只认小写包名片段：挡掉 `contrib/audit-{store,stream}`
	// 这类花括号展开残留与 `pkg/appkit.MustServe` 这类符号引用。
	backendNameRE = regexp.MustCompile(`^[a-z][a-z0-9_-]*[a-z0-9]$`)
	// versionShapeRE 挡掉 `v0.18.0`、`v1` 之类版本形状而非包名。
	versionShapeRE = regexp.MustCompile(`^v[0-9*]`)
	// docScopeNoteRE 命中即整篇豁免：登记册类文档按定义保留登记当时的路径。
	// 只认「注记/口径」这一批声明词，不认裸「扁平化」——后者是正文里的常见叙述，
	// 拿它当豁免会把真该判的文档放过。
	docScopeNoteRE = regexp.MustCompile(`精简注记|模块口径|现状注记|退役注记|外部项目口径|发布口径`)
)

// retirementMarks 是「这条路径已经不存在」的行内措辞证据。
var retirementMarks = []string{
	"退役", "下线", "已删", "删除", "reserved", "历史", "快照", "当时", "精简", "作废",
	"已并入", "不再存在", "不在仓内", "非本仓", "移除", "冻结", "遗留", "迁移", "随批",
	"当年", "沿革", "已修", "已随", "原「", "曾同形", "旧形态", "早期", "旧版", "改名", "重命名",
}

// hasScopeNote 报告文档前 10 行内是否有**以 `>` 开栏的**口径注记：要求可见的
// 引用块声明，而不是正文里随便出现「现状注记」字样——豁免本身要留得住人工审计的痕迹。
func hasScopeNote(lines []string) bool {
	for _, line := range lines[:min(len(lines), 10)] {
		if strings.HasPrefix(strings.TrimSpace(line), ">") && docScopeNoteRE.MatchString(line) {
			return true
		}
	}
	return false
}

// hasRetirementMark 报告该行是否已自证「说的是过去」。
func hasRetirementMark(line string) bool {
	return slices.ContainsFunc(retirementMarks, func(mark string) bool {
		return strings.Contains(line, mark)
	})
}

// phantomSurfaces 返回该行代码体里「首段是能力目录、次段在本仓与生成树都不存在」的二级路径。
func phantomSurfaces(line string, segs []string, root, appRoot string) []string {
	var out []string
	for _, span := range codeSpanRE.FindAllStringSubmatch(line, -1) {
		for _, token := range pathTokenRE.FindAllString(span[1], -1) {
			parts := strings.Split(token, "/")
			if len(parts) < 2 || !slices.Contains(segs, parts[0]) {
				continue
			}
			name := parts[1]
			if versionShapeRE.MatchString(name) || !backendNameRE.MatchString(name) {
				continue
			}
			surface := parts[0] + "/" + name
			if surfaceExists(root, surface) || surfaceExists(appRoot, surface) {
				continue
			}
			out = append(out, surface)
		}
	}
	return out
}

// surfaceExists 报告 dir 下该二级路径是否为目录或同名 .go 文件。
func surfaceExists(dir, surface string) bool {
	full := filepath.Join(dir, filepath.FromSlash(surface))
	if st, err := os.Stat(full); err == nil && st.IsDir() {
		return true
	}
	if st, err := os.Stat(full + ".go"); err == nil && !st.IsDir() {
		return true
	}
	return false
}
