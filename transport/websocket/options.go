package websocket

import (
	"crypto/tls"

	"github.com/kalandramo/bald/bconf/tlsconf"
	"net/http"
	"time"

	"github.com/kalandramo/bald/encoding"
)

// Option 是 WebSocket 服务器的配置选项。
type Option func(*Server)

// WithTLSConfig 设置 TLS 配置，启用 WSS（WebSocket Secure）。
func WithTLSConfig(c *tls.Config) Option {
	return func(s *Server) { s.tlsConfig = c }
}

// WithTLS 从证书和私钥文件加载 TLS 配置，启用 WSS。
// 装载统一走 bconf/tlsconf（与契约面共用同一安全基线）；失败 fail-fast——
// Option 无错误返回通道，声明了却静默不生效是最坏结果。
func WithTLS(certFile, keyFile string) Option {
	return func(s *Server) {
		c, err := tlsconf.Files(certFile, keyFile)
		if err != nil {
			panic("websocket: tlsconf.Files: " + err.Error())
		}
		s.tlsConfig = c
	}
}

// WithMiddleware 通过选项设置中间件，允许在创建 Server 时直接传入中间件。
func WithMiddleware(middlewares ...Middleware) Option {
	return func(s *Server) { s.middlewares = append(s.middlewares, middlewares...) }
}

// WithPath 设置 WebSocket 的 HTTP 路由路径（默认 "/ws"）。
func WithPath(path string) Option {
	return func(s *Server) {
		if path != "" {
			s.path = path
		}
	}
}

// WithReadBufferSize 设置 WebSocket 读取缓冲区大小。
func WithReadBufferSize(size int) Option {
	return func(s *Server) {
		s.upgrader.ReadBufferSize = size
	}
}

// WithWriteBufferSize 设置 WebSocket 写入缓冲区大小。
func WithWriteBufferSize(size int) Option {
	return func(s *Server) {
		s.upgrader.WriteBufferSize = size
	}
}

// WithCheckOrigin 设置 Origin 检查函数，仅允许指定域名的连接。
func WithCheckOrigin(domain string) Option {
	return func(s *Server) {
		s.upgrader.CheckOrigin = func(r *http.Request) bool {
			return r.Header.Get("Origin") == domain
		}
	}
}

// WithEnableCompression 启用或禁用 WebSocket 压缩。
func WithEnableCompression(enable bool) Option {
	return func(s *Server) {
		s.upgrader.EnableCompression = enable
	}
}

// WithHandshakeTimeout 设置 WebSocket 握手超时时间。
func WithHandshakeTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.upgrader.HandshakeTimeout = timeout
	}
}

// WithChannelBufferSize 设置每个会话发送通道的缓冲大小。
func WithChannelBufferSize(size int) Option {
	return func(_ *Server) {
		channelBufSize = size
	}
}

// WithPayloadType 设置消息载荷类型（二进制或文本）。
func WithPayloadType(payloadType PayloadType) Option {
	return func(s *Server) {
		s.payloadType = payloadType
	}
}

// WithCodecInstance 直接设编解码器实例，不经名称查表（ADR-0004 一期）。
//
// 与 [WithCodec] 互补：名称→实例的解析归调用方（典型为段装配层按 App 作用域
// 注册表解析），本 Option 只接收结果。nil 实例与「未注册」同语义——随后
// fail-fast，不静默回落。
func WithCodecInstance(c encoding.Codec) Option {
	return func(s *Server) {
		s.codec = c
	}
}

// WithCodec 设置编解码器名称（如 "json"、"proto" 等）。
// codec 会通过 encoding.GetCodec(name) 获取。
func WithCodec(name string) Option {
	return func(s *Server) {
		if name != "" {
			s.codec = encoding.GetCodec(name)
		}
	}
}

// WithInjectTokenToQuery 配置是否将 Sec-WebSocket-Protocol 中的 token
// 注入到查询参数中。
func WithInjectTokenToQuery(enable bool, tokenKey string) Option {
	return func(s *Server) {
		s.injectToken = enable
		s.tokenKey = tokenKey
	}
}

// WithMessageMarshaler 设置自定义的消息序列化函数。
func WithMessageMarshaler(m NetPacketMarshaler) Option {
	return func(s *Server) {
		s.netPacketMarshaler = m
	}
}

// WithMessageUnmarshaler 设置自定义的消息反序列化函数。
func WithMessageUnmarshaler(m NetPacketUnmarshaler) Option {
	return func(s *Server) {
		s.netPacketUnmarshaler = m
	}
}

// WithSendTimeout 设置慢客户端发送超时：发送缓冲满且写泵在该窗口内未消化
// （TCP 背压）时，该会话被按慢客户端关闭并从服务器注销——一个卡死的客户端
// 不再能把 Broadcast 与调用方 goroutine 挂死。默认 10s；d<=0 构造期 panic
// （与 WithTLS 的构造期 fail-fast 同款）。
func WithSendTimeout(d time.Duration) Option {
	return func(s *Server) {
		if d <= 0 {
			panic("websocket: send timeout must be positive")
		}
		s.sendTimeout = d
	}
}

// WithSocketConnectHandler 设置连接建立/断开时的回调函数。
func WithSocketConnectHandler(h SocketConnectHandler) Option {
	return func(s *Server) {
		s.socketConnectHandler = h
	}
}

// WithSocketRawDataHandler 设置自定义的原始数据处理函数。
// 设置后将绕过默认的类型分发逻辑。
func WithSocketRawDataHandler(h SocketRawDataHandler) Option {
	return func(s *Server) {
		if h != nil {
			s.socketRawDataHandler = h
		}
	}
}
