// checkcmd.go 承载顶层任务型命令 check / plan / doctor（Q2 候补 2 第三刀）。
//
// 为什么是顶层而不是 gen 子命令：gen 组是「一次性脚手架」（产出骨架、之后归用户），
// 这三条是「日常动作」——check 是提交前自证，plan/doctor 是排查装配。肌肉记忆
// 与 go vet / cargo check / npm test 同类，敲 `bald check` 而不是记 `gen verify`。
//
// 各自的口径，以及为什么这样定：
//
//   - check：**只是入口别名**。gen verify 已经是「app 树 + 域产物一致」的完整
//     只读口径（两条腿都是各自的 --check 分支），再写一遍就是第二份实现。这里
//     直接复用 verifyOptions，连 flag 集合都是同一份。
//
//   - plan / doctor：**转发到生成树自己的二进制**。计划与诊断要读 Go 声明值、
//     走 appkit 装配，静态分析给不出来（能给的只会是猜测）。所以 CLI 只做三件
//     它真正擅长的事：找到树、选对 cmd/<name>、把 `go run` 的输出原样转出。
//     这也意味着它们会**编译并运行用户代码**（首次还要联网 tidy）——不进 MCP
//     工具面，与 gen app 同一条理由。
package codegen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// NewCheckCommand 是 `bald check`：gen verify 的顶层入口。
//
// 同一实现而非复制：直接给 genVerifyCmd 的命令改名。两处若各写一份 Run，
// 「一致」的口径就会随改动分叉——这正是仓里最不愿看到的重复税。
func NewCheckCommand(streams ioStreams) *cobra.Command {
	cmd := genVerifyCmd(streams)
	cmd.Use = "check --spec <AppSpec.json>"
	cmd.Short = "只读校验生成树与声明是否一致（= gen verify，零写入）"
	cmd.Long = strings.Replace(cmd.Long, "gen verify", "bald check（与 gen verify 同一条实现）", 1)
	return cmd
}

// treeRunOptions 是 plan / doctor 两条转发命令的领域配置（同构，只差 verb）。
type treeRunOptions struct {
	Spec    string // --spec：AppSpec JSON 路径（缺省发现 cwd 的 appspec.json）
	OutRoot string // --out：树根（默认 .；go run 在这里执行）
	Cmd     string // --cmd：走哪个 cmd/<name>（树里只有一个时不填）

	ioStreams
}

func (o *treeRunOptions) Complete() error {
	if o.OutRoot == "" {
		o.OutRoot = "."
	}
	return nil
}

func (o *treeRunOptions) Validate() error {
	if !discoverSpec(&o.Spec, o.ErrOut) {
		return fmt.Errorf("--spec <AppSpec.json> is required (or run it in the directory holding appspec.json)")
	}
	if _, err := os.Stat(o.Spec); err != nil {
		return fmt.Errorf("read %s: %w", o.Spec, err)
	}
	return nil
}

// treeTargets 列出树里的 cmd/<name> 目录（生成树每个角色一个）。
func treeTargets(root string) ([]string, error) {
	dir := filepath.Join(root, "cmd")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("no generated tree at %s (missing cmd/): start with `bald new` or `bald gen app`", root)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no command directory under %s: generate the tree first (`bald gen app --spec appspec.json`)", dir)
	}
	return names, nil
}

// Run 纯执行：选目标 → go run ./cmd/<t> <verb>（在树根，输出原样转出）。
//
// 多目标（多角色树）时不猜：猜错会把人引到另一个角色的计划上，而两者的差异
// 是这份诊断的全部信息量。列出候选、要求 --cmd 指名。
func (o *treeRunOptions) Run(verb string) error {
	targets, err := treeTargets(o.OutRoot)
	if err != nil {
		return err
	}
	target := o.Cmd
	switch {
	case target == "" && len(targets) == 1:
		target = targets[0]
	case target == "":
		return fmt.Errorf("the tree has %d commands (%s): pass --cmd <name> to pick the one to run",
			len(targets), strings.Join(targets, ", "))
	case !containsStr(targets, target):
		return fmt.Errorf("--cmd %q is not a command of this tree (have: %s)", target, strings.Join(targets, ", "))
	}
	// go run 会编译并运行用户代码：首次还要联网 tidy。计划/诊断只能这样拿——
	// 声明值是 Go 代码里的，静态分析给不出真实装配。
	fmt.Fprintf(o.Out, "bald: forwarding to `go run ./cmd/%s %s` in %s\n", target, verb, o.OutRoot)
	if err := runShellCommand(o.OutRoot, "go run ./cmd/"+target+" "+verb, o.Out, o.ErrOut); err != nil {
		return fmt.Errorf("run ./cmd/%s %s failed: %w", target, verb, err)
	}
	return nil
}

// NewPlanCommand 是 `bald plan`：打印这棵树的装配计划（转发 `--plan`）。
func NewPlanCommand(streams ioStreams) *cobra.Command {
	o := &treeRunOptions{ioStreams: streams}
	cmd := &cobra.Command{
		Use:   "plan",
		Short: "打印这棵树的装配计划（转发到树自己的二进制 `--plan`）",
		Long: `编译并运行树里 cmd/<name> 的本机二进制，带上 --plan：

计划要读 Go 声明值、走 appkit 装配，静态分析给不出真实拓扑。所以本条命令
做的是「找到树、选对 cmd、把 go run 的输出原样转出」，不是第二套计划算法。

首次运行会按 go.mod 解析依赖（需网络）。多角色树有多个 cmd/<name>，用
--cmd <name> 指名。`,
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(*cobra.Command, []string) error {
			if err := o.Complete(); err != nil {
				return err
			}
			if err := o.Validate(); err != nil {
				return err
			}
			return o.Run("--plan")
		},
	}
	cmd.Flags().StringVar(&o.Spec, "spec", "", "AppSpec JSON 路径（缺省取 cwd 的 appspec.json）")
	cmd.Flags().StringVar(&o.OutRoot, "out", "", "树根（go run 在这里执行；默认 .）")
	cmd.Flags().StringVar(&o.Cmd, "cmd", "", "走哪个 cmd/<name>（树里只有一个时不填）")
	cmd.SetErr(streams.ErrOut)
	return cmd
}

// NewDoctorCommand 是 `bald doctor`：打印装配诊断（转发树的 `doctor` 子命令）。
func NewDoctorCommand(streams ioStreams) *cobra.Command {
	o := &treeRunOptions{ioStreams: streams}
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "打印装配诊断（转发到树自己的二进制 `doctor`）",
		Long: `编译并运行树里 cmd/<name> 的本机二进制，执行它的 doctor 子命令：

诊断与真实启动同一份装配 Options（生成树的 appcli.WithDoctor），报告的是
真的要跑的那套装配，不是 CLI 侧的复刻。

首次运行会按 go.mod 解析依赖（需网络）。多角色树用 --cmd <name> 指名。`,
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(*cobra.Command, []string) error {
			if err := o.Complete(); err != nil {
				return err
			}
			if err := o.Validate(); err != nil {
				return err
			}
			return o.Run("doctor")
		},
	}
	cmd.Flags().StringVar(&o.Spec, "spec", "", "AppSpec JSON 路径（缺省取 cwd 的 appspec.json）")
	cmd.Flags().StringVar(&o.OutRoot, "out", "", "树根（go run 在这里执行；默认 .）")
	cmd.Flags().StringVar(&o.Cmd, "cmd", "", "走哪个 cmd/<name>（树里只有一个时不填）")
	cmd.SetErr(streams.ErrOut)
	return cmd
}