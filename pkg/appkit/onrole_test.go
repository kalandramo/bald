// onrole_test.go 钉住 OnRole 的**应用顺序**语义（2026-12-10 选项体检第二处命中）。
//
// OnRole(role, opts...) 在应用时读 d.Role 判断是否落地，而 Option 按**注册序**
// 应用。于是「先写 OnRole、后写 WithRole」这种自然写法（先说「api 角色下加这个」，
// 再说「我是 api 角色」）会让包里的接线被**静默丢弃**：服务起得来，那个角色少了
// 一块面。探查实测（本轮体检的第一步）：
//
//	OnRole("api", ConfigFile("x")).Apply(&Decl{})  →  ConfigFile == ""
//
// 与「多角色时针对别的角色」在应用期不可区分，但后果完全不同——前者是缺陷，
// 后者是合法跳过。所以不在这里猜意图，而是记一笔（Decl.RoleScopedDropped）由
// compilePlan fail-fast，报错文案给出两种修法。
package appkit

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// TestOnRole_AfterRoleApplies 正常序：WithRole 在前，包内接线落地且无丢弃记录。
//
// 断言在 Decl 层而不是 Plan 层：Compile 不给 std 时不产 server.http 节点，
// 用计划形状判「接线在不在」会得到一条永远为假的断言（本轮写测试时踩到）。
func TestOnRole_AfterRoleApplies(t *testing.T) {
	d := newDecl(
		api.WithRole("api"),
		api.OnRole("api", api.WithHTTP(http.NotFoundHandler())),
	)
	if d.Role != "api" {
		t.Fatalf("Decl.Role = %q, want api", d.Role)
	}
	if d.HTTPHandler == nil {
		t.Fatal("OnRole 包里的 HTTP 面没落地——接线丢了")
	}
	if len(d.RoleScopedDropped) != 0 {
		t.Fatalf("正常序不该有丢弃记录: %v", d.RoleScopedDropped)
	}
}

// TestOnRole_BeforeRoleFailsFast 反序：包内接线已丢，必须启动期失败并指路。
func TestOnRole_BeforeRoleFailsFast(t *testing.T) {
	cfgPath := writePlanConfig(t, "onrole-late", "")
	_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.OnRole("api", api.WithHTTP(http.NotFoundHandler())),
		api.WithRole("api"),
	)
	if err == nil {
		t.Fatal("OnRole 在 WithRole 之前应 fail-fast——包内选项已静默丢弃")
	}
	for _, want := range []string{"OnRole", "WithRole", "dropped"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("报错须指出问题与两种修法（缺 %q）: %v", want, err)
		}
	}
}

// TestOnRole_OtherRoleSkipsSilently 合法跳过：角色已声明为别的角色，
// 针对本角色的接线不落地、也不报错（多角色二进制里这是正常形态）。
func TestOnRole_OtherRoleSkipsSilently(t *testing.T) {
	d := newDecl(
		api.WithRole("worker"),
		api.OnRole("api", api.WithHTTP(http.NotFoundHandler())),
	)
	if d.HTTPHandler != nil {
		t.Fatal("worker 角色不该带上 api 角色包的 HTTP 面")
	}
	if len(d.RoleScopedDropped) != 0 {
		t.Fatalf("角色已声明、只是不匹配，不该记丢弃: %v", d.RoleScopedDropped)
	}
}

// TestOnRole_SingleRoleAppRejected 单角色应用用 OnRole = 使用错误（角色恒空）。
func TestOnRole_SingleRoleAppRejected(t *testing.T) {
	cfgPath := writePlanConfig(t, "onrole-single", "")
	_, err := Compile(context.Background(), api.ConfigFile(cfgPath),
		api.OnRole("api", api.WithHTTP(http.NotFoundHandler())),
	)
	if err == nil {
		t.Fatal("单角色应用用 OnRole 应报错——它永远不会落地")
	}
}
