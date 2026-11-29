package kafka

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	kafkaGo "github.com/segmentio/kafka-go"
)

// defaultCreateTopicDialTimeout 是导出面 CreateTopic 裸连路径的拨号/请求超时
// 地板（J3：出站客户端必须设默认超时——「随调用方 ctx」不等于安全）。
const defaultCreateTopicDialTimeout = 10 * time.Second

func createConnection(addr string, dialer *kafkaGo.Dialer) (*kafkaGo.Conn, func(), error) {
	// dialer 为 nil 走裸拨号（无 SASL/TLS 的裸连，仅限本地/无认证集群）；broker
	// 内部自动建 topic 必须传 Init 装配的 Dialer（含 SASL/TLS），否则认证集群上
	// CreateTopics 裸连必失败。
	var conn *kafkaGo.Conn
	var err error
	if dialer != nil {
		conn, err = dialer.Dial("tcp", addr)
	} else {
		conn, err = kafkaGo.Dial("tcp", addr)
	}
	if err != nil {
		logErrorf("create kafka connection failed: %s", err.Error())
		return nil, nil, err
	}

	controller, err := conn.Controller()
	if err != nil {
		logErrorf("create kafka controller failed: %s", err.Error())
		return nil, nil, err
	}

	controllerAddr := net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port))
	var controllerConn *kafkaGo.Conn
	if dialer != nil {
		controllerConn, err = dialer.Dial("tcp", controllerAddr)
	} else {
		controllerConn, err = kafkaGo.Dial("tcp", controllerAddr)
	}
	if err != nil {
		logErrorf("create kafka controller connection failed: %s", err.Error())
		return nil, nil, err
	}

	return controllerConn, func() {
		if err = conn.Close(); err != nil {
			logErrorf("failed to close kafka connection: %v", err)
		}
		if err = controllerConn.Close(); err != nil {
			logErrorf("failed to close kafka controller connection: %v", err)
		}
	}, nil
}

// CreateTopic 建 topic（导出能力面：无 broker 装配上下文的直连调用方）。
// 破坏性变更（2026-11）：签名补 ctx 首参并加默认拨号超时——此前裸 Dial 无超时
// 上限（J3）。kafka-go 的 Dial/CreateTopics 不接 ctx，取消语义由等待侧 select
// 兑现；后台连接受 defaultCreateTopicDialTimeout 约束自灭。SASL/TLS 集群不要走
// 本函数裸连——用 WithSubscribeAutoCreateTopic 走 Init 装配的 Dialer。
func CreateTopic(ctx context.Context, addr string, topic string, numPartitions, replicationFactor int) error {
	errCh := make(chan error, 1)
	go func() {
		// dialer 只带超时、不带 SASL/TLS：保持导出面裸拨号语义，同时补上
		// J3 默认超时（此前 nil dialer 的裸 Dial 无超时上限）。
		errCh <- createTopic(addr, topic, numPartitions, replicationFactor,
			&kafkaGo.Dialer{Timeout: defaultCreateTopicDialTimeout})
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// createTopic 带 dialer 建 topic；broker 的 Subscribe 自动建 topic 路径传
// readerConfig.Dialer，使 SASL/TLS 贯通。
func createTopic(addr string, topic string, numPartitions, replicationFactor int, dialer *kafkaGo.Dialer) error {
	conn, cleanFunc, err := createConnection(addr, dialer)
	if err != nil {
		return fmt.Errorf("create kafka connection failed: %w", err)
	}
	defer cleanFunc()

	err = conn.CreateTopics(kafkaGo.TopicConfig{
		Topic:             topic,
		NumPartitions:     numPartitions,
		ReplicationFactor: replicationFactor,
	})
	if err != nil && errors.Is(err, kafkaGo.TopicAlreadyExists) {
		return nil
	}

	return err
}
