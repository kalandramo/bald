// Package sse provides a Server-Sent Events (SSE) server that implements the
// [transport.Server] interface.
//
// SSE is a standard HTTP-based push mechanism: the client opens a long-lived
// HTTP connection and the server pushes text events in a simple
// "field: value\n" wire format. The server supports multiple named streams,
// subscriber management, event replay (via Last-Event-ID), and optional
// authentication.
//
// Since SSE runs over HTTP, this server wraps a standard [http.Server] with a
// [http.ServeMux] and supports the same [Middleware] type as transport/http,
// allowing middleware (recovery, logging, request-id, etc.) to be shared.
//
// Usage:
//
//	import sseServer "github.com/kalandramo/bald/transport/sse"
//
//	srv := sseServer.NewServer(":8080",
//	    sseServer.WithPath("/events"),
//	)
//
//	// Create a named stream.
//	srv.CreateStream("notifications")
//
//	// Publish events.
//	srv.Publish(context.Background(), "notifications", &sseServer.Event{
//	    Data: []byte("hello"),
//	})
//
//	if err := srv.Start(ctx); err != nil { ... }
package sse

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/transport"
)

// KindSSE 是 SSE 传输类型标识。
const KindSSE = "sse"

// defaultShutdownTimeout 是 Start 退出路径（ctx 取消）的有界停机窗口，
// 对齐 cron/asynq 的 defaultShutdownTimeout——长连接不能让优雅停机无限挂起。
const defaultShutdownTimeout = 10 * time.Second

// DefaultBufferSize 是每个流事件通道的默认缓冲大小。
const DefaultBufferSize = 1024

// DefaultEventLogSize 是每个流回放日志默认保留的事件条数。上限避免长连接
// 服务持续发布时事件日志无界增长；更早的事件不再支持 Last-Event-ID 回放。
const DefaultEventLogSize = 1024

// 确保 Server 实现了 wind transport.Server 接口。
var _ transport.Server = (*Server)(nil)

// Middleware 是标准 HTTP 中间件类型。
// 使用类型别名（而非命名类型）使得 transport/http/middleware 下的中间件
// 可以直接传给 SSE server，无需类型转换。
type Middleware = func(http.Handler) http.Handler

// MessagePayload 表示可以被编码为 Event 的任意数据。
type MessagePayload any

// Server 是 SSE 服务器，实现 transport.Server 接口。
type Server struct {
	addr      string
	tlsConfig *tls.Config
	// listener/server 由 Start 写入，Endpoint/Stop 可能并发读取（引擎在
	// server 启动后轮询 Endpoint），故由 stateMu 保护。
	stateMu  sync.RWMutex
	listener net.Listener
	mux      *http.ServeMux
	server   *http.Server

	middlewares []Middleware

	// SSE 配置
	path        string
	streamIdKey string

	headers      map[string]string
	eventTTL     time.Duration
	bufferSize   int
	eventLogSize int

	encodeBase64 bool
	splitData    bool
	autoStream   bool
	autoReplay   bool

	corsAllowOrigin string

	codec encoding.Codec

	subscribeFunc   SubscriberFunction
	unsubscribeFunc SubscriberFunction
	authorizeFunc   AuthorizeFunc
	tokenExtractor  TokenExtractor

	streamMgr *StreamManager
}

// NewServer 创建一个 SSE 服务器实例。
// addr 是监听地址（如 ":8080"）。
func NewServer(addr string, opts ...Option) *Server {
	srv := &Server{
		addr:            addr,
		mux:             http.NewServeMux(),
		path:            "/events",
		streamIdKey:     "stream",
		bufferSize:      DefaultBufferSize,
		eventLogSize:    DefaultEventLogSize,
		corsAllowOrigin: "*",
		autoReplay:      true,
		headers:         map[string]string{},
		tokenExtractor:  DefaultTokenExtractor,
		streamMgr:       NewStreamManager(),
	}
	for _, opt := range opts {
		opt(srv)
	}
	if srv.codec == nil {
		srv.codec = encoding.GetCodec("json")
	}
	// 注册 SSE 处理器到指定路径
	srv.mux.HandleFunc(srv.path, srv.ServeHTTP)
	return srv
}

// Start 启动 SSE 服务器，阻塞直到 ctx 被取消。
func (s *Server) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	if s.tlsConfig != nil {
		ln = tls.NewListener(ln, s.tlsConfig)
	}

	// 应用中间件链
	h := http.Handler(s.mux)
	for i := len(s.middlewares) - 1; i >= 0; i-- {
		h = s.middlewares[i](h)
	}

	httpSrv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 120 * time.Second}
	httpSrv.BaseContext = func(net.Listener) context.Context { return ctx }

	s.stateMu.Lock()
	s.listener = ln
	s.server = httpSrv
	s.stateMu.Unlock()

	log.Info(ctx, "sse server listening", "addr", ln.Addr().String())

	errChan := make(chan error, 1)
	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
			return
		}
		errChan <- nil
	}()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
		s.streamMgr.Clean()
		// 有界停机窗口（对齐 cron/asynq）：长连接此前可让优雅停机无限挂起，
		// 绕过 appkit 的 stopTimeout。ctx 已取消，保留其值换上界窗口。
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultShutdownTimeout)
		defer cancel()
		return httpSrv.Shutdown(stopCtx)
	}
}

// Stop 优雅关闭服务器并清理所有流。
func (s *Server) Stop(ctx context.Context) error {
	s.streamMgr.Clean()
	s.stateMu.RLock()
	httpSrv := s.server
	s.stateMu.RUnlock()
	if httpSrv == nil {
		return nil
	}
	return httpSrv.Shutdown(ctx)
}

// Endpoint 返回服务器的访问地址。
//
// 通配 host（"" / "0.0.0.0"）必须经 transport.Extract 换成可达 IP——回落
// "localhost" 注册进注册中心后，其他节点解析到的端点不可达（接线审计
// 2026-11-29 D3，grpc/http 主线同走 Extract）。
func (s *Server) Endpoint() string {
	scheme := "http"
	if s.tlsConfig != nil {
		scheme = "https"
	}
	s.stateMu.RLock()
	ln := s.listener
	s.stateMu.RUnlock()
	hostPort, err := transport.Extract(s.addr, ln)
	if err != nil || !hasPort(hostPort) {
		// 畸形 addr（Extract 契约假定携带端口）或缺可达 IP：退 listener 实际
		// 地址；未启动则原样返回。
		if ln != nil {
			return scheme + "://" + ln.Addr().String()
		}
		return scheme + "://" + s.addr
	}
	return scheme + "://" + hostPort
}

// hasPort 判断 host:port 产物携带非空端口（Extract 对无端口 addr 的产物缺端口）。
func hasPort(hostPort string) bool {
	_, port, err := net.SplitHostPort(hostPort)
	return err == nil && port != ""
}

// Addr 返回配置的监听地址。
func (s *Server) Addr() string { return s.addr }

// HandleFunc 注册普通 HTTP 处理器到指定路径。
func (s *Server) HandleFunc(path string, h http.HandlerFunc) {
	s.mux.HandleFunc(path, h)
}

// Use 注册全局中间件，对所有路由生效。
// 必须在 Start 之前调用。
func (s *Server) Use(middlewares ...Middleware) {
	s.middlewares = append(s.middlewares, middlewares...)
}

// ---------------------------------------------------------------------------
// Stream 管理
// ---------------------------------------------------------------------------

// CreateStream 创建一个新流，如果已存在则返回已有流。
func (s *Server) CreateStream(streamId StreamID) *Stream {
	stream := s.streamMgr.Get(streamId)
	if stream != nil {
		return stream
	}

	stream = s.createStream(streamId)
	s.streamMgr.Add(stream)
	return stream
}

// RemoveStream 关闭并移除指定流。
func (s *Server) RemoveStream(streamId StreamID) {
	s.streamMgr.RemoveWithID(streamId)
}

// GetStream 返回指定 ID 的流，不存在返回 nil。
func (s *Server) GetStream(streamId StreamID) *Stream {
	return s.streamMgr.Get(streamId)
}

// StreamCount 返回当前活跃流的数量。
func (s *Server) StreamCount() int {
	return s.streamMgr.Count()
}

func (s *Server) createStream(streamId StreamID) *Stream {
	stream := newStream(streamId, s.bufferSize, s.eventLogSize, s.autoReplay, s.autoStream, s.subscribeFunc, s.unsubscribeFunc)
	stream.run()
	return stream
}

// ---------------------------------------------------------------------------
// 事件发布
// ---------------------------------------------------------------------------

// Publish 向指定流推送一个事件。如果流不存在则忽略。
func (s *Server) Publish(_ context.Context, streamId StreamID, event *Event) {
	stream := s.streamMgr.Get(streamId)
	if stream == nil {
		return
	}

	select {
	case <-stream.quit:
	case stream.event <- s.process(event.clone()):
	}
}

// TryPublish 尝试向指定流推送事件，不阻塞。成功返回 true。
func (s *Server) TryPublish(_ context.Context, streamId StreamID, event *Event) bool {
	stream := s.streamMgr.Get(streamId)
	if stream == nil {
		return false
	}

	select {
	case stream.event <- s.process(event.clone()):
		return true
	default:
		return false
	}
}

// PublishData 将任意数据编码为 Event 并发布到指定流。
func (s *Server) PublishData(ctx context.Context, streamId StreamID, data MessagePayload) error {
	event, err := s.marshalEvent(data)
	if err != nil {
		return err
	}
	s.Publish(ctx, streamId, event)
	return nil
}

// PublishDataWithEventName 编码数据，设置事件名，并发布到指定流。
func (s *Server) PublishDataWithEventName(ctx context.Context, streamId StreamID, eventName string, data MessagePayload) error {
	return s.PublishDataWithMeta(ctx, streamId, data, WithEventName(eventName))
}

// PublishDataWithMeta 编码数据，应用元数据选项，并发布到指定流。
func (s *Server) PublishDataWithMeta(ctx context.Context, streamId StreamID, data MessagePayload, opts ...EventMetaOption) error {
	event, err := s.marshalEvent(data)
	if err != nil {
		return err
	}
	for _, o := range opts {
		o(event)
	}
	s.Publish(ctx, streamId, event)
	return nil
}

// Notify 向所有流广播一个事件。
func (s *Server) Notify(_ context.Context, event *Event) {
	s.streamMgr.Range(func(stream *Stream) {
		if stream == nil {
			return
		}
		select {
		case <-stream.quit:
		case stream.event <- s.process(event.clone()):
		}
	})
}

// NotifyData 编码数据并向所有流广播。
func (s *Server) NotifyData(ctx context.Context, data MessagePayload) error {
	event, err := s.marshalEvent(data)
	if err != nil {
		return err
	}
	s.Notify(ctx, event)
	return nil
}

// NotifyDataWithEventName 编码数据，设置事件名，并向所有流广播。
func (s *Server) NotifyDataWithEventName(ctx context.Context, eventName string, data MessagePayload) error {
	return s.NotifyDataWithMeta(ctx, data, WithEventName(eventName))
}

// NotifyDataWithMeta 编码数据，应用元数据选项，并向所有流广播。
func (s *Server) NotifyDataWithMeta(ctx context.Context, data MessagePayload, opts ...EventMetaOption) error {
	event, err := s.marshalEvent(data)
	if err != nil {
		return err
	}
	for _, o := range opts {
		o(event)
	}
	s.Notify(ctx, event)
	return nil
}

// ---------------------------------------------------------------------------
// 内部方法
// ---------------------------------------------------------------------------

// process 在事件投递前应用服务器端的转换。
func (s *Server) process(event *Event) *Event {
	if s.encodeBase64 {
		event.encodeBase64()
	}
	return event
}

// marshalEvent 将任意 payload 转换为 Event。
func (s *Server) marshalEvent(data MessagePayload) (*Event, error) {
	event := &Event{}
	if data != nil {
		if s.codec == nil {
			return nil, fmt.Errorf("sse: codec is nil (nothing registered); register one via encoding.MustRegister, e.g. encoding.MustRegister(json.New())")
		}
		var err error
		event.Data, err = s.codec.Marshal(data)
		if err != nil {
			return nil, err
		}
	}
	return event, nil
}
