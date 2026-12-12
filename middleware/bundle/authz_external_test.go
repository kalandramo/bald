// authz_external_test.go 钉住授权姿态的三道闸 + Logging 的后写覆盖语义。
//
// 授权静默是 2026-12-10 体检发现的第二处：只注入 Authn 不注入 Authz 时链里
// 没有授权层，而此前**没有任何提示**（Authn 有姿态检查，Authz 没有）。认证
// 回答「你是谁」、授权回答「你能做什么」，只做前一半是经典越权形态——它的
// 可怕之处正是安静：服务起得来、登录成功、所有人都能调所有接口。
package bundle

import (
	"strings"
	"testing"
)

// TestAuthzExternal_PassesVerify Authn 在本链 + 声明授权在别处 → 姿态已决定。
func TestAuthzExternal_PassesVerify(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []Option
	}{
		{"认证+授权都在链上", []Option{Authn(&stubAuthn{}), Authz(&stubAuthz{})}},
		{"认证在链、授权在域内", []Option{Authn(&stubAuthn{}), AuthzExternal("域路由组的 AuthedGroup 内")}},
		{"认证在链、只认证不鉴权", []Option{Authn(&stubAuthn{}), AuthzExternal("内部服务：所有已认证主体均可访问")}},
		{"认证与授权都在域内", []Option{AuthnExternal("域内自持"), AuthzExternal("域内自持")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := New(tc.opts...).Verify(); err != nil {
				t.Fatalf("Verify = %v, want nil", err)
			}
		})
	}
}

// TestAuthzExternal_RejectsEmptyReason 空理由不能把「无授权层」按掉。
func TestAuthzExternal_RejectsEmptyReason(t *testing.T) {
	for _, reason := range []string{"", "  ", "\t\n"} {
		err := New(Authn(&stubAuthn{}), AuthzExternal(reason)).Verify()
		if err == nil || !strings.Contains(err.Error(), "AUTHZ_EXTERNAL_NO_REASON") {
			t.Fatalf("理由 %q 应报 NO_REASON，got %v", reason, err)
		}
	}
}

// TestAuthzExternal_Conflicts AuthzExternal 与 Authz/Public 同时给是自相矛盾。
func TestAuthzExternal_Conflicts(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []Option
	}{
		{"Authz + AuthzExternal", []Option{Authn(&stubAuthn{}), Authz(&stubAuthz{}), AuthzExternal("域内")}},
		{"Public + AuthzExternal", []Option{Public(), AuthzExternal("域内")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := New(tc.opts...).Verify()
			if err == nil || !strings.Contains(err.Error(), "AUTHZ_POSTURE_CONFLICT") {
				t.Fatalf("%s 应报姿态冲突，got %v", tc.name, err)
			}
		})
	}
}

// TestAuthzUndeclared_WarnsOnChainBuild 只接认证不表态授权 → 产出链时告警
// （不阻断：Verify 是显式调用才 fail-fast；产出链这条路径给警告）。
func TestAuthzUndeclared_WarnsOnChainBuild(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build func(*Bundle)
	}{
		{"Gin", func(b *Bundle) { b.Gin() }},
		{"gRPC", func(b *Bundle) { b.GRPCInterceptors() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := captureWarn(t)
			tc.build(New(Authn(&stubAuthn{})))
			if got := out(); !strings.Contains(got, "AUTHZ_UNDECLARED") {
				t.Fatalf("只接认证未表态授权，%s 面必须告警，got %q", tc.name, got)
			}
		})
	}
}

// TestLogging_ReopensAfterNoLogging 后写覆盖前写：显式给 Logging 就是「要日志」。
//
// 修复前 Logging(skipPaths) 只设 skipPaths、不置 logging=true，于是
// New(NoLogging(), Logging([]string{...})) 得到 logging=false + 一份永远读不到
// 的跳过表——后写覆盖的直觉失效且完全静默。
func TestLogging_ReopensAfterNoLogging(t *testing.T) {
	b := New(NoLogging(), Logging([]string{"/healthz"}))
	if !b.logging {
		t.Fatal("Logging 在 NoLogging 之后没把日志重新打开（skipPaths 会永远读不到）")
	}
	if len(b.loggingSkip) != 1 {
		t.Fatalf("skipPaths 未保留：%v", b.loggingSkip)
	}
	// 反过来：NoLogging 在后，仍应关闭。
	if b2 := New(Logging([]string{"/healthz"}), NoLogging()); b2.logging {
		t.Fatal("NoLogging 在后应当关闭日志")
	}
}
