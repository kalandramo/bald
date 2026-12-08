// newapp.go 承载 `bald new` 的一步起项目逻辑（任务型命令面，Q2 候补 2 的首刀）。
//
// 与 `bald gen app --preset <name> --name <app> --module <module> --out <dir>`
// 完全同源——预设声明写入、meta 覆盖、生成树三段都在本包既有的实现上，`bald new`
// 只是把「新服务的三个必答项」压成一个位置参数（module，对齐 `go mod init` 的肌肉
// 记忆），再补两个守卫与一段下一步指引：
//
//   - 空目录守卫：目标目录必须不存在或为空。`bald new` 面对的是新服务的起点，
//     不是「往既有仓库里塞生成物」的迁移工具——后者用 bald gen app（它有自己的
//     三态归属守卫）。
//   - 应用名派生：缺省取 module 路径末段，必须过 meta.name 白名单
//     （^[a-z][a-z0-9-]*$，它直接拼进 cmd/<name>/ 等路径）；不合规时报错并指路
//     --name，不静默清洗。
//
// 生成物与下一步命令以 README「5 分钟跑起一个服务」同一口径收口（go mod tidy →
// go build → go run）；两步路径仍是纸面承诺的判据路径（scripts/consumer-smoke.sh），
// 本命令是它的加速入口，不替换它。
package codegen

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kalandramo/bald/cli/internal/fsatomic"
)

// ScaffoldNewApp 在 dir 里一步起一个服务：写预置 appspec.json（meta.name/module
// 已替换）→ 生成整棵可编译树。dir 必须不存在或为空。
//
// appName 为空时取 module 路径末段；preset 为空时取默认 webserver。返回错误均为
// 用户可行动的（目录非空 / 名字不合规 / 预设未知），不包底层细节。
func ScaffoldNewApp(dir, module, appName, preset string, streams ioStreams) error {
	if module == "" {
		return fmt.Errorf("the module path is required (e.g. bald new example.com/demo-svc)")
	}
	// 预设先验：未知预设的报错带回可用清单（presetSpec 的错误文案），
	// 与「目录已就绪」这类环境错误分开——先做能静态发现的事。
	if preset == "" {
		preset = "webserver"
	}
	raw, err := presetSpec(preset)
	if err != nil {
		return err
	}
	if appName == "" {
		appName = path.Base(module)
	}
	if !nameShapeRe.MatchString(appName) {
		return fmt.Errorf("app name %q (derived from the module path's last segment) is not a valid name "+
			"(must match ^[a-z][a-z0-9-]*$; it is joined into filesystem paths like cmd/<name>/); "+
			"pass --name <lowercase-slug> to override", appName)
	}
	if err := ensureFreshDir(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	raw, err = applyPresetOverrides(raw, appName, module)
	if err != nil {
		return err
	}
	specPath := filepath.Join(dir, "appspec.json")
	if err := fsatomic.WriteFile(specPath, raw, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", specPath, err)
	}
	fmt.Fprintln(streams.Out, "generated:", specPath, "(preset "+preset+", app "+appName+")")
	// 与 gen app --preset --name --module 同一条生成流水线（三道门 + 三态归属）；
	// 失败时 appspec.json 已落盘——那是用户可编辑的起点，按 user 文件语义保留，
	// 报错信息带着病因，重跑 `bald gen app --spec appspec.json` 即可修复。
	if err := runGenAppSpec(specPath, dir, false, false, false, streams); err != nil {
		return err
	}
	fmt.Fprintf(streams.Out, "next:\n  cd %s\n  go mod tidy\n  go build ./...\n", dir)
	// 运行入口从生成物派生而不是猜：声明了 roles 的预设会落 cmd/<name>-<role>/
	// （单角色但显式声明 roles 也是），只有 roles 缺省的树才是 cmd/<name>/。
	for _, cmdName := range runTargets(dir) {
		fmt.Fprintf(streams.Out, "  go run ./cmd/%s\n", cmdName)
	}
	// 日常动作的入口：改完声明用 check 自证，看装配用 plan/doctor（都是顶层命令，
	// 不必记 gen verify / 二进制路径）。
	fmt.Fprintf(streams.Out, "next: after editing appspec.json run \"bald check\"; inspect the assembly with \"bald plan\" / \"bald doctor\"\n")
	return nil
}

// runTargets 扫生成树的 cmd/ 目录得到可运行入口名（排序保证输出确定）。
func runTargets(dir string) []string {
	entries, err := os.ReadDir(filepath.Join(dir, "cmd"))
	if err != nil {
		return []string{"..."}
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		return []string{"..."}
	}
	return names
}

// ensureFreshDir 校验 dir 不存在或为空：`bald new` 的起点不变量。
func ensureFreshDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read %s: %w", dir, err)
	}
	if len(entries) > 0 {
		return fmt.Errorf("target directory %s is not empty (%d entries); bald new starts from a fresh directory "+
			"— to generate into an existing tree, use `bald gen app --spec appspec.json`", dir, len(entries))
	}
	return nil
}

// NewNewAppCommand 构建 `bald new` 顶层命令（一步起项目的加速入口）。
func NewNewAppCommand(streams ioStreams) *cobra.Command {
	var (
		dir     string
		preset  string
		appName string
	)
	cmd := &cobra.Command{
		Use:   "new <module>",
		Short: "在空目录里一步起一个服务（预置声明 + 生成树）",
		Long: `在空目录里一步起一个服务：读预置模板 → 写 appspec.json（meta.name/module 已替换）
→ 生成整棵可编译树（与 bald gen app 同一流水线与同一套三道门）。

目标目录缺省取 module 路径末段（bald new example.com/demo-svc → ./demo-svc），
必须不存在或为空——往既有仓库里加生成物请用 bald gen app。

可用预置：` + strings.Join(PresetNames(), ", ") + `。生成后按输出提示跑
go mod tidy → go build → go run，与 README 的 5 分钟路径同一口径。`,
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(_ *cobra.Command, args []string) error {
			target := dir
			if target == "" {
				target = path.Base(args[0])
			}
			return ScaffoldNewApp(target, args[0], appName, preset, streams)
		},
	}
	cmd.Flags().StringVar(&dir, "dir", "", "目标目录（缺省 = module 路径末段；须不存在或为空）")
	cmd.Flags().StringVar(&preset, "preset", "webserver", "预置模板（"+strings.Join(PresetNames(), ", ")+"）")
	cmd.Flags().StringVar(&appName, "name", "", "应用名（缺省 = module 路径末段；须匹配 ^[a-z][a-z0-9-]*$）")
	cmd.SetErr(streams.ErrOut)
	return cmd
}