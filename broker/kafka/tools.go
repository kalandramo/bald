package kafka

import (
	"errors"
	"fmt"
	"net"
	"strconv"

	kafkaGo "github.com/segmentio/kafka-go"
)

func createConnection(addr string, dialer *kafkaGo.Dialer) (*kafkaGo.Conn, func(), error) {
	// dialer 为 nil 走裸拨号（导出面 CreateTopic 保持原语义）；broker 内部
	// 自动建 topic 必须传 Init 装配的 Dialer（含 SASL/TLS），否则认证集群上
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

// CreateTopic 裸连建 topic（导出能力面：无 broker 装配上下文的直连调用方）。
func CreateTopic(addr string, topic string, numPartitions, replicationFactor int) error {
	return createTopic(addr, topic, numPartitions, replicationFactor, nil)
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
