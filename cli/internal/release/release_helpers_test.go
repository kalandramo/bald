package release

import (
	"strings"
	"testing"
)

// 纯函数行级补全：变更日志文本折算与版本分级是确定性口径，表驱动锁住每条
// 分支，无需 git 夹具。

func TestHelpers_PlanDate(t *testing.T) {
	cases := map[string]string{
		"2026-11-09T12:00:00Z": "2026-11-09",
		"short":                "short",
		"":                     "",
	}
	for in, want := range cases {
		if got := planDate(&Plan{GeneratedAt: in}); got != want {
			t.Errorf("planDate(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestHelpers_SplitDateSection(t *testing.T) {
	cases := []struct{ in, heading, body string }{
		{"## 2026-11-09\n\n### x v1\n", "## 2026-11-09", "### x v1"},
		{"plain text", "", "plain text"},
		{"## only", "", "## only"},
		{"", "", ""},
	}
	for _, c := range cases {
		h, b := splitDateSection(c.in)
		if h != c.heading || b != c.body {
			t.Errorf("splitDateSection(%q)=(%q,%q), want (%q,%q)", c.in, h, b, c.heading, c.body)
		}
	}
}

func TestHelpers_DateHeadingIndex(t *testing.T) {
	cases := []struct {
		existing, heading string
		want              int
	}{
		{"anything", "", -1},
		{"## d\nrest", "## d", 0},
		{"intro\n## d\nrest", "## d", 6},
		{"no match here", "## d", -1},
	}
	for _, c := range cases {
		if got := dateHeadingIndex(c.existing, c.heading); got != c.want {
			t.Errorf("dateHeadingIndex(%q,%q)=%d, want %d", c.existing, c.heading, got, c.want)
		}
	}
}

func TestHelpers_InsertSections(t *testing.T) {
	sections := "## 2026-11-09\n\n### cli v1.0.0\n\n- `abcd1234` feat: x\n"

	// 空文件 → 头部说明 + 新节。
	if got := insertSections("", sections); !strings.HasPrefix(got, changelogHeader) || !strings.Contains(got, "### cli v1.0.0") {
		t.Errorf("empty existing: %q", got)
	}
	// 同日合并（标题在开头，其后无内容 → rest 为空）。
	if got := insertSections("## 2026-11-09\n", sections); strings.Count(got, "## 2026-11-09") != 1 {
		t.Errorf("same-day merge (empty rest) must keep one heading: %q", got)
	}
	// 同日合并（标题后有几余内容 → rest 非空，接在新节之后）。
	got := insertSections("## 2026-11-09\n\n### old v0.9.0\n", sections)
	if strings.Count(got, "## 2026-11-09") != 1 || !strings.Contains(got, "### old v0.9.0") {
		t.Errorf("same-day merge (rest) must keep heading and old section: %q", got)
	}
	// 新日期 → 插在首个历史日期节之前。
	got = insertSections("# 变更日志\n\n## 2026-01-01\n\n### old v0.1.0\n", sections)
	if !strings.Contains(got, "## 2026-01-01") || strings.Index(got, "## 2026-11-09") > strings.Index(got, "## 2026-01-01") {
		t.Errorf("new date must prepend before history: %q", got)
	}
	// 无任何日期标题 → 追加到末尾。
	got = insertSections("intro without heading\n", sections)
	if !strings.HasSuffix(got, strings.TrimRight(sections, "\n")+"\n") || !strings.Contains(got, "intro without heading") {
		t.Errorf("no heading must append: %q", got)
	}
}

func TestHelpers_RenderSections(t *testing.T) {
	// 配套表的数据源是各模块 go.mod 的内部 require 现值，不是本批 Change.Requires：
	// #57 的 HostDeferred 形态会把归位挪到批次之外的 chore 提交，那种批次 Requires
	// 为空，而「哪个 cli 配哪个 bconf」恰恰还在 go.mod 上——本用例就是这个形状。
	root := t.TempDir()
	runGit(t, root, "init", "-b", "main")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "config", "user.name", "test")
	writeFile(t, root, "go.mod", "module example.com/m\n\ngo 1.22\n")
	writeFile(t, root, "cli/go.mod", "module example.com/m/cli\n\ngo 1.22\n\nrequire example.com/m/bconf v0.33.0\n")
	writeFile(t, root, "bconf/go.mod", "module example.com/m/bconf\n\ngo 1.22\n")
	commit(t, root, "feat: fixture", "")

	plan := &Plan{
		GeneratedAt: "2026-11-09T00:00:00Z",
		Changes: []Change{{
			Dir: "cli", Module: "example.com/m/cli", Next: "v1.0.0",
			Commits: []Commit{
				{Hash: "abcdefgh1234", Subject: "feat: add", Breaking: true},
				{Hash: "short", Subject: "fix: bug"},
			},
		}, {
			// 根模块不依赖仓内任何 module → 它在表里不该有行（不是空行占位）。
			// Api 同时验证导出面差分那两条行的 Markdown 形状（粗体不能嵌套）。
			Dir: ".", Module: "example.com/m", Next: "v0.2.0",
			Commits: []Commit{{Hash: "r123456789", Subject: "docs: x"}},
			Api:     &ApiDelta{Removed: []string{"pkg/appkit.DiagInfo"}, Added: []string{"oss/s3.New"}},
		}},
	}
	got, err := renderSections(root, plan)
	if err != nil {
		t.Fatalf("renderSections: %v", err)
	}
	if !strings.Contains(got, "## 2026-11-09") || !strings.Contains(got, "### cli v1.0.0") {
		t.Errorf("headings missing: %q", got)
	}
	if !strings.Contains(got, "- `abcdefgh` feat: add **(breaking)**") {
		t.Errorf("breaking marker + short hash missing: %q", got)
	}
	if !strings.Contains(got, "- `short` fix: bug\n") || strings.Contains(got, "fix: bug **(breaking)**") {
		t.Errorf("non-breaking commit must not carry marker: %q", got)
	}
	if !strings.Contains(got, "- 移除导出声明 **(breaking)**：pkg/appkit.DiagInfo\n") {
		t.Errorf("移除导出声明行缺失或形状不对:\n%s", got)
	}
	if !strings.Contains(got, "- 新增导出声明：oss/s3.New\n") {
		t.Errorf("新增导出声明行缺失:\n%s", got)
	}
	if strings.Contains(got, "**移除导出声明") {
		t.Errorf("粗体嵌套会渲染成字面星号:\n%s", got)
	}
	if !strings.Contains(got, "| `cli` | `v1.0.0` | `bconf` → `v0.33.0` |") {
		t.Errorf("配套表未按 go.mod 现值产出（Change.Requires 为空也必须成表）:\n%s", got)
	}
	if strings.Contains(got, "| `m` |") {
		t.Errorf("无内部依赖的模块不应成行:\n%s", got)
	}
}

func TestHelpers_ShortHash(t *testing.T) {
	cases := map[string]string{
		"abcdefgh1234": "abcdefgh",
		"12345678":     "12345678",
		"short":        "short",
		"":             "",
	}
	for in, want := range cases {
		if got := shortHash(in); got != want {
			t.Errorf("shortHash(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestHelpers_ChangelogLabel(t *testing.T) {
	if got := changelogLabel("/x/myrepo", Change{Dir: "."}); got != "myrepo" {
		t.Errorf("root label=%q, want myrepo", got)
	}
	if got := changelogLabel("/x/myrepo", Change{Dir: "cli"}); got != "cli" {
		t.Errorf("subdir label=%q, want cli", got)
	}
}

func TestHelpers_Classify(t *testing.T) {
	cases := []struct {
		name    string
		commits []Commit
		current string
		want    string
	}{
		{"major breaking", []Commit{{Breaking: true}}, "v1.2.3", "major"},
		{"0.x breaking is minor", []Commit{{Breaking: true}}, "v0.2.3", "minor"},
		{"feat", []Commit{{Type: "feat"}}, "v1.0.0", "minor"},
		{"non-conventional", []Commit{{Type: ""}}, "v1.0.0", "patch"},
		{"docs only", []Commit{{Type: "docs"}}, "v1.0.0", ""},
		{"fix default", []Commit{{Type: "fix"}}, "v1.0.0", "patch"},
		{"highest wins", []Commit{{Type: "docs"}, {Type: "feat"}}, "v1.0.0", "minor"},
		{"empty", nil, "v1.0.0", ""},
	}
	for _, c := range cases {
		if got := classify(c.commits, c.current); got != c.want {
			t.Errorf("%s: classify=%q, want %q", c.name, got, c.want)
		}
	}
}

func TestHelpers_NextVersion(t *testing.T) {
	// 未发布 + 无提交 → 不发。
	if bump, next := (&Module{Latest: ""}).nextVersion(nil); bump != "" || next != "" {
		t.Errorf("unpublished no commits: (%q,%q), want empty", bump, next)
	}
	// 未发布 + 有提交 → initial v0.1.0。
	if bump, next := (&Module{Latest: ""}).nextVersion([]Commit{{Type: "feat"}}); bump != "initial" || next != "v0.1.0" {
		t.Errorf("unpublished with commits: (%q,%q), want (initial,v0.1.0)", bump, next)
	}
	// 已发布 + 纯 docs → 不发。
	if bump, next := (&Module{Latest: "v1.0.0"}).nextVersion([]Commit{{Type: "docs"}}); bump != "" || next != "" {
		t.Errorf("docs only: (%q,%q), want empty", bump, next)
	}
	// 已发布 + feat → minor。
	if bump, next := (&Module{Latest: "v1.2.3"}).nextVersion([]Commit{{Type: "feat"}}); bump != "minor" || next != "v1.3.0" {
		t.Errorf("feat bump: (%q,%q), want (minor,v1.3.0)", bump, next)
	}
}

func TestHelpers_ZipPathElemOK(t *testing.T) {
	cases := map[string]bool{
		"":            false,
		"abc123":      true,
		"my-pkg_v1.0": true,
		"a b":         true, // 空格在 zipFilePunct 白名单内
		"a/b":         false,
		"a:b":         false,
		"café":        true,  // 非 ASCII 字母放行
		"（":           false, // 全角括号不是字母
		"123":         true,
	}
	for in, want := range cases {
		if got := zipPathElemOK(in); got != want {
			t.Errorf("zipPathElemOK(%q)=%v, want %v", in, got, want)
		}
	}
}

// TestBreakingNote_ExtractsMigrationText 钉「迁移段的唯一出处是提交正文」。
//
// 立规的因由（2026-12-06）：破坏性变更此前在 CHANGELOG 里只得到一个
// `**(breaking)**` 标记，读者拿不到「我该怎么改」——于是迁移指导活在 ADR 里、
// 活在 PR 描述里，就是不活在发版说明里。而手写 CHANGELOG 会被下次发版覆盖。
// 现在说明与代码同住一份提交，谁改谁写，发版时零人工誊写。
func TestBreakingNote_ExtractsMigrationText(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "同行余下内容",
			body: "正文\n\nBREAKING CHANGE: 同段双声明现在报错，覆盖改走 api.OverrideSegment。\n",
			want: "同段双声明现在报错，覆盖改走 api.OverrideSegment。",
		},
		{
			name: "续行并入",
			body: "正文\n\nBREAKING CHANGE:\n第一句。\n第二句。\n",
			// 中文句末续行之间不插空格（插了会读成「此前是 静默末者胜」）。
			want: "第一句。第二句。",
		},
		{
			name: "英文续行仍按空格拼接",
			body: "BREAKING CHANGE: first clause.\nsecond clause.\n",
			want: "first clause. second clause.",
		},
		{
			name: "空行截断（句后的其它 footer 不该被吞）",
			body: "BREAKING CHANGE: 只有这句。\n\nRefs: #12\n",
			want: "只有这句。",
		},
		{
			name: "连字符变体",
			body: "BREAKING-CHANGE: 同样认。\n",
			want: "同样认。",
		},
		{
			name: "没有 footer",
			body: "普通正文，无迁移说明。\n",
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := breakingNote(tc.body); got != tc.want {
				t.Fatalf("breakingNote = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestRenderSections_EmitsMigrationSection 钉 CHANGELOG 的「迁移」小节形状：
// 破坏性提交必须带说明，非破坏性提交不产生空小节。
func TestRenderSections_EmitsMigrationSection(t *testing.T) {
	root := t.TempDir()
	runGit(t, root, "init", "-b", "main")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "config", "user.name", "test")
	writeFile(t, root, "go.mod", "module example.com/m\n\ngo 1.22\n")
	commit(t, root, "feat: fixture", "")

	plan := &Plan{
		GeneratedAt: "2026-12-06T00:00:00Z",
		Changes: []Change{
			{
				Dir: ".", Module: "example.com/m", Next: "v0.64.0",
				Commits: []Commit{{
					Hash: "deadbeef01", Subject: "feat(appkit)!: 同段多声明报错", Breaking: true,
					Migration: "把同段双 Provider 改成先调 api.OverrideSegment(\"server.http\", \"<理由>\")。",
				}},
				Api: &ApiDelta{Added: []string{"pkg/appkit/api.OverrideSegment"}},
			},
			{
				Dir: ".", Module: "example.com/m", Next: "v0.65.0",
				Commits: []Commit{{Hash: "cafe1234", Subject: "fix: 小修"}},
			},
		},
	}
	got, err := renderSections(root, plan)
	if err != nil {
		t.Fatalf("renderSections: %v", err)
	}
	if !strings.Contains(got, "#### 迁移") {
		t.Fatalf("破坏性提交必须产出「迁移」小节:\n%s", got)
	}
	if !strings.Contains(got, "api.OverrideSegment") {
		t.Fatalf("迁移小节缺提交正文里的说明:\n%s", got)
	}
	// 两条 Change 落在同一模块名下时标题重复，本判据只关心「非破坏性那批
	// 不单独生出空迁移段」——用段落计数守住。
	if n := strings.Count(got, "#### 迁移"); n != 1 {
		t.Fatalf("「迁移」小节出现 %d 次（只应 1 次，非破坏性批次不生成）:\n%s", n, got)
	}
	// 小节归属：API 差分必须在「迁移」标题**之前**。反过来（迁移在前）时，
	// 「新增导出声明」那行会排在迁移标题之后，读者会把它当成一条迁移指令。
	if api, mig := strings.Index(got, "新增导出声明"), strings.Index(got, "#### 迁移"); api < 0 {
		t.Fatalf("缺 API 差分那行:\n%s", got)
	} else if mig < api {
		t.Fatalf("API 差分排在「迁移」小节之后（它属于本批事实，不是迁移指令）:\n%s", got)
	}
}
