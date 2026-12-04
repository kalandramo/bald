// config_load.go 收敛 App 的配置装载输入、flag 绑定（Bind/PlainBinder）与
// config.Store 生命周期（loadConfig/Settings/closeStore）。
package appkit

import (
	"fmt"
	"os"

	"github.com/spf13/pflag"
	"google.golang.org/protobuf/proto"

	bconf "github.com/kalandramo/bald/bconf"
	"github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// appConfig 收敛 App 的配置装配输入与加载结果。
// 装配输入：cfgFile / remote / layers（契约源层） / env / watchFile / onChange / bindings；加载结果：store。
type appConfig struct {
	cfgFile   string
	remote    config.RemoteSource
	layers    []config.Layer
	env       string
	watchFile bool
	onChange  func(map[string]any)
	bindings  []api.BindDecl
	store     *config.Store
	// storeClosed 是 AR-25 的幂等标记：watcher 已停但快照读仍可用（见 closeStore）。
	storeClosed bool
	// strictContract / businessSections 透传到 config.Options（见 StrictContract）。
	strictContract   bool
	businessSections []string
	// flagSet 是 loadConfig 注册并解析过**全部** flag（含 PlainBinder 自带前缀那类）的
	// 集合：不进合并树的 flag 由它提供 Changed 状态与取值（§7.39）。
	flagSet *pflag.FlagSet
}

// closeStore 释放配置仓库的监听资源（fsnotify watcher）；未加载时 no-op。
func (c *appConfig) closeStore() {
	if c.store != nil && !c.storeClosed {
		_ = c.store.Close()
		c.storeClosed = true // 幂等标记：watcher 已停。**不置 nil**——closed Store 的
		// 快照读（Settings/GetString）仍然可用，停机钩子与 Dispose 读到的还是
		// 最终配置快照而不是 nil（AR-25 审阅 A4）。
	}
}

// PlainBinder 支持"无前缀"注册 flag 的配置对象，键前缀由实现体内置。
// 例如 log.Options 固定注册 --log.*。
// 归 appkit 而非配置仓库：与 Bind 的 prefix 规则配套（见 Bind 注释）。
type PlainBinder interface {
	AddFlags(fs *pflag.FlagSet)
}

// Bind 把业务配置对象的 flag 注册进 App 的 FlagSet，从而接入配置装载的
// flag 层，使「业务 flag > env > 本地文件 > 远程」这条优先级链完整生效。
//
// 两种 opt：
//  1. proto.Message（全栈 proto 驱动推荐）：Bind("biz.notify", &notify.Conf)。
//     bconf.BindFlags 会遍历 proto 字段描述符生成带前缀的 flag（--biz.notify.addr 等），
//     与配置键路径（biz.notify.addr）、环境变量（NAME_BIZ_NOTIFY_ADDR）、配置文件一致。
//     契约自带的 server.http / server.grpc 段引擎装配时已代为 Bind（bootstrap_assemble.go），
//     业务无需也不应重复登记这两个段。
//  2. PlainBinder：opt 自行注册无前缀 flag（键前缀由实现体内置，如 log.Options
//     的 --log.*），此时 prefix 必须传空字符串。
//
// 合并树落点：Bind 注册的 flag 默认全部进合并树，键名须落到契约段或应用自持业务段
// （《设计判据》J9）。唯一例外由框架自持：`--log.*` 由 loadConfig 从合并树摘出，
// 改在校验后由 ApplyLogFlagOverrides 按 Changed 写进契约 logger 段（§7.39）。
func Bind(prefix string, opt any) api.Option {
	return optionFunc(func(a *api.Decl) { a.Binds = append(a.Binds, api.BindDecl{Prefix: prefix, Opt: opt}) })
}

// bindFlags 把一个 BindDecl 注册进给定 FlagSet（Bind 的落地步骤）。
func bindFlags(fs *pflag.FlagSet, b api.BindDecl) error {
	switch opt := b.Opt.(type) {
	case proto.Message:
		bconf.BindFlags(fs, opt, b.Prefix)
	case api.PlainBinder:
		if b.Prefix != "" {
			return fmt.Errorf("appkit: Bind(%q): opt registers its own flag prefix, prefix must be empty", b.Prefix)
		}
		opt.AddFlags(fs)
	case nil:
		return fmt.Errorf("appkit: Bind(%q): opt is nil", b.Prefix)
	default:
		return fmt.Errorf("appkit: Bind(%q): opt %T is neither a proto.Message (BindFlags) nor a PlainBinder (AddFlags)", b.Prefix, b.Opt)
	}
	return nil
}

// validateBindPrefixes 在注册 flag 之前校验非空 prefix 不重复。
//
// pflag 对同名 flag 直接 panic（"flag redefined: <name>"），而重复 prefix 是
// 声明侧的错误——同一配置段被 Bind 两次，两份声明的叶子 flag 必然撞名。
// panic 消息里只有 flag 名，看不出冲突的是哪两条 Bind；这里按 prefix 查重，
// 给出点名到 Bind(...) 的稳定错误。
//
// 只查完全相同的 prefix：父子段重叠（"biz" 与 "biz.notify"）是否真冲突取决于
// 父段消息里有没有对应字段，静态判断会误伤合法声明，留给实际注册暴露。
func validateBindPrefixes(binds []api.BindDecl) error {
	seen := make(map[string]bool, len(binds))
	for _, b := range binds {
		// 空 prefix 不参与查重：PlainBinder 约定 prefix 为空、各自注册自有
		// flag，多个 PlainBinder 并存是合法用法。
		if b.Prefix == "" {
			continue
		}
		if seen[b.Prefix] {
			return fmt.Errorf("appkit: Bind(%q): 同一配置段被绑定两次——重复 prefix 会让同一 FlagSet 重复定义 flag（pflag 直接 panic）；请合并为一个 Bind 或改用不同段", b.Prefix)
		}
		seen[b.Prefix] = true
	}
	return nil
}

// loadConfig 在启动期加载配置：本地 --config 文件 + 环境变量 + 业务 flag + 可选远程配置中心。
// 结果是 a.cfg.store（*config.Store），调用方经 Settings() 取快照并
// Unmarshal 到业务 options。
func (a *App) loadConfig() error {
	// 先查声明侧冲突，避免 pflag 在注册阶段 panic（S-1）。
	if err := validateBindPrefixes(a.cfg.bindings); err != nil {
		return err
	}
	fs := pflag.NewFlagSet("bald", pflag.ContinueOnError)
	fs.StringVar(&a.cfg.cfgFile, "config", a.cfg.cfgFile,
		"Read configuration from specified FILE (JSON/YAML); "+
			"also supports remote provider if RemoteConfig is set.")
	// 白名单忽略未知 flag，避免未注册的 flag 中断解析。
	fs.ParseErrorsAllowlist.UnknownFlags = true

	// 注册业务 flag：必须进入本 FlagSet（而非仅 pflag.CommandLine），
	// 它才会被 config.Options.Flags 传入装载器落到 flag 层（仅 Changed 的 flag
	// 参与合并），从而压过环境变量、本地文件与远程基准。
	cfgFS := pflag.NewFlagSet("bald-config", pflag.ContinueOnError)
	cfgFS.ParseErrorsAllowlist.UnknownFlags = true
	// pflag 注册后无法摘除，故先注册到 scratch，再按落点白名单过滤进 cfgFS。
	register := pflag.NewFlagSet("bald-config-register", pflag.ContinueOnError)
	for _, b := range a.cfg.bindings {
		if err := bindFlags(fs, b); err != nil {
			return err
		}
		if err := bindFlags(register, b); err != nil {
			return err
		}
	}
	// 框架的日志 CLI 键摘出合并树：顶层 `log` 不是契约路径（repeated
	// logger.backends[i].slog 没有任何等价的标量键名），进树必被严格契约
	// 校验判成未知键（§7.39）。终值改由 syncBootstrap / hotReload 在校验之后
	// 按 Changed 写进契约 logger 段。其余 flag（含业务 PlainBinder）照常进树，
	// flag > 环境变量 > 文件 的优先级不变。
	offTree := make(map[string]struct{}, 8)
	for _, name := range LogFlagNames() {
		offTree[name] = struct{}{}
	}
	register.VisitAll(func(f *pflag.Flag) {
		if _, ok := offTree[f.Name]; !ok {
			cfgFS.AddFlag(f)
		}
	})

	if err := parseTolerantArgs(fs, a.argv()); err != nil {
		return err
	}
	if err := parseTolerantArgs(cfgFS, a.argv()); err != nil {
		return err
	}
	// flagSet 保留**全量**解析结果（含摘出合并树的 log.*）：不进树的 flag
	// 由它提供 Changed 状态与取值，见 ApplyLogFlagOverrides。
	a.cfg.flagSet = fs

	s, err := config.Load(config.Options{
		// Name 是配置命名空间（env 前缀 / 多环境文件名），非服务身份——
		// 二者已在 App 内分字段（见 App.cfgNamespace 注释）。
		Name:           a.cfgNamespace,
		Env:            a.cfg.env,
		ConfigFile:     a.cfg.cfgFile,
		Flags:          cfgFS,
		Layers:         a.cfg.layers,
		Remote:         a.cfg.remote,
		WatchLocalFile: a.cfg.watchFile,
		OnChange:       a.wrapKeyWatch(a.cfg.onChange), // 包装全量回调，追加 key 级分发
		// 严格契约校验（opt-in，见 StrictContract）：业务段经白名单整棵放行，
		// 其余顶层段内的未知键 fail-fast。框架**不认识任何业务段名**——白名单由
		// 应用传入，故此处只做透传，不引入业务概念。
		StrictContract:        a.cfg.strictContract,
		AllowBusinessSections: a.cfg.businessSections,
	})
	if err != nil {
		return err
	}
	a.cfg.store = s
	a.armKeyWatchers() // 以首次加载值为基线
	return nil
}

// Settings 返回加载后的配置快照（深拷贝 map），供 bconf.UnmarshalMap /
// baldconfig.Unmarshal 填充契约。仅在 Run 触发配置加载后才有有效内容；
// 未加载时为 nil。热更新不影响已取出的快照（发布语义：快照稳定）。
func (a *App) Settings() map[string]any {
	if a.cfg.store == nil {
		return nil
	}
	return a.cfg.store.Settings()
}

// argv 返回入口参数视图：装配期快照优先，未设置（NewApp 直构、测试）回退
// os.Args[1:]——框架 flag 的读取点因此只有 Serve 一处 + 本回退。
func (a *App) argv() []string {
	if a.args != nil {
		return a.args
	}
	return os.Args[1:]
}
