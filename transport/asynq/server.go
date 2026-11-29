// Package asynq provides an async task queue server based on [hibiken/asynq]
// that implements the [transport.Server] interface.
//
// Asynq uses Redis as its backend and supports:
//   - Task enqueue with retry, timeout, scheduling (ProcessIn/ProcessAt)
//   - Task handler registration with type-based dispatch
//   - Periodic (cron) tasks via a built-in scheduler
//   - Result inspection (wait for completion)
//   - Redis single-node, cluster, and sentinel modes
//
// The server wraps asynq.Server + asynq.Scheduler + asynq.Client into a single
// lifecycle managed by Start/Stop, making it compatible with [wind.App].
//
// Usage:
//
//	import asynqServer "github.com/kalandramo/bald/transport/asynq"
//
//	srv := asynqServer.NewServer(
//	    asynqServer.WithRedisURI("redis://127.0.0.1:6379"),
//	)
//
//	// Register a typed handler.
//	asynqServer.RegisterSubscriber(srv, "email:send", func(taskType string, msg *EmailPayload) error {
//	    // send email...
//	    return nil
//	})
//
//	// Enqueue a task.
//	srv.NewTask("email:send", &EmailPayload{To: "user@example.com"})
//
//	if err := srv.Start(ctx); err != nil { ... }
package asynq

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hibiken/asynq"

	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/transport"
)

// KindAsynq 是 Asynq 传输类型标识。
const KindAsynq = "asynq"

// 确保 Server 实现了 wind transport.Server 接口。
var _ transport.Server = (*Server)(nil)

const (
	defaultConcurrency = 20
)

// ---------------------------------------------------------------------------
// Server
// ---------------------------------------------------------------------------

// Server 是基于 asynq 的异步任务队列服务器，实现 transport.Server 接口。
// 它集成了 asynq.Server（消费者）、asynq.Client（生产者）、asynq.Scheduler（定时任务）
// 和 asynq.Inspector（任务巡检）于一体。
type Server struct {
	mu sync.Mutex

	started atomic.Bool
	// stopping 是一次性闸门：置位后不再复位（见 shutdown 里的说明），
	// 因为 stopDone 也不重建——这台机器停机后就地报废。
	stopping atomic.Bool

	// stopDone 在首次停机完成后关闭，供并发调用方等待停机结束。
	stopDone chan struct{}
	stopErr  error

	server    *asynq.Server
	client    *asynq.Client
	scheduler *asynq.Scheduler
	inspector *asynq.Inspector

	serverEnabled    bool
	clientEnabled    bool
	schedulerEnabled bool

	mux           *asynq.ServeMux
	asynqConfig   asynq.Config
	redisConnOpt  asynq.RedisConnOpt
	schedulerOpts *asynq.SchedulerOpts

	// Redis connection parameters
	addresses        []string
	username         *string
	password         *string
	db               *int32
	poolSize         *int32
	dialTimeout      *time.Duration
	readTimeout      *time.Duration
	writeTimeout     *time.Duration
	tlsConfig        *tls.Config
	maxRedirects     *int32
	masterName       *string
	sentinelUsername *string
	sentinelPassword *string
	network          *string

	gracefullyShutdown bool

	codec encoding.Codec

	entryIDs    map[string]string
	mtxEntryIDs sync.RWMutex

	typeNameMap sync.Map
}

// NewServer 创建一个 Asynq 服务器实例。
func NewServer(opts ...Option) *Server {
	srv := &Server{
		redisConnOpt: newRedisClientOpt(),
		asynqConfig: asynq.Config{
			Concurrency: defaultConcurrency,
			// 默认 ErrorHandler——把 asynq 的静默失败提升为显式日志。
			// 关键场景：消费无对应处理器的任务类型时，asynq 抛
			// ErrHandlerNotFound 且默认不打印 → 表现为「注册成功但永不执行、
			// 无任何输出」。此处至少留下可观测痕迹。
			// 仅加可观测性，不改变任务是否触发：类型定义可先于处理器存在
			// 是刻意的设计张力。
			ErrorHandler: asynq.ErrorHandlerFunc(defaultErrorHandler),
		},
		schedulerOpts: &asynq.SchedulerOpts{},
		mux:           asynq.NewServeMux(),

		codec: encoding.GetCodec("json"),

		entryIDs:    make(map[string]string),
		mtxEntryIDs: sync.RWMutex{},

		stopDone: make(chan struct{}),

		serverEnabled:    true,
		clientEnabled:    true,
		schedulerEnabled: true,
	}

	srv.init(opts...)

	return srv
}

// defaultErrorHandler 是 NewServer 装配的默认 asynq.ErrorHandler。
//
// 旁路语义：绝不 panic、绝不吞掉之后的处理（与审计/效应撤销同一纪律）。
// 业务可用 [WithErrorHandler] 覆盖它（覆盖优先——init 在 NewServer 之后跑）。
func defaultErrorHandler(_ context.Context, task *asynq.Task, err error) {
	typeName := "<nil>"
	if task != nil {
		typeName = task.Type()
	}
	if errors.Is(err, asynq.ErrHandlerNotFound) {
		// 最高价值的告警：注册了任务却无人消费（错误可排查性最低的场景）。
		log.Warn(context.Background(), "asynq no handler registered for task type, task will NOT be processed",
			"type", typeName, "hint", "register one via RegisterSubscriber / RegisterSubscriberWithCtx")
		return
	}
	if err != nil {
		log.Error(context.Background(), "asynq task processing failed", "error", err, "type", typeName)
	}
}

func (s *Server) init(opts ...Option) {
	for _, o := range opts {
		o(s)
	}

	s.applyRedisOptions()

	if err := s.createAsynqServer(); err != nil {
		log.Error(context.Background(), "asynq create server failed", "error", err)
	}
	if err := s.createAsynqClient(); err != nil {
		log.Error(context.Background(), "asynq create client failed", "error", err)
	}
	if err := s.createAsynqScheduler(); err != nil {
		log.Error(context.Background(), "asynq create scheduler failed", "error", err)
	}
}

// applyRedisOptions applies the stored Redis connection parameters to the
// redisConnOpt based on its concrete type.
func (s *Server) applyRedisOptions() {
	switch v := s.redisConnOpt.(type) {
	case *asynq.RedisClientOpt:
		s.updateRedisClientOpt(v)
	case asynq.RedisClientOpt:
		s.updateRedisClientOpt(&v)
	case *asynq.RedisClusterClientOpt:
		s.updateRedisClusterClientOpt(v)
	case asynq.RedisClusterClientOpt:
		s.updateRedisClusterClientOpt(&v)
	case *asynq.RedisFailoverClientOpt:
		s.updateRedisFailoverClientOpt(v)
	case asynq.RedisFailoverClientOpt:
		s.updateRedisFailoverClientOpt(&v)
	}
}

func (s *Server) updateRedisClientOpt(opt *asynq.RedisClientOpt) {
	if s.username != nil {
		opt.Username = *s.username
	}
	if s.password != nil {
		opt.Password = *s.password
	}
	if s.db != nil {
		opt.DB = int(*s.db)
	}
	if len(s.addresses) > 0 {
		opt.Addr = s.addresses[0]
	}
	if s.poolSize != nil {
		opt.PoolSize = int(*s.poolSize)
	}
	if s.dialTimeout != nil {
		opt.DialTimeout = *s.dialTimeout
	}
	if s.readTimeout != nil {
		opt.ReadTimeout = *s.readTimeout
	}
	if s.writeTimeout != nil {
		opt.WriteTimeout = *s.writeTimeout
	}
	if s.tlsConfig != nil {
		opt.TLSConfig = s.tlsConfig
	}
	if s.network != nil {
		opt.Network = *s.network
	}
}

func (s *Server) updateRedisClusterClientOpt(opt *asynq.RedisClusterClientOpt) {
	if s.username != nil {
		opt.Username = *s.username
	}
	if s.password != nil {
		opt.Password = *s.password
	}
	if len(s.addresses) > 0 {
		opt.Addrs = s.addresses
	}
	if s.dialTimeout != nil {
		opt.DialTimeout = *s.dialTimeout
	}
	if s.readTimeout != nil {
		opt.ReadTimeout = *s.readTimeout
	}
	if s.writeTimeout != nil {
		opt.WriteTimeout = *s.writeTimeout
	}
	if s.tlsConfig != nil {
		opt.TLSConfig = s.tlsConfig
	}
	if s.maxRedirects != nil {
		opt.MaxRedirects = int(*s.maxRedirects)
	}
}

func (s *Server) updateRedisFailoverClientOpt(opt *asynq.RedisFailoverClientOpt) {
	if s.username != nil {
		opt.Username = *s.username
	}
	if s.password != nil {
		opt.Password = *s.password
	}
	if s.db != nil {
		opt.DB = int(*s.db)
	}
	if len(s.addresses) > 0 {
		opt.SentinelAddrs = s.addresses
	}
	if s.poolSize != nil {
		opt.PoolSize = int(*s.poolSize)
	}
	if s.dialTimeout != nil {
		opt.DialTimeout = *s.dialTimeout
	}
	if s.readTimeout != nil {
		opt.ReadTimeout = *s.readTimeout
	}
	if s.writeTimeout != nil {
		opt.WriteTimeout = *s.writeTimeout
	}
	if s.tlsConfig != nil {
		opt.TLSConfig = s.tlsConfig
	}
	if s.masterName != nil {
		opt.MasterName = *s.masterName
	}
	if s.sentinelUsername != nil {
		opt.SentinelUsername = *s.sentinelUsername
	}
	if s.sentinelPassword != nil {
		opt.SentinelPassword = *s.sentinelPassword
	}
}

// ---------------------------------------------------------------------------
// transport.Server 实现
// ---------------------------------------------------------------------------

// defaultShutdownTimeout 是 Start 因 ctx 取消触发的停机窗口默认值
// （asynq.Config.ShutdownTimeout 未设置时使用）。
// 与 appkit 默认 stopTimeout 对齐，避免停机拖过引擎的停机预算。
const defaultShutdownTimeout = 10 * time.Second

// Start 启动 Asynq 服务器（消费者、调度器），阻塞直到 ctx 被取消。
// ctx 取消后使用有界停机窗口，运行中的任务不会让退出无限挂起。
//
// 生命周期是一次性的：底层 asynq 的 Server/Scheduler 停机后不可重启，
// 因此 Stop 之后再次 Start 会直接返回错误，而不是启动一组永远无法停机的组件。
func (s *Server) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.started.Load() {
		s.mu.Unlock()
		return nil
	}
	select {
	case <-s.stopDone:
		s.mu.Unlock()
		return errors.New("asynq: server already stopped; create a new Server to restart")
	default:
	}

	if s.server == nil {
		if err := s.createAsynqServer(); err != nil {
			s.mu.Unlock()
			return err
		}
	}
	if s.scheduler == nil {
		if err := s.createAsynqScheduler(); err != nil {
			s.mu.Unlock()
			return err
		}
	}

	s.started.Store(true)

	// 起任何组件前先对 Redis 探活：asynq 的 Run 对「连不上 Redis」不报错
	// （后台处理器只在运行期记错误），不探活就是进程假启动——自报已启动，
	// 任务却进了死消费者。探活必须先于调度器/消费者启动：失败路径此刻
	// 还没有任何后台组件，无需停机清理，零泄漏。
	if s.serverEnabled && s.server != nil {
		if err := s.server.Ping(); err != nil {
			s.started.Store(false)
			s.mu.Unlock()
			return fmt.Errorf("asynq: redis ping failed: %w", err)
		}
	}

	// 启动调度器
	if s.schedulerEnabled && s.scheduler != nil {
		if err := s.scheduler.Start(); err != nil {
			s.started.Store(false)
			s.mu.Unlock()
			return fmt.Errorf("asynq scheduler start failed: %w", err)
		}
		log.Info(ctx, "asynq scheduler started")
	}

	// 启动消费者服务器（非阻塞 goroutine）。
	// Run 的启动期错误必须回到调用方：此前只进日志，Start 继续阻塞。
	var runErr chan error
	if s.serverEnabled && s.server != nil {
		runErr = make(chan error, 1)
		go func() {
			if err := s.server.Run(s.mux); err != nil {
				runErr <- err
			}
		}()
		log.Info(ctx, "asynq server started")
	}
	s.mu.Unlock()

	if runErr != nil {
		select {
		case err := <-runErr:
			s.started.Store(false)
			log.Error(ctx, "asynq server run failed", "error", err)
			// 有界窗口收掉已起组件（调度器等）；停机错误并入返回，不掩盖起因。
			stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.shutdownTimeout())
			defer cancel()
			if serr := s.shutdown(stopCtx); serr != nil {
				return fmt.Errorf("asynq server run failed: %w; shutdown: %w", err, serr)
			}
			return fmt.Errorf("asynq server run failed: %w", err)
		case <-ctx.Done():
			// 与取消同时到达的 Run 错误不丢：取出记录，保留起因归因。
			select {
			case err := <-runErr:
				log.Error(ctx, "asynq server run failed during shutdown", "error", err)
			default:
			}
		}
	}

	// 阻塞等待 ctx 取消
	<-ctx.Done()
	s.started.Store(false)

	// ctx 已取消，不能直接复用；保留其值并换上有界的停机窗口。
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.shutdownTimeout())
	defer cancel()
	return s.shutdown(stopCtx)
}

// Stop 优雅关闭服务器及其所有组件。ctx 携带停机超时（必须未取消）。
// 多次调用只执行一次实际停机，各调用方按自己的 ctx 等待。
func (s *Server) Stop(ctx context.Context) error {
	s.started.Store(false)
	return s.shutdown(ctx)
}

func (s *Server) shutdownTimeout() time.Duration {
	if s.asynqConfig.ShutdownTimeout > 0 {
		return s.asynqConfig.ShutdownTimeout
	}
	return defaultShutdownTimeout
}

// shutdown 首次调用时在后台执行停机，其余调用方等待其完成或 ctx 到期。
func (s *Server) shutdown(ctx context.Context) error {
	select {
	case <-s.stopDone:
		return s.stopErr
	default:
	}

	if !s.stopping.CompareAndSwap(false, true) {
		select {
		case <-s.stopDone:
			return s.stopErr
		case <-ctx.Done():
		}
		return nil
	}

	// stopping 不复位：stopDone 在构造时建一次、停机后永不重建（Start 见它已关
	// 就返回「already stopped」），所以 CAS 是一次性闸门。在 close 之前复位会
	// 打开「标记已清、通道还没关」的窗口，晚到的调用方在那里过 CAS 起第二个
	// 停机体——第二次 close 直接 panic，两次 stopErr 写入还与等待方的读并发。
	go func() {
		s.stopErr = s.stopInternal(ctx)
		close(s.stopDone)
	}()

	select {
	case <-s.stopDone:
		return s.stopErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Server) stopInternal(ctx context.Context) error {
	var stopErr error

	// 1. 清理定时任务注册表（逐条检查 ctx，避免 Redis 不可达时拖过停机预算）
	s.removeAllPeriodicTaskInternal(ctx)

	// 2. 关闭调度器
	if s.scheduler != nil {
		done := make(chan struct{})
		go func() {
			s.scheduler.Shutdown()
			close(done)
		}()
		select {
		case <-done:
			log.Info(ctx, "asynq scheduler stopped")
		case <-ctx.Done():
			log.Warn(ctx, "asynq scheduler shutdown timeout, abandoned")
		}
	}

	// 3. 关闭消费者
	if s.server != nil {
		if s.gracefullyShutdown {
			done := make(chan struct{})
			go func() {
				s.server.Shutdown()
				close(done)
			}()
			select {
			case <-done:
				log.Info(ctx, "asynq server gracefully stopped")
			case <-ctx.Done():
				log.Warn(ctx, "asynq graceful shutdown timeout, force stopping")
				s.server.Stop()
			}
		} else {
			s.server.Stop()
			log.Info(ctx, "asynq server force stopped")
		}
	}

	// 4. 关闭客户端
	if s.client != nil {
		if err := s.client.Close(); err != nil {
			log.Error(ctx, "asynq client close failed", "error", err)
			stopErr = err
		}
	}

	// 5. 关闭巡检器
	if s.inspector != nil {
		if err := s.inspector.Close(); err != nil {
			log.Error(ctx, "asynq inspector close failed", "error", err)
			stopErr = err
		}
	}

	return stopErr
}

// Endpoint 返回服务器的访问端点描述。
func (s *Server) Endpoint() string {
	switch v := s.redisConnOpt.(type) {
	case *asynq.RedisClientOpt:
		return fmt.Sprintf("%s://%s", KindAsynq, v.Addr)
	case asynq.RedisClientOpt:
		return fmt.Sprintf("%s://%s", KindAsynq, v.Addr)
	case *asynq.RedisClusterClientOpt:
		return fmt.Sprintf("%s://cluster:%v", KindAsynq, v.Addrs)
	case asynq.RedisClusterClientOpt:
		return fmt.Sprintf("%s://cluster:%v", KindAsynq, v.Addrs)
	case *asynq.RedisFailoverClientOpt:
		return fmt.Sprintf("%s://%s@%v", KindAsynq, v.MasterName, v.SentinelAddrs)
	case asynq.RedisFailoverClientOpt:
		return fmt.Sprintf("%s://%s@%v", KindAsynq, v.MasterName, v.SentinelAddrs)
	default:
		return KindAsynq + "://unknown"
	}
}

// ---------------------------------------------------------------------------
// 任务处理器注册
// ---------------------------------------------------------------------------

// RegisterSubscriber 注册指定任务类型的处理器。
// creator 用于创建载荷实例以进行反序列化；如果为 nil 则直接传递原始字节。
//
// Deprecated: 处理器不接 context（日志与取消语义脱钩）；用 RegisterSubscriberWithCtx
// （ctx 贯穿处理器与框架日志）。本方法仅为存量调用方保留，仓内已全部迁移。
func (s *Server) RegisterSubscriber(taskType string, handler MessageHandler, creator Creator) error {
	if s.started.Load() {
		return errors.New("cannot register handler, server already started")
	}

	s.mux.HandleFunc(taskType, func(ctx context.Context, task *asynq.Task) error {
		var payload MessagePayload

		if creator != nil {
			payload = creator()
			if s.codec == nil {
				return errors.New("codec is nil (nothing registered); register one via encoding.MustRegister, e.g. encoding.MustRegister(json.New())")
			}
			if err := s.codec.Unmarshal(task.Payload(), payload); err != nil {
				log.Error(ctx, "asynq unmarshal payload failed", "error", err)
				return err
			}
		} else {
			payload = task.Payload()
		}

		if err := handler(task.Type(), payload); err != nil {
			log.Error(ctx, "asynq handler failed", "error", err)
			return err
		}
		return nil
	})

	s.typeNameMap.Store(taskType, true)
	return nil
}

// RegisterSubscriber 是 RegisterSubscriber 的泛型便捷方法。
// 它自动创建 T 类型的载荷实例并调用 handler。
//
// Deprecated: 处理器不接 context；用泛型 RegisterSubscriberWithCtx
// （handler 签名 func(ctx, taskType, *T) error）。本函数仅为存量调用方保留，仓内已全部迁移。
func RegisterSubscriber[T any](srv *Server, taskType string, handler func(string, *T) error) error {
	return srv.RegisterSubscriber(taskType,
		func(taskType string, payload MessagePayload) error {
			switch t := payload.(type) {
			case *T:
				return handler(taskType, t)
			default:
				return fmt.Errorf("invalid payload struct type: %T", t)
			}
		},
		func() any {
			var t T
			return &t
		},
	)
}

// RegisterSubscriberWithCtx 注册带 context 的任务处理器。
func (s *Server) RegisterSubscriberWithCtx(
	taskType string,
	handler func(context.Context, string, MessagePayload) error,
	creator Creator,
) error {
	if s.started.Load() {
		return errors.New("cannot register handler, server already started")
	}

	s.mux.HandleFunc(taskType, func(ctx context.Context, task *asynq.Task) error {
		var payload MessagePayload

		if creator != nil {
			payload = creator()
			if s.codec == nil {
				return errors.New("codec is nil (nothing registered); register one via encoding.MustRegister, e.g. encoding.MustRegister(json.New())")
			}
			if err := s.codec.Unmarshal(task.Payload(), payload); err != nil {
				log.Error(ctx, "asynq unmarshal payload failed", "error", err)
				return err
			}
		} else {
			payload = task.Payload()
		}

		if err := handler(ctx, task.Type(), payload); err != nil {
			log.Error(ctx, "asynq handler failed", "error", err)
			return err
		}
		return nil
	})

	s.typeNameMap.Store(taskType, true)
	return nil
}

// RegisterSubscriberWithCtx 是带 context 的泛型注册方法。
func RegisterSubscriberWithCtx[T any](srv *Server, taskType string,
	handler func(context.Context, string, *T) error,
) error {
	return srv.RegisterSubscriberWithCtx(taskType,
		func(ctx context.Context, taskType string, payload MessagePayload) error {
			switch t := payload.(type) {
			case *T:
				return handler(ctx, taskType, t)
			default:
				return fmt.Errorf("invalid payload struct type: %T", t)
			}
		},
		func() any {
			var t T
			return &t
		},
	)
}

// TaskTypeExists 检查任务类型是否已注册。
func (s *Server) TaskTypeExists(taskType string) bool {
	_, ok := s.typeNameMap.Load(taskType)
	return ok
}

// GetRegisteredTaskTypes 返回所有已注册的任务类型。
func (s *Server) GetRegisteredTaskTypes() []string {
	var types []string
	s.typeNameMap.Range(func(key, _ any) bool {
		if typeName, ok := key.(string); ok {
			types = append(types, typeName)
		}
		return true
	})
	return types
}

// ---------------------------------------------------------------------------
// 任务发布
// ---------------------------------------------------------------------------

// marshalPayload 编码任务 payload；codec 未注册时给出可行动的错误而非 panic。
func (s *Server) marshalPayload(msg any) ([]byte, error) {
	if s.codec == nil {
		return nil, errors.New("codec is nil (nothing registered); register one via encoding.MustRegister, e.g. encoding.MustRegister(json.New())")
	}
	return s.codec.Marshal(msg)
}

// NewTask 将一个新任务入队。
func (s *Server) NewTask(typeName string, msg any, opts ...asynq.Option) error {
	if typeName == "" {
		return errors.New("typeName cannot be empty")
	}

	if s.client == nil {
		if err := s.createAsynqClient(); err != nil {
			return err
		}
	}

	payload, err := s.marshalPayload(msg)
	if err != nil {
		return err
	}

	task := asynq.NewTask(typeName, payload, opts...)
	if task == nil {
		return errors.New("new task failed")
	}

	taskInfo, err := s.client.Enqueue(task, opts...)
	if err != nil {
		return fmt.Errorf("[%s] enqueue failed: %w", typeName, err)
	}

	log.Info(context.Background(), "asynq task enqueued", "type", typeName, "id", taskInfo.ID, "queue", taskInfo.Queue)
	return nil
}

// NewWaitResultTask 将一个新任务入队，并等待结果。
// 等待窗口固定为 5 分钟；需要响应取消/超时时用 [Server.NewWaitResultTaskWithContext]。
func (s *Server) NewWaitResultTask(typeName string, msg any, opts ...asynq.Option) error {
	return s.NewWaitResultTaskWithContext(context.Background(), typeName, msg, opts...)
}

// NewWaitResultTaskWithContext 将一个新任务入队，并等待结果。
// 等待期间响应 ctx 取消或超时：ctx 先于任务完成结束则立即返回 ctx 的错误。
func (s *Server) NewWaitResultTaskWithContext(ctx context.Context, typeName string, msg any, opts ...asynq.Option) error {
	if typeName == "" {
		return errors.New("typeName cannot be empty")
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("[%s] wait result canceled: %w", typeName, err)
	}

	if s.client == nil {
		if err := s.createAsynqClient(); err != nil {
			return err
		}
	}

	payload, err := s.marshalPayload(msg)
	if err != nil {
		return err
	}

	task := asynq.NewTask(typeName, payload, opts...)
	if task == nil {
		return errors.New("new task failed")
	}

	taskInfo, err := s.client.Enqueue(task, opts...)
	if err != nil {
		return fmt.Errorf("[%s] enqueue failed: %w", typeName, err)
	}

	if s.inspector == nil {
		if err = s.createAsynqInspector(); err != nil {
			return err
		}
	}

	if _, err = waitResult(ctx, s.inspector, taskInfo); err != nil {
		return fmt.Errorf("[%s] wait result failed: %w", typeName, err)
	}

	log.Info(ctx, "asynq task completed", "type", typeName, "id", taskInfo.ID, "queue", taskInfo.Queue)
	return nil
}

// NewPeriodicTask 注册一个定时（cron）任务。
// 返回 entryID，可用于后续移除。
// 调度器被关掉时（[WithSchedulerEnabled] false，即契约 scheduler_enabled=false）
// 返回错误而不是注册成功——否则该契约字段会被这次调用悄悄顶开。
func (s *Server) NewPeriodicTask(cronSpec, typeName string, msg any, opts ...asynq.Option) (string, error) {
	if cronSpec == "" {
		return "", errors.New("cronSpec cannot be empty")
	}
	if typeName == "" {
		return "", errors.New("typeName cannot be empty")
	}

	if s.scheduler == nil {
		// 契约把调度器关掉时，createAsynqScheduler 原样返回、s.scheduler 仍是 nil，
		// 下面那句 Register 就是对 nil 接收者取字段——实测直接 panic。改判为明确错误：
		// scheduler_enabled 是契约字段，周期任务能把它顶开就等于该字段没人读。
		if !s.schedulerEnabled {
			return "", errors.New("asynq: scheduler is disabled (server.asynq.scheduler_enabled=false); enable it to register periodic tasks")
		}
		if err := s.createAsynqScheduler(); err != nil {
			return "", err
		}
	}

	payload, err := s.marshalPayload(msg)
	if err != nil {
		return "", err
	}

	task := asynq.NewTask(typeName, payload, opts...)
	if task == nil {
		return "", errors.New("new task failed")
	}

	entryID, err := s.scheduler.Register(cronSpec, task, opts...)
	if err != nil {
		return "", fmt.Errorf("[%s] register periodic task failed: %w", typeName, err)
	}

	s.addPeriodicTaskEntryID(typeName, entryID)
	log.Info(context.Background(), "asynq periodic entry registered", "type", typeName, "id", entryID)

	return entryID, nil
}

// RemovePeriodicTask 移除一个定时任务。
// RemovePeriodicTask 按 **taskId（任务类型名，即 NewPeriodicTask 的 typeName）**
// 移除周期任务——内部经 QueryPeriodicTaskEntryID 反查 entryID。
//
// ⚠️ 参数语义提示：本方法收的是 **taskId**，而 [Server.NewPeriodicTask]
// 的返回值是 **entryID**——两者不对称，直接回传会报 `periodic task not found`。
// 若持有的是 NewPeriodicTask 的返回值，请用 [Server.RemovePeriodicTaskByEntryID]。
func (s *Server) RemovePeriodicTask(taskId string) error {
	entryId := s.QueryPeriodicTaskEntryID(taskId)
	if entryId == "" {
		return fmt.Errorf("[%s] periodic task not found", taskId)
	}

	if err := s.unregisterPeriodicTask(entryId); err != nil {
		return err
	}

	s.removePeriodicTaskEntryID(taskId)
	return nil
}

// RemovePeriodicTaskByEntryID 按 **entryID（NewPeriodicTask 的返回值）** 移除
// 周期任务——与 [Server.NewPeriodicTask] 的返回类型对称，避免调用方把 entryID
// 误传给收 taskId 的 RemovePeriodicTask。
//
// 幂等：entryID 不存在（或对应的 taskId 已不在反查表）时返回 nil——移除本就不
// 存在的东西是成功的（与 Store.Delete 的幂等语义一致），而非报错。
func (s *Server) RemovePeriodicTaskByEntryID(entryID string) error {
	if err := s.unregisterPeriodicTask(entryID); err != nil {
		return err
	}
	// 同步清理 taskId→entryID 反查表，避免留下指向已注销 entry 的孤儿条目。
	s.mtxEntryIDs.Lock()
	for taskID, eid := range s.entryIDs {
		if eid == entryID {
			delete(s.entryIDs, taskID)
		}
	}
	s.mtxEntryIDs.Unlock()
	return nil
}

// RemoveAllPeriodicTask 移除所有定时任务。
func (s *Server) RemoveAllPeriodicTask() {
	s.removeAllPeriodicTaskInternal(context.Background())
}

func (s *Server) removeAllPeriodicTaskInternal(ctx context.Context) {
	s.mtxEntryIDs.Lock()
	ids := s.entryIDs
	s.entryIDs = make(map[string]string)
	s.mtxEntryIDs.Unlock()

	for _, v := range ids {
		if ctx.Err() != nil {
			log.Warn(ctx, "asynq periodic task cleanup aborted, context done")
			return
		}
		_ = s.unregisterPeriodicTask(v)
	}
}

func (s *Server) unregisterPeriodicTask(entryId string) error {
	if s.scheduler == nil {
		return nil
	}
	return s.scheduler.Unregister(entryId)
}

func (s *Server) addPeriodicTaskEntryID(taskId, entryId string) {
	s.mtxEntryIDs.Lock()
	defer s.mtxEntryIDs.Unlock()
	s.entryIDs[taskId] = entryId
}

func (s *Server) removePeriodicTaskEntryID(taskId string) {
	s.mtxEntryIDs.Lock()
	defer s.mtxEntryIDs.Unlock()
	delete(s.entryIDs, taskId)
}

// QueryPeriodicTaskEntryID 查询定时任务的 entry ID。
func (s *Server) QueryPeriodicTaskEntryID(taskId string) string {
	s.mtxEntryIDs.RLock()
	defer s.mtxEntryIDs.RUnlock()
	entryID, ok := s.entryIDs[taskId]
	if !ok {
		return ""
	}
	return entryID
}

// ---------------------------------------------------------------------------
// 内部方法
// ---------------------------------------------------------------------------

func (s *Server) createAsynqServer() error {
	if !s.serverEnabled || s.server != nil {
		return nil
	}
	s.server = asynq.NewServer(s.redisConnOpt, s.asynqConfig)
	if s.server == nil {
		return errors.New("create asynq server failed")
	}
	return nil
}

func (s *Server) createAsynqClient() error {
	if !s.clientEnabled || s.client != nil {
		return nil
	}
	s.client = asynq.NewClient(s.redisConnOpt)
	if s.client == nil {
		return errors.New("create asynq client failed")
	}
	return nil
}

func (s *Server) createAsynqScheduler() error {
	if !s.schedulerEnabled || s.scheduler != nil {
		return nil
	}
	s.scheduler = asynq.NewScheduler(s.redisConnOpt, s.schedulerOpts)
	if s.scheduler == nil {
		return errors.New("create asynq scheduler failed")
	}
	return nil
}

func (s *Server) createAsynqInspector() error {
	if s.inspector != nil {
		return nil
	}
	s.inspector = asynq.NewInspector(s.redisConnOpt)
	if s.inspector == nil {
		return errors.New("create asynq inspector failed")
	}
	return nil
}

// ---------------------------------------------------------------------------
// waitResult 等待任务完成
// ---------------------------------------------------------------------------

const (
	defaultWaitResultPollInterval = 1 * time.Second
	defaultWaitResultTimeout      = 5 * time.Minute
)

// waitResult 轮询任务状态直到完成、进入终态、ctx 结束或达到等待上限。
func waitResult(ctx context.Context, intor *asynq.Inspector, info *asynq.TaskInfo) (*asynq.TaskInfo, error) {
	deadline := time.NewTimer(defaultWaitResultTimeout)
	defer deadline.Stop()

	for {
		taskInfo, err := intor.GetTaskInfo(info.Queue, info.ID)
		if err != nil {
			return nil, err
		}

		switch taskInfo.State {
		case asynq.TaskStateCompleted:
			return taskInfo, nil
		case asynq.TaskStateArchived:
			return nil, fmt.Errorf("task state is %s", taskInfo.State.String())
		case asynq.TaskStateRetry:
			return nil, fmt.Errorf("task state is %s", taskInfo.State.String())
		}

		poll := time.NewTimer(defaultWaitResultPollInterval)
		select {
		case <-ctx.Done():
			poll.Stop()
			return nil, ctx.Err()
		case <-deadline.C:
			poll.Stop()
			return nil, fmt.Errorf("wait result timed out after %v (task state: %s)",
				defaultWaitResultTimeout, taskInfo.State.String())
		case <-poll.C:
		}
	}
}
