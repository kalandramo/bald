package kafka

import (
	"fmt"
	"hash"
	"time"

	kafkaGo "github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	"github.com/segmentio/kafka-go/sasl/scram"

	"github.com/kalandramo/bald/broker"
)

type BalancerName string

const (
	LeastBytesBalancer    BalancerName = "LeastBytes"
	RoundRobinBalancer    BalancerName = "RoundRobin"
	HashBalancer          BalancerName = "Hash"
	ReferenceHashBalancer BalancerName = "ReferenceHash"
	Crc32Balancer         BalancerName = "CRC32Balancer"
	Murmur2Balancer       BalancerName = "Murmur2Balancer"
)

type ScramAlgorithm string

const (
	ScramAlgorithmSHA256 ScramAlgorithm = "SHA256"
	ScramAlgorithmSHA512 ScramAlgorithm = "SHA512"
)

///
/// Option
///

type readerConfigKey struct{}
type writerConfigKey struct{}
type retriesCountKey struct{}
type mechanismKey struct{}
type loggerKey struct{}
type errorLoggerKey struct{}
type enableLoggerKey struct{}
type enableErrorLoggerKey struct{}
type enableOneTopicOneWriterKey struct{}
type batchSizeKey struct{}
type batchTimeoutKey struct{}
type batchBytesKey struct{}
type asyncKey struct{}
type readTimeoutKey struct{}
type writeTimeoutKey struct{}
type allowPublishAutoTopicCreationKey struct{}
type completionKey struct{}

// WithReaderConfig .
func WithReaderConfig(cfg kafkaGo.ReaderConfig) broker.Option {
	return broker.OptionContextWithValue(readerConfigKey{}, cfg)
}

// WithWriterConfig .
func WithWriterConfig(cfg WriterConfig) broker.Option {
	return broker.OptionContextWithValue(writerConfigKey{}, cfg)
}

// WithEnableOneTopicOneWriter .
func WithEnableOneTopicOneWriter(enable bool) broker.Option {
	return broker.OptionContextWithValue(enableOneTopicOneWriterKey{}, enable)
}

// WithPlainMechanism PLAIN认证信息
func WithPlainMechanism(username, password string) broker.Option {
	mechanism := plain.Mechanism{
		Username: username,
		Password: password,
	}
	return broker.OptionContextWithValue(mechanismKey{}, mechanism)
}

// WithScramMechanism SCRAM认证信息
//
// 构造失败在 option 构造期即 fail-fast（panic 点名非法值）：未知算法名透传
// 给 xdg-go/scram 会在库内部 nil-deref panic；凭证含 SASLprep 禁控字符则
// Mechanism 返回 error——两条路都不允许静默降级成无认证裸连（J4）。option
// 无法返回 error，fail-fast 是唯一收口。transport/kafka 的同名守卫只挡
// transport 路径，broker 原点此处是唯一收口。
func WithScramMechanism(algoName ScramAlgorithm, username, password string) broker.Option {
	var algo scram.Algorithm
	switch algoName {
	case ScramAlgorithmSHA256:
		algo = scram.SHA256
	case ScramAlgorithmSHA512:
		algo = scram.SHA512
	default:
		panic(fmt.Sprintf("kafka: unknown SCRAM algorithm %q (want SHA256 or SHA512; the value is case-sensitive)", algoName))
	}

	mechanism, err := scram.Mechanism(algo, username, password)
	if err != nil {
		panic(fmt.Sprintf("kafka: create SCRAM mechanism failed (credentials rejected by SASLprep): %v", err))
	}

	return broker.OptionContextWithValue(mechanismKey{}, mechanism)
}

// WithMaxAttempts .
func WithMaxAttempts(cnt int) broker.Option {
	return broker.OptionContextWithValue(maxAttemptsKey{}, cnt)
}

// WithLogger inject info logger
func WithLogger(l kafkaGo.Logger) broker.Option {
	return broker.OptionContextWithValue(loggerKey{}, l)
}

// WithErrorLogger inject error logger
func WithErrorLogger(l kafkaGo.Logger) broker.Option {
	return broker.OptionContextWithValue(errorLoggerKey{}, l)
}

// WithEnableLogger enable info logger
func WithEnableLogger(enable bool) broker.Option {
	return broker.OptionContextWithValue(enableLoggerKey{}, enable)
}

// WithEnableErrorLogger enable error logger
func WithEnableErrorLogger(enable bool) broker.Option {
	return broker.OptionContextWithValue(enableErrorLoggerKey{}, enable)
}

// WithBatchSize 发送批次大小 batch.size
//
//	default：100
func WithBatchSize(size int) broker.Option {
	return broker.OptionContextWithValue(batchSizeKey{}, size)
}

// WithBatchTimeout linger.ms
//
// default：10ms
func WithBatchTimeout(timeout time.Duration) broker.Option {
	return broker.OptionContextWithValue(batchTimeoutKey{}, timeout)
}

// WithBatchBytes
//
// default：1048576 bytes
func WithBatchBytes(by int64) broker.Option {
	return broker.OptionContextWithValue(batchBytesKey{}, by)
}

// WithAsync 异步发送消息 default：false
//
// 异步模式下 WriteMessages 不返回错误（broker 不可达也报成功）且缓冲区无界；
// 需要「丢消息可接受、只求吞吐」时才显式开启。
func WithAsync(enable bool) broker.Option {
	return broker.OptionContextWithValue(asyncKey{}, enable)
}

// WithPublishMaxAttempts .
func WithPublishMaxAttempts(cnt int) broker.Option {
	return broker.OptionContextWithValue(maxAttemptsKey{}, cnt)
}

// WithReadTimeout 读取超时时间 default：10s
func WithReadTimeout(timeout time.Duration) broker.Option {
	return broker.OptionContextWithValue(readTimeoutKey{}, timeout)
}

// WithWriteTimeout 写入超时时间 default：10s
func WithWriteTimeout(timeout time.Duration) broker.Option {
	return broker.OptionContextWithValue(writeTimeoutKey{}, timeout)
}

// WithAllowPublishAutoTopicCreation .
func WithAllowPublishAutoTopicCreation(enable bool) broker.Option {
	return broker.OptionContextWithValue(allowPublishAutoTopicCreationKey{}, enable)
}

// WithCompletion 消息发布完成回调
func WithCompletion(completion func(messages []kafkaGo.Message, err error)) broker.Option {
	return broker.OptionContextWithValue(completionKey{}, completion)
}

///
/// PublishOption
///

type balancerKey struct{}
type balancerValue struct {
	Name       BalancerName
	Consistent bool
	Hasher     hash.Hash32
}

// WithLeastBytesBalancer LeastBytes负载均衡器
func WithLeastBytesBalancer() broker.PublishOption {
	return broker.PublishContextWithValue(balancerKey{},
		&balancerValue{
			Name: LeastBytesBalancer,
		},
	)
}

// WithRoundRobinBalancer RoundRobin负载均衡器，默认均衡器。
func WithRoundRobinBalancer() broker.PublishOption {
	return broker.PublishContextWithValue(balancerKey{},
		&balancerValue{
			Name: RoundRobinBalancer,
		},
	)
}

// WithHashBalancer Hash负载均衡器
func WithHashBalancer(hasher hash.Hash32) broker.PublishOption {
	return broker.PublishContextWithValue(balancerKey{},
		&balancerValue{
			Name:   HashBalancer,
			Hasher: hasher,
		},
	)
}

// WithReferenceHashBalancer ReferenceHash负载均衡器
func WithReferenceHashBalancer(hasher hash.Hash32) broker.PublishOption {
	return broker.PublishContextWithValue(balancerKey{},
		&balancerValue{
			Name:   ReferenceHashBalancer,
			Hasher: hasher,
		},
	)
}

// WithCrc32Balancer CRC32负载均衡器
func WithCrc32Balancer(consistent bool) broker.PublishOption {
	return broker.PublishContextWithValue(balancerKey{},
		&balancerValue{
			Name:       Crc32Balancer,
			Consistent: consistent,
		},
	)
}

// WithMurmur2Balancer Murmur2负载均衡器
func WithMurmur2Balancer(consistent bool) broker.PublishOption {
	return broker.PublishContextWithValue(balancerKey{},
		&balancerValue{
			Name:       Murmur2Balancer,
			Consistent: consistent,
		},
	)
}

///
/// SubscribeOption
///

type autoSubscribeCreateTopicKey struct{}
type autoSubscribeCreateTopicValue struct {
	Topic             string
	NumPartitions     int
	ReplicationFactor int
}

type queueCapacityKey struct{}
type minBytesKey struct{}
type maxBytesKey struct{}
type maxWaitKey struct{}
type readLagIntervalKey struct{}
type heartbeatIntervalKey struct{}
type commitIntervalKey struct{}
type partitionWatchIntervalKey struct{}
type watchPartitionChangesKey struct{}
type sessionTimeoutKey struct{}
type rebalanceTimeoutKey struct{}
type retentionTimeKey struct{}
type startOffsetKey struct{}
type dialerConfigKey struct{}
type dialerTimeoutKey struct{}
type maxAttemptsKey struct{}
type partitionKey struct{}
type readBatchTimeoutKey struct{}
type readBackoffMin struct{}
type readBackoffMax struct{}

type subscribeBatchSizeKey struct{}
type subscribeBatchIntervalKey struct{}

func WithSubscribeAutoCreateTopic(topic string, numPartitions, replicationFactor int) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(autoSubscribeCreateTopicKey{},
		&autoSubscribeCreateTopicValue{
			Topic:             topic,
			NumPartitions:     numPartitions,
			ReplicationFactor: replicationFactor,
		},
	)
}

// WithDialerTimeout .
func WithDialerTimeout(tm time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(dialerTimeoutKey{}, tm)
}

// WithRetries 设置消息发布失败后的重发次数（publish 重建 writer 路径消费
// b.retriesCount）。此前误标 SubscribeOption 且写进订阅选项上下文，而读取
// 侧（Init 的 retriesCountKey）在 broker 选项上下文——声明面与消费面脱节，
// 选项从未生效。
func WithRetries(cnt int) broker.Option {
	return broker.OptionContextWithValue(retriesCountKey{}, cnt)
}

// WithQueueCapacity .
func WithQueueCapacity(cap int) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(queueCapacityKey{}, cap)
}

// WithMinBytes fetch.min.bytes
func WithMinBytes(bytes int) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(minBytesKey{}, bytes)
}

// WithMaxBytes .
func WithMaxBytes(bytes int) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(maxBytesKey{}, bytes)
}

// WithMaxWait fetch.max.wait.ms
func WithMaxWait(time time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(maxWaitKey{}, time)
}

// WithReadLagInterval .
func WithReadLagInterval(interval time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(readLagIntervalKey{}, interval)
}

// WithHeartbeatInterval .
func WithHeartbeatInterval(interval time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(heartbeatIntervalKey{}, interval)
}

// WithCommitInterval .
func WithCommitInterval(interval time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(commitIntervalKey{}, interval)
}

// WithPartitionWatchInterval .
func WithPartitionWatchInterval(interval time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(partitionWatchIntervalKey{}, interval)
}

// WithWatchPartitionChanges .
func WithWatchPartitionChanges(enable bool) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(watchPartitionChangesKey{}, enable)
}

// WithSessionTimeout .
func WithSessionTimeout(timeout time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(sessionTimeoutKey{}, timeout)
}

// WithRebalanceTimeout .
func WithRebalanceTimeout(timeout time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(rebalanceTimeoutKey{}, timeout)
}

// WithRetentionTime .
func WithRetentionTime(time time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(retentionTimeKey{}, time)
}

// WithStartOffset .
func WithStartOffset(offset int64) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(startOffsetKey{}, offset)
}

// WithDialer .
func WithDialer(cfg *kafkaGo.Dialer) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(dialerConfigKey{}, cfg)
}

// WithPartition 指定消费分区。
//
// kafka-go 约束 Partition 与 GroupID 互斥：Subscribe 恒生成 uuid Queue
// （组消费），同用会在 NewReader 处响亮 panic（非静默）。分区直连消费
// 需 Queue 为空的入口，本 broker 当前不提供。
func WithPartition(partition int) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(partitionKey{}, partition)
}

func WithReadBatchTimeout(tm time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(readBatchTimeoutKey{}, tm)
}

func WithReadBackoffMin(tm time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(readBackoffMin{}, tm)
}

func WithReadBackoffMax(tm time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(readBackoffMax{}, tm)
}

func WithSubscribeBatchSize(batchSize int) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(subscribeBatchSizeKey{}, batchSize)
}

func WithSubscribeBatchInterval(batchInterval time.Duration) broker.SubscribeOption {
	return broker.SubscribeContextWithValue(subscribeBatchIntervalKey{}, batchInterval)
}
