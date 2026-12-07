package bootstrap

import (
	"log/slog"

	"github.com/kalandramo/bald/log/bslog"
	"github.com/kalandramo/bald/pkg/appkit"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// newLoggerProvider 覆盖 std 的默认 logger Provider：Attr 层脱敏 + 服务标识。
//
// 不复制框架的分派逻辑：StandardLoggerProvider 的 deco（bslog.Option）在阶段 A
// 引导与各后端 slog 构造点统一生效。它与 std.Standard() 打包的那份同名声明
// `logger` 段，所以调用方必须先 api.OverrideSegment(api.SegmentLogger, …) 显式授权覆盖
// （v0.64.0 起同段双声明是编译错误，ADR-0001）——装饰日志只需这一个构造器
// （见 pkg/appkit/standard.go 注记）。
func newLoggerProvider() api.Provider {
	return appkit.StandardLoggerProvider(
		bslog.WithFilter(bslog.FilterKey("password")),
		bslog.WithFilter(bslog.FilterKey("token")),
		bslog.WithAttrs(slog.String("service.name", "bald-demo")),
	)
}
