// authn_external_test.go 钉住 AuthnExternal 的三条边界（2026-12-10 真实消费者实测得出）。
//
// 起因：bald-admin 的 gin 面把认证挂在**域注册的路由组**上（AuthedGroup 里传
// authn），bundle 只产装配层横切链，看不到域内部——于是 Verify 报
// AUTHN_UNDECLARED，日志打出「链中无认证层，服务等同公开」。而实测业务路由
// 返回 401，服务根本不公开：**字面正确、语义误导**，运维会当安全事件处理。
//
// 但这个口子不能随便开——「声明认证在别处」若可以靠空理由或与 Authn/Public
// 混用来按掉告警，它就退化成掩盖遗漏的开关。所以三条边界各有一条判据：
//
//  1. 给了理由 → Verify 通过且两个产出点都不告警（这是它的用途）；
//  2. 空理由 → 报 NO_REASON（不是「静默通过」，也不是并进「未决定」）；
//  3. 与 Authn/Public 同时给 → 报 POSTURE_CONFLICT（姿态不能自相矛盾）。
package bundle

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/kalandramo/bald/log"
	bslog "github.com/kalandramo/bald/log/bslog"
)

// captureWarn 把全局 logger 换成收集器，返回读缓冲区的函数。
func captureWarn(t *testing.T) func() string {
	t.Helper()
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })
	buf := &bytes.Buffer{}
	log.SetLogger(bslog.New(bslog.NewOptions(),
		bslog.WithHandler(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	return func() string { return buf.String() }
}

// TestAuthnExternal_SilencesWarningOnBothFaces 给了理由即「姿态已决定」：
// Verify 通过，且 Gin() 与 GRPCInterceptors() 两个产出点都不出告警。
//
// 两个面都测：告警由 warnIfUndeclaredAuthn 在**各自的产出点**触发，只修一边
// 会让另一半继续误报。
func TestAuthnExternal_SilencesWarningOnBothFaces(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build func(*Bundle)
	}{
		{"Gin", func(b *Bundle) { b.Gin() }},
		{"gRPC", func(b *Bundle) { b.GRPCInterceptors() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := captureWarn(t)
			b := New(AuthnExternal("认证在域路由组的 AuthedGroup 内"))
			if err := b.Verify(); err != nil {
				t.Fatalf("AuthnExternal 给了理由，Verify 应通过，got %v", err)
			}
			tc.build(b)
			if got := out(); strings.Contains(got, "AUTHN_UNDECLARED") || strings.Contains(got, "等同公开") {
				t.Fatalf("声明了认证在别处，%s 面仍告警「%s」——这正是本次要消除的误导", tc.name, got)
			}
		})
	}
}

// TestAuthnExternal_RejectsEmptyReason 空理由不算声明：不能靠一个空字符串
// 把「服务等同公开」的告警按掉——那是安全姿态，必须能回答「认证在哪」。
func TestAuthnExternal_RejectsEmptyReason(t *testing.T) {
	for _, reason := range []string{"", "   ", "\n\t"} {
		b := New(AuthnExternal(reason))
		err := b.Verify()
		if err == nil {
			t.Fatalf("理由 %q 应被拒（空/纯空白不能算声明），Verify 却通过", reason)
		}
		if !strings.Contains(err.Error(), "AUTHN_EXTERNAL_NO_REASON") {
			t.Fatalf("理由 %q 的报错应点名 NO_REASON（修法是「补一句认证在哪」），got %v", reason, err)
		}
	}
}

// TestAuthnExternal_ConflictsWithAuthnAndPublic 姿态自相矛盾必须报冲突。
//
// 为什么不是「更安全」：同时写「认证在本链」与「认证在别处」，读代码的人无法
// 判断哪条是真的；而 Public 语义相反（有意公开），与「需要认证」并存更矛盾。
func TestAuthnExternal_ConflictsWithAuthnAndPublic(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []Option
	}{
		{"Authn + AuthnExternal", []Option{Authn(&stubAuthn{}), AuthnExternal("域自持")}},
		{"Public + AuthnExternal", []Option{Public(), AuthnExternal("域自持")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := New(tc.opts...).Verify()
			if err == nil {
				t.Fatalf("%s 应报姿态冲突，Verify 却通过", tc.name)
			}
			if !strings.Contains(err.Error(), "AUTHN_POSTURE_CONFLICT") {
				t.Fatalf("%s 的报错应点名 POSTURE_CONFLICT，got %v", tc.name, err)
			}
		})
	}
}

// TestAuthnExternal_UndeclaredStillWarns 回归保护：这个 Option 的存在不能让
// 「真的没决定」也变安静——否则它就是掩盖遗漏的开关。
func TestAuthnExternal_UndeclaredStillWarns(t *testing.T) {
	out := captureWarn(t)
	New().Gin()
	if got := out(); !strings.Contains(got, "AUTHN_UNDECLARED") {
		t.Fatalf("未声明姿态仍必须告警，got %q", got)
	}
}
