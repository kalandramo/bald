// shutdown_log_test.go 钉住收尾日志的可见性（open-items 的 SHUTDOWN-STOPPED-LOG）。
//
// 立规的因由（2026-12-06 CI 实测）：消费者端到端判据在 Linux runner 上看到
// 「SIGTERM 后退出码 0、日志有 received signal、没有 appkit stopped」。追下来
// 不是停机没走优雅路径，而是 logger 恢复在 stopAll 阶段 5 里就执行了，之后
// `log.Info(ctx, "appkit stopped")` 落到恢复后的全局 logger（默认实现是 nop）。
//
// 判定口径刻意选「配置后端真的收到了这一行」而不是「全局 logger 被调过」：
// 后者在 logger 已经关掉的实现里同样成立，测不出这个缺陷。
//
// 只用一条判据：验收时按「把 logger 恢复放回 Effect 账本」做过变异，这条会红
// （文件里只剩 appkit started）；而「晚注册的清理仍能写日志」那条在旧实现下
// 也过——Effect 回放是逆序的，晚注册的先跑、赶在 logger 恢复之前——它测不出
// 缺陷，留着只会给人「已覆盖」的错觉。
package appkit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bconf "github.com/kalandramo/bald/bconf"
	"github.com/kalandramo/bald/log"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// TestShutdown_StoppedLogReachesConfiguredBackend 用「写文件的 slog 后端」
// 充当真实使用者的日志落点：Run 返回后读该文件，必须能看到收尾那一行。
func TestShutdown_StoppedLogReachesConfiguredBackend(t *testing.T) {
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })

	logPath := filepath.Join(t.TempDir(), "app.log")
	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Logger = &bootstrapv1.Logger{Backends: []*bootstrapv1.Logger_Backend{{
		Type: "slog",
		Slog: &bootstrapv1.Logger_Slog{Level: "info", Format: "console", OutputPath: logPath},
	}}}

	a := assembleForTest(t, cfg, stubStandardHTTPProvider(), stubStandardGRPCProvider())
	runBriefly(t, a, 30*time.Millisecond)

	// 恢复 must 在 Run 退出时完成：否则后续进程级调用会写进未知后端。
	if got := log.GetLogger(); got != old {
		t.Fatalf("Run 返回后全局 logger 未被恢复（装配前 %T，现在 %T）", old, got)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("读日志文件 %s: %v", logPath, err)
	}
	logged := string(data)
	for _, want := range []string{"appkit started", "appkit stopped"} {
		if !strings.Contains(logged, want) {
			t.Errorf("配置的日志后端缺 %q——收尾日志没有到达配置后端：\n%s", want, logged)
		}
	}
}
