// logger_slot_owner_test.go 钉住 logger 槽的**所有权**语义（ADR-0004 二期收口）：
// 容器负责还原全局写入的前提是「只有装过的容器才还原」。
//
// 为什么值得独立判据：restore 抹错全局 Logger 是静默事故——不 panic、不报错，
// 只是从此以后所有日志都不见了。单 App 时发现不了（未装过时 SetLogger(nil) 回退
// nop，与「本来就没装」同观感）；一进程两个 App 时才显形，而那正是 ADR-0004
// 要支持的多实例场景。判据三条各挡一种「抹错」。
package appkit

import (
	"context"
	"testing"

	"github.com/kalandramo/bald/log"
)

// sentinelLogger 是可比较的日志后端桩（只用于身份比对，不实现任何行为）。
type sentinelLogger struct{ id string }

func (sentinelLogger) Debug(context.Context, string, ...any) {}
func (sentinelLogger) Info(context.Context, string, ...any)  {}
func (sentinelLogger) Warn(context.Context, string, ...any)  {}
func (sentinelLogger) Error(context.Context, string, ...any) {}
func (sentinelLogger) Enabled(log.Level) bool                { return false }
func (s sentinelLogger) With(...any) log.Logger              { return s }

// TestLoggerSlot_NeverInstalledRestoreIsNoop 从未 install 的槽调用 restore 不得
// 改动全局 Logger。
//
// 可达路径：closeLogger 的 defer 在 loadConfig 成功后注册，而 install 在阶段 B；
// 中间的 Resolve 失败（能力缺失 fail-fast）会让从未 install 的 App 走到 restore。
func TestLoggerSlot_NeverInstalledRestoreIsNoop(t *testing.T) {
	prev := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(prev) })

	sentinel := sentinelLogger{id: "running-app"}
	log.SetLogger(sentinel)

	var slot loggerSlot
	slot.restore() // 从未 install

	if got := log.GetLogger(); got != log.Logger(sentinel) {
		t.Fatalf("未 install 的槽 restore 后全局 Logger 被改成了 %T——它抹掉了另一个在跑 App 的日志后端", got)
	}
}

// TestLoggerSlot_InstallThenRestore 装过的槽 restore 恢复装配前的全局 Logger
// 并兑现 cleanup（一次，且只一次）。
func TestLoggerSlot_InstallThenRestore(t *testing.T) {
	prev := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(prev) })

	outer := sentinelLogger{id: "before-app"}
	log.SetLogger(outer)

	var slot loggerSlot
	var cleaned int
	boot := sentinelLogger{id: "app-boot"}
	slot.install(boot, func() { cleaned++ })

	if got := slot.current(); got != log.Logger(boot) {
		t.Fatalf("install 后槽内应为本 App 的 boot Logger, got %T", got)
	}
	if got := log.GetLogger(); got != log.Logger(boot) {
		t.Fatalf("install 应把全局切到本 App 的 boot Logger, got %T", got)
	}

	slot.restore()
	if got := log.GetLogger(); got != log.Logger(outer) {
		t.Fatalf("restore 应恢复装配前的全局 Logger, got %T", got)
	}
	if cleaned != 1 {
		t.Fatalf("cleanup 调用次数 = %d, want 1", cleaned)
	}

	// 幂等：再还原一次不得二次兑现 cleanup，也不得把全局改回去。
	slot.restore()
	if cleaned != 1 {
		t.Errorf("重复 restore 触发了第二次 cleanup（%d）——双重释放", cleaned)
	}
	if got := log.GetLogger(); got != log.Logger(outer) {
		t.Errorf("重复 restore 改动了全局 Logger, got %T", got)
	}
}

// TestLoggerSlot_TwoAppsNeverCrossRestore 两 App 场景：A 装过，B 没装过就退出，
// 不得影响 A（这正是 ADR-0004 一期「一进程多 App」那条场景的反面）。
func TestLoggerSlot_TwoAppsNeverCrossRestore(t *testing.T) {
	prev := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(prev) })

	outer := sentinelLogger{id: "process-default"}
	log.SetLogger(outer)

	var a loggerSlot
	aBoot := sentinelLogger{id: "app-a"}
	a.install(aBoot, nil)

	// B 在阶段 B 之前失败退出：closeLogger → restore，但它从未 install。
	var b loggerSlot
	b.restore()

	if got := log.GetLogger(); got != log.Logger(aBoot) {
		t.Fatalf("App B 的退出把 App A 的全局 Logger 换成了 %T——多实例场景下 A 会静默失声", got)
	}

	a.restore()
	if got := log.GetLogger(); got != log.Logger(outer) {
		t.Fatalf("A 正常还原后应为进程原值, got %T", got)
	}
}
