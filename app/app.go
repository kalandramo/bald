// Package app 是**业务应用作者**的稳定门面：一个 `main` 只需要 import 这一个包。
//
// 它回答四个问题：怎么起（Run/MustRun）、怎么声明（Option 家族）、业务挂在哪
// （Domain）、框架自带的后端长什么样（Standard）。适配器作者写 Provider 用
// github.com/kalandramo/bald/assembly；两边都不需要知道 `pkg/appkit` 的内部结构。
//
//	app.MustRun(ctx,
//	    app.Standard(),
//	    app.ConfigFile("configs/demo.yaml"),
//	    app.Domain(greet.Domain),
//	)
//
// 与 assembly 一样，这里只有别名与一行转发：`app.Option` 就是 api.Option，
// `app.Domain` 就是 api.Domain。旧路径（pkg/appkit/api、pkg/appkit.MustServe）
// 继续可用，删除面为 0——门面是入口收敛，不是破坏性搬家。
//
// 接一个后端该 import 哪（清单的机器可读版在 docs/参考/公开门面.md，
// 两边由 docscheck 对账；这里是 godoc 落点，因为 pkg.go.dev 是 Go 用户第一站）：
//
//	broker.kafka       broker/kafka/contract.AppProvider()
//	broker.rabbitmq    broker/rabbitmq/contract.AppProvider()
//	cache.redis        cache/redis/contract.AppProvider()
//	server.websocket   transport/websocket/contract.AppProvider()
//	server.sse         transport/sse/contract.AppProvider()
//	server.asynq       transport/asynq/contract.AppProvider()
//	server.cron        transport/cron/contract.AppProvider()
//	server.mcp         transport/mcp/contract.AppProvider()
//	server.gateway     transport/gateway/contract.AppProvider()
//	server.kafka       transport/kafka/contract.AppProvider()
//	server.rabbitmq    transport/rabbitmq/contract.AppProvider()
//	registry.etcd      registry/etcd/contract.AppProvider()
//	registry.nacos     registry/nacos/contract.AppProvider()
//	storage.s3         oss/s3/contract.AppProvider()
//	instrumentation.otlp            metrics/otel/contract.AppProvider()
//	instrumentation.prometheus      metrics/prometheus/contract.AppProvider()
//	database.sql       contrib/store-gorm.AppProvider()
//	config             contrib/config-nacos.AppProvider()
//
// 刻意不出现的东西：`mech`（高级机制面）与 `backends`（后端选择面）。它们属于
// 「读懂了框架之后才需要」的层，把它们摆在第一跳会让入门心智重新变重，而本包
// 存在的全部理由就是让第一跳变轻。需要时去 import 对应子包，那是显式的第二跳。
package app

import (
	"context"
	"net/http"

	"google.golang.org/grpc"

	"github.com/kalandramo/bald/health"
	"github.com/kalandramo/bald/pkg/appkit"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/std"
)

// --- 启动 ---

// Run 装配并运行到停机，返回错误而不是退出进程（测试与嵌入式场景用）。
func Run(ctx context.Context, opts ...Option) error { return appkit.Serve(ctx, opts...) }

// MustRun 是 `main` 的入口：失败记日志并以非零码退出（os.Exit）。
func MustRun(ctx context.Context, opts ...Option) { appkit.MustServe(ctx, opts...) }

// --- 声明词汇 ---

// Option 是一次装配声明。Provider 与 Domain 值本身也是 Option，可直接并列传入。
type Option = api.Option

// Domain 是一个业务域：声明期纯函数产出计划节点，运行期由 Wire 建立接线。
type Domain = api.Domain

// --- 声明构造器（都是转发，无独立实现） ---

// ConfigFile 指定契约文件路径；缺失即启动失败（fail-closed，不静默取零值）。
func ConfigFile(path string) Option { return api.ConfigFile(path) }

// WatchConfigFile 开启/关闭契约文件监听（热更新的前提）。
func WatchConfigFile(on bool) Option { return api.WatchConfigFile(on) }

// StrictContract 打开运行期契约门：未知契约键启动即报。
func StrictContract(businessSections ...string) Option {
	return api.StrictContract(businessSections...)
}

// WithRole 声明本进程的角色（多角色部署按角色分核）。
func WithRole(role string) Option { return api.WithRole(role) }

// WithHTTP 声明 HTTP 面并给出业务 handler。
func WithHTTP(handler http.Handler) Option { return api.WithHTTP(handler) }

// WithGRPC 声明 gRPC 面并挂上服务注册函数。
func WithGRPC(register func(*grpc.Server)) Option { return api.WithGRPC(register) }

// WithHealth 覆盖健康检查装配（探针数据源）。
func WithHealth(h *health.Health, opts ...Option) Option { return api.WithHealth(h, opts...) }

// Standard 返回框架自带后端的段驱动 Provider 集合（server/audit/logger）。
//
// 这是「零配置也能跑」的来源：显式声明它，而不是由框架偷偷替你装上。第三方
// 后端用自己的 Provider 接管同一段，接管必须显式（OverrideSegment）。
func Standard() Option { return std.Standard() }

// --- 覆盖与段路径（业务作者的第一周动作） ---

// SegmentPath 是契约段路径（= api.SegmentPath）。字面量可直接写；string 变量
// 需显式转换，拼错在编译期显形。
//
// 放在 app 的理由：覆盖（Override）是**业务应用作者**的动作——「我要用 nacos
// 而不是框架默认」，不是适配器作者的动作。让它留在 assembly 会逼应用作者为一行
// 声明 import 第二个包。
type SegmentPath = api.SegmentPath

// 框架自有稳定段常量（与 assembly 的同名常量同一实体，都转发 api 的生成常量）。
const (
	SegmentServerHTTP = api.SegmentServerHTTP
	SegmentServerGRPC = api.SegmentServerGRPC
	SegmentLogger     = api.SegmentLogger
	SegmentRegistry   = api.SegmentRegistry
)

// Override 显式接管一条契约段：同一段被多个 Provider 声明时，只有登记过的路径
// 才允许接管（ADR-0001）。理由必填，进计划诊断。
//
//	app.Override(app.SegmentLogger, "接入自研 logger，替换 std 默认后端")
func Override(path SegmentPath, reason string) Option {
	return api.OverrideSegment(path, reason)
}
