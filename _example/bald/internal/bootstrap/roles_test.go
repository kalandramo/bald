package bootstrap

import (
	"strings"
	"testing"
)

// TestParseRole_ListsAvailableRoles 钉住角色解析的错误可处置性（P1-4）。
//
// 立规的因由：角色名此前只是字符串字面量，写错（workre）会一路走到装配期，
// 以「appkit: assembly is empty」失败——报错里既没有拼错的角色名，也没有可用
// 清单，只能靠读生成代码猜。这条判据要求错误同时给出两者。
func TestParseRole_ListsAvailableRoles(t *testing.T) {
	if got, err := ParseRole("worker"); err != nil || got != RoleWorker {
		t.Fatalf("ParseRole(worker) = (%v, %v)，want (RoleWorker, nil)", got, err)
	}

	_, err := ParseRole("workre")
	if err == nil {
		t.Fatal("ParseRole(workre) 应当报错")
	}
	msg := err.Error()
	for _, want := range []string{`unknown role "workre"`, "available roles:", "api", "worker"} {
		if !strings.Contains(msg, want) {
			t.Errorf("错误信息缺 %q：%s", want, msg)
		}
	}
	// 清单来自生成的角色声明，不是手写第二份——数量对不上说明枚举漏了角色。
	if len(Roles()) != len(roleNames) {
		t.Errorf("Roles() 有 %d 个角色，roleNames 有 %d 个：两份清单漂移", len(Roles()), len(roleNames))
	}
}
