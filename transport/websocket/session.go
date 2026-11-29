package websocket

import (
	"context"
	"net/url"
	"sync"
	"time"

	ws "github.com/gorilla/websocket"

	"github.com/google/uuid"
	"github.com/kalandramo/bald/log"
)

// channelBufSize 是每个 session 发送通道的默认缓冲大小。
var channelBufSize = 256

// defaultSendTimeout 是慢客户端发送超时的默认值：缓冲满且写泵在该窗口内未
// 消化（TCP 背压），会话按慢客户端踢除。健康客户端写入是微秒级，不受影响。
const defaultSendTimeout = 10 * time.Second

// 读路径心跳接线默认值（接线审计 2026-11-29 D4）：对端半开（断网、NAT 静默
// 丢链）时 ReadMessage 此前永久阻塞，每条死连接泄漏 2 goroutine + send chan
// + 会话条目。
const (
	// defaultPingInterval 是写泵的周期 Ping 间隔。
	defaultPingInterval = 30 * time.Second
	// defaultReadWait 是读 deadline：窗口内既无 Pong 也无任何读事件即判死。
	// 取两次允许错过的心跳 + 余量。
	defaultReadWait = 70 * time.Second
)

// SessionID 唯一标识一个 WebSocket 会话。
type SessionID string

// SessionHooks 定义了 Session 与上层 Server 交互所需的回调接口。
type SessionHooks interface {
	// removeSession 从服务器中注销会话。
	removeSession(*Session)
	// handleSocketRawData 处理从 socket 接收到的原始数据。
	handleSocketRawData(SessionID, []byte) error
	// getPayloadType 返回当前服务器的载荷类型（二进制或文本）。
	getPayloadType() PayloadType
}

// Session 封装单个 WebSocket 连接的生命周期。
type Session struct {
	id SessionID

	conn    *ws.Conn
	queries url.Values

	send chan []byte

	hooks SessionHooks

	// sendTimeout 是慢客户端发送超时：由 Server 装配（WithSendTimeout），
	// 会话创建后由 wsHandler 注入。<=0 视为使用 defaultSendTimeout。
	sendTimeout time.Duration

	lastReadMessageTime  time.Time
	lastWriteMessageTime time.Time

	connMu     sync.RWMutex
	done       chan struct{}
	listenOnce sync.Once
	closeOnce  sync.Once
	wg         sync.WaitGroup
}

// NewSession 创建一个 WebSocket 会话实例。
func NewSession(hooks SessionHooks, conn *ws.Conn, vars url.Values) *Session {
	if conn == nil {
		panic("conn cannot be nil")
	}

	// 心跳接线：读 deadline 由 Pong 与任何成功读刷新（见 readPump），写泵
	// 周期 Ping 提供续期事件并探测半开链路。
	_ = conn.SetReadDeadline(time.Now().Add(defaultReadWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(defaultReadWait))
	})

	return &Session{
		id:      SessionID(uuid.New().String()),
		conn:    conn,
		queries: vars,
		send:    make(chan []byte, channelBufSize),
		hooks:   hooks,
		done:    make(chan struct{}),
	}
}

// Conn 返回底层 WebSocket 连接。
func (s *Session) Conn() *ws.Conn {
	s.connMu.RLock()
	defer s.connMu.RUnlock()
	return s.conn
}

// Queries 返回连接请求的查询参数。
func (s *Session) Queries() url.Values {
	return s.queries
}

// SessionID 返回会话 ID。
func (s *Session) SessionID() SessionID {
	return s.id
}

// SendMessage 将消息加入发送队列。缓冲有空位时零开销直达；缓冲满（慢客户端
// TCP 背压卡住写泵）时进入发送超时路径——sendTimeout 内仍未入队即按慢客户端
// 关闭会话并从服务器注销。此前这里是 select{done,send} 无界阻塞：一个卡死的
// 客户端会把 Broadcast 与调用方 goroutine 一起挂死（sse 的 trySend 踢除范式
// 的 websocket 对应实现）。
func (s *Session) SendMessage(message []byte) {
	select {
	case <-s.done:
		return
	case s.send <- message:
		return
	default:
	}

	timeout := s.sendTimeout
	if timeout <= 0 {
		timeout = defaultSendTimeout
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-s.done:
		return
	case s.send <- message:
	case <-timer.C:
		log.Warn(context.Background(), "websocket slow client kicked",
			"session", string(s.id), "timeout", timeout.String())
		s.Close()
	}
}

// Close 关闭会话并注销。仅执行一次。
func (s *Session) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
		s.closeConnect()

		if s.hooks != nil {
			s.hooks.removeSession(s)
		}
	})
}

// Listen 启动读写 goroutine。仅执行一次。
func (s *Session) Listen() {
	s.listenOnce.Do(func() {
		s.wg.Add(2)
		go s.writePump()
		go s.readPump()
	})
}

// Wait 等待读写 goroutine 结束。
func (s *Session) Wait() {
	s.wg.Wait()
}

func (s *Session) closeConnect() {
	s.connMu.Lock()
	conn := s.conn
	s.conn = nil
	s.connMu.Unlock()

	if conn != nil {
		if err := conn.Close(); err != nil {
			log.Error(context.Background(), "websocket disconnect failed", "error", err.Error())
		}
	}
}

func (s *Session) sendPongMessage(message string) error {
	s.connMu.RLock()
	conn := s.conn
	s.connMu.RUnlock()
	if conn == nil {
		return nil
	}
	return conn.WriteMessage(ws.PongMessage, []byte(message))
}

func (s *Session) sendTextMessage(message string) error {
	s.connMu.RLock()
	conn := s.conn
	s.connMu.RUnlock()
	if conn == nil {
		return nil
	}
	return conn.WriteMessage(ws.TextMessage, []byte(message))
}

func (s *Session) sendBinaryMessage(message []byte) error {
	s.connMu.RLock()
	conn := s.conn
	s.connMu.RUnlock()
	if conn == nil {
		return nil
	}
	return conn.WriteMessage(ws.BinaryMessage, message)
}

func (s *Session) writePump() {
	defer s.wg.Done()
	defer s.Close()

	// 周期 Ping：给对端的读 deadline 提供续期事件并探测半开链路。所有写都
	// 在本 goroutine 串行（gorilla 连接不支持并发写）。
	ticker := time.NewTicker(defaultPingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.done:
			return

		case msg := <-s.send:
			s.lastWriteMessageTime = time.Now()

			var err error
			switch s.hooks.getPayloadType() {
			case PayloadTypeBinary:
				if err = s.sendBinaryMessage(msg); err != nil {
					log.Error(context.Background(), "websocket write binary message failed", "error", err)
					return
				}

			case PayloadTypeText:
				if err = s.sendTextMessage(string(msg)); err != nil {
					log.Error(context.Background(), "websocket write text message failed", "error", err)
					return
				}
			}

		case <-ticker.C:
			conn := s.Conn()
			if conn == nil {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(defaultReadWait))
			if err := conn.WriteMessage(ws.PingMessage, nil); err != nil {
				log.Error(context.Background(), "websocket ping failed", "error", err)
				return
			}
		}
	}
}

func (s *Session) readPump() {
	defer s.wg.Done()
	defer s.Close()

	for {
		select {
		case <-s.done:
			return
		default:
		}

		conn := s.Conn()
		if conn == nil {
			return
		}

		messageType, data, err := conn.ReadMessage()
		if err != nil {
			if ws.IsUnexpectedCloseError(err, ws.CloseNormalClosure, ws.CloseGoingAway, ws.CloseAbnormalClosure) {
				log.Error(context.Background(), "websocket read message failed", "error", err)
			}
			return
		}

		// 活跃数据流同样续期读 deadline：只靠 Pong 刷新会误杀「持续收数据但
		// 不回 Pong」的客户端。
		_ = conn.SetReadDeadline(time.Now().Add(defaultReadWait))

		s.lastReadMessageTime = time.Now()

		switch messageType {
		case ws.CloseMessage:
			return //cov:excl gorilla ReadMessage 只返回 Text/Binary 数据帧；Close 控制帧由库内部转成 ReadMessage 错误，此 case 不可达

		case ws.BinaryMessage:
			_ = s.hooks.handleSocketRawData(s.SessionID(), data)

		case ws.TextMessage:
			_ = s.hooks.handleSocketRawData(s.SessionID(), data)

		case ws.PingMessage: //cov:excl 同上，Ping 控制帧由库自动回 Pong，ReadMessage 永不返回 PingMessage
			if err = s.sendPongMessage(""); err != nil { //cov:excl ping case 不可达
				log.Error(context.Background(), "websocket write pong message failed", "error", err) //cov:excl ping case 不可达
				return
			}

		case ws.PongMessage:
			// no-op
		}
	}
}
