package codegen

import (
	"strings"
	"testing"
)

// TestGenAppRoleEnum 钉住生成的角色枚举（P1-4）。
//
// 立规的因由：角色名此前只是散落的字符串字面量（Options("api") 与 case "api":）。
// 拼错（workre）不会在编译期被发现，而是一路走到装配期以「空装配」失败——报错
// 里既没有拼错的角色名，也没有可用清单。生成器把声明固化成 Role 常量 + ParseRole
// 之后，写错常量编译期就红，外部输入走 ParseRole 拿到可处置的错误。
//
// 判据盯三处，缺一即退化成「看起来有枚举」：
//  1. roles.gen.go 真的落了盘（多角色树专属）；
//  2. 常量与角色名一一对应（声明序）；
//  3. Options 的形参是 Role、switch 用常量，且 ParseRole 的错误格式带可用清单。
func TestGenAppRoleEnum(t *testing.T) {
	_, all := renderAppTree(t, fanoutFixture(t))

	for _, want := range []string{
		"type Role string",
		`RoleApi Role = "api"`,
		`RoleRunner Role = "runner"`,
		`unknown role %q; available roles: %s`,
		"func ParseRole(s string) (Role, error)",
		"func Roles() []Role",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("生成物缺 %q——角色枚举没有真正落地", want)
		}
	}
	// 形参与分派：Options 收 Role，switch 用常量（写字符串就等于没上类型）。
	for _, want := range []string{
		"func Options(role Role) []app.Option",
		"case RoleApi:",
		"case RoleRunner:",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("生成物缺 %q", want)
		}
	}
	// 单角色树不该多出一个只有一项的枚举文件（多一份要读的东西）。
	_, single := renderAppTree(t, guardFixture())
	if strings.Contains(single, "func ParseRole(") {
		t.Error("单角色树不该生成 roles.gen.go：Options() 无参，多一个角色枚举只是噪音")
	}
}
