package bconf

import (
	"fmt"
	"strings"
	"time"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
)

// NewBootstrap 返回带默认值的顶层配置契约（bootstrapv1.BootstrapConfig）。
//
// 默认值：
//   - App.Id 取主机名（实例唯一标识），Name/Version 给占位默认；
//   - Server.Http ":8080"、Server.Grpc ":9090"；
//   - Logger 选 slog 后端（console / stdout / info）。
//
// 用法：
//
//	cfg := bconf.NewBootstrap()
//	bconf.UnmarshalMap(settings, cfg) // 配置覆盖默认值（合并语义）
//	bconf.Validate(cfg)               // 启动前校验
//
// 配置源（bootstrap/config Layer 合并树、bconfig KV、测试桩）里未出现的字段
// 保留这里的默认值。
// 例外是 repeated 字段：配置中出现的列表整体替换默认列表、新元素不继承
// 默认项的任何字段（见 UnmarshalMap 的 clearPresentLists）——配置了
// logger.backends 就须写全该项，缺输出目标会被 Validate fail-fast。
func NewBootstrap() *bootstrapv1.BootstrapConfig {
	return &bootstrapv1.BootstrapConfig{
		App: &bootstrapv1.App{
			Id:          hostname(),
			Name:        "bald-app",
			Version:     "v0.0.0",
			StopTimeout: durationpb.New(30 * time.Second),
		},
		Server: &bootstrapv1.Server{
			Http: &bootstrapv1.Server_Http{Addr: ":8080"},
			Grpc: &bootstrapv1.Server_Grpc{Addr: ":9090"},
		},
		Logger: &bootstrapv1.Logger{
			Backends: []*bootstrapv1.Logger_Backend{{
				Type: "slog",
				Slog: &bootstrapv1.Logger_Slog{
					Level:      "info",
					Format:     "console",
					OutputPath: "stdout",
				},
			}},
		},
	}
}

// Validate 校验顶层配置的取值合法性，供进程入口在装配前 fail-fast。
//
// 校验范围（缺省字段视为未启用，跳过）：
//   - app.id / app.name 非空；
//   - server.http.addr / server.grpc.addr 为合法 :port 或 ip:port；
//   - server.asynq 队列名与数值字段满足契约值域；
//   - logger.backends 至少一项；逐项校验 type 非空与六种后端段的段级规则
//     （值域、必填连接目标、数值非负，详见 validateLogger）。
func Validate(cfg *bootstrapv1.BootstrapConfig) error {
	if cfg == nil {
		return fmt.Errorf("bconf: bootstrap config is nil")
	}
	if err := validateApp(cfg.GetApp()); err != nil {
		return fmt.Errorf("app: %w", err)
	}
	if s := cfg.GetServer(); s != nil {
		if h := s.GetHttp(); h != nil {
			if err := validateAddress(h.GetAddr()); err != nil {
				return fmt.Errorf("server.http.addr: %w", err)
			}
		}
		if g := s.GetGrpc(); g != nil {
			if err := validateAddress(g.GetAddr()); err != nil {
				return fmt.Errorf("server.grpc.addr: %w", err)
			}
		}
		if a := s.GetAsynq(); a != nil {
			if err := validateAsynq(a); err != nil {
				return err
			}
		}
	}
	if err := validateLogger(cfg.GetLogger()); err != nil {
		return fmt.Errorf("logger: %w", err)
	}
	return nil
}

func validateAsynq(a *bootstrapv1.Server_Asynq) error {
	seen := make(map[string]int, len(a.GetQueues()))
	for i, name := range a.GetQueues() {
		path := fmt.Sprintf("server.asynq.queues[%d]", i)
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("%s must contain a non-whitespace queue name", path)
		}
		if previous, ok := seen[name]; ok {
			return fmt.Errorf("%s duplicates server.asynq.queues[%d] (%q)", path, previous, name)
		}
		seen[name] = i
	}
	if a.GetRedisDb() < 0 {
		return fmt.Errorf("server.asynq.redis_db must be zero or greater")
	}
	if a.GetConcurrency() < 0 {
		return fmt.Errorf("server.asynq.concurrency must be zero or greater")
	}
	ms := a.GetShutdownTimeoutMs()
	if ms < 0 {
		return fmt.Errorf("server.asynq.shutdown_timeout_ms must be zero or greater")
	}
	const maxDurationMillis = int64((1<<63 - 1) / int64(time.Millisecond))
	if ms > maxDurationMillis {
		return fmt.Errorf("server.asynq.shutdown_timeout_ms exceeds maximum %d milliseconds", maxDurationMillis)
	}
	return nil
}

func validateApp(a *bootstrapv1.App) error {
	if a == nil {
		return nil
	}
	if a.GetId() == "" {
		return fmt.Errorf("id must not be empty")
	}
	if a.GetName() == "" {
		return fmt.Errorf("name must not be empty")
	}
	return nil
}

// validateLogger 校验日志契约段。段级规则只到形状可判定层（值域、必填
// 连接目标、数值非负）；能否装配由段 Provider 在装配期决定（段存在而无
// Provider 时 L3 覆盖检查启动期报错）——契约层不硬编码后端清单。
//
// filter_keys 与 backends 两个 repeated 字段逐项校验：前者先做（脱敏对
// 全部后端生效），项非空；后者校验 type 非空与六种后端段的段级规则
// （slog/charm/loki/sentry/aliyun/tencent，见各自的 validate*Section）。
func validateLogger(l *bootstrapv1.Logger) error {
	if l == nil {
		return nil
	}
	// 全局脱敏清单：空串项 fail-fast（对齐 output_paths 先例）——空 key
	// 永不命中任何属性，配置错误应显式暴露而非静默吞掉。
	for i, k := range l.GetFilterKeys() {
		if k == "" {
			return fmt.Errorf("filter_keys[%d] must not be empty", i)
		}
	}
	bs := l.GetBackends()
	if len(bs) == 0 {
		return fmt.Errorf("backends must not be empty")
	}
	for i, b := range bs {
		if err := validateLoggerBackend(b); err != nil {
			return fmt.Errorf("backends[%d].%w", i, err)
		}
	}
	return nil
}

// validateLoggerBackend 使用固定段名校验，仅在失败时由调用方补全列表索引，
// 避免合法配置为错误路径分配字符串。
func validateLoggerBackend(b *bootstrapv1.Logger_Backend) error {
	if b.GetType() == "" {
		return fmt.Errorf("type must not be empty")
	}
	if s := b.GetSlog(); s != nil {
		if err := validateSlogSection(s, "slog"); err != nil {
			return err
		}
	}
	if s := b.GetCharm(); s != nil {
		if err := validateCharmSection(s, "charm"); err != nil {
			return err
		}
	}
	if s := b.GetLoki(); s != nil {
		if err := validateLokiSection(s, "loki"); err != nil {
			return err
		}
	}
	if s := b.GetSentry(); s != nil {
		if err := validateSentrySection(s, "sentry"); err != nil {
			return err
		}
	}
	if s := b.GetAliyun(); s != nil {
		if err := validateAliyunSection(s, "aliyun"); err != nil {
			return err
		}
	}
	if s := b.GetTencent(); s != nil {
		if err := validateTencentSection(s, "tencent"); err != nil {
			return err
		}
	}
	return nil
}

// validateSlogSection 校验后端声明项的 slog 段规则。
// prefix 用于错误定位（"backends[i].slog"）。
//
// level/format 空串放行（装配层 LogOptions 对空值回退默认 info/console——
// 多后端项是 repeated 新元素，不继承 NewBootstrap 默认值，字段缺省是
// 常态）；非空才校验取值。与 Validate 总则「缺省字段视为未启用，跳过」一致。
func validateSlogSection(s *bootstrapv1.Logger_Slog, prefix string) error {
	if v := s.GetLevel(); v != "" {
		switch v {
		case "debug", "info", "warn", "error":
		default:
			return fmt.Errorf("%s.level %q, want debug|info|warn|error", prefix, v)
		}
	}
	if v := s.GetFormat(); v != "" {
		switch v {
		case "console", "json":
		default:
			return fmt.Errorf("%s.format %q, want console|json", prefix, v)
		}
	}
	// 输出目标：output_paths 非空时逐项非空；两者都空时**放行**——装配层
	// 回退默认 stdout（见 bootstrap/log.go 的 LogOptions，与 log.proto 的
	// 「两者都空时装配层回退默认 stdout」一致）。空串有明确定义的语义，
	// 不是漏配；与 charm 段的 output_path 空串放行同款。
	//
	// 这里刻意不 fail-fast：「显式给了 Slog 段却不给输出目标，更可能是漏配」
	// 是猜测而非事实，且与 repeated 字段的替换语义叠加后代价过高：
	// logger.backends 是 repeated，配置中出现的列表**整体替换**默认列表、新元素
	// 不继承默认项任何字段（见 bconf/unmarshal.go 的 clearPresentLists）——用户
	// 只想改 format 就必须额外补 output_path，否则在几百行外报一个看不懂的错。
	if ps := s.GetOutputPaths(); len(ps) > 0 {
		for i, p := range ps {
			if p == "" {
				return fmt.Errorf("%s.output_paths[%d] must not be empty", prefix, i)
			}
		}
	}
	if r := s.GetRotate(); r != nil {
		if r.GetMaxSize() < 0 {
			return fmt.Errorf("%s.rotate.max_size must be >= 0", prefix)
		}
		if r.GetMaxBackups() < 0 {
			return fmt.Errorf("%s.rotate.max_backups must be >= 0", prefix)
		}
		if r.GetMaxAge() < 0 {
			return fmt.Errorf("%s.rotate.max_age must be >= 0", prefix)
		}
	}
	return nil
}

// validateCharmSection 校验后端声明项的 charm 段规则：level/format 值域
// （空串放行，装配层回退默认，与 slog 段一致）。
//
// 值域校验的必要性：charm contract 对未知值静默回退默认——level "fatal"
// 落 info、format "console" 落 text，错配无任何报错；契约层把静默错配变
// 启动报错。output_path 空串放行：contract 明确空值与 "stderr" 等价
// （终端美化日志走 stderr 是 charmbracelet 惯例），不是漏配。
func validateCharmSection(s *bootstrapv1.Logger_Charm, prefix string) error {
	if v := s.GetLevel(); v != "" {
		switch v {
		case "debug", "info", "warn", "error":
		default:
			return fmt.Errorf("%s.level %q, want debug|info|warn|error", prefix, v)
		}
	}
	if v := s.GetFormat(); v != "" {
		switch v {
		case "json", "text":
		default:
			return fmt.Errorf("%s.format %q, want json|text", prefix, v)
		}
	}
	return nil
}

// validateLokiSection 校验后端声明项的 loki 段规则：endpoint 必填（contract
// 同款 required 前移到契约层，错误更早且带段级定位）；batch_size /
// flush_interval 非负（contract 仅 >0 生效，负数会静默用默认——配置错误
// 应显式暴露）。
func validateLokiSection(s *bootstrapv1.Logger_Loki, prefix string) error {
	if s.GetEndpoint() == "" {
		return fmt.Errorf("%s.endpoint must not be empty", prefix)
	}
	if s.GetBatchSize() < 0 {
		return fmt.Errorf("%s.batch_size must be >= 0", prefix)
	}
	if s.GetFlushInterval() < 0 {
		return fmt.Errorf("%s.flush_interval must be >= 0", prefix)
	}
	return nil
}

// validateSentrySection 校验后端声明项的 sentry 段规则：dsn 必填（contract
// 同款 required 前移）。dsn 格式不校——Sentry SDK 构造期的解析错误更专业，
// 留在装配层。
func validateSentrySection(s *bootstrapv1.Logger_Sentry, prefix string) error {
	if s.GetDsn() == "" {
		return fmt.Errorf("%s.dsn must not be empty", prefix)
	}
	return nil
}

// validateAliyunSection 校验后端声明项的 aliyun 段规则：落点三项 + 凭证两项必填，
// endpoint 必须自带 scheme。
//
// 这五项在适配器层是同一套必给项（log/aliyun 的 validateRequiredOptions 逐条
// 说明后果），这里的价值在于定位到 backends[i].aliyun.<字段>——装配期报错只说
// 「哪一项有问题」，契约校验层报错能说「配置文件的哪一项」。凭证之所以在必给之列：
// producer 侧不存在环境变量凭证链（SDK 的 createClient 只认 CredentialsProvider、
// UpdateStsToken 回调与两个 plain 字段，兜底也是静态空凭证），留空只能得到
// 「签名合法但服务端 401」的静默丢日志。security_token 不校验：长期 AK/SK 下
// 留空是正常配置。
func validateAliyunSection(s *bootstrapv1.Logger_Aliyun, prefix string) error {
	if s.GetEndpoint() == "" {
		return fmt.Errorf("%s.endpoint must not be empty", prefix)
	}
	if !hasEndpointScheme(s.GetEndpoint()) {
		return fmt.Errorf("%s.endpoint %s must start with https:// or http:// (a scheme-less endpoint goes to plaintext HTTP, see log/aliyun)", prefix, s.GetEndpoint())
	}
	if s.GetProject() == "" {
		return fmt.Errorf("%s.project must not be empty", prefix)
	}
	if s.GetLogstore() == "" {
		return fmt.Errorf("%s.logstore must not be empty", prefix)
	}
	if s.GetAccessKey() == "" {
		return fmt.Errorf("%s.access_key must not be empty (the SLS producer has no credential chain to fall back on)", prefix)
	}
	if s.GetAccessSecret() == "" {
		return fmt.Errorf("%s.access_secret must not be empty (an empty secret signs with an empty key; the service rejects every request)", prefix)
	}
	return nil
}

// hasEndpointScheme 报告端点是否显式带 http(s):// 前缀。裸 host 的传输方式由
// SDK 的默认（含进程级 GlobalForceUsingHTTP）决定，配置里必须写清楚。
func hasEndpointScheme(endpoint string) bool {
	return strings.HasPrefix(endpoint, "https://") || strings.HasPrefix(endpoint, "http://")
}

// validateTencentSection 校验后端声明项的 tencent 段规则：四项全必填，endpoint
// 必须自带 scheme——与适配器层（log/tencent 的 validateRequiredOptions）同一套口径。
//
// 凭证进必给之列是实测出来的，不是照抄 aliyun：CLS 客户端没有凭证链——SDK 的
// validateOptions 里那段凭证校验是注释掉的，Send 只在 SecretID 与 SecretKEY 都非空
// 时才加 Authorization 头，所以留空得到的不是「带空身份的签名」而是「完全未签名的
// 请求」（假线上实测，见 log/tencent/contract 的 TestSdkAssumption_*）。服务端必然
// 401，而投递路径不消费错误。裸 host 按 SDK 默认走明文 HTTP，上不上 TLS 由配置写清楚。
func validateTencentSection(s *bootstrapv1.Logger_Tencent, prefix string) error {
	if s.GetEndpoint() == "" {
		return fmt.Errorf("%s.endpoint must not be empty", prefix)
	}
	if !hasEndpointScheme(s.GetEndpoint()) {
		return fmt.Errorf("%s.endpoint %s must start with https:// or http:// (a scheme-less endpoint goes to plaintext HTTP, see log/tencent)", prefix, s.GetEndpoint())
	}
	if s.GetTopicId() == "" {
		return fmt.Errorf("%s.topic_id must not be empty", prefix)
	}
	if s.GetAccessKey() == "" {
		return fmt.Errorf("%s.access_key must not be empty (the CLS client has no credential chain to fall back on)", prefix)
	}
	if s.GetAccessSecret() == "" {
		return fmt.Errorf("%s.access_secret must not be empty (with an empty secret the CLS client sends the request without any Authorization header)", prefix)
	}
	return nil
}

// 编译期断言：契约消息实现 proto.Message。
var (
	_ proto.Message = (*bootstrapv1.BootstrapConfig)(nil)
	_ proto.Message = (*bootstrapv1.App)(nil)
)
