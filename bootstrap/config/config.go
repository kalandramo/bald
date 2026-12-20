// Package config 提供 bald 的配置装载器（merge-store 内核，viper 已退役）。
//
// 定位：配置装载的事实方向是
// bootstrap 根包的 ConfigProvider 工厂（契约 Config 段 → bconfig 源）；本包是
// appkit 现行依赖的统一装载内核，基于「命名层（Layer）+ map 深合并」实现，
// 类型规范化交由 bconf.UnmarshalMap。
//
// 归一模型：Store 只有一种动态源机制——命名层。远程桥、
// 契约源（调用方按序传入的 Layers）、本地文件都是 layerM 中的一层；各层 reader 实现
// bconfig.ValueWatcher 即参与热更新（变更 → decode → 层缓存 → 全量重合并）。
//
// 加载优先级（高 → 低）：
//
//	flag > 环境变量 > 本地文件 > 契约源层（列表首最高）> 远程桥（基准）
package config

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/kalandramo/bald/bconf"
	"github.com/kalandramo/bald/bconfig"
	"github.com/kalandramo/bald/bconfig/file"
	"github.com/kalandramo/bald/errcode"
	"github.com/spf13/pflag"
	"google.golang.org/protobuf/proto"
)

// Layer 一个命名的配置源层：由调用方经 bootstrap.ConfigProvider 工厂装配的 bconfig 源。
//
// Reader 语义为整文档源：Load(ctx, "") 返回整份配置文档字节；
// 若 Reader 同时实现 bconfig.ValueWatcher 且 Watch 为 true，则该层参与热更新。
type Layer struct {
	// Name 层名（日志/错误信息标识，如 "nacos" / "kubernetes" / "file"）。
	Name string
	// Reader 整文档源（bconfig.Reader，key 固定传空串）。
	Reader bconfig.Reader
	// Format 文档格式（yaml/yml/json）。为空时：若 Reader 实现内部
	// formatAware 接口则动态取（远程桥适配器）；否则回退按 yaml 解析
	//（yaml.v3 是 JSON 超集，JSON 文档天然兼容）。
	Format string
	// Watch 是否订阅该层热更新（Reader 须实现 bconfig.ValueWatcher 才生效）。
	// bootstrap 契约源适配器产出的层默认 true；本地文件层由 Options.WatchLocalFile 控制。
	Watch bool
}

// formatAware 允许源动态声明文档格式（远程桥适配器每次 Read/Watch 返回格式）。
type formatAware interface{ currentFormat() string }

const (
	// DefaultLoadTimeout 单层初始装配的默认超时：远端配置中心不可达时
	// 快速失败，而非无限阻塞启动。源自身已有超时的（如 etcd dial timeout）
	// 不受影响；设为负值可禁用本超时（信任源自身控制）。
	DefaultLoadTimeout = 10 * time.Second

	// watchReconnectInterval 层 watch 通道断开后的重连退避间隔。
	watchReconnectInterval = time.Second
)

// Options 配置加载参数。
type Options struct {
	// Name 应用配置名，用于按规则查找本地文件（如 config.yaml / config-prod.yaml）
	// 与环境变量前缀（NAME_）。
	Name string
	// ConfigFile 显式指定的本地配置文件路径；为空时按 Name + Env 规则查找。
	ConfigFile string
	// Env 运行环境（dev/test/prod...）。非空时：
	//   - 本地：尝试 Name-Env.yaml/json 作为默认文件（多环境路线 1）
	//   - 远程：path 已由后端构造时拼接（如 /config/demo/prod.yaml），Load 不感知
	Env string
	// Flags 业务命令行参数集合（最高优先级）；仅「用户显式传入」的 flag 参与合并。
	Flags *pflag.FlagSet
	// Layers 命名配置源层（契约 Config 段 → bconfig 源，由调用方按 bootstrap.ConfigProvider
	// 工厂的返回值拼装成切片）。
	// 列表首元素优先级最高（切片序即优先级），合并时从列表尾向头叠加；
	// 整体位于本地文件/env/flag 之下、远程桥之上。
	Layers []Layer
	// Remote 远程配置源（经 FromKratosSource 桥接或自定义实现）；为空表示不启用。
	// 内部被适配为最低优先级的基准层；契约源层由 Layers 声明（推荐）。
	Remote RemoteSource
	// WatchLocalFile 是否监听本地配置文件变更（fsnotify，经 bconfig/file 源）。
	WatchLocalFile bool
	// OnChange 配置变更回调（任一层变更均触发）。形参为合并后的最新配置
	// 快照（各层重新合并后的整体树），业务在其中重新 Unmarshal 完成热重载。
	OnChange func(map[string]any)
	// LoadTimeout 单层初始装配（Reader.Load）的超时；零值用
	// [DefaultLoadTimeout]，负值禁用（信任源自身超时控制）。
	// 远端配置中心不可达时快速失败，避免启动无限阻塞。
	LoadTimeout time.Duration
	// AllowBusinessSections 声明业务自持的配置路径（如未被契约声明的 file / login，
	// 或契约段下的 workflow.engine）。未声明的顶层路径命中时整棵子树放行；点路径
	// 只放行指定子树。严格校验时其余路径继续按契约检查。
	//
	// 只在 StrictContract 开启时有意义。
	AllowBusinessSections []string
	// DeferEnv 延迟 env 层装载（两遍合并的第一遍）：Load 不构建 env 层，
	// merged 仅含声明层（远程桥/契约源/本地文件）。供「先由文件层解析配置名
	// （如契约 app.name），再经 (*Store).MountEnv 按派生前缀挂载 env 层」的
	// 自指消解流程——env 前缀依赖配置名、而配置名可能来自配置文件本身。
	//
	// 约定：DeferEnv 时 Name 仅用于本地文件发现（可空——空 Name 跳过发现），
	// env 前缀由 MountEnv 的实参决定；StrictContract 校验只覆盖已挂载的层，
	// env 键的未知键检查需在 MountEnv 后自行用 bconf.FindUnknownKeys 补做
	//（Run 期 loadConfig 不延迟，不受影响）。
	DeferEnv bool
	// StrictContract 启用「契约段未知键」校验：Load 后用
	// [bconf.FindUnknownKeys] 扫一遍合并树，发现未知键即返回错误（fail-fast）。
	//
	// 默认为 false。原因是框架无法区分「用户笔误」与「业务自持键」——二者的
	// 父段都可能是契约段（实测：bald-admin 在契约段 audit 下使用业务键
	// fallback_tenant）。故必须由调用方用 AllowBusinessSections 声明业务段；
	// 契约段**内部**的业务键（如 audit.fallback_tenant）仍会被判为未知——
	// 这是刻意的：要放行它们，应把键挪到独立顶层段，而非让框架猜。
	//
	// 开启后能捕获的最有价值场景：env / 配置文件里把 server.http 写成
	// server.htpp 这类笔误——默认会被 DiscardUnknown 静默丢弃（进程照常
	// 启动、行为却不对）。
	StrictContract bool
}

// layerState 一个层的运行期状态：声明 + 当前文档缓存。
// m 一律在 Store.mu 写锁内访问。
type layerState struct {
	spec Layer
	m    map[string]any
}

// Store 配置仓库：持有「动态源层 + env + flag」合并后的配置树，
// 并发安全，支持热更新（任一层 watch 触发全量重合并）。
//
// 快照语义：Settings() 返回深拷贝——已发布的快照不受后续热更新影响；
// 热更新重建 merged 树（copy-on-write 深合并），旧引用天然稳定。
type Store struct {
	mu     sync.RWMutex
	merged map[string]any // 当前合并树（低→高：层序→env→flag）
	layerM []layerState   // 动态源层，索引 0 优先级最低（远程桥 → 契约层逆序 → 本地文件）
	envM   map[string]any // env 层缓存
	flagM  map[string]any // flag 层缓存（flag 层静态：进程运行期不变）

	onChange              func(map[string]any)
	allowBusinessSections []string
	// notifyMu 串行化「重合并 → 快照 → OnChange」：多个层的 watch goroutine
	// 并发触发时，回调里的状态修改（契约、Logger、计划）必须一次只发生一个，
	// 且发布顺序与合并顺序一致。
	notifyMu    sync.Mutex
	watchCancel context.CancelFunc // 取消所有层 watcher（Close 调用）
	watchWG     sync.WaitGroup     // 转发 goroutine 生命周期
	selfClosers []io.Closer        // Store 自建源（本地文件 watch 源），Close 释放
	localFile   string             // discoverLocalFile 解析出的本地文件（AR-3：两遍装载同源）
}

// Load 加载配置：远程桥 + 契约源层 + 本地文件 + env + flag 合并，并可选地监听热更新。
//
// 优先级（高 → 低，符合 K8s/容器部署运维预期）：
//
//	flag > 环境变量 > 本地文件 > 契约源层（Layers 列表首最高）> 远程桥（基准）。
//
// 设计要点：
//   - flag 仅取「用户显式传入」的（Changed==true），未传的 flag 不参与合并，
//     避免零值 flag 压过 env/文件的反直觉行为；
//   - env 为枚举驱动（NAME_ 前缀 → 点路径，下划线/连字符切段）；
//   - 任一层 watch 触发时全量重合并（各层缓存仍在），天然保证「上层覆盖
//     不污染底层基准、底层更新不冲掉上层覆盖」——不存在旧 viper 方案的
//     底层重置问题；
//   - 层初始装配失败即整体报错（fail-fast）；热更新期间解码失败保留旧层
//     缓存，仍触发重合并与 OnChange（编辑半写状态可观测）。
func Load(opts Options) (*Store, error) {
	// Name 缺省即 env 前缀来源，必须非空；DeferEnv 把 env 层延迟到 MountEnv，
	// Name 只剩文件发现职责——可为空（空 Name 跳过发现）。
	if opts.Name == "" && !opts.DeferEnv {
		return nil, fmt.Errorf("config: Name is required")
	}

	s := &Store{onChange: opts.OnChange}

	// 每层初始装配单独带超时：配置中心不可达时快速失败而非无限阻塞
	//（LoadTimeout < 0 信任源自身超时控制）。
	assemble := func(l Layer) (*layerState, error) {
		ctx := context.Background()
		if opts.LoadTimeout >= 0 {
			timeout := opts.LoadTimeout
			if timeout == 0 {
				timeout = DefaultLoadTimeout
			}
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}
		return assembleLayer(ctx, l)
	}

	// 1) 远程桥 → 最低优先级基准层。
	if opts.Remote != nil {
		ls, err := assemble(Layer{
			Name:   "remote",
			Reader: newRemoteLayer(opts.Remote),
			Watch:  true,
		})
		if err != nil {
			return nil, err
		}
		s.layerM = append(s.layerM, *ls)
	}

	// 2) 契约源层：Layers[0] 优先级最高 → 逆序 append（layerM 索引 0 最低）。
	for i := len(opts.Layers) - 1; i >= 0; i-- {
		l := opts.Layers[i]
		if l.Reader == nil {
			return nil, fmt.Errorf("config: layer %q: Reader is required", l.Name)
		}
		if l.Name == "" {
			l.Name = fmt.Sprintf("layer-%d", i)
		}
		if l.Watch {
			if _, ok := l.Reader.(bconfig.ValueWatcher); !ok {
				return nil, fmt.Errorf("config: layer %q: Watch=true but Reader does not implement bconfig.ValueWatcher", l.Name)
			}
		}
		ls, err := assemble(l)
		if err != nil {
			return nil, err
		}
		s.layerM = append(s.layerM, *ls)
	}

	// 3) 本地文件层（运维显式覆盖，高于全部声明式源）。
	localPath := DiscoverLocalFile(opts)
	s.localFile = localPath // AR-3：两遍装载经 Store.LocalFile() 同源复用
	if localPath != "" {
		src, err := file.New(file.WithPath(localPath))
		if err != nil {
			return nil, fmt.Errorf("config: open local %s: %w", localPath, err)
		}
		ls, err := assemble(Layer{
			Name:   "local:" + localPath,
			Reader: src,
			Format: FormatOf(localPath),
			Watch:  opts.WatchLocalFile,
		})
		if err != nil {
			_ = src.Close()
			return nil, err
		}
		s.layerM = append(s.layerM, *ls)
		s.selfClosers = append(s.selfClosers, src)
	}

	// 4) env 与 flag 层（进程运行期静态）。DeferEnv 时 env 层缺位，由调用方
	// 派生配置名后经 MountEnv 挂载（两遍合并第二遍）。
	s.allowBusinessSections = append([]string(nil), opts.AllowBusinessSections...)
	if !opts.DeferEnv {
		s.envM = envLayer(opts.Name, opts.AllowBusinessSections...)
	}
	s.flagM = flattenFlags(opts.Flags)

	s.merged = s.remerge()

	// 4.5) 严格契约校验（opt-in）：把「写错键名静默落到零值」变成可见错误。
	// 必须在合并完成后做——env/flag 也参与合并，只查文件会漏掉 env 的笔误。
	if opts.StrictContract {
		if unknown := bconf.FindUnknownKeys(s.merged, bconf.NewBootstrap(),
			opts.AllowBusinessSections...); len(unknown) > 0 {
			_ = s.Close()
			return nil, errcode.Wrap(errcode.CodeUnknownKey,
				fmt.Errorf("config: unknown contract keys (typo? or pass them to appkit.StrictContract as business sections): %s; see: docs/guide/zh-CN/Bald 配置系统.md#71-未知键防护strictcontract-让键名笔误响亮失败",
					strings.Join(unknown, ", ")))
		}
	}

	// 5) 热更新监听。
	if err := s.setupWatch(opts); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

// assembleLayer 初始装配一层：Load 整文档 → 按格式解码 → 层缓存。
//
// 动态层（带 watch 能力、参与热更新的源，含远端与本地 watch 文件）空文档
// fail-fast（接线审计 2026-11-29 F15，产品裁决从严）：路径/dataId 指错环境
// 与「声明了一个空源」都产生空层，静默缺失与 nacos 侧已专门防护的
// public-namespace 危害同形——声明了动态源却给它空文档属装配矛盾，点名
// 层名报错。静态层（Watch=false）空文档仍视为无配置（合法）。
func assembleLayer(ctx context.Context, l Layer) (*layerState, error) {
	data, err := l.Reader.Load(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("config: load layer %q: %w", l.Name, err)
	}
	format := l.Format
	if format == "" {
		if fa, ok := l.Reader.(formatAware); ok {
			format = fa.currentFormat()
		}
	}
	if format == "" {
		// yaml.v3 是 JSON 超集：未声明格式的文档按 yaml 解析，JSON 天然兼容。
		format = "yaml"
	}
	m, err := decodeDocument(data, format)
	if err != nil {
		return nil, fmt.Errorf("config: decode layer %q: %w", l.Name, err)
	}
	if len(m) == 0 && l.Watch {
		return nil, fmt.Errorf("config: dynamic layer %q loaded an empty document "+
			"(path/dataId may point at the wrong environment, or the source is not yet initialized; "+
			"declare the layer only when it has configuration)", l.Name)
	}
	return &layerState{spec: l, m: m}, nil
}

// layerFormat 返回层的生效格式（formatAware 源动态取，否则用声明值）。
func layerFormat(l *layerState) string {
	if l.spec.Format != "" {
		return l.spec.Format
	}
	if fa, ok := l.spec.Reader.(formatAware); ok {
		if f := fa.currentFormat(); f != "" {
			return f
		}
	}
	return "yaml"
}

// remerge 按优先级重合并（低 → 高：层序叠加 → env → flag）。
// 调用方须已持有写锁。
func (s *Store) remerge() map[string]any {
	capacity := len(s.envM) + len(s.flagM)
	for i := range s.layerM {
		capacity += len(s.layerM[i].m)
	}
	m := make(map[string]any, capacity)
	for i := range s.layerM {
		mergeInto(m, s.layerM[i].m)
	}
	if len(s.envM) > 0 {
		mergeInto(m, s.envM)
	}
	if len(s.flagM) > 0 {
		mergeInto(m, s.flagM)
	}
	return m
}

// MountEnv 以 name 派生 env 前缀（NAME_ 语义）挂载 env 层并全量重合并
// （两遍合并的第二遍）。与 DeferEnv 配对使用；对已含 env 层的
// Store 调用等价于换前缀重建 env 层（幂等收口在 remerge，快照发布语义不变）。
// 之后任一层 watch 触发的重合并照常叠加 env 层——热更语义不因延迟挂载回归。
func (s *Store) MountEnv(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.envM = envLayer(name, s.allowBusinessSections...)
	s.merged = s.remerge()
}

// setupWatch 配置热更新监听：对每个 Watch 且实现 ValueWatcher 的层启动
// 转发 goroutine（变更 → decode → 更新层缓存 → 全量重合并 + OnChange）。
// watch 生命周期归 Store：Close 时 cancel ctx 使各源关闭通道、goroutine 退出。
func (s *Store) setupWatch(opts Options) error {
	if s.onChange == nil {
		// 无回调时 watch 无意义（没人消费变更），直接跳过，避免空转 goroutine。
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.watchCancel = cancel

	for i := range s.layerM {
		ls := &s.layerM[i]
		if !ls.spec.Watch {
			continue
		}
		vw, ok := ls.spec.Reader.(bconfig.ValueWatcher)
		if !ok {
			continue // 静态层
		}
		ch, err := vw.WatchValue(ctx, "")
		if err != nil {
			cancel()
			s.watchWG.Wait()
			s.watchCancel = nil
			return fmt.Errorf("config: watch layer %q: %w", ls.spec.Name, err)
		}
		s.watchWG.Add(1)
		go func() {
			defer s.watchWG.Done()

			// apply 处理一次推送/补偿拉取：decode → 更新层缓存 → 全量重合并 + OnChange。
			// 解析失败（如编辑中途半写状态）：保留旧层缓存，仍通知以便观测。
			apply := func(data []byte) {
				m, derr := decodeDocument(data, layerFormat(ls))
				s.notifyMu.Lock()
				defer s.notifyMu.Unlock()

				s.mu.Lock()
				if derr == nil {
					ls.m = m // 解析成功：更新该层缓存（其余层覆盖保留——重合并叠加）
				}
				s.merged = s.remerge()
				snapshot := deepCopyMap(s.merged)
				s.mu.Unlock()
				s.onChange(snapshot)
			}

			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-ch:
					if !ok {
						// 源关闭通道（监听器致命错误，如 fsnotify 故障、watch 流断开）。
						// 退避后重建监听，避免热更新永久停更；Store 关闭（ctx 取消）时退出。
						if ctx.Err() != nil {
							return
						}
						select {
						case <-ctx.Done():
							return
						case <-time.After(watchReconnectInterval):
						}
						next, err := vw.WatchValue(ctx, "")
						if err != nil {
							continue // 重试（外层退避兜底）
						}
						ch = next
						// 重连后主动拉一次全量，弥补断连期间可能丢失的变更。
						if data, lerr := ls.spec.Reader.Load(ctx, ""); lerr == nil {
							apply(data)
						}
						continue
					}
					apply(data)
				}
			}
		}()
	}
	return nil
}

// Close 停止所有层的热更新监听并释放 Store 自建的资源（本地文件 watch 源）。
//
// 生命周期约定：Store 只负责自己的转发 goroutine 与自建源；bootstrap
// ConfigProvider 工厂返回的 cleanup 负责契约源 reader 的资源（构造方职责），
// Store 不重复关闭。
func (s *Store) Close() error {
	s.mu.Lock()
	cancel := s.watchCancel
	s.watchCancel = nil
	closers := s.selfClosers
	s.selfClosers = nil
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	s.watchWG.Wait()

	var firstErr error
	for _, c := range closers {
		if err := c.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Settings 返回合并后的配置快照（深拷贝，只读使用）。
// 供 bconf.UnmarshalMap / baldconfig.Unmarshal 填充契约。
// LocalFile 返回 discoverLocalFile→DiscoverLocalFile 解析出的本地配置文件
// 路径（未发现时为空）。AR-3：预装载（探针）与正式装载必须读同一个文件——
// 调用方把这里返回的路径作为正式装载的显式 ConfigFile 传入，两遍即同源。
func (s *Store) LocalFile() string {
	if s == nil {
		return ""
	}
	return s.localFile
}

// Settings 返回合并后的配置快照。
func (s *Store) Settings() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return deepCopyMap(s.merged)
}

// Get 读取点路径的原始值（"server.http.addr" → server.http.addr 节点的值）。
// 路径不存在时返回 (nil, false)。
func (s *Store) Get(key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return getAtPath(s.merged, key)
}

// GetString 读取点路径的字符串值。与旧 viper cast.ToString 语义对齐：
// bool → "true"/"false"，整型 → 十进制，nil/缺失 → ""。
func (s *Store) GetString(key string) string {
	v, ok := s.Get(key)
	if !ok {
		return ""
	}
	return toString(v)
}

// GetStringParts 读取预分段点路径的字符串值。调用方在重复读取同一路径时可缓存
// parts，避免每次读取重新扫描路径字符串。
func (s *Store) GetStringParts(parts []string) string {
	s.mu.RLock()
	v, ok := getAtParts(s.merged, parts)
	s.mu.RUnlock()
	if !ok {
		return ""
	}
	if value, ok := v.(string); ok {
		return value
	}
	return toString(v)
}

// GetStringSlice 读取点路径的字符串列表：支持 []string、[]any（yaml 列表）
// 与逗号分隔的字符串（"log,store,stream"）；缺失/空值返回 nil。
func (s *Store) GetStringSlice(key string) []string {
	v, ok := s.Get(key)
	if !ok {
		return nil
	}
	return toStringSlice(v)
}

// Unmarshal 把当前配置快照反序列化为 Protobuf 消息（bconf.UnmarshalMap 桥接）。
func (s *Store) Unmarshal(msg proto.Message) error {
	return Unmarshal(s.Settings(), msg)
}

// DiscoverLocalFile 按规则查找本地配置文件。
// 查找顺序：显式 ConfigFile > Name-Env.yaml/json > Name.yaml/json（AR-3：
// Env 非空时此前只试 Name-Env，注释承诺的 Name 回退缺失——预装载按 Name
// 找到的文件，正式装载会找不到，运行期配置为空且不受 watch）；搜索目录：
// . / ./configs / $HOME/.config/Name（对齐旧 viper AddConfigPath 语义）。
// 轴序说明：名字轴（Name-Env > Name）最优先且全局生效；同名字内扩展名轴
// 先于目录轴。找不到返回空串（不报错：允许纯远程/纯 flag 配置）。
func DiscoverLocalFile(opts Options) string {
	if opts.ConfigFile != "" {
		return opts.ConfigFile
	}
	home, _ := os.UserHomeDir()
	dirs := []string{".", "./configs"}
	if home != "" {
		dirs = append(dirs, filepath.Join(home, ".config", opts.Name))
	}
	names := []string{opts.Name}
	if opts.Env != "" {
		// 环境专属优先，基础名兜底——两遍装载（预装载按 Name 探针）才不会
		// 与正式装载找到不同的文件。
		names = append([]string{opts.Name + "-" + opts.Env}, opts.Name)
	}
	for _, name := range names {
		for _, ext := range []string{"yaml", "yml", "json"} {
			for _, dir := range dirs {
				p := filepath.Join(dir, name+"."+ext)
				if st, err := os.Stat(p); err == nil && !st.IsDir() {
					return p
				}
			}
		}
	}
	return ""
}

// getAtPath 按点路径查找嵌套 map 中的值。
func getAtPath(m map[string]any, key string) (any, bool) {
	if m == nil || key == "" {
		return nil, false
	}
	cur := m
	for start := 0; ; {
		end := strings.IndexByte(key[start:], '.')
		if end >= 0 {
			end += start
		}
		part := key[start:]
		if end >= 0 {
			part = key[start:end]
		}
		v, ok := cur[part]
		if !ok {
			return nil, false
		}
		if end < 0 {
			return v, true
		}
		cur, ok = v.(map[string]any)
		if !ok {
			return nil, false
		}
		start = end + 1
	}
}

func getAtParts(m map[string]any, parts []string) (any, bool) {
	if m == nil || len(parts) == 0 {
		return nil, false
	}
	cur := m
	for _, part := range parts[:len(parts)-1] {
		v, ok := cur[part]
		if !ok {
			return nil, false
		}
		cur, ok = v.(map[string]any)
		if !ok {
			return nil, false
		}
	}
	v, ok := cur[parts[len(parts)-1]]
	return v, ok
}

// toString 标量转字符串（对齐旧 viper cast.ToString 的常见分支）。
func toString(v any) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case bool:
		if val {
			return "true"
		}
		return "false"
	case int:
		return fmt.Sprint(val)
	case int64:
		return fmt.Sprint(val)
	case float64:
		return fmt.Sprint(val)
	default:
		return fmt.Sprint(val)
	}
}

// toStringSlice 值转字符串列表：[]string / []any / 逗号分隔字符串。
func toStringSlice(v any) []string {
	switch val := v.(type) {
	case nil:
		return nil
	case []string:
		out := make([]string, 0, len(val))
		for _, s := range val {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		if strings.TrimSpace(val) == "" {
			return nil
		}
		parts := strings.Split(val, ",")
		out := make([]string, 0, len(parts))
		for _, s := range parts {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
		return out
	case []any:
		out := make([]string, 0, len(val))
		for _, item := range val {
			if s := toString(item); strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	default:
		return nil
	}
}

// At 按点路径在配置树中查找值（"server.http.addr"），路径不存在返回
// (nil, false)。包级纯函数——Store.Get 与 ReconcileCtx 等无 Store 场景共用
// 同一点路径语义。
func At(m map[string]any, key string) (any, bool) {
	return getAtPath(m, key)
}

// String 标量转字符串（对齐旧 viper cast.ToString 的常见分支：bool →
// "true"/"false"、数值 → 十进制文本、nil → ""）。Store.GetString 的包级形态。
func String(v any) string {
	return toString(v)
}

// StringList 值转字符串列表：[]string、[]any（yaml 列表，非字符串项按
// String 标量化）与逗号分隔的字符串；空值返回 nil。
func StringList(v any) []string {
	return toStringSlice(v)
}

// Unmarshal 把配置快照（合并后的 map）反序列化为 Protobuf 消息。
//
// 类型规范化与「合并而非替换」的核心实现已下沉至 bconf.UnmarshalMap
// （契约层工具，加载器无关）；本函数只是 map 树模型与契约层之间的薄桥。
//
// 语义细节（合并式、repeated 替换、proto3 标量无 presence 的注意点）
// 见 bconf.UnmarshalMap 的文档注释。
func Unmarshal(m map[string]any, msg proto.Message) error {
	if msg == nil {
		return fmt.Errorf("config: proto message is nil")
	}
	if m == nil {
		m = map[string]any{}
	}
	return bconf.UnmarshalMap(m, msg)
}
