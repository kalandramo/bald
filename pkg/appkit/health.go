package appkit

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/health"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// applyContractHealth 把契约 app 段的三个健康字段填进声明里**业务未表态**的位。
// 次序与 transport/sse 的 buildOpts 一致：契约先应用、业务 Option 覆盖。
//
// 写回 Decl 而不是只喂内置 Provider：探针路径有两个消费者——appkit 的
// stdHTTPProvider 与 transport/gateway 的 HTTPProvider（后者直读 Decl 字段、
// 自己不兜默认值），落在 Decl 上两面才同源，gateway 无需跟着改。
//
// 纯映射不校验：校验集中在 validateCapabilities，assemble 与 Compile 共用一条，
// 故 `--plan` 预检与真实启动对同一批非法值 fail-fast。热更新不重映射——app 段
// 是 ReloadStatic（探针在 server 构造期挂上 mux），改了要重启。
func applyContractHealth(d *api.Decl, cfg *bootstrapv1.BootstrapConfig) {
	if d.Health == nil {
		return
	}
	app := cfg.GetApp()
	if !d.ProbeLiveSet {
		if v := app.GetProbeLivePath(); v != "" {
			d.ProbeLivePath = v
		}
	}
	if !d.ProbeReadySet {
		if v := app.GetProbeReadyPath(); v != "" {
			d.ProbeReadyPath = v
		}
	}
	if !d.HealthIntervalSet {
		if v := app.GetHealthPollInterval(); v != nil {
			d.HealthInterval = v.AsDuration()
		}
	}
}

// validateHealthContract 校验契约 app 段的健康字段与代码声明的对偶关系，以及
// 映射后探针路径的可用性。由 validateCapabilities 调用，故 assemble 与 Compile
// 共用——`--plan` 预检与真实启动对同一批非法值 fail-fast。
//
// 三条判据各自防一个静默/崩溃面：
//   - 字段有值却没有 WithHealth：健康源是注入对象，契约构造不出来，不拦就是
//     「写了配置、探针没挂」的静默失效。
//   - 间隔非正：bootstrap 侧 interval <= 0 会回退默认 2s，契约里写 0s 于是
//     「看着生效其实没生效」；显式拒绝而不是悄悄回退。
//   - 路径相同或不以 / 开头：两者都是 http.ServeMux 的非法注册（同路径重复
//     注册 panic、非 / 开头不是合法 pattern），原先只在 server 构造期崩，
//     现在提前到装配期报错。判的是**映射后**的值，两个来源同一条规则。
func validateHealthContract(d *api.Decl, cfg *bootstrapv1.BootstrapConfig) error {
	app := cfg.GetApp()
	live, ready := app.GetProbeLivePath(), app.GetProbeReadyPath()
	interval := app.GetHealthPollInterval()
	if d.Health == nil {
		if live != "" || ready != "" || interval != nil {
			return errors.New("appkit: app.probe_live_path/probe_ready_path/health_poll_interval are set " +
				"but no health source is declared: the contract cannot construct one; " +
				"declare appkit.WithHealth(health.New(...)) or remove the fields")
		}
		return nil
	}
	if interval != nil && interval.AsDuration() <= 0 {
		return fmt.Errorf("appkit: app.health_poll_interval must be positive, got %s", interval.AsDuration())
	}
	if d.ProbeLivePath == d.ProbeReadyPath {
		return fmt.Errorf("appkit: WithHealth probe paths must differ, got %q twice "+
			"(app.probe_live_path/app.probe_ready_path or appkit.WithProbePaths)", d.ProbeLivePath)
	}
	for _, p := range []struct{ field, value string }{
		{"probe_live_path", d.ProbeLivePath},
		{"probe_ready_path", d.ProbeReadyPath},
	} {
		if !strings.HasPrefix(p.value, "/") {
			return fmt.Errorf("appkit: probe path %q must start with \"/\" (http.ServeMux pattern); "+
				"fix app.%s or appkit.WithProbePaths", p.value, p.field)
		}
	}
	return nil
}

// WithProbes 在业务 handler 外层包一层探针 mux（精确路径给探针，其余交给业务），
// 导出给手工装配（NewApp + Servers）场景复用：CLI 生成的 app、不走 Serve 的
// 装配代码。live/ready 传空串时用默认路径（/healthz、/readyz）。
func WithProbes(business http.Handler, h *health.Health, live, ready string) http.Handler {
	if live == "" {
		live = api.DefaultHealthPath
	}
	if ready == "" {
		ready = api.DefaultReadyPath
	}
	return withProbes(business, h, live, ready)
}

// withProbes 在业务 handler 外层包一层探针 mux：精确路径给探针（存活恒 200、
// 就绪按依赖 503），其余路径交给业务。
func withProbes(business http.Handler, h *health.Health, live, ready string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle(live, health.NewLivenessHandler())
	mux.Handle(ready, health.NewHandler(h))
	if business != nil {
		mux.Handle("/", business)
	}
	return mux
}
