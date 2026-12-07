// 本文件是生成器之外的装配接线（gen app 生成一次，此后归业务维护）：
// assemble.gen.go 只声明 AppSpec 能表达的东西，第三方 Provider、显式
// Registrar、拦截器链、契约白名单与逃逸舱预算收敛在这里，由 Options()
// 末尾的 customOptions 展开（同名单值字段末者胜）。
package bootstrap

import (
	storegorm "github.com/kalandramo/bald/contrib/store-gorm"
	"github.com/kalandramo/bald/example/bald/mqdemo"
	"github.com/kalandramo/bald/pkg/appkit/api"
	clientcontract "github.com/kalandramo/bald/transport/client/contract"
)

// 角色名不再在本文件重复声明：generator 已把 AppSpec.meta.roles 固化成
// roles.gen.go 的 Role 常量（RoleApi / RoleWorker）。两份清单会漂移，而
// 「哪个角色跑哪个面」正是最不该漂移的一处。

// customOptions 返回应用自定义接线（消费域按角色分叉）。
func customOptions(role string) []api.Option {
	opts := []api.Option{
		// database.sql 段 → GORM 连接池（资源容器取用，停机释放）。
		storegorm.AppProvider(),
		// client 段 → 出站连接（client.<面>.<名字> 资源容器，停机释放）。
		// 段缺席即无产物，两个角色的既有契约都不含该段。grpc 出站挂
		// bald_selector + 按节点熔断，见 outbound.go。
		clientcontract.AppProvider(outboundClientOptions()...),
		// broker.redis 段的接线已由生成器从声明派生（assemble.gen.go 公共区，
		// 资源键 broker.redis.redis）——J2 清偿：同一不变量不再手写第二份。
	}
	if role == string(RoleWorker) {
		// worker 是 mq 消费角色：mqdemo 域订阅演示主题。它不进
		// AppSpec.domains（域声明三选一都要求 proto 契约，纯消费域无从
		// 派生），按本文件的业务接线面装配。
		opts = append(opts, mqdemo.Domain)
	}
	// 注册中心按构建形态接：见 registrar_inmemory.go（默认）与
	// register_nacos.go（-tags nacos）。
	opts = append(opts, registrarOptions()...)
	return append(opts,
		// 拦截器链是安全策略，归应用自持（ErrorInterceptor 必须在最外层）；
		// 链的限流/超时参数来自契约 server.grpc.middleware 段——
		// WithGRPCOptionsContract 是该段的消费口，与 HTTP 面的
		// WithHTTPContract(apiserver.NewRouter) 对称。
		api.WithGRPCOptionsContract(newGRPCChain),
		// Attr 层脱敏 + 服务标识：覆盖 std 的默认 logger Provider。
		// v0.64.0 起同段双声明是编译错误（ADR-0001），「刻意的覆盖」必须显式
		// 授权并写清理由——此前靠声明顺序静默生效，正是这条改动要终结的形态。
		api.OverrideSegment(api.SegmentLogger, "Attr 层脱敏 + 服务标识，替换 std 默认 logger Provider"),
		newLoggerProvider(),
		// biz.* 是业务配置段（域经 Settings 快照读取），不在 bconf 契约里。
		api.StrictContract("biz"),
		// 逃逸舱预算：进程内 registry + std 的两个 server 面（server.http、
		// server.grpc 各一节点，注册回调装在闭包里）。计量口径是节点数，
		// 分段声明的面各自计——转码面接管 server.http 时仍是 3（同键替换）。
		// -tags nacos 时 registry 由契约段派生，不是舱（实测 2 个）；预算是上界，
		// 少一个不响，plan_acceptance_test.go 那条按构建形态派生的清单才是判据。
		api.WithOpaqueBudget(3),
	)
}

// variantOpts 是构建期变体的应用级接线表（键 = AppSpec.variants.name）：
// 带 //go:build 的文件在 init 里登记，variantOptions() 在 Options() 调用期
// 取出——init 顺序与文件名无关。
var variantOpts = map[string][]api.Option{}

func customVariantOpts(name string) []api.Option { return variantOpts[name] }
