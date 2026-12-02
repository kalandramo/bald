package release

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newRepo 建一个最小多模块仓库：根模块 + sub 子模块，两者互相 require。
// 测试只依赖本机 git，不需要网络。
func newRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGit(t, root, "init", "-b", "main")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "config", "user.name", "test")
	runGit(t, root, "config", "commit.gpgsign", "false")
	writeFile(t, root, "go.mod", `module example.com/m

go 1.22

require example.com/m/sub v0.1.0
`)
	writeFile(t, root, "root.go", "package m\n")
	writeFile(t, root, "sub/go.mod", `module example.com/m/sub

go 1.22

require example.com/m v0.1.0
`)
	writeFile(t, root, "sub/sub.go", "package sub\n")
	commit(t, root, "feat: initial", "")
	runGit(t, root, "tag", "v0.1.0")
	runGit(t, root, "tag", "sub/v0.1.0")
	return root
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, root, subject, body string) {
	t.Helper()
	runGit(t, root, "add", "-A")
	args := []string{"commit", "-m", subject}
	if body != "" {
		args = append(args, "-m", body)
	}
	runGit(t, root, args...)
}

func runGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return string(out)
}

func planFor(t *testing.T, root string) *Plan {
	t.Helper()
	repo, err := Discover(root)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	plan, err := repo.BuildPlan(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	return plan
}

func changeByDir(t *testing.T, plan *Plan, dir string) *Change {
	t.Helper()
	for i := range plan.Changes {
		if plan.Changes[i].Dir == dir {
			return &plan.Changes[i]
		}
	}
	t.Fatalf("no change for dir %q in %+v", dir, plan.Changes)
	return nil
}

func subjects(commits []Commit) []string {
	out := make([]string, len(commits))
	for i, c := range commits {
		out[i] = c.Subject
	}
	return out
}

func TestBuildPlan_BumpOwnershipAndRequires(t *testing.T) {
	root := newRepo(t)

	writeFile(t, root, "root.go", "package m\n\n// root fix\n")
	commit(t, root, "fix: root bug", "")
	writeFile(t, root, "sub/sub.go", "package sub\n\n// feature\n")
	commit(t, root, "feat: sub feature", "")
	writeFile(t, root, "sub/README.md", "docs\n")
	commit(t, root, "docs: sub docs", "")

	plan := planFor(t, root)
	if len(plan.Changes) != 2 {
		t.Fatalf("changes = %d, want 2: %+v", len(plan.Changes), plan.Changes)
	}

	rootChange := changeByDir(t, plan, ".")
	if rootChange.Current != "v0.1.0" || rootChange.Next != "v0.1.1" || rootChange.Bump != "patch" {
		t.Errorf("root change = %+v, want v0.1.0 -> v0.1.1 patch", rootChange)
	}
	if got := subjects(rootChange.Commits); len(got) != 1 || got[0] != "fix: root bug" {
		t.Errorf("root commits = %v, want only root fix (submodule files must not leak)", got)
	}

	subChange := changeByDir(t, plan, "sub")
	if subChange.Current != "sub/v0.1.0" || subChange.Next != "v0.2.0" || subChange.Tag != "sub/v0.2.0" || subChange.Bump != "minor" {
		t.Errorf("sub change = %+v, want sub/v0.1.0 -> v0.2.0 minor", subChange)
	}
	if got := subjects(subChange.Commits); len(got) != 2 ||
		got[0] != "docs: sub docs" || got[1] != "feat: sub feature" {
		t.Errorf("sub commits = %v, want docs + feat", got)
	}

	// 两个模块都发版，互相的 require 都要归位到下一版本。
	if len(rootChange.Requires) != 1 || rootChange.Requires[0].Module != "example.com/m/sub" || rootChange.Requires[0].To != "v0.2.0" {
		t.Errorf("root requires = %+v", rootChange.Requires)
	}
	if len(subChange.Requires) != 1 || subChange.Requires[0].Module != "example.com/m" || subChange.Requires[0].To != "v0.1.1" {
		t.Errorf("sub requires = %+v", subChange.Requires)
	}
}

func TestBuildPlan_NoReleaseForDocsOnlyModule(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "sub/README.md", "docs only\n")
	commit(t, root, "docs: sub docs", "")
	writeFile(t, root, "root.go", "package m\n\n// fix\n")
	commit(t, root, "fix: root bug", "")

	plan := planFor(t, root)
	if len(plan.Changes) != 1 {
		t.Fatalf("changes = %d, want root only: %+v", len(plan.Changes), plan.Changes)
	}
	if plan.Changes[0].Dir != "." {
		t.Errorf("unexpected change %+v", plan.Changes[0])
	}
}

func TestBuildPlan_BreakingRules(t *testing.T) {
	root := newRepo(t)
	runGit(t, root, "tag", "-d", "v0.1.0")
	runGit(t, root, "tag", "v1.2.3") // 根模块按 1.x 规则升 major

	writeFile(t, root, "root.go", "package m\n\n// break\n")
	writeFile(t, root, "sub/sub.go", "package sub\n\n// break\n")
	commit(t, root, "refactor!: drop legacy api", "")

	plan := planFor(t, root)
	if got := changeByDir(t, plan, "."); got.Next != "v2.0.0" || got.Bump != "major" {
		t.Errorf("root = %s/%s, want v2.0.0 major", got.Next, got.Bump)
	}
	if got := changeByDir(t, plan, "sub"); got.Next != "v0.2.0" || got.Bump != "minor" {
		t.Errorf("sub = %s/%s, want v0.2.0 minor (0.x breaking)", got.Next, got.Bump)
	}
}

func TestCommitParsing(t *testing.T) {
	typ, breaking := parseSubject("feat(api)!: add endpoint")
	if typ != "feat" || !breaking {
		t.Errorf("parseSubject = %q/%v", typ, breaking)
	}
	if typ, breaking := parseSubject("not conventional"); typ != "" || breaking {
		t.Errorf("non-conventional = %q/%v", typ, breaking)
	}
	if !hasBreakingFooter("details\n\nBREAKING CHANGE: removed X") {
		t.Error("BREAKING CHANGE footer not detected")
	}
	if hasBreakingFooter("ordinary body") {
		t.Error("false positive breaking footer")
	}
}

func TestSetRequireVersion(t *testing.T) {
	block := "module example.com/m\n\nrequire (\n\texample.com/dep v0.1.0 // indirect\n\tother.example/x v1.0.0\n)\n"
	got, err := setRequireVersion(block, "example.com/dep", "v0.1.0", "v0.2.0")
	if err != nil {
		t.Fatalf("block update: %v", err)
	}
	if !strings.Contains(got, "example.com/dep v0.2.0 // indirect") {
		t.Errorf("block update result:\n%s", got)
	}

	single := "module example.com/m\n\nrequire example.com/dep v0.1.0\n"
	got, err = setRequireVersion(single, "example.com/dep", "v0.1.0", "v0.2.0")
	if err != nil {
		t.Fatalf("single-line update: %v", err)
	}
	if !strings.Contains(got, "require example.com/dep v0.2.0") {
		t.Errorf("single-line update result:\n%s", got)
	}

	if again, err := setRequireVersion(got, "example.com/dep", "v0.1.0", "v0.2.0"); err != nil || again != got {
		t.Errorf("already-at-target must be a no-op, got %v / %q", err, again)
	}
	if _, err := setRequireVersion(single, "example.com/dep", "v0.0.1", "v0.2.0"); err == nil {
		t.Error("stale version must fail instead of silently skipping")
	}
	if _, err := setRequireVersion(single, "example.com/missing", "v0.1.0", "v0.2.0"); err == nil {
		t.Error("missing require must fail")
	}
}

func TestSync_WritesRequiresAndIsIdempotent(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "root.go", "package m\n\n// fix\n")
	commit(t, root, "fix: root bug", "")
	writeFile(t, root, "sub/sub.go", "package sub\n\n// feature\n")
	commit(t, root, "feat: sub feature", "")

	plan := planFor(t, root)

	var out bytes.Buffer
	if err := Sync(root, plan, false, &out); err != nil {
		t.Fatalf("dry-run sync: %v", err)
	}
	if !strings.Contains(out.String(), "would update") {
		t.Errorf("dry-run output = %q", out.String())
	}
	if data := readFile(t, root, "sub/go.mod"); !strings.Contains(data, "example.com/m v0.1.0") {
		t.Errorf("dry-run must not modify go.mod:\n%s", data)
	}

	out.Reset()
	if err := Sync(root, plan, true, &out); err != nil {
		t.Fatalf("sync: %v", err)
	}
	if data := readFile(t, root, "sub/go.mod"); !strings.Contains(data, "example.com/m v0.1.1") {
		t.Errorf("sub go.mod not synced:\n%s", data)
	}
	if data := readFile(t, root, "go.mod"); !strings.Contains(data, "example.com/m/sub v0.2.0") {
		t.Errorf("root go.mod not synced:\n%s", data)
	}

	out.Reset()
	if err := Sync(root, plan, true, &out); err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if !strings.Contains(out.String(), "无需归位") {
		t.Errorf("second sync should be a no-op, output = %q", out.String())
	}
}

func TestDiscover_ExamplesAreNotReleasable(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "examples/demo/go.mod", "module example.com/m/examples/demo\n\ngo 1.22\n")
	writeFile(t, root, "examples/demo/main.go", "package main\n")
	commit(t, root, "feat: demo server", "")

	repo, err := Discover(root)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	var demo *Module
	for _, m := range repo.Modules {
		if m.Dir == "examples/demo" {
			demo = m
		}
	}
	if demo == nil || demo.Releasable {
		t.Fatalf("examples/demo = %+v, want discovered but non-releasable", demo)
	}

	// 演示 module 的改动不能算到根模块头上。
	plan, err := repo.BuildPlan(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	if len(plan.Changes) != 0 {
		t.Errorf("plan = %+v, want no release", plan.Changes)
	}
}

// TestBuildPlan_ConsumerRequiresAndSync 验证不进本轮发布的两个场景：
// _example 消费者（自身不发版、改动不泄漏到外层模块）与无发版提交的可发布
// 模块——二者的 go.mod 对同批发布模块的 require 都会随 sync 归位。
func TestBuildPlan_ConsumerRequiresAndSync(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "lib/go.mod", `module example.com/m/lib

go 1.22

require example.com/m v0.1.0
`)
	writeFile(t, root, "lib/lib.go", "package lib\n")
	commit(t, root, "chore: add lib", "") // chore 不触发发版
	runGit(t, root, "tag", "lib/v0.1.0")

	writeFile(t, root, "_example/demo/go.mod", `module example.com/m/example/demo

go 1.22

require (
	example.com/m v0.1.0
	example.com/m/sub v0.1.0
	other.example/x v1.0.0
)

replace example.com/m => ../..

replace example.com/m/sub => ../../sub
`)
	writeFile(t, root, "_example/demo/main.go", "package main\n")
	commit(t, root, "fix: demo tweak", "")

	writeFile(t, root, "root.go", "package m\n\n// fix\n")
	commit(t, root, "fix: root bug", "")
	writeFile(t, root, "sub/sub.go", "package sub\n\n// feature\n")
	commit(t, root, "feat: sub feature", "")

	repo, err := Discover(root)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	var demo *Module
	for _, m := range repo.Modules {
		if m.Dir == "_example/demo" {
			demo = m
		}
	}
	if demo == nil || demo.Releasable {
		t.Fatalf("_example/demo = %+v, want discovered but non-releasable", demo)
	}

	plan := planFor(t, root)
	if len(plan.Changes) != 2 {
		t.Fatalf("changes = %d, want root + sub: %+v", len(plan.Changes), plan.Changes)
	}
	if got := subjects(changeByDir(t, plan, ".").Commits); len(got) != 1 || got[0] != "fix: root bug" {
		t.Errorf("root commits = %v, want only root fix (consumer files must not leak)", got)
	}

	if len(plan.Consumers) != 2 {
		t.Fatalf("consumers = %+v, want _example/demo + lib", plan.Consumers)
	}
	consumer := consumerByDir(t, plan, "_example/demo")
	if consumer.Module != "example.com/m/example/demo" {
		t.Errorf("consumer = %+v", consumer)
	}
	want := []RequireUpdate{
		{Module: "example.com/m", From: "v0.1.0", To: "v0.1.1"},
		{Module: "example.com/m/sub", From: "v0.1.0", To: "v0.2.0"},
	}
	if len(consumer.Requires) != len(want) {
		t.Fatalf("consumer requires = %+v, want %+v", consumer.Requires, want)
	}
	for i := range want {
		if consumer.Requires[i] != want[i] {
			t.Errorf("consumer requires[%d] = %+v, want %+v", i, consumer.Requires[i], want[i])
		}
	}

	// lib 可发布但本轮无发版提交：不进 Changes，仍需跟随归位。
	if got := consumerByDir(t, plan, "lib"); len(got.Requires) != 1 ||
		got.Requires[0] != (RequireUpdate{Module: "example.com/m", From: "v0.1.0", To: "v0.1.1"}) {
		t.Errorf("lib requires = %+v, want root bump only", got.Requires)
	}

	var out bytes.Buffer
	if err := Sync(root, plan, true, &out); err != nil {
		t.Fatalf("sync: %v", err)
	}
	data := readFile(t, root, "_example/demo/go.mod")
	for _, s := range []string{"example.com/m v0.1.1", "example.com/m/sub v0.2.0", "other.example/x v1.0.0"} {
		if !strings.Contains(data, s) {
			t.Errorf("consumer go.mod missing %q:\n%s", s, data)
		}
	}
	if data := readFile(t, root, "lib/go.mod"); !strings.Contains(data, "example.com/m v0.1.1") {
		t.Errorf("unreleased module go.mod not synced:\n%s", data)
	}
}

// consumerByDir 在计划的消费者/未发版模块里按目录查找。
func consumerByDir(t *testing.T, plan *Plan, dir string) ConsumerUpdate {
	t.Helper()
	for _, c := range plan.Consumers {
		if c.Dir == dir {
			return c
		}
	}
	t.Fatalf("no consumer entry for dir %q in %+v", dir, plan.Consumers)
	return ConsumerUpdate{}
}

func TestPlanFileRoundTrip(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "root.go", "package m\n\n// fix\n")
	commit(t, root, "fix: root bug", "")
	plan := planFor(t, root)

	path := filepath.Join(t.TempDir(), "plan.json")
	if err := WritePlan(path, plan); err != nil {
		t.Fatalf("write plan: %v", err)
	}
	loaded, err := ReadPlan(path)
	if err != nil {
		t.Fatalf("read plan: %v", err)
	}
	if loaded.Head != plan.Head || len(loaded.Changes) != len(plan.Changes) {
		t.Errorf("round trip mismatch: %+v vs %+v", loaded, plan)
	}
}

// TestSyncAndChangelog_RejectStalePlan 钉住「计划过期时不得交出结论」：sync 与
// changelog 的写入全部由计划派生，HEAD 领先时它们打出的「已是最新」/「没有待发布
// 模块」是用一条旧结论把「没检查」说成「检查过」。反向半边（同 HEAD 的新计划照旧
// 放行）也必须测，否则这条守卫只是恒红。
func TestSyncAndChangelog_RejectStalePlan(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "root.go", "package m\n\n// fix\n")
	commit(t, root, "fix: root bug", "")
	stale := planFor(t, root)

	// 第二个提交真改了 sub 模块 ⇒ 计划的 changes 会变，过期计划是有害而不只是难看。
	writeFile(t, root, "sub/sub.go", "package sub\n\n// feature\n")
	commit(t, root, "feat: sub feature", "")
	fresh := planFor(t, root)
	if len(stale.Changes) == len(fresh.Changes) {
		t.Fatalf("夹具失效：过期计划与新计划的 changes 数相同（%d），这条测试没有区分度", len(stale.Changes))
	}

	for _, step := range []struct {
		name string
		run  func(io.Writer, *Plan) error
	}{
		{"sync", func(w io.Writer, p *Plan) error { return Sync(root, p, false, w) }},
		{"changelog", func(w io.Writer, p *Plan) error { return WriteChangelog(root, p, false, w) }},
	} {
		var out bytes.Buffer
		err := step.run(&out, stale)
		if err == nil || !strings.Contains(err.Error(), "release plan") {
			t.Fatalf("%s: 过期计划必须被拒，got err=%v output=%q", step.name, err, out.String())
		}
		if out.Len() != 0 {
			t.Fatalf("%s: 判红之前不得先打印结论，免得「已是最新」那句留在输出里：%q", step.name, out.String())
		}
		out.Reset()
		if err := step.run(&out, fresh); err != nil {
			t.Fatalf("%s: 新计划必须照旧放行，got %v (output=%q)", step.name, err, out.String())
		}
	}
}

// TestSyncAndChangelog_EmptyStalePlanStillRefused 钉的是同一句结论的两个「最绿形状」：
// 过期计划的 changes 通常为空（本轮还没算进去），于是 sync 打「依赖已是最新，无需归位。」、
// changelog 打「没有待发布模块，变更日志不变。」双双 exit 0。守卫必须在早退之前，
// 否则这两句就是「没检查」的伪装。
func TestSyncAndChangelog_EmptyStalePlanStillRefused(t *testing.T) {
	root := newRepo(t)
	// docs 提交不触发发版 ⇒ 这份计划的 changes 为空，正是要挡的形状。
	writeFile(t, root, "notes.txt", "unrelated\n")
	commit(t, root, "docs: notes", "")
	stale := planFor(t, root)
	if len(stale.Changes) != 0 {
		t.Fatalf("夹具失效：期望空计划，实际 %d 个 changes", len(stale.Changes))
	}

	writeFile(t, root, "sub/sub.go", "package sub\n\n// feature\n")
	commit(t, root, "feat: sub feature", "")
	fresh := planFor(t, root)
	if len(fresh.Changes) == 0 {
		t.Fatal("夹具失效：新计划也应非空，否则两半都在真空跑")
	}

	cases := []struct {
		name string
		want string // 修之前会打印的那句假绿
		run  func(io.Writer, *Plan) error
	}{
		{"sync", "依赖已是最新", func(w io.Writer, p *Plan) error { return Sync(root, p, false, w) }},
		{"changelog", "没有待发布模块", func(w io.Writer, p *Plan) error { return WriteChangelog(root, p, false, w) }},
	}
	for _, c := range cases {
		var out bytes.Buffer
		err := c.run(&out, stale)
		if err == nil || !strings.Contains(err.Error(), "release plan") {
			t.Fatalf("%s: 空计划也必须先判过期，got err=%v output=%q", c.name, err, out.String())
		}
		if strings.Contains(out.String(), c.want) {
			t.Fatalf("%s: 假绿那句不得出现在判红之前：%q", c.name, out.String())
		}
		out.Reset()
		if err := c.run(&out, fresh); err != nil {
			t.Fatalf("%s: 新计划必须放行，got %v", c.name, err)
		}
	}
}

func TestChangelog_InsertsAndGuardsDuplicate(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "sub/sub.go", "package sub\n\n// feature\n")
	commit(t, root, "feat: sub feature", "")

	plan := planFor(t, root)
	var out bytes.Buffer
	if err := WriteChangelog(root, plan, true, &out); err != nil {
		t.Fatalf("write changelog: %v", err)
	}
	data := readFile(t, root, "CHANGELOG.md")
	for _, want := range []string{"# 变更日志", "## 2026-01-02", "### sub v0.2.0", "feat: sub feature"} {
		if !strings.Contains(data, want) {
			t.Errorf("CHANGELOG missing %q:\n%s", want, data)
		}
	}

	if err := WriteChangelog(root, plan, true, &out); err == nil || !strings.Contains(err.Error(), "已包含") {
		t.Fatalf("duplicate changelog write must fail, got %v", err)
	}
}

func TestChangelog_PrependsBeforeHistory(t *testing.T) {
	existing := "# 变更日志\n\n说明。\n\n## 2025-01-01\n\n### old v0.0.1\n\n- `abc` chore: old\n"
	got := insertSections(existing, "## 2026-01-02\n\n### sub v0.2.0\n\n- `def` feat: new\n")
	if strings.Index(got, "### sub v0.2.0") > strings.Index(got, "### old v0.0.1") {
		t.Errorf("new versions must be before old history:\n%s", got)
	}
	if !strings.Contains(got, "# 变更日志") || !strings.Contains(got, "### old v0.0.1") {
		t.Errorf("existing content lost:\n%s", got)
	}
	if strings.Contains(got, "\n\n\n") {
		t.Errorf("insertion must not accumulate blank lines:\n%s", got)
	}
}

func TestChangelog_MergesSameDayIntoOneHeading(t *testing.T) {
	existing := "# 变更日志\n\n说明。\n\n## 2026-01-02\n\n### sub v0.2.0\n\n- `def` feat: existing\n"
	got := insertSections(existing, "## 2026-01-02\n\n### root v0.1.1\n\n- `abc` fix: new\n")

	if n := strings.Count(got, "## 2026-01-02"); n != 1 {
		t.Errorf("date heading count = %d, want 1:\n%s", n, got)
	}
	if strings.Index(got, "### root v0.1.1") > strings.Index(got, "### sub v0.2.0") {
		t.Errorf("same-day new version must be first:\n%s", got)
	}
	if strings.Contains(got, "\n\n\n") {
		t.Errorf("merged section must not contain extra blank lines:\n%s", got)
	}
}

func TestTag_ApplyAndGuards(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "root.go", "package m\n\n// fix\n")
	commit(t, root, "fix: root bug", "")
	writeFile(t, root, "sub/sub.go", "package sub\n\n// feature\n")
	commit(t, root, "feat: sub feature", "")

	plan := planFor(t, root)

	var out bytes.Buffer
	if err := Tag(root, plan, false, false, &out); err != nil {
		t.Fatalf("dry-run tag: %v", err)
	}
	if !strings.Contains(out.String(), "would tag: sub/v0.2.0") {
		t.Errorf("dry-run output = %q", out.String())
	}
	if got := strings.TrimSpace(runGit(t, root, "tag", "--list", "sub/v0.2.0")); got != "" {
		t.Fatalf("dry-run created tag %q", got)
	}

	if err := Tag(root, plan, false, true, &out); err == nil {
		t.Fatal("--push without --apply must fail")
	}

	if err := Tag(root, plan, true, false, &out); err != nil {
		t.Fatalf("apply tag: %v", err)
	}
	for _, tag := range []string{"v0.1.1", "sub/v0.2.0"} {
		if got := strings.TrimSpace(runGit(t, root, "tag", "--list", tag)); got != tag {
			t.Errorf("tag %s missing after apply", tag)
		}
	}

	if err := Tag(root, plan, true, false, &out); err == nil || !strings.Contains(err.Error(), "已存在") {
		t.Fatalf("second apply must fail on existing tags, got %v", err)
	}
}

func TestTag_RejectsZipIllegalPath(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "root.go", "package m\n\n// fix\n")
	commit(t, root, "fix: root bug", "")
	// 生成物导出常见的那种目录名：全角括号不是字母，代理建 zip 时整模块失败，
	// 而本地 build 与 CI 都照绿——只能在这里拦。
	writeFile(t, root, "docs/模块（示例）/概述.md", "# 概述\n")
	commit(t, root, "docs: 入库生成物", "")

	plan := planFor(t, root)
	var out bytes.Buffer
	err := Tag(root, plan, true, false, &out)
	if err == nil || !strings.Contains(err.Error(), "进不了模块 zip") {
		t.Fatalf("want zip-path rejection, got %v", err)
	}
	if !strings.Contains(err.Error(), "docs/模块（示例）/概述.md") {
		t.Errorf("error must name the offending path, got %v", err)
	}
	if got := strings.TrimSpace(runGit(t, root, "tag", "--list", "v0.1.1")); got != "" {
		t.Errorf("illegal zip path must not create tags, found %q", got)
	}
}

func TestTag_PushesInBatches(t *testing.T) {
	root := newRepo(t)
	for _, name := range []string{"a", "b", "c", "d"} {
		writeFile(t, root, name+"/go.mod", "module example.com/m/"+name+"\n\ngo 1.22\n")
		writeFile(t, root, name+"/x.go", "package "+name+"\n")
	}
	commit(t, root, "feat: add four modules", "")

	plan := planFor(t, root)
	if len(plan.Changes) != 4 {
		t.Fatalf("changes = %d, want 4: %+v", len(plan.Changes), plan.Changes)
	}

	remote := filepath.Join(t.TempDir(), "remote.git")
	runGit(t, root, "init", "--bare", remote)
	runGit(t, root, "remote", "add", "origin", remote)

	var out bytes.Buffer
	if err := Tag(root, plan, true, true, &out); err != nil {
		t.Fatalf("tag and push: %v", err)
	}
	if got := strings.Count(out.String(), "pushed:"); got != 2 {
		t.Errorf("push batches = %d, want 2 (3 tags max per push):\n%s", got, out.String())
	}
	for _, c := range plan.Changes {
		if got := strings.TrimSpace(runGit(t, root, "-C", remote, "tag", "--list", c.Tag)); got != c.Tag {
			t.Errorf("tag %s missing on remote", c.Tag)
		}
	}
}

func TestTag_RejectsUnrelatedHeadMovement(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "root.go", "package m\n\n// fix\n")
	commit(t, root, "fix: root bug", "")
	plan := planFor(t, root)

	writeFile(t, root, "notes.txt", "unrelated\n")
	commit(t, root, "docs: notes", "")

	var out bytes.Buffer
	err := Tag(root, plan, true, false, &out)
	if err == nil || !strings.Contains(err.Error(), "非发布改动") {
		t.Fatalf("expected unrelated-head guard, got %v", err)
	}
}

func readFile(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestBuildPlan_DefersToolHostSelfLock —— risk-review #57 的计划期固化：
// 工具宿主（cli）零 replace 且 require 同批未发版本时，整模块延期出批；
// 依赖 tag 落地后重跑 plan，它自然归批。
func TestBuildPlan_DefersToolHostSelfLock(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "cli/go.mod", `module example.com/m/cli

go 1.22

require example.com/m/sub v0.1.0
`)
	writeFile(t, root, "cli/main.go", "package main\n")
	commit(t, root, "feat: tool host", "")
	runGit(t, root, "tag", "cli/v0.1.0")

	// 一轮改动：sub 与 cli 各有一个 feat——同批即自锁。
	writeFile(t, root, "sub/sub.go", "package sub\n\nconst V = 2\n")
	commit(t, root, "feat: sub api", "")
	writeFile(t, root, "cli/main.go", "package main\n\nfunc main() {}\n")
	commit(t, root, "feat: tool uses sub api", "")

	plan := planFor(t, root)
	for _, c := range plan.Changes {
		if c.Dir == "cli" {
			t.Fatalf("cli must be deferred, got in Changes: %+v", c)
		}
	}
	if len(plan.Deferred) != 1 || plan.Deferred[0].Dir != "cli" {
		t.Fatalf("want one deferred cli, got %+v", plan.Deferred)
	}
	d := plan.Deferred[0]
	if d.Next != "v0.2.0" || len(d.Blocks) != 1 || d.Blocks[0].To != "v0.2.0" {
		t.Fatalf("deferred entry mismatch: %+v", d)
	}
	for _, c := range plan.Consumers {
		if c.Dir == "cli" {
			t.Fatalf("deferred module must not be a consumer: %+v", c)
		}
	}
	// sub 照常进批；root 对 sub 的归位不受影响（root 非工具宿主）。
	if changeByDir(t, plan, "sub").Next != "v0.2.0" {
		t.Fatal("sub should still be in this batch")
	}

	// 二阶段：sub 的新 tag 落地后，重跑 plan——cli 应正常进批。
	runGit(t, root, "tag", "sub/v0.2.0")
	plan2 := planFor(t, root)
	found := false
	for _, c := range plan2.Changes {
		if c.Dir == "cli" {
			found = true
		}
	}
	if found != true {
		t.Fatalf("after sub tag exists, cli should re-enter Changes: %+v (deferred %+v)", plan2.Changes, plan2.Deferred)
	}
	if len(plan2.Deferred) != 0 {
		t.Fatalf("no deferral expected now, got %+v", plan2.Deferred)
	}
}

// TestBuildPlan_DefersToolHostConsumerRequires 钉 #57 的消费者形态：宿主不进批、
// 只作为批内模块的消费者时，sync 同样不能顶它的 require（零 replace 无本地兜底，
// go.sum 补不了哈希，后续 go run 自锁）。归位行移出 Consumers、记入 HostDeferred；
// 宿主若配有该依赖的 replace（联调窗口），行归 Consumers。
func TestBuildPlan_DefersToolHostConsumerRequires(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "cli/go.mod", `module example.com/m/cli

go 1.22

require example.com/m/sub v0.1.0
`)
	writeFile(t, root, "cli/main.go", "package main\n")
	commit(t, root, "feat: tool host", "")
	runGit(t, root, "tag", "cli/v0.1.0")

	// 只有 sub 进批；cli 与 root 都是它的消费者。
	writeFile(t, root, "sub/sub.go", "package sub\n\nconst V = 2\n")
	commit(t, root, "feat: sub api", "")

	plan := planFor(t, root)
	if len(plan.Deferred) != 0 {
		t.Fatalf("host not in batch, Deferred should stay empty: %+v", plan.Deferred)
	}
	for _, c := range plan.Consumers {
		if c.Dir == "cli" {
			t.Fatalf("tool host consumer line must be excluded from Consumers: %+v", c)
		}
	}
	if len(plan.HostDeferred) != 1 || plan.HostDeferred[0].Module != "example.com/m/sub" ||
		plan.HostDeferred[0].From != "v0.1.0" || plan.HostDeferred[0].To != "v0.2.0" {
		t.Fatalf("want one host-deferred sub line v0.1.0->v0.2.0, got %+v", plan.HostDeferred)
	}
	// root 非宿主，带 replace 兜底的消费者照常归位。
	rootSeen := false
	for _, c := range plan.Consumers {
		if c.Dir == "." {
			rootSeen = true
		}
	}
	if !rootSeen {
		t.Fatalf("root consumer line should remain: %+v", plan.Consumers)
	}

	// 宿主对 sub 配了 replace（联调窗口形态）：归位行回到 Consumers，不再延期。
	writeFile(t, root, "cli/go.mod", `module example.com/m/cli

go 1.22

require example.com/m/sub v0.1.0

replace example.com/m/sub => ../sub
`)
	commit(t, root, "chore: host temp replace", "")
	plan2 := planFor(t, root)
	if len(plan2.HostDeferred) != 0 {
		t.Fatalf("replace-covered dependency must not defer: %+v", plan2.HostDeferred)
	}
	hostSeen := false
	for _, c := range plan2.Consumers {
		if c.Dir == "cli" && len(c.Requires) == 1 && c.Requires[0].Module == "example.com/m/sub" {
			hostSeen = true
		}
	}
	if !hostSeen {
		t.Fatalf("replace-covered host line should stay in Consumers: %+v", plan2.Consumers)
	}
}

// TestParseReplaces —— replace 行各种形态的左侧集合。
func TestParseReplaces(t *testing.T) {
	src := `module example.com/m

go 1.22

require example.com/m/bconf v0.31.0

replace example.com/m/bconf => ./bconf

require (
	example.com/other v1.0.0
)

replace (
	example.com/a v1.0.0 => example.com/a-fork v1.1.0
	example.com/b => ../b
)
`
	got := parseReplaces(src)
	if !got["example.com/m/bconf"] || !got["example.com/a"] || !got["example.com/b"] {
		t.Fatalf("parseReplaces = %v", got)
	}
	if len(got) != 3 {
		t.Fatalf("want exactly 3 replace lefts, got %v", got)
	}
}

// TestChangelog_SameDayMergePreservesHistoryVerbatim 钉 R-9 的「生成器写回历史
// 条目」担忧：同日再次发布时，insertSections 必须把原有版本节的每一行逐字、
// 按原顺序保留，只在前面插入新版本。若哪天改成「重写整节」，本用例即红。
func TestChangelog_SameDayMergePreservesHistoryVerbatim(t *testing.T) {
	history := []string{
		"### sub v0.2.0",
		"",
		"- `abc12345` feat: 旧条目一",
		"- `def67890` fix: 旧条目二",
		"",
		"#### 本批版本配套（cli ↔ bconf / pkg 等内部依赖）",
		"",
		"| 模块 | 本批版本 | 内部依赖 require 现值 |",
		"|---|---|---|",
		"| `sub` | `v0.2.0` | `bconf` → `v0.33.0` |",
	}
	existing := "# 变更日志\n\n说明。\n\n## 2026-01-02\n\n" + strings.Join(history, "\n") + "\n"
	sections := "## 2026-01-02\n\n### root v0.1.1\n\n- `new11111` fix: 新条目\n"
	got := insertSections(existing, sections)

	// 原有每一行都还在，且相对顺序不变（逐字保留，不是重新渲染）。
	last := -1
	for _, line := range history {
		if strings.TrimSpace(line) == "" {
			continue
		}
		idx := strings.Index(got, line)
		if idx < 0 {
			t.Errorf("同日合并丢失历史行 %q", line)
			continue
		}
		if idx < last {
			t.Errorf("同日合并打乱历史行顺序: %q 出现在前一行之前", line)
		}
		last = idx
	}
	// 新版本在前，日期标题仍只有一个，且不积累空行。
	if strings.Index(got, "### root v0.1.1") > strings.Index(got, "### sub v0.2.0") {
		t.Error("同日新版本必须在历史版本之前")
	}
	if n := strings.Count(got, "## 2026-01-02"); n != 1 {
		t.Errorf("日期标题数 = %d, want 1", n)
	}
	if strings.Contains(got, "\n\n\n") {
		t.Error("同日合并积累了多余空行")
	}
}
