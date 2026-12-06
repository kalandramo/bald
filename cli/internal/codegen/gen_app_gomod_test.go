package codegen

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestSeedGoMod_WritesValidGoDirective 复现种子 go.mod 的 go 指令无效：
// runtime.Version() 返回 "go1.27.1"（带 go 前缀），直接拼进 go 指令会生成
// `go go1.27.1`——每个新生成树的第一次 `go mod tidy` 即失败，且 go.mod 不在
// manifest 清单内，--check 拦不住。修复后复用 appspec_gen.go 的
// goMinorVersion()（剥前缀、取主次版本），go 指令必须是 1.NN 形式。
func TestSeedGoMod_WritesValidGoDirective(t *testing.T) {
	root := t.TempDir()
	streams := NewDefaultIOStreams()

	wrote, err := seedGoMod(root, "example.com/skeleton", streams)
	if err != nil {
		t.Fatalf("seedGoMod: %v", err)
	}
	if !wrote {
		t.Fatal("空目录下 seedGoMod 应写入 go.mod")
	}

	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}

	// 已存在时不覆盖（幂等口径沿用）。
	wroteAgain, err := seedGoMod(root, "example.com/skeleton", streams)
	if err != nil || wroteAgain {
		t.Fatalf("二次 seedGoMod 不应重写: wrote=%v err=%v", wroteAgain, err)
	}

	// go 指令必须匹配 go.mod 语法的版本形式（1.NN[.patch]），不带工具链前缀。
	goLine := regexp.MustCompile(`(?m)^go (.+)$`).FindSubmatch(data)
	if goLine == nil {
		t.Fatalf("go.mod 缺少 go 指令:\n%s", data)
	}
	if !regexp.MustCompile(`^[1-9][0-9]*(\.[0-9]+){1,2}$`).Match(goLine[1]) {
		t.Fatalf("go 指令版本无效 %q（修复前是 runtime.Version() 的 go1.NN 原文）:\n%s", goLine[1], data)
	}
}

// TestSeedGoMod_AnchorsRootModule 钉住「显式 require 根模块」这条布局锚点。
//
// 立规的因由（2026-12-06 实测）：不锚时 `go mod tidy` 在真实消费者目录里直接失败——
//
//	ambiguous import: found package github.com/kalandramo/bald/pkg/audit
//	  in multiple modules: bald v0.63.0 与 bald/pkg v0.18.0
//
// 扁平化把库面收进根模块，但旧独立模块仍留在代理上提供 `pkg/...` 前缀。
// 这条 require 不是版本映射，是让解析锚定在扁平化后的布局上。
func TestSeedGoMod_AnchorsRootModule(t *testing.T) {
	root := t.TempDir()
	if _, err := seedGoMod(root, "example.com/consumer", NewDefaultIOStreams()); err != nil {
		t.Fatalf("seedGoMod: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	want := "require github.com/kalandramo/bald " + libVersion()
	if !strings.Contains(string(data), want) {
		t.Fatalf("骨架缺布局锚点 %q（缺了真实消费者会在 pkg/audit 上撞 ambiguous）:\n%s", want, data)
	}
}

// TestDefaultLibVersionMatchesChangelog 让「生成树该配哪个库版本」只有一个出处：
// CHANGELOG 最新的根模块小节。发版时若忘了改 defaultLibVersion，生成树就会
// 钉在一个不存在的版本上（`go mod tidy` 报 unknown revision），本判据在合并前拦住。
func TestDefaultLibVersionIsReleasedAndNotAhead(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "CHANGELOG.md"))
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	m := regexp.MustCompile(`(?m)^### bald (v[0-9]+\.[0-9]+\.[0-9]+)$`).FindSubmatch(raw)
	if m == nil {
		t.Fatal("CHANGELOG 里没有 `### bald vX.Y.Z` 小节：判据失去出处")
	}
	latest := string(m[1])

	// 判据一：不能锚在「比最新发布还新」的版本上——生成树会去拉一个不存在的 tag。
	// 放宽成「不新于最新」而不是「等于最新」：只改文档的根模块发版（如 v0.66.0）
	// 不需要逼着生成器跟着跳版本，否则每次文档发版都要连带一次 cli 发版。
	if cmpSemver(defaultLibVersion, latest) > 0 {
		t.Fatalf("defaultLibVersion=%s 比 CHANGELOG 最新根模块版本 %s 还新——生成树会锚到不存在的 tag", defaultLibVersion, latest)
	}
	// 判据二：必须是真实存在的 tag。
	//
	// 三处「判不了」必须显式跳过，否则判据会在不同的检出形态里假红：
	//   - 仓外副本（git archive）：根本没有版本库；
	//   - CI 的 actions/checkout 默认浅克隆（fetch-depth: 1）：有版本库但**没有 tag**；
	//   - 浅克隆 + 恰好取到几个 tag：tag 集合不完整，同样不可判定。
	// 判据在能判的地方照常执法（本地全量检出、或 fetch-depth: 0 的作业）。
	switch tagVerdict(t) {
	case tagCheckOK:
		if !strings.Contains(gitOut(t), "\n"+defaultLibVersion+"\n") {
			t.Fatalf("defaultLibVersion=%s 不是已发布的 tag——生成树会锚到一个拉不到的版本", defaultLibVersion)
		}
	}
}

// cmpSemver 比较 vX.Y.Z 三个数值段（-1/0/1）。刻意不处理预发布后缀：本仓的
// 发版 tag 都是纯语义版本，出现后缀应当先改这里而不是猜。
func cmpSemver(a, b string) int {
	parse := func(s string) [3]int {
		var out [3]int
		s = strings.TrimPrefix(s, "v")
		for i, part := range strings.SplitN(s, ".", 3) {
			n, _ := strconv.Atoi(part)
			out[i] = n
		}
		return out
	}
	x, y := parse(a), parse(b)
	for i := 0; i < 3; i++ {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

// TestAnchorGoMod_WhenGoModInitRanFirst 钉住 README 的真实起步顺序：
// `go mod init` 先于 `gen app`，此时 seedGoMod 不覆盖，锚点必须由
// anchorGoMod 补上——否则消费者照样在 pkg/audit 上撞 ambiguous import。
func TestAnchorGoMod_WhenGoModInitRanFirst(t *testing.T) {
	root := t.TempDir()
	pre := "module example.com/consumer\n\ngo 1.27\n"
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(pre), 0o644); err != nil {
		t.Fatal(err)
	}
	anchored, err := anchorGoMod(root, NewDefaultIOStreams())
	if err != nil {
		t.Fatalf("anchorGoMod: %v", err)
	}
	if !anchored {
		t.Fatal("已有 go.mod 但缺根模块 require 时应补锚点")
	}
	data, _ := os.ReadFile(filepath.Join(root, "go.mod"))
	if !strings.Contains(string(data), "require github.com/kalandramo/bald "+libVersion()) {
		t.Fatalf("锚点未写入:\n%s", data)
	}
	// 幂等：第二次不再改，且不动已有内容。
	again, err := anchorGoMod(root, NewDefaultIOStreams())
	if err != nil || again {
		t.Fatalf("二次 anchorGoMod 应无操作: again=%v err=%v", again, err)
	}
	if !strings.Contains(string(data), "module example.com/consumer") {
		t.Fatal("锚点操作丢失了 module 行")
	}
	// 已钉了别的版本时尊重用户的 pin，不再追加第二行。
	root2 := t.TempDir()
	pinned := "module example.com/consumer\n\ngo 1.27\n\nrequire github.com/kalandramo/bald v0.99.0\n"
	if err := os.WriteFile(filepath.Join(root2, "go.mod"), []byte(pinned), 0o644); err != nil {
		t.Fatal(err)
	}
	if anchored2, err := anchorGoMod(root2, NewDefaultIOStreams()); err != nil || anchored2 {
		t.Fatalf("用户已 pin 根模块时不应再追加: anchored=%v err=%v", anchored2, err)
	}
}

// tagCheckVerdict 是「能不能在本检出里判 tag 存在性」的三态。
type tagCheckVerdict int

const (
	tagCheckUnavailable tagCheckVerdict = iota // 没有版本库（仓外副本）
	tagCheckIncomplete                         // 浅克隆：tag 集合不完整
	tagCheckOK                                 // 全量检出
)

// tagVerdict 判定当前检出能否用于 tag 存在性核对，并把不可判的原因讲清楚。
func tagVerdict(t *testing.T) tagCheckVerdict {
	t.Helper()
	if _, err := exec.Command("git", "rev-parse", "--git-dir").Output(); err != nil {
		t.Log("跳过 tag 存在性核对：无版本库（发布形态副本）")
		return tagCheckUnavailable
	}
	if out, _ := exec.Command("git", "rev-parse", "--is-shallow-repository").Output(); strings.TrimSpace(string(out)) == "true" {
		t.Log("跳过 tag 存在性核对：浅克隆不含完整 tag 集合（CI checkout 默认 depth=1）")
		return tagCheckIncomplete
	}
	if !strings.Contains(gitOut(t), "\nv0.") {
		t.Log("跳过 tag 存在性核对：本检出没有任何 v* tag——集合为空，判了也不是真值")
		return tagCheckIncomplete
	}
	return tagCheckOK
}

// gitOut 返回 `git tag --list` 的输出，两侧补换行以便整行匹配（避免 v0.6 命中 v0.65.0）。
func gitOut(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("git", "tag", "--list").Output()
	if err != nil {
		t.Fatalf("git tag --list: %v", err)
	}
	return "\n" + strings.Join(strings.Fields(string(out)), "\n") + "\n"
}
