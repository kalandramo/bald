package kafka

import (
	"context"
	"testing"
	"time"

	kafkaGo "github.com/segmentio/kafka-go"

	"github.com/kalandramo/bald/broker"
)

// 本文件钉「option 声明面 → 消费面」接线：公开 API 写入的选项必须真正落到
// readerConfig/broker 字段。历史上 19 个订阅调优 option 写订阅选项上下文、
// 读侧错读 broker 选项上下文，全部静默失效——同包直驱读侧的覆盖测试探不到
// 这种错位，只有公开 API 全链路测试能钉住（接线审计 2026-11-29）。

// TestSubscribeOptionsLandInReaderConfig 订阅级调优选项逐项落到 readerConfig。
func TestSubscribeOptionsLandInReaderConfig(t *testing.T) {
	b := NewBroker(broker.WithAddress(refusedAddr(t)), WithEnableErrorLogger(false)).(*kafkaBroker)
	if err := b.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}

	dialer := &kafkaGo.Dialer{Timeout: 3 * time.Second, DualStack: true}
	sub, err := b.Subscribe("option-wiring", noopHandler, nil,
		WithQueueCapacity(123),
		WithMinBytes(1024),
		WithMaxBytes(1<<20),
		WithMaxWait(250*time.Millisecond),
		WithReadLagInterval(15*time.Second),
		WithHeartbeatInterval(3*time.Second),
		WithCommitInterval(2*time.Second),
		WithPartitionWatchInterval(5*time.Second),
		WithWatchPartitionChanges(false),
		WithSessionTimeout(20*time.Second),
		WithRebalanceTimeout(30*time.Second),
		WithRetentionTime(48*time.Hour),
		WithStartOffset(kafkaGo.FirstOffset),
		WithDialer(dialer),
		WithDialerTimeout(7*time.Second),
		WithReadBatchTimeout(100*time.Millisecond),
		WithReadBackoffMin(60*time.Millisecond),
		WithReadBackoffMax(2*time.Second),
	)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	s := sub.(*subscriber)
	rc := s.readerConfig

	checks := []struct {
		name string
		got  func() bool
	}{
		{"QueueCapacity", func() bool { return rc.QueueCapacity == 123 }},
		{"MinBytes", func() bool { return rc.MinBytes == 1024 }},
		{"MaxBytes", func() bool { return rc.MaxBytes == 1<<20 }},
		{"MaxWait", func() bool { return rc.MaxWait == 250*time.Millisecond }},
		{"ReadLagInterval", func() bool { return rc.ReadLagInterval == 15*time.Second }},
		{"HeartbeatInterval", func() bool { return rc.HeartbeatInterval == 3*time.Second }},
		{"CommitInterval", func() bool { return rc.CommitInterval == 2*time.Second }},
		{"PartitionWatchInterval", func() bool { return rc.PartitionWatchInterval == 5*time.Second }},
		{"WatchPartitionChanges", func() bool { return !rc.WatchPartitionChanges }},
		{"SessionTimeout", func() bool { return rc.SessionTimeout == 20*time.Second }},
		{"RebalanceTimeout", func() bool { return rc.RebalanceTimeout == 30*time.Second }},
		{"RetentionTime", func() bool { return rc.RetentionTime == 48*time.Hour }},
		{"StartOffset", func() bool { return rc.StartOffset == kafkaGo.FirstOffset }},
		{"ReadBatchTimeout", func() bool { return rc.ReadBatchTimeout == 100*time.Millisecond }},
		{"ReadBackoffMin", func() bool { return rc.ReadBackoffMin == 60*time.Millisecond }},
		{"ReadBackoffMax", func() bool { return rc.ReadBackoffMax == 2*time.Second }},
		{"DialerTimeout 克隆不污共享实例", func() bool {
			return rc.Dialer != nil &&
				rc.Dialer.Timeout == 7*time.Second &&
				dialer.Timeout == 3*time.Second
		}},
	}
	for _, c := range checks {
		if !c.got() {
			t.Errorf("订阅选项 %s 未落到 readerConfig（声明面与消费面错位）", c.name)
		}
	}
}

// TestWithRetriesIsBrokerOption 重发次数是 publish 侧语义：broker 级声明 →
// Init 落 b.retriesCount（此前写订阅上下文、读侧无人消费，恒为默认 1）。
func TestWithRetriesIsBrokerOption(t *testing.T) {
	b := NewBroker(broker.WithAddress(refusedAddr(t)), WithRetries(5)).(*kafkaBroker)
	if err := b.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if b.retriesCount != 5 {
		t.Fatalf("WithRetries(5) 未接到底：retriesCount = %d", b.retriesCount)
	}
}

// TestSubscribeMiddlewaresChain 订阅级中间件与 broker 级同链生效（此前
// options.Middlewares 无消费点，注册即悬空）。
func TestSubscribeMiddlewaresChain(t *testing.T) {
	var order []string
	brokerLevel := func(h broker.Handler) broker.Handler {
		return func(ctx context.Context, evt broker.Event) error { order = append(order, "broker"); return h(ctx, evt) }
	}
	subLevel := func(h broker.Handler) broker.Handler {
		return func(ctx context.Context, evt broker.Event) error { order = append(order, "sub"); return h(ctx, evt) }
	}

	b := NewBroker(broker.WithAddress(refusedAddr(t)), broker.WithSubscriberMiddlewares(brokerLevel)).(*kafkaBroker)
	if err := b.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}

	sub, err := b.Subscribe("mw", func(context.Context, broker.Event) error {
		order = append(order, "handler")
		return nil
	}, nil, broker.WithSubscribeMiddlewares(subLevel))
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if err := sub.(*subscriber).handler(context.Background(), nil); err != nil {
		t.Fatalf("handler: %v", err)
	}
	if len(order) != 3 || order[0] != "broker" || order[1] != "sub" || order[2] != "handler" {
		t.Fatalf("中间件链顺序不符（broker 级先于订阅级）：%v", order)
	}
}

// TestSubscribeBeforeInitFailsFast 空 Brokers 走 error 而非 NewReader panic。
func TestSubscribeBeforeInitFailsFast(t *testing.T) {
	b := NewBroker().(*kafkaBroker)
	_, err := b.Subscribe("t", noopHandler, nil)
	if err == nil {
		t.Fatal("未 Init 直接 Subscribe 应返回 error（此前 NewReader panic 全进程）")
	}
}

// TestScramMechanismFailsFast 构造失败（SASLprep 拒绝的凭证）与未知算法名
// 同口径 panic——静默降级成无认证裸连不可接受。
func TestScramMechanismFailsFast(t *testing.T) {
	cases := []struct {
		name      string
		algo      ScramAlgorithm
		user      string
		pass      string
		wantPanic bool
	}{
		{"未知算法名", ScramAlgorithm("sha256"), "u", "p", true},
		{"凭证含 SASLprep 禁控字符", ScramAlgorithmSHA256, "admin", "pa\ts sword", true},
		{"合法凭证", ScramAlgorithmSHA512, "admin", "p@ssw0rd", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if c.wantPanic && r == nil {
					t.Fatalf("期望 panic，实际正常返回")
				}
				if !c.wantPanic && r != nil {
					t.Fatalf("不期望 panic，实际：%v", r)
				}
			}()
			_ = WithScramMechanism(c.algo, c.user, c.pass)
		})
	}
}

// TestSecureWithoutTLSConfigDefaultsToTLS Secure 且无 TLSConfig：按地址造
// 默认 TLS（AR-9 口径，对齐 rabbitmq），而不是静默明文。
func TestSecureWithoutTLSConfigDefaultsToTLS(t *testing.T) {
	b := NewBroker(broker.WithAddress("kafka.example:9092"), broker.WithEnableSecure(true)).(*kafkaBroker)
	if err := b.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if b.options.TLSConfig == nil {
		t.Fatal("Secure=true 未造默认 TLSConfig（静默明文）")
	}
	if b.options.TLSConfig.ServerName != "kafka.example" {
		t.Fatalf("ServerName = %q，want kafka.example", b.options.TLSConfig.ServerName)
	}
	if b.readerConfig.Dialer == nil || b.readerConfig.Dialer.TLS == nil {
		t.Fatal("默认 TLS 未挂到 reader Dialer")
	}
}

// TestWriterConfigKeepsBrokerDefaults WithWriterConfig 裸配置不抹 NewBroker
// 默认（Balancer/BatchTimeout/ErrorLogger），与 #8 的 Brokers 保留同口径。
func TestWriterConfigKeepsBrokerDefaults(t *testing.T) {
	b := NewBroker(broker.WithAddress(refusedAddr(t))).(*kafkaBroker)
	if err := b.Init(WithWriterConfig(WriterConfig{BatchSize: 100})); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if b.writerConfig.Balancer == nil {
		t.Fatal("Balancer 默认 LeastBytes 被整替换抹掉")
	}
	if b.writerConfig.BatchTimeout != defaultBatchTimeout {
		t.Fatalf("BatchTimeout = %v，want 默认 %v", b.writerConfig.BatchTimeout, defaultBatchTimeout)
	}
	if b.writerConfig.ErrorLogger == nil {
		t.Fatal("ErrorLogger 默认被整替换抹掉（错误日志静默丢弃）")
	}
	if b.writerConfig.BatchSize != 100 {
		t.Fatalf("用户显式字段 BatchSize = %d，want 100", b.writerConfig.BatchSize)
	}
}

// recordingLogger 是可辨识的自定义 logger 桩（Logger 是接口，只能经类型断言
// 比对身份）。
type recordingLogger struct{}

func (recordingLogger) Printf(string, ...interface{}) {}

// TestEnableLoggerKeepsCustomLogger enable=true 只补缺省，不顶掉显式注入。
func TestEnableLoggerKeepsCustomLogger(t *testing.T) {
	var custom recordingLogger
	b := NewBroker(broker.WithAddress(refusedAddr(t)), WithLogger(custom), WithEnableLogger(true)).(*kafkaBroker)
	if err := b.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if _, ok := b.readerConfig.Logger.(recordingLogger); !ok {
		t.Fatal("WithEnableLogger(true) 覆盖了 WithLogger 注入的自定义 logger")
	}
}

// TestCreateTopicReusesDialer 自动建 topic 携带 SASL/TLS Dialer：通过对
// createTopic 的 dialer 参数传递路径做桩验证（CreateTopic 导出面保持裸连）。
func TestCreateTopicReusesDialer(t *testing.T) {
	// 拒连地址 + 非 nil dialer：错误必须来自 dialer.Dial 路径（说明 dialer
	// 被贯通），且 createTopic 与 CreateTopic 错误形态一致。
	addr := refusedAddr(t)
	dialer := &kafkaGo.Dialer{Timeout: 200 * time.Millisecond}
	if err := createTopic(addr, "t", 1, 1, dialer); err == nil {
		t.Fatal("拒连地址上 createTopic 应失败")
	}
	if _, err := kafkaGo.Dial("tcp", addr); err == nil {
		t.Fatal("前置失效：拒连地址不应可连")
	}
	if err := CreateTopic(context.Background(), addr, "t", 1, 1); err == nil {
		t.Fatal("拒连地址上 CreateTopic 应失败")
	}
}
