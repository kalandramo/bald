// checkcmd_test.go 钉住顶层任务型命令的三个面：
//
//  1. `bald check` 与 `gen verify` 是**同一个命令形状**（flag 集合逐项相同、
//     同一处 Run）——别名一旦分叉成第二份实现，「一致」的口径就随改动漂移；
//  2. plan/doctor 的拒绝面在**不跑用户代码**的前提下可判（无树、多目标未指名、
//     --cmd 不存在）——这三条是用户实际会撞到的坑；
//  3. 转发确实把正确的 verb 拼给正确的 cmd（注入假 runner 观察命令行，不真跑
//     go run：判据要能在 CI 的无网环境里跑）。
package codegen

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

// flagT 是 pflag.Flag 的短别名（VisitAll 的回调签名要具体类型）。
type flagT = pflag.Flag

// TestCheckAliasesGenVerify check 与 gen verify 必须同一把命令形状。
func TestCheckAliasesGenVerify(t *testing.T) {
	var a, b bytes.Buffer
	streams := ioStreams{Out: &a, ErrOut: &b}

	check := NewCheckCommand(streams)
	verify := genVerifyCmd(streams)

	if check.Name() != "check" {
		t.Errorf("NewCheckCommand name = %q, want check", check.Name())
	}
	if verify.Name() != "verify" {
		t.Errorf("genVerifyCmd name = %q, want verify（它仍是 gen 子命令）", verify.Name())
	}

	cnames := []string{}
	check.Flags().VisitAll(func(f *flagT) { cnames = append(cnames, f.Name) })
	vnames := []string{}
	verify.Flags().VisitAll(func(f *flagT) { vnames = append(vnames, f.Name) })
	if strings.Join(cnames, ",") != strings.Join(vnames, ",") {
		t.Errorf("check flags %v != gen verify flags %v（别名不得增减 flag）", cnames, vnames)
	}
	if got := check.Annotations["readOnlyHint"]; got != "true" {
		t.Errorf("check must inherit readOnlyHint=true, got %q", got)
	}
}

// treeFixture 造一棵只有 cmd/ 的最小树：本测试只判「选目标」这段，不需要整棵树。
func treeFixture(t *testing.T, cmds ...string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "appspec.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range cmds {
		if err := os.MkdirAll(filepath.Join(dir, "cmd", c), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestTreeRunTargetSelection 判据集中在「选哪个 cmd」：它是转发命令里唯一
// 属于自己的逻辑，其余都是输出透传。
func TestTreeRunTargetSelection(t *testing.T) {
	t.Run("no tree refuses with guidance", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "appspec.json"), []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		o := &treeRunOptions{ioStreams: ioStreams{Out: &out, ErrOut: &errOut}, Spec: filepath.Join(dir, "appspec.json"), OutRoot: dir}
		_ = o.Complete()
		err := o.Run("--plan")
		if err == nil || !strings.Contains(err.Error(), "no generated tree") {
			t.Fatalf("no cmd/ = %v, want guidance mentioning bald new", err)
		}
	})

	t.Run("multi target without --cmd refuses and lists", func(t *testing.T) {
		dir := treeFixture(t, "demo-api", "demo-worker")
		var out, errOut bytes.Buffer
		o := &treeRunOptions{ioStreams: ioStreams{Out: &out, ErrOut: &errOut}, Spec: filepath.Join(dir, "appspec.json"), OutRoot: dir}
		_ = o.Complete()
		err := o.Run("doctor")
		if err == nil {
			t.Fatal("multi-target without --cmd must refuse（猜错角色 = 诊断信息全错）")
		}
		for _, want := range []string{"demo-api", "demo-worker", "--cmd"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("refusal must mention %q, got: %s", want, err)
			}
		}
	})

	t.Run("unknown --cmd refuses", func(t *testing.T) {
		dir := treeFixture(t, "demo-api")
		var out, errOut bytes.Buffer
		o := &treeRunOptions{ioStreams: ioStreams{Out: &out, ErrOut: &errOut}, Spec: filepath.Join(dir, "appspec.json"), OutRoot: dir, Cmd: "nope"}
		_ = o.Complete()
		err := o.Run("--plan")
		if err == nil || !strings.Contains(err.Error(), "not a command of this tree") {
			t.Fatalf("unknown --cmd = %v, want refusal", err)
		}
	})
}

// TestTreeRunForwardsVerb 用假 runner 观察真实命令行。
func TestTreeRunForwardsVerb(t *testing.T) {
	var gotDir, gotLine string
	orig := shellRunner
	shellRunner = func(dir, cmdline string, _, _ io.Writer) error {
		gotDir, gotLine = dir, cmdline
		return nil
	}
	t.Cleanup(func() { shellRunner = orig })

	dir := treeFixture(t, "demo-api")
	var out, errOut bytes.Buffer
	o := &treeRunOptions{ioStreams: ioStreams{Out: &out, ErrOut: &errOut}, Spec: filepath.Join(dir, "appspec.json"), OutRoot: dir}
	_ = o.Complete()
	if err := o.Run("--plan"); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if gotDir != dir {
		t.Errorf("runner dir = %q, want tree root %q", gotDir, dir)
	}
	if want := "go run ./cmd/demo-api --plan"; gotLine != want {
		t.Errorf("runner cmdline = %q, want %q", gotLine, want)
	}
}