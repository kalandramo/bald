package release

import (
	"slices"
	"strings"
	"testing"
)

// 导出面差分是发版定级的第二依据：提交类型漏标（甚至标成 chore）也要能升版本。
// 下面三条 git 夹具各钉一种「闸门必须闭住 / 必须不误伤」的形状。

func TestPublicDecls(t *testing.T) {
	const src = `package m

import "context"

func Exported() {}
func internal() {}

type Visible struct{}

func (v Visible) Method() {}
func (v *Visible) PtrMethod(ctx context.Context) error { return nil }
func (v invisible) HiddenReceiver() {}

type invisible struct{}

const (
	Top    = 1
	hidden = 2
)

var (
	Slice = []string{}
	_     = Top
)

func generic[T any](x T) T { return x }

type Numbered interface{ Num() int }
`
	got, err := publicDecls(src, "pkg/m")
	if err != nil {
		t.Fatalf("publicDecls: %v", err)
	}
	// 小写函数/类型/常量、下划线、以及「导出方法挂在不可导出接收者上」都不算对外承诺。
	want := []string{
		"pkg/m.Exported",
		"pkg/m.Numbered",
		"pkg/m.Slice",
		"pkg/m.Top",
		"pkg/m.Visible",
		"pkg/m.Visible.Method",
		"pkg/m.Visible.PtrMethod",
	}
	var names []string
	for n := range got {
		names = append(names, n)
	}
	slices.Sort(names)
	if !slices.Equal(names, want) {
		t.Errorf("publicDecls = %s, want %s", strings.Join(names, ","), strings.Join(want, ","))
	}
}

func TestPublicTypeAliasesResolveInternalTargets(t *testing.T) {
	repo := &Repo{Modules: []*Module{{Dir: ".", Path: "example.com/project"}}}
	src := "package middleware\n\nimport mwcore \"example.com/project/middleware/internal/core\"\n\ntype Kind = mwcore.Kind\n"
	got, err := repo.publicTypeAliases(src, "middleware")
	if err != nil {
		t.Fatalf("publicTypeAliases: %v", err)
	}
	want := aliasTarget{dir: "middleware/internal/core", typeName: "Kind"}
	if got["middleware.Kind"] != want {
		t.Fatalf("alias target = %+v, want %+v", got["middleware.Kind"], want)
	}
}

func TestAPIBump(t *testing.T) {
	cases := []struct {
		name   string
		latest string
		delta  *ApiDelta
		want   string
	}{
		{"无差分不触发", "v0.59.0", nil, ""},
		{"0.x 删导出走 minor（与 classify 同口径）", "v0.59.0", &ApiDelta{Removed: []string{"pkg/appkit.DiagInfo"}}, "minor"},
		{"1.x 删导出走 major", "v1.2.3", &ApiDelta{Removed: []string{"Exported"}}, "major"},
		{"只增导出走 minor", "v0.59.0", &ApiDelta{Added: []string{"oss/s3.New"}}, "minor"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := &Module{Dir: ".", Latest: c.latest}
			if got := m.apiBump(c.delta); got != c.want {
				t.Errorf("apiBump(%+v) = %q, want %q", c.delta, got, c.want)
			}
		})
	}
}

// retag 把基线 tag 移到 HEAD，用来构造「tag 之后只有非发版类型提交」的夹具。
func retag(t *testing.T, root, tag string) {
	t.Helper()
	runGit(t, root, "tag", "-f", tag)
}

func TestBuildPlan_ChoreRemovingExportedAPIReleases(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "root.go", "package m\n\nfunc Gone() string { return \"x\" }\n")
	commit(t, root, "feat: 加导出 API", "")
	retag(t, root, "v0.1.0")

	// 关键形状：提交类型是 chore（非发版类型），但它删掉了对外承诺。
	writeFile(t, root, "root.go", "package m\n\nfunc Fresh() string { return \"x\" }\n")
	commit(t, root, "chore: 清掉接不上的常量", "")

	plan := planFor(t, root)
	c := changeByDir(t, plan, ".")
	if c.Bump != "minor" {
		t.Errorf("bump = %q, want minor（0.x 的 breaking 由 minor 承载）", c.Bump)
	}
	if c.Next != "v0.2.0" {
		t.Errorf("next = %q, want v0.2.0", c.Next)
	}
	if c.Api == nil || strings.Join(c.Api.Removed, ",") != "Gone" {
		t.Errorf("api.removed = %+v, want [Gone]", c.Api)
	}
	if c.Api == nil || strings.Join(c.Api.Added, ",") != "Fresh" {
		t.Errorf("api.added = %+v, want [Fresh]", c.Api)
	}
}

func TestBuildPlan_InternalChangeDoesNotRelease(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "internal/tool/tool.go", "package tool\n\nfunc Helper() {}\n")
	writeFile(t, root, "root.go", "package m\n")
	commit(t, root, "feat: 加内部工具", "")
	retag(t, root, "v0.1.0")

	// internal 包按 Go 的可见性规则不是对外 API：删掉它不该触发发版。
	writeFile(t, root, "internal/tool/tool.go", "package tool\n")
	commit(t, root, "chore: 删内部助手", "")

	plan := planFor(t, root)
	for _, c := range plan.Changes {
		if c.Dir == "." {
			t.Errorf("internal 改动进了发版计划：%+v", c)
		}
	}
}

func TestBuildPlan_TestOnlyAndCommentOnlyChangeDoesNotRelease(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "root.go", "package m\n\n// Helper 说明。\nfunc Helper() {}\n")
	writeFile(t, root, "root_test.go", "package m\n\nfunc TestHelper(t *T) {}\n")
	commit(t, root, "feat: 基线", "")
	retag(t, root, "v0.1.0")

	// 只改注释与测试文件：导出面一字未变。
	writeFile(t, root, "root.go", "package m\n\n// Helper 说明改写得更长一点，仍然没有改变声明。\nfunc Helper() {}\n")
	writeFile(t, root, "root_test.go", "package m\n\nfunc TestHelper(t *testing.T) {}\n")
	commit(t, root, "docs: 补注释", "")

	plan := planFor(t, root)
	for _, c := range plan.Changes {
		if c.Dir == "." {
			t.Errorf("注释/测试改动进了发版计划：%+v", c)
		}
	}
}
