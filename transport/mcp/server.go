package mcp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/kalandramo/bald/transport"
)

const (
	DefaultMCPServerName    = "MCP Server"
	DefaultMCPServerVersion = "1.0.0"
	DefaultMCPServerAddress = ":8080"
)

// defaultShutdownTimeout 是 Start 取消退出路径的有界停机窗口，与 sse /
// websocket 的 Start 同形：长连接（SSE/Streamable HTTP 会话）不能让取消后的
// 关停无限挂起。
const defaultShutdownTimeout = 10 * time.Second

type Server struct {
	mu      sync.RWMutex
	started atomic.Bool

	baseCtx context.Context
	err     error

	serverName    string
	serverVersion string

	mcpServer *server.MCPServer
	endpoint  *url.URL

	mcpOpts []server.ServerOption
	sseOpts []server.SSEOption

	// middlewares 是 SSE/HTTP 传输层最外层的 HTTP 中间件链
	// （按注册顺序从外到内包裹）。stdio / in-process 不适用。
	middlewares []Middleware

	// prmConfig 非 nil 时，在 SSE / Streamable HTTP 形态下启用 RFC 9728 OAuth
	// 资源元数据端点。
	prmConfig *server.ProtectedResourceMetadataConfig

	serverType ServerType
	serverAddr string

	// 运行期传输句柄：Start 时填充、Stop 时释放（仅 SSE/HTTP 使用）。
	httpSrv          *http.Server
	sseServer        *server.SSEServer
	streamableServer *server.StreamableHTTPServer
	ln               net.Listener

	// lnClosedByStop 标记 listener Close 是否由有序停机流程发起（Stop 或
	// Start 的取消收尾）：Serve 收到的 accept 关闭错误是预期停机形状，
	// 不记入 s.err（外部对 listener 的关闭仍照记——TestServer_HTTPServeError 钉住）。
	// 不用区分的话，Stop 读 s.err 与 serve goroutine 的 setErr 存在调度竞态，
	// TestServer_StopClosesListenOnly 在 CI 上间歇判红即此。
	lnClosedByStop *atomic.Bool

	// done 在服务实际结束（stdio 退出）或 Stop 完成后关闭，
	// 供上层在 CLI 场景判断"客户端已断开、可以退出进程"。
	done     chan struct{}
	doneOnce sync.Once
}

func NewServer(opts ...ServerOption) *Server {
	srv := &Server{
		baseCtx:        context.Background(),
		started:        atomic.Bool{},
		serverType:     ServerTypeStdio,
		serverVersion:  DefaultMCPServerVersion,
		serverName:     DefaultMCPServerName,
		serverAddr:     DefaultMCPServerAddress,
		done:           make(chan struct{}),
		lnClosedByStop: new(atomic.Bool),
	}

	srv.init(opts...)

	return srv
}

func (s *Server) init(opts ...ServerOption) {
	for _, o := range opts {
		o(s)
	}

	switch s.serverType {
	case ServerTypeSSE, ServerTypeHTTP:
		logInfof("MCP server type set to %s, address: %s", s.serverType, s.serverAddr)
	case ServerTypeInProcess:
		logInfo("MCP server type set to IN_PROCESS")
	case ServerTypeStdio:
		logInfo("MCP server type set to STDIO")
	default:
		logWarnf("Unsupported MCP server type: %s, defaulting to STDIO", s.serverType)
		s.serverType = ServerTypeStdio
	}

	// endpoint 只在 Start 绑定成功后由真实 listener 推导（支持 ":0" 动态端口），
	// 因此 Start 之前 Endpoint() 为空——上层可据此区分"未监听"与"已监听"。

	// Create a new MCP server
	s.mcpServer = server.NewMCPServer(s.serverName, s.serverVersion, s.mcpOpts...)
}

func (s *Server) Name() string {
	return KindMCP
}

// Start 按 transport.Server 契约运行 MCP 服务。
//
// 绑定在返回前完成（":0" 动态端口可立即被 Endpoint() 读到）；随后按传输形态
// 与 ctx 类型分流：
//
//   - 可取消 ctx（appkit errgroup / cobramcp 宿主）：stdio 与 SSE/HTTP 都阻塞
//     到 ctx 取消、Serve 正常结束或 Serve 失败。Serve 失败非 nil 返回，
//     errgroup 由此级联停机；
//   - context.Background/TODO（Done()==nil，无取消通道）：SSE/HTTP 在绑定后
//     立即返回，由 Stop 负责收尾——保留既有同步调用方的行为，Serve 的后续
//     错误仍写入 s.err 并经 Stop 返回；stdio 始终阻塞，因为它的进程生命周期
//     由 stdin 决定，没有可等待的取消信号；
//   - in-process 无传输可等，绑定后立即返回。
//
// 无论哪条路径，Start 失败后调用方都应调用 Stop 释放监听资源（appkit 的
// stopAll 已覆盖），与 transport/sse 的既有口径一致。
func (s *Server) Start(ctx context.Context) error {
	s.mu.RLock()
	if s.err != nil {
		e := s.err
		s.mu.RUnlock()
		return e
	}
	s.mu.RUnlock()

	if s.started.Load() {
		logWarn("MCP server already started")
		return nil
	}

	s.baseCtx = ctx

	// serveErr 必须在任何 goroutine 启动前建立：Serve 的非预期退出由此上达
	// Start，而不是只写进 s.err 等 Stop 才读（R-1）。缓冲 1 保证即使调用方
	// 走 Background 兼容路径不接收，goroutine 也不会阻塞泄漏。
	serveErr := make(chan error, 1)

	// SSE/HTTP 同步完成端口绑定（绑定失败即刻返回错误，避免"启动成功但没在听"）；
	// stdio 在后台 goroutine 内阻塞服务，in-process 不启动任何传输。
	// ownedListener 是本函数建的监听器（stdio/in-process 为 nil）。取消退出时必须
	// 在 **Start 返回之前** 关掉它：SSE/HTTP 的 serve goroutine 会在 defer 里关，
	// 但那是异步的，而调用方可能立刻重试同端口（appkit 的启动失败路径正是如此）。
	var ownedListener net.Listener
	var ownedListenerClosedByStop *atomic.Bool

	switch s.serverType {
	case ServerTypeStdio:
		go func() {
			defer s.markDone()
			if err := server.ServeStdio(s.mcpServer); err != nil {
				wrapped := fmt.Errorf("start MCP stdio server: %w", err)
				s.setErr(wrapped)
				serveErr <- wrapped
				return
			}
			serveErr <- nil
		}()

	case ServerTypeSSE, ServerTypeHTTP:
		ln, listenErr := net.Listen("tcp", s.serverAddr)
		if listenErr != nil {
			return fmt.Errorf("mcp: listen on %q: %w", s.serverAddr, listenErr)
		}
		// 每个 listener 独享关闭标记，避免重启清零时影响上一代 Serve 的错误分类。
		closedByStop := new(atomic.Bool)

		var (
			handler    http.Handler
			sse        *server.SSEServer
			streamable *server.StreamableHTTPServer
		)
		if s.serverType == ServerTypeSSE {
			sseOpts := s.sseOpts
			if s.prmConfig != nil {
				sseOpts = append(sseOpts, server.WithSSEProtectedResourceMetadata(*s.prmConfig))
			}
			sse = server.NewSSEServer(s.mcpServer, sseOpts...)
			handler = sse
		} else {
			var streamableOpts []server.StreamableHTTPOption
			if s.prmConfig != nil {
				streamableOpts = append(streamableOpts, server.WithProtectedResourceMetadata(*s.prmConfig))
			}
			streamable = server.NewStreamableHTTPServer(s.mcpServer, streamableOpts...)
			handler = streamable
		}

		// 应用中间件链：从后往前包裹，使注册顺序 = 执行顺序
		// （与 transport/http3 的 Use 一致）。stdio/in-process 无 HTTP 层，不适用。
		for i := len(s.middlewares) - 1; i >= 0; i-- {
			handler = s.middlewares[i](handler)
		}

		httpSrv := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 120 * time.Second}

		s.mu.Lock()
		s.ln = ln
		s.lnClosedByStop = closedByStop
		s.httpSrv = httpSrv
		s.sseServer = sse
		s.streamableServer = streamable
		s.endpoint = endpointFromListener(ln, s.serverAddr)
		s.mu.Unlock()
		ownedListener = ln
		ownedListenerClosedByStop = closedByStop

		go func() {
			// ErrServerClosed：Shutdown 自己触发，预期停机；net.ErrClosed 仅在
			// lnClosedByStop（有序停机流程自己关的）时同为预期——
			// 外部关闭 listener 的 accept 错误照记（TestServer_HTTPServeError）。
			if err := httpSrv.Serve(ln); err != nil &&
				!errors.Is(err, http.ErrServerClosed) &&
				!(errors.Is(err, net.ErrClosed) && closedByStop.Load()) {
				wrapped := fmt.Errorf("serve MCP %s server: %w", s.serverType, err)
				s.setErr(wrapped)
				serveErr <- wrapped
				return
			}
			serveErr <- nil
		}()

	case ServerTypeInProcess:
	}

	s.started.Store(true)

	logInfof("MCP server started, [%s][%s][%s] endpoint=%s",
		s.serverName, s.serverVersion, s.serverType, s.Endpoint())

	if s.serverType == ServerTypeStdio || ctx.Done() != nil {
		select {
		case err := <-serveErr:
			return err
		case <-ctx.Done():
			// 取消即所有权：listener / httpSrv 都是本函数建的，必须由本函数
			// 关掉再返回。
			//
			// 反例（2026-12-13 example 作业级联红）：appkit 的启动失败路径是
			// cancel → stopAll → 等 Start 收敛。Stop 到得比这里的绑定早时，
			// 看到的 started 还是 false，只打一句 already stopped 就返回；本
			// 分支若直接 return nil，监听器就没人关了——同端口的下一次启动
			// （下一个用例）全部 bind: address already in use。判据：
			// TestServer_StopBeforeStartLeavesNoListener。
			stopCtx, cancelStop := context.WithTimeout(context.WithoutCancel(ctx), defaultShutdownTimeout)
			if stopErr := s.Stop(stopCtx); stopErr != nil {
				s.setErr(fmt.Errorf("shutdown MCP server: %w", stopErr))
			}
			// 同步关掉监听器：Shutdown 只置 inShutdown，真正 Close 在 serve
			// goroutine 的 defer 里（异步）。这里显式关，把「Start 返回 ⇒ 端口
			// 已释放」变成可依赖的顺序而不是靠调度；重复 Close 安全
			// （onceCloseListener 吞第二次）。
			if ownedListener != nil {
				ownedListenerClosedByStop.Store(true)
				_ = ownedListener.Close()
			}
			cancelStop()
			// Serve 失败与外部取消可能同时就绪；select 随机取一路时不要
			// 把真实失败吞成"正常停机"（appkit.abortStartup 依赖该错误）。
			select {
			case err := <-serveErr:
				return err
			default:
				return nil
			}
		}
	}
	// Background/TODO 的 SSE/HTTP 兼容口：立即失败仍上达，晚到的失败留给
	// Stop 从 s.err 读取（既有调用方语义不变）。
	select {
	case err := <-serveErr:
		return err
	default:
		return nil
	}
}

func (s *Server) Stop(ctx context.Context) error {
	// CAS 而不是 Load+Store：停机有两条路——appkit 的 stopAll，以及 Start 自己
	// 在 ctx 取消时的收尾（见 Start 的取消分支）。两者可能并发到达，Load+Store
	// 会让两边都通过检查、把关闭动作做两遍。谁先翻牌谁负责，另一个按既有语义
	// 打一句 already stopped 返回。
	if !s.started.CompareAndSwap(true, false) {
		logWarn("MCP server already stopped")
		return nil
	}

	logInfof("MCP server stopping, name: %s", s.serverName)

	s.mu.Lock()
	httpSrv := s.httpSrv
	sseServer := s.sseServer
	streamableServer := s.streamableServer
	ln := s.ln
	closedByStop := s.lnClosedByStop
	s.httpSrv, s.sseServer, s.streamableServer, s.ln = nil, nil, nil, nil
	s.mu.Unlock()

	defer s.markDone()

	// SSE 与 Streamable HTTP 的会话都是长连接，必须先关闭会话再 Shutdown，
	// 否则会一直等到 ctx 超时。
	if sseServer != nil {
		sseServer.CloseSessions()
	}
	if streamableServer != nil {
		streamableServer.CloseSessions(ctx)
	}

	// SSE/HTTP 走优雅停机（等待在途请求，超时由 ctx 控制）；
	// stdio 与 in-process 没有监听资源需要释放。
	if httpSrv != nil {
		if shutdownErr := httpSrv.Shutdown(ctx); shutdownErr != nil {
			s.setErr(fmt.Errorf("shutdown MCP server: %w", shutdownErr))
		}
	} else if ln != nil {
		// listen-only：Stop 自己关 listener——Serve 的 accept 关闭错误由
		// lnClosedByStop 标记豁免（见 Start 的 serve goroutine），Stop 此处
		// 因此确定性返回 s.err 的既有值，不与 goroutine 调度赛跑。
		closedByStop.Store(true)
		_ = ln.Close()
	}

	s.mu.RLock()
	err := s.err
	s.mu.RUnlock()

	if err != nil {
		logError("server stopped with error", err)
	} else {
		logInfo("server stopped.")
	}

	return err
}

func (s *Server) Endpoint() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.endpoint == nil {
		return ""
	}
	return s.endpoint.String()
}

// Done 在服务实际结束（stdio 对端断开）或 Stop 完成后关闭。
// CLI 场景可据此判断"客户端已断开、可以退出进程"。
func (s *Server) Done() <-chan struct{} {
	return s.done
}

func (s *Server) markDone() {
	s.doneOnce.Do(func() { close(s.done) })
}

func (s *Server) RegisterHandler(tool mcp.Tool, handler server.ToolHandlerFunc) error {
	if s.mcpServer == nil {
		return errors.New("mcp server is nil")
	}

	s.mcpServer.AddTool(tool, handler)

	return nil
}

func (s *Server) RegisterHandlerWithJsonString(jsonString string, handler server.ToolHandlerFunc) error {
	if s.mcpServer == nil {
		return errors.New("mcp server is nil")
	}

	tool, err := LoadToolFromJsonString(jsonString)
	if err != nil {
		return err
	}

	return s.RegisterHandler(tool, handler)
}

func (s *Server) RegisterHandlerWithJsonSchema(name, description string, jsonSchemaString string, handler server.ToolHandlerFunc) error {
	if s.mcpServer == nil {
		return errors.New("mcp server is nil")
	}

	raw := toRawMessage(jsonSchemaString)

	tool := mcp.NewToolWithRawSchema(name, description, raw)

	return s.RegisterHandler(tool, handler)
}

// RegisterResource 在底层 MCP 服务端注册一个资源及其读取处理器。
//
// 与 RegisterHandler 一样是对 mcp-go 的薄封装：resources/list 与
// resources/read 的协议帧、能力声明、分页都由 mcp-go 完成，本层不介入
// 资源内容的语义（URI 编解码、MIME 类型与序列化格式由调用方决定）。
//
// 纯增量：不注册任何资源时，initialize 响应中不会声明 resources 能力，
// 客户端行为与本方法引入之前完全一致。
func (s *Server) RegisterResource(resource mcp.Resource, handler server.ResourceHandlerFunc) error {
	if s.mcpServer == nil {
		return errors.New("mcp server is nil")
	}

	s.mcpServer.AddResource(resource, handler)

	return nil
}

// RegisterResourceTemplate adds a parameterized MCP resource.
func (s *Server) RegisterResourceTemplate(template mcp.ResourceTemplate, handler server.ResourceTemplateHandlerFunc) error {
	if s.mcpServer == nil {
		return errors.New("mcp server is nil")
	}
	s.mcpServer.AddResourceTemplate(template, handler)
	return nil
}

// endpointFromListener 由真实 listener 推导 endpoint，":0" 动态端口取系统分配端口。
//
// 通配 host（"" / "0.0.0.0"）必须经 transport.Extract 换成可达 IP——回落
// "localhost" 注册进服务发现后，其他节点解析到的端点不可达（接线审计
// 2026-11-29 D3，grpc/http 主线同走 Extract）。
func endpointFromListener(ln net.Listener, addr string) *url.URL {
	hostPort, err := transport.Extract(addr, ln)
	if err != nil || hostPort == "" {
		hostPort = ln.Addr().String()
	} else if _, port, splitErr := net.SplitHostPort(hostPort); splitErr != nil || port == "" {
		// Extract 契约假定 addr 携带端口；畸形 addr 的产物缺端口，回退
		// listener 实际地址。
		hostPort = ln.Addr().String()
	}
	return &url.URL{Scheme: "http", Host: hostPort}
}

func (s *Server) setErr(err error) {
	if err == nil {
		return
	}
	s.mu.Lock()
	s.err = errors.Join(s.err, err)
	s.mu.Unlock()
}
