package release

import (
	"fmt"
	"github.com/kalandramo/bald/cli/internal/fsatomic"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const changelogFile = "CHANGELOG.md"

const changelogHeader = `# 变更日志

本文件由 ` + "`bald release changelog`" + ` 从提交历史生成：每个模块一节，版本按发布时间倒序。
条目取自该版本区间内的提交标题（Conventional Commits），不要手工调整顺序。
`

// WriteChangelog 把计划中的版本与提交写入 CHANGELOG.md，新版本插在历史记录之前。
// 同一模块的同一版本已存在时拒绝写入——重复执行不会制造重复条目。
func WriteChangelog(root string, plan *Plan, write bool, out io.Writer) error {
	// 守卫放在「没有待发布模块」那句之前：过期计划最可能的形状就是 changes 为空，
	// 先打印那句就等于是用一条旧结论把「没检查」说成「检查过」。
	if err := CheckPlanFresh(root, plan); err != nil {
		return err
	}
	if len(plan.Changes) == 0 {
		_, _ = fmt.Fprintln(out, "没有待发布模块，变更日志不变。")
		return nil
	}
	path := filepath.Join(root, changelogFile)
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	sections, err := renderSections(root, plan)
	if err != nil {
		return err
	}
	for _, c := range plan.Changes {
		heading := "### " + changelogLabel(root, c) + " " + c.Next
		if strings.Contains(string(existing), heading+"\n") {
			return fmt.Errorf("%s 已包含 %q；计划已应用过或版本重复", changelogFile, heading)
		}
	}

	merged := insertSections(string(existing), sections)
	if !write {
		_, _ = fmt.Fprintf(out, "would write %s（%d 个版本）：\n\n%s", changelogFile, len(plan.Changes), sections)
		return nil
	}
	if err := fsatomic.WriteFile(path, []byte(merged), 0o644); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "更新 %s（%d 个版本）\n", changelogFile, len(plan.Changes))
	return nil
}

// migrationNote 是一条可渲染的迁移说明。
type migrationNote struct {
	hash string
	text string
}

// migrationNotes 收集本模块下所有带 BREAKING CHANGE: 正文的提交。
//
// 顺序沿用提交序（新→旧），与上面的变更条目一致：读者按同一顺序对照就行。
func migrationNotes(commits []Commit) []migrationNote {
	out := make([]migrationNote, 0, len(commits))
	for _, c := range commits {
		if c.Migration != "" {
			out = append(out, migrationNote{hash: c.Hash, text: c.Migration})
		}
	}
	return out
}

func renderSections(root string, plan *Plan) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", planDate(plan))
	for _, c := range plan.Changes {
		fmt.Fprintf(&b, "### %s %s\n\n", changelogLabel(root, c), c.Next)
		for _, commit := range c.Commits {
			fmt.Fprintf(&b, "- `%s` %s", shortHash(commit.Hash), commit.Subject)
			if commit.Breaking {
				b.WriteString(" **(breaking)**")
			}
			b.WriteString("\n")
		}
		// 导出面变化单独一条：提交类型漏标 breaking 时，这一行就是读者的依据。
		if !c.Api.empty() {
			if len(c.Api.Removed) > 0 {
				fmt.Fprintf(&b, "- 移除导出声明 **(breaking)**：%s\n", strings.Join(c.Api.Removed, ", "))
			}
			if len(c.Api.Added) > 0 {
				fmt.Fprintf(&b, "- 新增导出声明：%s\n", strings.Join(c.Api.Added, ", "))
			}
		}
		// 迁移段放在 API 差分之后：读者先看到「这版动了哪些面」，再看「我该怎么改」。
		// 反过来会让「新增导出声明」那行落在迁移小节里，读起来像一条迁移指令。
		// 数据只来自提交正文的 BREAKING CHANGE: footer——变更日志不与提交记录分叉。
		if notes := migrationNotes(c.Commits); len(notes) > 0 {
			b.WriteString("\n#### 迁移\n\n")
			for _, n := range notes {
				fmt.Fprintf(&b, "- `%s` %s\n", shortHash(n.hash), n.text)
			}
		}
		b.WriteString("\n")
	}
	// DX-11：版本配套矩阵。数据取各发布模块 go.mod 的内部 require 现值，不臆造 tag。
	table, err := renderCompatibilityTable(root, plan)
	if err != nil {
		return "", err
	}
	if table != "" {
		b.WriteString(table)
	}
	return strings.TrimRight(b.String(), "\n") + "\n", nil
}

// renderCompatibilityTable 从各发布模块 go.mod 的内部 require 现值渲染版本配套表。
// 每行 = 一个声明了仓内依赖的发布模块 + 它的内部 require 清单（按模块路径升序）。
// 模块名取 go.mod 路径的最后一段（cli/bconf/pkg/… 的读者口径）。
//
// 为什么取现值而不是本批 diff（Change.Requires）：归位可以落在批次之外的 chore 提交里
// ——#57 的 HostDeferred 形态就是「sync 不写这行，tag 之后单独 go get」。那种批次
// Requires 为空，而读者真正要的组合（哪个 cli 配哪个 bconf）仍写在 go.mod 上。
// 这张表回答的是「这个版本等于什么组合」，不是「这次 diff 动了哪一行」。
func renderCompatibilityTable(root string, plan *Plan) (string, error) {
	repo, err := Discover(root)
	if err != nil {
		return "", err
	}
	inRepo := make(map[string]bool, len(repo.Modules))
	for _, m := range repo.Modules {
		inRepo[m.Path] = true
	}
	var rows []string
	for _, c := range plan.Changes {
		deps, err := internalRequires(root, c.Dir, c.Module, inRepo)
		if err != nil {
			return "", err
		}
		if len(deps) == 0 {
			continue
		}
		rows = append(rows, fmt.Sprintf("| `%s` | `%s` | %s |",
			shortModule(c.Module), c.Next, strings.Join(deps, ", ")))
	}
	if len(rows) == 0 {
		return "", nil
	}
	var b strings.Builder
	b.WriteString("#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）\n\n")
	b.WriteString("| 模块 | 本批版本 | 内部依赖 require 现值 |\n|---|---|---|\n")
	b.WriteString(strings.Join(rows, "\n"))
	b.WriteString("\n\n本表取自各发布模块 `go.mod` 的内部 require 现值（同仓联调走 `replace`，" +
		"外部按 tag 解析时这一行就是生效组合）；未列模块表示它不依赖仓内其它 module，" +
		"或未在本批发版。业务项目升级时用 `go mod tidy` 从各 module tag 解析，按此表核对版本组合。\n\n")
	return b.String(), nil
}

// internalRequires 读该模块 go.mod，返回指向仓内其它 module 的 require（去重后按路径升序）。
// 读不到 go.mod 直接失败：模块表本就是从 go.mod 走出来的，缺文件说明计划与工作树
// 已经不一致——静默少一行表正是这张表要避免的形状。
func internalRequires(root, dir, modulePath string, inRepo map[string]bool) ([]string, error) {
	src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(dir), "go.mod"))
	if err != nil {
		return nil, err
	}
	type dep struct {
		path    string
		version string
	}
	var got []dep
	seen := map[string]bool{}
	for _, r := range parseRequires(string(src)) {
		if r.Path == modulePath || !inRepo[r.Path] || seen[r.Path] {
			continue
		}
		seen[r.Path] = true
		got = append(got, dep{path: r.Path, version: r.Version})
	}
	sort.Slice(got, func(i, j int) bool { return got[i].path < got[j].path })
	deps := make([]string, 0, len(got))
	for _, d := range got {
		deps = append(deps, fmt.Sprintf("`%s` → `%s`", shortModule(d.path), d.version))
	}
	return deps, nil
}

func shortModule(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// planDate 取计划生成日期（RFC3339 的前 10 位）。
func planDate(plan *Plan) string {
	if len(plan.GeneratedAt) >= 10 {
		return plan.GeneratedAt[:10]
	}
	return plan.GeneratedAt
}

// insertSections 把新版本放在文件头部说明之后、最早的历史版本之前。
// 同一天再次发布时并入已有日期节（新版本在前），避免重复的日期标题。
func insertSections(existing, sections string) string {
	if strings.TrimSpace(existing) == "" {
		return changelogHeader + "\n" + sections
	}
	existing = strings.TrimRight(existing, "\n") + "\n"

	heading, body := splitDateSection(sections)
	if idx := dateHeadingIndex(existing, heading); idx >= 0 {
		rest := strings.TrimLeft(existing[idx+len(heading):], "\n")
		out := existing[:idx] + heading + "\n\n" + body + "\n"
		if rest != "" {
			out += "\n" + rest
		}
		return strings.TrimRight(out, "\n") + "\n"
	}

	if idx := strings.Index(existing, "\n## "); idx >= 0 {
		head := strings.TrimRight(existing[:idx], "\n")
		return head + "\n\n" + strings.TrimSpace(sections) + "\n\n" + existing[idx+1:]
	}
	return existing + "\n" + sections
}

// splitDateSection 拆出 "## <date>" 标题与其后的版本节内容。
func splitDateSection(sections string) (heading, body string) {
	trimmed := strings.TrimSpace(sections)
	heading, body, found := strings.Cut(trimmed, "\n")
	if !found || !strings.HasPrefix(heading, "## ") {
		return "", trimmed
	}
	return heading, strings.TrimSpace(body)
}

// dateHeadingIndex 返回日期标题所在行的起始下标；标题必须独占一行。
func dateHeadingIndex(existing, heading string) int {
	if heading == "" {
		return -1
	}
	if strings.HasPrefix(existing, heading+"\n") {
		return 0
	}
	if idx := strings.Index(existing, "\n"+heading+"\n"); idx >= 0 {
		return idx + 1
	}
	return -1
}
