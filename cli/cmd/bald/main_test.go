package main

// main_test.go 钉住 MCP 工具面的**边界**（不是清单本身）：
//
// 工具面每扩一格，AI 就多一份能改用户仓库的能力。边界靠三件事守住：
//
//  1. 写命令不进（gen app/domain/proto/store/resource、release、ide init、prd）
//  2. 进的那条要么天然只读（convention），要么构造上只读（gen verify 两条腿
//     都是 --check）
//  3. 新增命令默认不进——空选择器会让工具面被动扩大，所以这里遍历真实命令树
//     逐个判，而不是维护一份允许清单

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kalandramo/bald/cobramcp"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// commandPath 返回命令路径（去掉根命令名，空格分隔）。
func commandPath(cmd *cobra.Command) string {
	parts := strings.Fields(cmd.CommandPath())
	if len(parts) > 0 {
		parts = parts[1:]
	}
	return strings.Join(parts, " ")
}

// leafCommands 遍历真实命令树，返回所有可运行叶子（跳过 help/completion/mcp
// 这类框架内置命令——它们由 cobramcp 的安全过滤器统一处理）。
func leafCommands(root *cobra.Command) map[string]*cobra.Command {
	out := map[string]*cobra.Command{}
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		for _, child := range c.Commands() {
			name := child.Name()
			if name == "help" || name == "completion" || name == "mcp" {
				continue
			}
			if !child.HasSubCommands() {
				out[commandPath(child)] = child
			}
			walk(child)
		}
	}
	walk(root)
	return out
}

// selectorFor 模拟 cobramcp 的选择：按顺序取第一个命中的 CmdSelector。
func selectorFor(cmd *cobra.Command, sels []cobramcp.Selector) *cobramcp.Selector {
	for i := range sels {
		if sels[i].CmdSelector == nil || sels[i].CmdSelector(cmd) {
			return &sels[i]
		}
	}
	return nil
}

// TestMCPSurface_OnlyReadOnlyCommands 全树对账：进 MCP 面的命令逐条符合
// 「只读或已排掉写 flag」，且写命令一条都不在。
func TestMCPSurface_OnlyReadOnlyCommands(t *testing.T) {
	root := newRootCommand()
	sels := mcpSelectors()

	// 明确不进工具面的写/外向命令（新增写命令时这条断言逼你表态）。
	//   - gen app 整体不进：它的 schema 里 --check 是可选布尔，客户端不传时
	//     执行的就是写树路径——排除个别 flag 钉不住只读承诺（cobramcp 没有
	//     「钉住取值」的原语），自证统一走 gen verify。
	//   - release changelog 写 CHANGELOG.md，prd translate 写翻译提示词文件，
	//     都是真实写路径，与 plan/sync/tag 同罪。
	mustBeExcluded := []string{
		"add domain",
		"new",
		// plan/doctor 编译并运行树里的二进制（首次还联网 tidy）——与 gen app 同罪；
		// check 虽只读，但它与已暴露的 gen verify 是同一个命令，重复暴露只会给
		// AI 两条名字干同一件事。
		"plan", "doctor", "check",
		"gen app", "gen proto", "gen store", "gen domain", "gen resource",
		"ide init", "release plan", "release sync", "release changelog", "release tag",
		"prd translate",
		// compose 整组不进：起停本机容器是不可回滚的环境副作用；只读的那三个
		// （list/config/status）也不进——本机环境归人管，信息在 `compose list` 里。
		"compose up", "compose stop", "compose down", "compose status",
		"compose list", "compose config",
	}
	leaves := leafCommands(root)
	for _, path := range mustBeExcluded {
		cmd, ok := leaves[path]
		if !ok {
			continue // 命令不存在（重命名/移除）不算失败
		}
		if sel := selectorFor(cmd, sels); sel != nil {
			t.Errorf("%q must not be exposed over MCP (it writes or acts outward), got selector localFlags=%v",
				path, sel.LocalFlagSelector != nil)
		}
	}

	// 明确要进的两条只读通道。
	for _, path := range []string{"gen verify"} {
		cmd, ok := leaves[path]
		if !ok {
			t.Fatalf("%q must exist (read-only self-check channel)", path)
		}
		if sel := selectorFor(cmd, sels); sel == nil {
			t.Errorf("%q must be exposed over MCP", path)
		}
	}
	verify := leaves["gen verify"]
	if got := verify.Annotations[cobramcp.AnnotationReadOnly]; got != "true" {
		t.Errorf("gen verify must be annotated readOnlyHint=true (it is read-only by construction), got %q", got)
	}

	// convention：只读查询面，flags 不设限。
	conv, ok := leaves["convention check"]
	if !ok {
		t.Fatal("convention check must exist")
	}
	if selectorFor(conv, sels) == nil {
		t.Error("convention check must be exposed over MCP")
	}
}

// TestMCPSurface_GenVerifyIsReadOnlyByConstruction gen verify 的只读性来自
// 实现（两条腿都是 --check），不来自调用方自觉：它的 flag 集合里不得出现任何
// 写开关。这条断言防止有人日后给它加 --adopt/--force 并顺手带进工具面。
func TestMCPSurface_GenVerifyIsReadOnlyByConstruction(t *testing.T) {
	root := newRootCommand()
	verify, ok := leafCommands(root)["gen verify"]
	if !ok {
		t.Fatal("gen verify must exist")
	}
	writeFlags := map[string]bool{"adopt": true, "force": true, "apply-decl": true, "write": true}
	verify.Flags().VisitAll(func(f *pflag.Flag) {
		if writeFlags[f.Name] {
			t.Errorf("gen verify must not carry a write flag --%s (its MCP readOnlyHint would become a lie)", f.Name)
		}
	})
}

// allCommandPaths 遍历真实命令树的全部节点（含中间层），产出空格分隔的路径。
// 跳过 cobra 自带的 help/completion 与隐藏命令——它们不是产品命令面。
func allCommandPaths(root *cobra.Command) []string {
	var out []string
	var walk func(*cobra.Command, string)
	walk = func(c *cobra.Command, prefix string) {
		for _, child := range c.Commands() {
			if child.Hidden {
				continue
			}
			switch child.Name() {
			case "help", "completion":
				continue
			}
			p := child.Name()
			if prefix != "" {
				p = prefix + " " + p
			}
			out = append(out, p)
			walk(child, p)
		}
	}
	walk(root, "")
	return out
}

// fencedList 取出 ```<tag> 围栏里的非空、非注释行。
func fencedList(text, tag string) []string {
	open := "```" + tag
	lines := strings.Split(text, "\n")
	var out []string
	in := false
	for _, line := range lines {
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

// TestCommandSurfaceMatchesDoc 钉 P0-7：CLI 命令面只有一份清单，住在
// docs/参考/CLI 命令面.md 的 ```cli-commands 围栏里，由本测试与真实命令树对账。
// 加/删/改名任一命令而不更新文档，这里就红——README 与 guide 引用的命令名
// 因此不会静默失效。
func TestCommandSurfaceMatchesDoc(t *testing.T) {
	got := allCommandPaths(newRootCommand())
	if len(got) < 20 {
		t.Fatalf("命令树只有 %d 个节点——遍历失效，判据会空转", len(got))
	}

	docPath := filepath.Join("..", "..", "..", "docs", "参考", "CLI 命令面.md")
	raw, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("读 %s: %v\n实际命令面：\n%s", docPath, err, strings.Join(got, "\n"))
	}
	want := fencedList(string(raw), "cli-commands")
	if len(want) == 0 {
		t.Fatalf("文档里没有 cli-commands 围栏——清单消失，判据已空转\n实际命令面：\n%s", strings.Join(got, "\n"))
	}

	inDoc := map[string]bool{}
	for _, w := range want {
		inDoc[w] = true
	}
	inCode := map[string]bool{}
	for _, g := range got {
		inCode[g] = true
	}
	// 文档写了但代码没有：文档在教用户敲不存在的命令。
	for _, w := range want {
		if !inCode[w] {
			t.Errorf("文档列了不存在的命令 %q——请删除或改名", w)
		}
	}
	// 代码有但文档没写：用户无从发现。
	for _, g := range got {
		if !inDoc[g] {
			t.Errorf("命令 %q 未出现在 docs/参考/CLI 命令面.md 的 cli-commands 围栏里", g)
		}
	}
}
