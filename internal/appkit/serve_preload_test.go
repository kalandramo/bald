package appkit

import (
	"strings"
	"testing"

	bconf "github.com/kalandramo/bald/bconf"
)

// TestPreloadContract_StrictCatchesTypo 钉 S-4：预检（--plan / doctor 走
// preloadContract）此前不传 StrictContract，`server.htpp` 这类笔误在预检静默
// 通过、只在真实启动时判红——两个阶段面对的不是同一个契约集合（J9）。
func TestPreloadContract_StrictCatchesTypo(t *testing.T) {
	cfgFile := writeCfg(t, "app:\n  name: bald-test\nserver:\n  htpp:\n    addr: \":8080\"\n")
	_, _, _, err := preloadContract(bconf.NewBootstrap(), "", cfgFile, true, nil)
	if err == nil {
		t.Fatal("严格契约下预检应判红，实际通过——预检与启动的判定不一致")
	}
	if !strings.Contains(err.Error(), "unknown contract keys") {
		t.Errorf("错误应指向未知契约键，实际: %v", err)
	}
	if !strings.Contains(err.Error(), "htpp") {
		t.Errorf("错误应点名拼错的键，实际: %v", err)
	}
}

// TestPreloadContract_StrictCatchesEnvTypo 钉 env 腿：env 层在 Load 之后才
// 挂载，Load 的严格校验覆盖不到它，需在 MountEnv 后补一次未知键检查。不补的话，
// 只经环境变量到达的笔误仍只在真实启动时判红——「预检与启动同判」不成立。
func TestPreloadContract_StrictCatchesEnvTypo(t *testing.T) {
	cfgFile := writeCfg(t, "app:\n  name: bald-test\n")
	// bald-test → 前缀 BALD_TEST_，下划线视作路径分隔（与 K8s 命名习惯一致）。
	t.Setenv("BALD_TEST_SERVER_HTPP_ADDR", ":8080")

	_, _, _, err := preloadContract(bconf.NewBootstrap(), "", cfgFile, true, nil)
	if err == nil {
		t.Fatal("env 层的契约笔误在严格契约下应判红，实际通过")
	}
	if !strings.Contains(err.Error(), "htpp") {
		t.Errorf("错误应点名拼错的键，实际: %v", err)
	}
}

// TestPreloadContract_NonStrictStaysTolerant 钉「语义不回退」：未开启严格契约
// 的应用，预检行为与改造前完全一致（笔误照常放行）。
func TestPreloadContract_NonStrictStaysTolerant(t *testing.T) {
	cfgFile := writeCfg(t, "app:\n  name: bald-test\nserver:\n  htpp:\n    addr: \":8080\"\n")
	if _, _, _, err := preloadContract(bconf.NewBootstrap(), "", cfgFile, false, nil); err != nil {
		t.Fatalf("未开严格契约不应校验未知键，实际: %v", err)
	}
}

// TestPreloadContract_StrictAllowsDeclaredBusinessSections 钉业务段放行不回退：
// 白名单内的顶层段整棵放行，严格契约不能把业务配置一起判红。
func TestPreloadContract_StrictAllowsDeclaredBusinessSections(t *testing.T) {
	cfgFile := writeCfg(t, "app:\n  name: bald-test\nbiz:\n  notify:\n    addr: \":8080\"\n")
	if _, _, _, err := preloadContract(bconf.NewBootstrap(), "", cfgFile, true, []string{"biz"}); err != nil {
		t.Fatalf("声明的业务段应放行，实际: %v", err)
	}
	// 反证：同一份配置不给白名单时必须判红，否则上一条断言可能空转。
	if _, _, _, err := preloadContract(bconf.NewBootstrap(), "", cfgFile, true, nil); err == nil {
		t.Fatal("未声明业务段时应判红（否则白名单断言无意义）")
	}
}

func TestPreloadContract_StrictAllowsNestedBusinessEnvPath(t *testing.T) {
	cfgFile := writeCfg(t, "app:\n  name: bald-test\n")
	t.Setenv("BALD_TEST_WORKFLOW_ENGINE_BACKEND", "mixed")
	t.Setenv("BALD_TEST_WORKFLOW_ENGINE_DEFAULT_BACKEND", "postgres")

	_, _, settings, err := preloadContract(bconf.NewBootstrap(), "", cfgFile, true, []string{"workflow.engine"})
	if err != nil {
		t.Fatalf("nested workflow.engine env path should pass preload: %v", err)
	}
	workflow, ok := settings["workflow"].(map[string]any)
	if !ok {
		t.Fatalf("workflow settings missing: %#v", settings)
	}
	engine, ok := workflow["engine"].(map[string]any)
	if !ok || engine["backend"] != "mixed" || engine["default_backend"] != "postgres" {
		t.Fatalf("workflow.engine settings = %#v", workflow)
	}
}
