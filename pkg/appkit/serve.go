package appkit

// serve.go 是单一装配入口。
//
// Serve 内部完成「--config 解析 → 契约两遍预装载（含命名空间派生）→ 约定装配
// （assemble，bootstrap.go）→ Run（信号处理内建）」；MustServe 是 main 用的
// 薄壳：Serve 失败记日志后以非零码退出。
//
// --config 解析：flag 名 --config、
// 默认值取 ConfigFile 声明路径（与 loadConfig 的 --config 注册同一默认——
// 两阶段装载命中同一文件）、ContinueOnError + 未知 flag 白名单 + 解析错误忽略。
//
// --plan 解析走同款容错：--plan 打印装配计划（text）并返回 nil（退出码 0），
// --plan-format=json 输出机读格式；打印发生在任何副作用之前（见 plan.go）。
//
// 配置命名空间：命名空间（env 前缀 NAME_* 与多环境
// 文件名来源）由**契约 app.name 派生**，不再有显式声明口。
//
//	第一遍：预装载文件/远程层（env 层延迟）→ Unmarshal 解析契约 app.name；
//	第二遍：以 app.name 为前缀挂 env 层（Store.MountEnv）全量重合并 → 契约定形。
//
// 自指由两遍顺序消解：env 前缀在 env 层挂载前已从文件层定死，配置里的
// app.name 不再改变「能读到哪些环境变量」——现有用户的 NAME_ 前缀 env 原样
// 生效。Run 期 loadConfig 以派生命名空间整体装载（含 env 层），与预装载同源。
// 无 --config 时的本地文件发现以 Name Option 为键（缺省 "bald-app"）；依赖
// 命名空间命名文件发现的使用方式改传 --config 或 appkit.Name。

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/pflag"

	bconf "github.com/kalandramo/bald/bconf"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	baldconfig "github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/errcode"
	log "github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// Serve 完成契约驱动的约定装配并阻塞运行到优雅停机。
//
// 唯一装配入口：内部完成 --config 解析 → 契约两遍预装载（文件/远程层 → 解析
// app.name 派生命名空间 → 挂 env 层重合并定形）→ 约定装配（段驱动 Provider
// 循环，见 provider.go/bootstrap.go；框架自有后端经 std.Standard() 声明）→
// Run。业务只经 Option 声明配置表达不了的能力（WithHTTP/WithGRPC/钩子/
// 第三方 Provider 等）。
//
// 契约无 app.name 即 fail-fast（错误指明 app.name 必填）——env 前缀与多环境
// 文件名都由它派生。
//
// 运行期行为（信号处理、优雅停机、防重入）与 App.Run 一致。
func Serve(ctx context.Context, opts ...api.Option) error {
	d := newDecl(opts...)
	// A-6：os.Args 在装配路径上只在这里读一次，快照进声明；预扫与 Run 期
	// 装载（config_load.argv）共用同一份。
	d.Args = declArgs(d)

	// --config 解析：内化业务侧手写 pflag 扫描（见文件头）。解析结果写回
	// ConfigFile，使 Run 期 loadConfig 的 --config 注册与预装载同源。
	cfgFile, err := parseConfigFlag(d.ConfigFile, d.Args)
	if err != nil {
		return err
	}
	d.ConfigFile = cfgFile

	// --plan：在任何副作用（阶段 A Logger、Provider Build、钩子）之前打印
	// 装配计划并返回 nil（MustServe 路径据此以 0 退出）。编译复用 compileDecl
	// ——与真实启动同一份声明/契约，预检错误在启动前暴露。
	out, err := parsePlanFlag(d.Args)
	if err != nil {
		return err
	}
	if out.enabled {
		p, err := compileDecl(ctx, d)
		if err != nil {
			return err
		}
		return writePlan(os.Stdout, p, out.format)
	}

	// 契约两遍预装载：第一遍文件/远程层 → app.name 派生命名空间；第二遍挂
	// env 层全量重合并 → 契约定形（含 env 覆盖）。预装载是无 flag 层、无契约
	// 源层的基线装载，仅使契约引导信息在装配期可得；完整装载仍由 Run 期
	// loadConfig + BeforeStart 的 Unmarshal 负责（合并结果覆盖同一契约指针），
	// 两阶段无冲突。
	cfg := bconf.NewBootstrap()
	ns, localFile, settings, err := preloadContract(cfg, d.Name, d.ConfigFile, d.StrictContract, d.BusinessSections)
	if err != nil {
		return errcode.Wrap(errcode.CodeConfigLoad, err)
	}
	d.ConfigNamespace.Set(ns)
	// AR-3：两遍装载同源。pin 仅在「正式装载按自己的规则发现不到文件」时
	// 生效（name ≠ 命名空间的场景——探针读到 bald-app.yaml，正式按 mybiz
	// 什么都找不到）；Name-Env 多环境文件布局（bald-app.yaml + bald-app-prod.yaml）
	// 的发现路由保持原样，prod 覆盖照常生效。审阅 B1：无条件 pin 会把该布局
	// 静默关掉（prod 文件不再加载也不在 watch 里）。
	if d.ConfigFile == "" && localFile != "" {
		if baldconfig.DiscoverLocalFile(baldconfig.Options{
			Name:       ns,
			Env:        cfg.GetApp().GetEnv(),
			ConfigFile: d.ConfigFile,
		}) == "" {
			d.ConfigFile = localFile
		}
	}

	// 空装配守卫放在契约检查之后：缺 app.name 是契约问题，优先报它；而「什么都没
	// 声明」是声明问题。反过来会让前者被后者盖掉，用户拿到的是次要错误。
	// 标准装配含 app.Standard()，正常业务不可能命中这里。
	if len(d.Providers) == 0 && len(d.Domains) == 0 && len(d.Servers) == 0 && len(d.ServersFunc) == 0 {
		return errcode.Wrap(errcode.CodeEmptyAssembly,
			errors.New("appkit: nothing to assemble (no Provider, Domain, Server or ServersFunc declared)"))
	}

	a, err := assemble(d, cfg, settings)
	if err != nil {
		// 装配失败是「配置装载之后、Run 之前」的兜底类；内层若已有更精确的码
		// （Provider 构建、L3、同段多声明）WrapIf 不会覆盖。
		return errcode.WrapIf(errcode.CodeAssemblyFailed, err)
	}
	// 计划缓存：记录启动基线（仅本地文件，失败只告警——缓存不是执行依据）。
	a.recordPlanCache(ctx, d.PlanCache)
	return a.Run(ctx)
}

// MustServe 运行 Serve，失败记日志并以非零码退出（os.Exit）。
// 供 main 使用；失败半边（reportServeFailure + os.Exit(1)）由 re-exec 子进程
// 真测覆盖（serve_reexec_test.go），主测试进程内不可触发。
func MustServe(ctx context.Context, opts ...api.Option) {
	if err := Serve(ctx, opts...); err != nil {
		reportServeFailure(ctx, err)
		os.Exit(1)
	}
}

// reportServeFailure 把启动失败写到日志，并在日志后端未启用 Error 级时兜底
// 写 stderr。装配完成前的失败（典型：配置文件读不到）发生在日志后端注入之
// 前，此时全局后端仍是静默的 nop——只写日志会让进程「无声」退出，只剩退出码。
// failureText 把错误渲染成面向使用者的最终文案：原文 + 文档锚点 + 修复建议。
//
// 单独抽成函数是为了可判：报告函数本身会 os.Exit，测试碰不到；文案拼装是
// 「码是否真的带来处置信息」的唯一落点，必须有判据（见 serve_failure_test.go）。
func failureText(err error) string {
	msg := err.Error()
	if code, ok := errcode.From(err); ok {
		if e, ok := errcode.Lookup(code); ok {
			msg += "\n  see: " + e.Doc + "\n  fix: " + e.Fix
		}
	}
	return msg
}

func reportServeFailure(ctx context.Context, err error) {
	// 带码的失败追加「去哪查」与「怎么改」：码本身只是身份，处置信息才让它有用。
	// 码表在 errcode 包里，与 docs/参考/错误码.md 由判据对账，不在这里复制文案。
	msg := failureText(err)
	log.Error(ctx, "appkit: serve failed", "error", msg)
	if !log.GetLogger().Enabled(log.LevelError) {
		_, _ = fmt.Fprintf(os.Stderr, "appkit: serve failed: %v\n", msg)
	}
}

// parseTolerantArgs 用「宽容 FlagSet」解析 args：调用方须先给 fs 打开
// ParseErrorsAllowlist.UnknownFlags，未知 flag 会在 pflag 解析阶段被静默跳过
// （Parse 返回 nil，见 pflag parseLongArg），因此这里拿到的非 nil 错误只可能是
// 畸形值（InvalidValueError）、缺值（ValueRequiredError）或语法错
// （InvalidSyntaxError）——不存在「靠字符串匹配区分 unknown 与畸形值」的必要。
//
// 分类口径（W-4 / J4/J5）：未知 flag 类与 help 请求是既有刻意容忍的语义，返回
// nil 放行；其余一律包装成可行动错误交调用方 fail-fast（Serve/Doctor 把错误
// 返回给 MustServe，由它 reportServeFailure + os.Exit(1)）。NotExistError 的
// 显式放行是防御性兜底，确保「未知 flag 容忍」不会因将来 allowlist 配置变动
// 而被本校验链改坏。
func parseTolerantArgs(fs *pflag.FlagSet, args []string) error {
	err := fs.Parse(args)
	if err == nil {
		return nil
	}
	var unknown *pflag.NotExistError
	if errors.As(err, &unknown) || errors.Is(err, pflag.ErrHelp) {
		return nil
	}
	return fmt.Errorf("appkit: invalid command-line flag: %w", err)
}

// parseConfigFlag 解析 --config：ContinueOnError + 未知 flag 白名单，未知/写错
// 的 flag 不阻断启动（由各自消费方负责报错），但畸形值必须 fail-fast（W-4）。
// args 由生产入口传 os.Args[1:]，测试直接传同型切片，二者走同一段代码。
func parseConfigFlag(defaultPath string, args []string) (string, error) {
	fs := pflag.NewFlagSet("bald", pflag.ContinueOnError)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	var cfgFile string
	fs.StringVar(&cfgFile, "config", defaultPath, "config file")
	return cfgFile, parseTolerantArgs(fs, args)
}

// planFlagOutput 是 --plan 的解析结果（enabled=false 时 Serve 走正常装配）。
type planFlagOutput struct {
	enabled bool
	format  string
}

// parsePlanFlag 解析 --plan / --plan-format：与 --config 同款 pflag 容错
// （未知 flag 容忍、畸形值 fail-fast）。
func parsePlanFlag(args []string) (planFlagOutput, error) {
	fs := pflag.NewFlagSet("bald", pflag.ContinueOnError)
	fs.ParseErrorsAllowlist.UnknownFlags = true
	out := planFlagOutput{format: "text"}
	fs.BoolVar(&out.enabled, "plan", false, "print the assembly plan and exit")
	fs.StringVar(&out.format, "plan-format", out.format, "plan output format: text or json")
	return out, parseTolerantArgs(fs, args)
}

// preloadContract 两遍预装载配置进契约并返回派生的配置命名空间与合并快照：
//
//	第一遍：baldconfig.Load（本地文件 + 远程层，DeferEnv——env 层延迟，前缀
//	依赖尚未知的 app.name）→ Unmarshal 探针契约 → 解析 app.name。文件缺失且
//	未显式声明路径时按 Name 规则发现，找不到则静默跳过文件层（discoverLocalFile
//	语义，与 loadConfig 一致）；显式路径缺失 fail-fast。app.name 缺失 fail-fast
//	且错误可行动（指明必填与供给途径）。
//	第二遍：Store.MountEnv(app.name) 挂 env 层全量重合并 → Unmarshal 正式契约
//	（env 覆盖生效）。预装载 store 无 watch，Unmarshal 后立即释放；返回的快照
//	（含业务段）供计划期 `biz.<path>` 期望态摘要使用（无 flag 层——flag 只在
//	运行期完整装载，计划会在 BeforeStart 以合并后的快照重算）。
//
//	严格契约（S-4）：strict/businessSections 原样透传给装载器，使预检（--plan /
//	doctor）与启动对「契约段未知键」给出同一判定。此前预检不传开关，
//	`server.htpp` 这类笔误只在真实启动时判红，预检却静默通过——两个阶段面对
//	的不是同一个契约集合（J9）。注意 Load 的严格校验只覆盖已挂载的层，故第一遍
//	（文件/远程层）与第二遍（+env 层）各自校验一次，env 层引入的笔误同样拦下。
func preloadContract(cfg *bootstrapv1.BootstrapConfig, name, cfgFile string, strict bool, businessSections []string) (string, string, map[string]any, error) {
	opts := baldconfig.Options{Name: name, ConfigFile: cfgFile, DeferEnv: true}
	if strict {
		opts.StrictContract = true
		opts.AllowBusinessSections = businessSections
	}
	s, err := baldconfig.Load(opts)
	if err != nil {
		return "", "", nil, fmt.Errorf("appkit: preload config: %w", err)
	}
	defer func() { _ = s.Close() }()

	// 第一遍：探针契约只用于解析 app.name（不落入正式契约，避免二次
	// Unmarshal 的合并语义纠缠）。
	probe := &bootstrapv1.BootstrapConfig{}
	if err := s.Unmarshal(probe); err != nil {
		return "", "", nil, fmt.Errorf("appkit: preload bootstrap config: %w", err)
	}
	ns := probe.GetApp().GetName()
	if ns == "" {
		return "", "", nil, errors.New("appkit: bootstrap.app.name is required: the config namespace " +
			"(env prefix NAME_* and multi-env file name) is derived from it; " +
			"set app.name in the config file loaded via --config")
	}

	// 第二遍：env 层按派生前缀挂载，重合并后契约定形。
	s.MountEnv(ns)
	// env 层是在 Load 之后才挂上的，Load 的严格校验覆盖不到它（bootstrap/config
	// 的 Options 注释明确要求调用方在 MountEnv 后自行补做）。不补的话，只经
	// 环境变量到达的笔误仍只在真实启动时判红，「预检与启动同判」就不成立。
	if strict {
		if unknown := bconf.FindUnknownKeys(s.Settings(), bconf.NewBootstrap(), businessSections...); len(unknown) > 0 {
			return "", "", nil, fmt.Errorf("appkit: preload config: unknown contract keys "+
				"(typo? or pass them to appkit.StrictContract as business sections): %s",
				strings.Join(unknown, ", "))
		}
	}
	if err := s.Unmarshal(cfg); err != nil {
		return "", "", nil, fmt.Errorf("appkit: preload bootstrap config: %w", err)
	}
	return ns, s.LocalFile(), s.Settings(), nil
}

// declArgs 是框架 flag 的唯一 argv 读取点（A-6）：声明携带快照时用快照
// （Serve 已 pin，测试可注入），否则回退 os.Args[1:]。Serve 与 Doctor
// 共用，装配路径不再各读各的。
func declArgs(d *api.Decl) []string {
	if len(d.Args) > 0 {
		return d.Args
	}
	return os.Args[1:]
}
