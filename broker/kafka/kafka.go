package kafka

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"

	kafkaGo "github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"

	"github.com/kalandramo/bald/broker"
)

const (
	defaultAddr = "127.0.0.1:9092"

	defaultMaxWaitTime = 500 * time.Millisecond

	defaultBatchTimeout = 10 * time.Millisecond

	defaultDialTimeout = 10 * time.Second

	defaultRetriesCount = 1
)

type kafkaBroker struct {
	sync.RWMutex

	readerConfig  kafkaGo.ReaderConfig
	writerConfig  WriterConfig
	saslMechanism sasl.Mechanism

	writer *Writer

	connected    bool
	options      broker.Options
	retriesCount int

	subscribers *broker.SubscriberSyncMap
}

func NewBroker(opts ...broker.Option) broker.Broker {
	options := broker.NewOptionsAndApply(opts...)

	b := &kafkaBroker{
		readerConfig: kafkaGo.ReaderConfig{
			WatchPartitionChanges: true,
			MaxWait:               defaultMaxWaitTime,
			Logger:                nil,
			ErrorLogger:           ErrorLogger{},
		},
		writerConfig: WriterConfig{
			Balancer:     &kafkaGo.LeastBytes{},
			Logger:       nil,
			ErrorLogger:  ErrorLogger{},
			BatchTimeout: defaultBatchTimeout,
			// 同步发送：kafka-go 的异步写不返回错误（broker 不可达也报成功），
			// 且缓冲区无界。默认同步 + 10ms 批量窗口，调用方能感知失败。
			Async: false,
		},
		options:      options,
		retriesCount: defaultRetriesCount,
		subscribers:  broker.NewSubscriberSyncMap(),
	}

	return b
}

func (b *kafkaBroker) Name() string {
	return "kafka"
}

func (b *kafkaBroker) Address() string {
	if len(b.options.Addrs) > 0 {
		return b.options.Addrs[0]
	}
	return defaultAddr
}

func (b *kafkaBroker) Options() broker.Options {
	return b.options
}

func (b *kafkaBroker) Init(opts ...broker.Option) error {
	b.options.Apply(opts...)

	if value, ok := broker.FamilySetting[WriterConfig](b.options, writerConfigKey{}); ok {
		// WithWriterConfig 提供整份配置，但 NewBroker 落的默认值只应被用户
		// 显式给出的字段覆盖（#8 同族教训：整体替换不得抹掉未声明字段）——
		// Balancer/BatchTimeout/ErrorLogger 缺席时保留缺省，否则 kafka-go 零值
		// 各自回落成另一套语义（RoundRobin/1s/无日志）。
		balancer, batchTimeout, errLogger :=
			b.writerConfig.Balancer, b.writerConfig.BatchTimeout, b.writerConfig.ErrorLogger
		b.writerConfig = value
		if b.writerConfig.Balancer == nil {
			b.writerConfig.Balancer = balancer
		}
		if b.writerConfig.BatchTimeout == 0 {
			b.writerConfig.BatchTimeout = batchTimeout
		}
		if b.writerConfig.ErrorLogger == nil {
			b.writerConfig.ErrorLogger = errLogger
		}
	}

	if value, ok := broker.FamilySetting[sasl.Mechanism](b.options, mechanismKey{}); ok {
		b.saslMechanism = value
	}

	var addrs []string
	for _, addr := range b.options.Addrs {
		if len(addr) == 0 {
			continue
		}
		addrs = append(addrs, addr)
	}
	if len(addrs) == 0 {
		addrs = []string{defaultAddr}
	}
	b.options.Addrs = addrs
	b.readerConfig.Brokers = addrs
	b.writerConfig.Brokers = addrs

	enableOneTopicOneWriter := true
	if value, ok := broker.FamilySetting[bool](b.options, enableOneTopicOneWriterKey{}); ok {
		enableOneTopicOneWriter = value
	}
	b.writer = NewWriter(enableOneTopicOneWriter)

	if value, ok := broker.FamilySetting[func(messages []kafkaGo.Message, err error)](b.options, completionKey{}); ok {
		b.writerConfig.Completion = value
	}

	if value, ok := broker.FamilySetting[kafkaGo.ReaderConfig](b.options, readerConfigKey{}); ok {
		// Brokers 单一真相源在 addrs（WithAddress/契约段），裸配置整体替换时
		// 必须保留——否则 Subscribe 时 NewReader 空 brokers panic（段 6 实测）。
		brokers := b.readerConfig.Brokers
		b.readerConfig = value
		b.readerConfig.Brokers = brokers
	}

	// Dialer 次序：nil 先落默认；有 SASL mechanism 时必须挂上——旧实现先填默认
	// 再判 nil，第二个 if 恒假，WithReaderConfig 与 SASL 同用时 mechanism 被静默
	// 丢弃（连接裸奔连集群）。
	if b.readerConfig.Dialer == nil {
		dialer := &kafkaGo.Dialer{
			Timeout:   defaultDialTimeout,
			DualStack: true,
		}
		if b.saslMechanism != nil {
			dialer.SASLMechanism = b.saslMechanism
		}
		b.readerConfig.Dialer = dialer
	} else if b.saslMechanism != nil {
		b.readerConfig.Dialer.SASLMechanism = b.saslMechanism
	}

	// Secure 声明但未给 TLSConfig：对齐 rabbitmq AR-9 口径——按地址造最小
	// TLS 配置（ServerName 取 host），而不是静默明文（用户声明了加密，连接
	// 却裸奔）。要明文别开 Secure。
	if b.options.Secure && b.options.TLSConfig == nil {
		host, _, err := net.SplitHostPort(b.Address())
		if err != nil {
			host = b.Address()
		}
		b.options.TLSConfig = &tls.Config{ServerName: host}
	}

	if b.options.Secure && b.options.TLSConfig != nil {
		if b.readerConfig.Dialer == nil {
			dialer := &kafkaGo.Dialer{
				Timeout:   defaultDialTimeout,
				DualStack: true,
			}
			b.readerConfig.Dialer = dialer
		}
		b.readerConfig.Dialer.TLS = b.options.TLSConfig
	}

	if cnt, ok := broker.FamilySetting[int](b.options, retriesCountKey{}); ok {
		b.retriesCount = cnt
	}

	if value, ok := broker.FamilySetting[kafkaGo.Logger](b.options, loggerKey{}); ok {
		b.readerConfig.Logger = value
		b.writerConfig.Logger = value
	}
	if value, ok := broker.FamilySetting[kafkaGo.Logger](b.options, errorLoggerKey{}); ok {
		b.readerConfig.ErrorLogger = value
		b.writerConfig.ErrorLogger = value
	}

	if value, ok := broker.FamilySetting[bool](b.options, enableLoggerKey{}); ok {
		if value {
			// enable=true 只补缺省：显式注入的自定义 logger（WithLogger）是
			// 更具体的声明，不被默认 Logger{} 顶掉。
			if b.readerConfig.Logger == nil {
				b.readerConfig.Logger = Logger{}
			}
			if b.writerConfig.Logger == nil {
				b.writerConfig.Logger = Logger{}
			}
		} else {
			b.readerConfig.Logger = nil
			b.writerConfig.Logger = nil
		}
	}
	if value, ok := broker.FamilySetting[bool](b.options, enableErrorLoggerKey{}); ok {
		if value {
			b.readerConfig.ErrorLogger = ErrorLogger{}
			b.writerConfig.ErrorLogger = ErrorLogger{}
		} else {
			b.readerConfig.ErrorLogger = nil
			b.writerConfig.ErrorLogger = nil
		}
	}

	//if value, ok := b.options.Context.Value(balancerKey{}).(string); ok {
	//	switch value {
	//	default:
	//	case LeastBytesBalancer:
	//		b.writerConfig.BalancerName = &kafkaGo.LeastBytes{}
	//		break
	//	case RoundRobinBalancer:
	//		b.writerConfig.BalancerName = &kafkaGo.RoundRobin{}
	//		break
	//	case HashBalancer:
	//		b.writerConfig.BalancerName = &kafkaGo.Hash{}
	//		break
	//	case ReferenceHashBalancer:
	//		b.writerConfig.BalancerName = &kafkaGo.ReferenceHash{}
	//		break
	//	case Crc32Balancer:
	//		b.writerConfig.BalancerName = &kafkaGo.CRC32Balancer{}
	//		break
	//	case Murmur2Balancer:
	//		b.writerConfig.BalancerName = &kafkaGo.Murmur2Balancer{}
	//		break
	//	}
	//}

	if value, ok := broker.FamilySetting[int](b.options, batchSizeKey{}); ok {
		b.writerConfig.BatchSize = value
	}

	if value, ok := broker.FamilySetting[time.Duration](b.options, batchTimeoutKey{}); ok {
		b.writerConfig.BatchTimeout = value
	}

	if value, ok := broker.FamilySetting[int64](b.options, batchBytesKey{}); ok {
		b.writerConfig.BatchBytes = value
	}

	if value, ok := broker.FamilySetting[bool](b.options, asyncKey{}); ok {
		b.writerConfig.Async = value
	}

	if value, ok := broker.FamilySetting[int](b.options, maxAttemptsKey{}); ok {
		b.writerConfig.MaxAttempts = value
	}

	if value, ok := broker.FamilySetting[time.Duration](b.options, readTimeoutKey{}); ok {
		b.writerConfig.ReadTimeout = value
	}

	if value, ok := broker.FamilySetting[time.Duration](b.options, writeTimeoutKey{}); ok {
		b.writerConfig.WriteTimeout = value
	}

	if value, ok := broker.FamilySetting[bool](b.options, allowPublishAutoTopicCreationKey{}); ok {
		b.writerConfig.AllowAutoTopicCreation = value
	}

	return nil
}

// Connect connects to the broker
// 编译期钉住：kafkaBroker 天然满足 Meta 小接口（胖接口拆分的加法面）。
var _ broker.Meta = (*kafkaBroker)(nil)

func (b *kafkaBroker) Connect() error {
	b.RLock()
	if b.connected {
		b.RUnlock()
		return nil
	}
	b.RUnlock()

	kAddrs := append([]string(nil), b.options.Addrs...)

	if len(kAddrs) == 0 {
		return errors.New("no available brokers")
	}

	b.Lock()
	b.options.Addrs = kAddrs
	b.readerConfig.Brokers = kAddrs
	b.connected = true
	b.Unlock()

	return nil
}

// Disconnect disconnects from the broker
func (b *kafkaBroker) Disconnect() error {
	b.RLock()
	if !b.connected {
		b.RUnlock()
		return nil
	}
	b.RUnlock()

	b.Lock()
	defer b.Unlock()

	if b.writer != nil {
		b.writer.Close()
	}

	if b.subscribers != nil {
		b.subscribers.Clear()
	}

	b.connected = false
	return nil
}

// initPublishOption initializes publish options for the Kafka writer
func (b *kafkaBroker) initPublishOption(writer *kafkaGo.Writer, options broker.PublishOptions) {
	//writer.BalancerName = b.writerConfig.BalancerName
	if value, ok := broker.PublishFamilySetting[*balancerValue](options, balancerKey{}); ok {
		switch value.Name {
		default:
		case LeastBytesBalancer:
			writer.Balancer = &kafkaGo.LeastBytes{}
		case RoundRobinBalancer:
			writer.Balancer = &kafkaGo.RoundRobin{}
		case HashBalancer:
			writer.Balancer = &kafkaGo.Hash{
				Hasher: value.Hasher,
			}
		case ReferenceHashBalancer:
			writer.Balancer = &kafkaGo.ReferenceHash{
				Hasher: value.Hasher,
			}
		case Crc32Balancer:
			writer.Balancer = &kafkaGo.CRC32Balancer{
				Consistent: value.Consistent,
			}
		case Murmur2Balancer:
			writer.Balancer = &kafkaGo.Murmur2Balancer{
				Consistent: value.Consistent,
			}
		}
	}
}

// Request sends a request and waits for a response

// Publish publishes a message to a topic
func (b *kafkaBroker) Publish(ctx context.Context, topic string, msg *broker.Message, opts ...broker.PublishOption) error {
	var finalTask = b.internalPublish

	if len(b.options.PublishMiddlewares) > 0 {
		finalTask = broker.ChainPublishMiddleware(finalTask, b.options.PublishMiddlewares)
	}

	return finalTask(ctx, topic, msg, opts...)
}

// internalPublish handles the internal publishing logic
func (b *kafkaBroker) internalPublish(ctx context.Context, topic string, msg *broker.Message, opts ...broker.PublishOption) error {
	buf, err := broker.Marshal(b.options.Codec, msg.Body)
	if err != nil {
		return err
	}

	sendMsg := msg.Clone()
	sendMsg.Body = buf

	if b.writer.EnableOneTopicOneWriter {
		return b.publishMultipleWriter(ctx, topic, sendMsg, opts...)
	} else {
		return b.publishOneWriter(ctx, topic, sendMsg, opts...)
	}
}

// shouldRetryFreshWriter 判定「刚新建的 writer 首次写入失败」是不是 broker 侧的
// 瞬时错误：协议里的 retriable 集合（Temporary）且不是 RequestTimedOut（Timeout）。
// 命中就原地重试一次；缓存命中的失败走重建路径，不由这个判据决定。
func shouldRetryFreshWriter(err error) bool {
	var kerr kafkaGo.Error
	return errors.As(err, &kerr) && kerr.Temporary() && !kerr.Timeout()
}

// publishMultipleWriter publishes message with multiple writers (one topic one writer)
func (b *kafkaBroker) publishMultipleWriter(ctx context.Context, topic string, msg *broker.Message, opts ...broker.PublishOption) error {
	b.RLock()
	if b.writer == nil {
		b.RUnlock()
		return errors.New("kafka writer not initialized")
	}
	b.RUnlock()

	options := broker.PublishOptions{
		Context: ctx,
	}
	for _, o := range opts {
		o(&options)
	}

	kMsg := kafkaGo.Message{
		Topic:     topic,
		Value:     msg.BodyBytes(),
		Key:       []byte(msg.Key),
		Offset:    msg.Offset,
		Partition: msg.Partition,
	}

	for k, v := range msg.Headers {
		header := kafkaGo.Header{
			Key:   k,
			Value: []byte(v),
		}
		kMsg.Headers = append(kMsg.Headers, header)
	}

	var cached bool
	b.Lock()
	writer, ok := b.writer.Writers[topic]
	if !ok {
		writer = b.writer.CreateProducer(b.writerConfig, b.saslMechanism, b.options.TLSConfig)
		b.initPublishOption(writer, options)
		b.writer.Writers[topic] = writer
	} else {
		cached = true
	}
	b.Unlock()

	var err error
	err = writer.WriteMessages(options.Context, kMsg)
	if err != nil {
		logErrorf("WriteMessages error: %s", err.Error())
		switch cached {
		case false:
			if shouldRetryFreshWriter(err) {
				// AR-30：退避等待随 ctx 取消中断（此前 time.Sleep 不看 ctx，
				// 停机时发布卡 200ms）。
				select {
				case <-time.After(200 * time.Millisecond):
				case <-options.Context.Done():
					return options.Context.Err()
				}
				err = writer.WriteMessages(options.Context, kMsg)
			}
		case true:
			// 命中缓存的坏 writer：先关闭并摘除，再换新 writer 按 retriesCount 重建。
			// Close 的错误只记日志，不覆盖写失败本身——否则 retriesCount==0 时
			// 重试循环一次也不跑，Publish 会对一条从未写出的消息返回 nil。
			b.Lock()
			if cerr := writer.Close(); cerr != nil {
				logErrorf("close broken writer error: %s", cerr.Error())
			}
			delete(b.writer.Writers, topic)
			b.Unlock()

			writer = b.writer.CreateProducer(b.writerConfig, b.saslMechanism, b.options.TLSConfig)
			b.initPublishOption(writer, options)
			for i := 0; i < b.retriesCount; i++ {
				if err = writer.WriteMessages(options.Context, kMsg); err == nil {
					b.Lock()
					b.writer.Writers[topic] = writer
					b.Unlock()
					break
				}
			}
			// If all retries failed, close the orphaned writer
			if err != nil {
				_ = writer.Close()
			}
		}
	}

	return err
}

// publishOneWriter publishes message with a single writer
func (b *kafkaBroker) publishOneWriter(ctx context.Context, topic string, msg *broker.Message, opts ...broker.PublishOption) error {
	b.RLock()
	if b.writer == nil {
		b.RUnlock()
		return errors.New("kafka writer not initialized")
	}
	b.RUnlock()

	options := broker.PublishOptions{
		Context: ctx,
	}
	for _, o := range opts {
		o(&options)
	}

	kMsg := kafkaGo.Message{
		Topic:     topic,
		Value:     msg.BodyBytes(),
		Key:       []byte(msg.Key),
		Offset:    msg.Offset,
		Partition: msg.Partition,
	}

	for k, v := range msg.Headers {
		header := kafkaGo.Header{
			Key:   k,
			Value: []byte(v),
		}
		kMsg.Headers = append(kMsg.Headers, header)
	}

	var cached bool
	b.Lock()
	writer := b.writer.Writer
	if writer == nil {
		writer = b.writer.CreateProducer(b.writerConfig, b.saslMechanism, b.options.TLSConfig)
		b.initPublishOption(writer, options)
		b.writer.Writer = writer
	} else {
		cached = true
	}
	b.Unlock()

	// 写入与错误恢复全程只用锁内捕获的局部 writer：b.writer.Writer 在错误路径
	// 会被并发的发布者置 nil（锁内），解锁后裸读字段就是 nil 解引用或撕裂读
	// （家族同构缺陷，publishMultipleWriter 路径已按同一范式修过）。
	var err error
	err = writer.WriteMessages(options.Context, kMsg)
	if err != nil {
		logErrorf("WriteMessages error: %s", err.Error())
		switch cached {
		case false:
			if shouldRetryFreshWriter(err) {
				select {
				case <-time.After(200 * time.Millisecond):
				case <-options.Context.Done():
					return options.Context.Err()
				}
				err = writer.WriteMessages(options.Context, kMsg)
			}

		case true:
			b.Lock()
			if cerr := writer.Close(); cerr != nil {
				logErrorf("close broken writer error: %s", cerr.Error())
			}
			b.writer.Writer = nil
			b.Unlock()

			writer = b.writer.CreateProducer(b.writerConfig, b.saslMechanism, b.options.TLSConfig)
			b.initPublishOption(writer, options)
			for i := 0; i < b.retriesCount; i++ {
				if err = writer.WriteMessages(options.Context, kMsg); err == nil {
					b.Lock()
					b.writer.Writer = writer
					b.Unlock()
					break
				}
			}
			// If all retries failed, close the orphaned writer
			if err != nil {
				_ = writer.Close()
			}
		}
	}

	return err
}

func (b *kafkaBroker) Subscribe(
	topic string,
	handler broker.Handler,
	binder broker.Binder,
	opts ...broker.SubscribeOption,
) (broker.Subscriber, error) {
	options := broker.SubscribeOptions{
		Context: context.Background(),
		AutoAck: true,
		Queue:   uuid.New().String(),
	}
	for _, o := range opts {
		o(&options)
	}

	readerConfig := b.readerConfig
	// 未 Init（或 Init 前装配未落地）时 readerConfig.Brokers 为空：往下走
	// NewReader 会 panic 全进程，这里 fail-fast 返回错误（与 Publish 无
	// writer 返回 error 同口径）。
	if len(readerConfig.Brokers) == 0 {
		return nil, fmt.Errorf("kafka: subscribe called before Init (reader brokers empty)")
	}
	readerConfig.Topic = topic
	readerConfig.GroupID = options.Queue

	//LogInfof("topic: %s, group: %s, queue: %s", readerConfig.Topic, readerConfig.GroupID, options.Queue)

	if value, ok := broker.SubscribeFamilySetting[*autoSubscribeCreateTopicValue](options, autoSubscribeCreateTopicKey{}); ok {
		// 建 topic 连接必须复用 Init 装配的 Dialer（含 SASL/TLS）：认证集群上
		// 裸拨号 CreateTopics 必失败，声明的建 topic 语义静默落空。
		if err := createTopic(b.Address(), value.Topic, value.NumPartitions, value.ReplicationFactor, readerConfig.Dialer); err != nil {
			logErrorf("create topic error: %s", err.Error())
		}
	}

	if readerConfig.Dialer == nil {
		readerConfig.Dialer = kafkaGo.DefaultDialer
	}

	// 订阅调优选项统一从订阅选项上下文（options.Context）读取：写入侧
	// WithQueueCapacity 等全是 SubscribeOption，经 SubscribeFamilyValue
	// 落在 options.Context——此前错读 broker 选项上下文，且键未导出无外部
	// 通路送进去，全部 19 项静默失效。maxAttemptsKey 例外：它是 broker 级
	// WithMaxAttempts/WithPublishMaxAttempts 的键，仍在 b.options.Context。
	if value, ok := broker.SubscribeFamilySetting[int](options, queueCapacityKey{}); ok {
		readerConfig.QueueCapacity = value
	}
	if value, ok := broker.SubscribeFamilySetting[int](options, minBytesKey{}); ok {
		readerConfig.MinBytes = value
	}
	if value, ok := broker.SubscribeFamilySetting[int](options, maxBytesKey{}); ok {
		readerConfig.MaxBytes = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, maxWaitKey{}); ok {
		readerConfig.MaxWait = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, readLagIntervalKey{}); ok {
		readerConfig.ReadLagInterval = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, heartbeatIntervalKey{}); ok {
		readerConfig.HeartbeatInterval = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, commitIntervalKey{}); ok {
		readerConfig.CommitInterval = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, partitionWatchIntervalKey{}); ok {
		readerConfig.PartitionWatchInterval = value
	}
	if value, ok := broker.SubscribeFamilySetting[bool](options, watchPartitionChangesKey{}); ok {
		readerConfig.WatchPartitionChanges = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, sessionTimeoutKey{}); ok {
		readerConfig.SessionTimeout = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, rebalanceTimeoutKey{}); ok {
		readerConfig.RebalanceTimeout = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, retentionTimeKey{}); ok {
		readerConfig.RetentionTime = value
	}
	if value, ok := broker.SubscribeFamilySetting[int64](options, startOffsetKey{}); ok {
		readerConfig.StartOffset = value
	}
	if value, ok := broker.FamilySetting[int](b.options, maxAttemptsKey{}); ok {
		readerConfig.MaxAttempts = value
	}
	if value, ok := broker.SubscribeFamilySetting[*kafkaGo.Dialer](options, dialerConfigKey{}); ok {
		readerConfig.Dialer = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, dialerTimeoutKey{}); ok {
		// AR-30：克隆 Dialer 再改 Timeout——此前改写的是共享 Dialer 实例，
		// 多个订阅各自设置互相覆盖。
		if readerConfig.Dialer != nil {
			d := *readerConfig.Dialer
			d.Timeout = value
			readerConfig.Dialer = &d
		}
	}

	if value, ok := broker.SubscribeFamilySetting[int](options, partitionKey{}); ok {
		readerConfig.Partition = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, readBatchTimeoutKey{}); ok {
		readerConfig.ReadBatchTimeout = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, readBackoffMin{}); ok {
		readerConfig.ReadBackoffMin = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, readBackoffMax{}); ok {
		readerConfig.ReadBackoffMax = value
	}

	// 中间件链：broker 级（b.options.SubscriberMiddlewares）+ 订阅级
	// （options.Middlewares，WithSubscribeMiddlewares）都生效——此前订阅级
	// 注册后无处消费，声明面悬空。
	if len(b.options.SubscriberMiddlewares) > 0 || len(options.Middlewares) > 0 {
		mws := make([]broker.SubscriberMiddleware, 0, len(b.options.SubscriberMiddlewares)+len(options.Middlewares))
		mws = append(mws, b.options.SubscriberMiddlewares...)
		mws = append(mws, options.Middlewares...)
		handler = broker.ChainSubscriberMiddleware(handler, mws)
	}

	// 同 topic 且旧订阅者仍存活时拒绝重复 Subscribe：Add 会静默覆盖旧条目，
	// 旧 reader 的 fetch 循环失去 Unsubscribe 入口，永续退避空转（双消费 +
	// 泄漏）。死条目放行覆盖——致命退出后条目留在注册表是注册语义
	// （摘除是调用方/Disconnect 的责任），不得挡住重订阅。
	if old := b.subscribers.Get(topic); old != nil {
		if alive, ok := old.(interface{ IsClosed() bool }); !ok || !alive.IsClosed() {
			return nil, fmt.Errorf("kafka: subscription for topic %q already exists (unsubscribe first)", topic)
		}
	}

	sub := newSubscriber(b, topic, options, readerConfig, handler, binder)

	if value, ok := broker.SubscribeFamilySetting[int](options, subscribeBatchSizeKey{}); ok {
		sub.batchSize = value
	}
	if value, ok := broker.SubscribeFamilySetting[time.Duration](options, subscribeBatchIntervalKey{}); ok {
		sub.batchInterval = value
	}
	// 批量订阅的两个参数必须成对声明（J5 显式声明不推断，不猜默认值）：
	// 只给 batchSize 时 batchInterval==0，processBatchMessage 的
	// time.NewTicker(0) 直接 panic（非正周期，后台 goroutine 崩全进程）；
	// 只给 interval 时 batchSize==0，缓冲区每收一条就清空，interval 形同虚设。
	// 负值一律拒绝：cap 为负的 make 会 panic，且「负的批量大小」语义不明。
	if sub.batchSize < 0 || sub.batchInterval < 0 {
		return nil, fmt.Errorf(
			"kafka batch subscribe options must be positive, got batchSize=%d batchInterval=%s",
			sub.batchSize, sub.batchInterval)
	}
	if sub.batchSize > 0 || sub.batchInterval > 0 {
		if sub.batchSize <= 0 || sub.batchInterval <= 0 {
			return nil, fmt.Errorf(
				"kafka batch subscribe requires both WithSubscribeBatchSize(>0) and WithSubscribeBatchInterval(>0), got batchSize=%d batchInterval=%s",
				sub.batchSize, sub.batchInterval)
		}
	}

	go func() {
		sub.run()
	}()

	b.subscribers.Add(topic, sub)

	return sub, nil
}
