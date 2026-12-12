package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenAppUsesFacadeVocabulary 钉住「生成树从公开门面起步」（P1-3）。
//
// 立规的因由：门面（app/assembly）存在的全部意义是让新人第一跳只见一个包。
// 只要生成器还在发 `std.Standard()` / `api.ConfigFile`，README 教的「从这里开始」
// 和用户真正拿到的骨架就是两套词汇——这类漂移不会有人报 bug，只会让门面慢慢
// 变成一个没人用的摆设。
//
// 判据刻意写成「必须出现 X、不得出现 Y」而不是整文件快照：模板细节（注释、
// 顺序）可以改，词汇归属不能偷偷改回去。
func TestGenAppUsesFacadeVocabulary(t *testing.T) {
	// guardFixture 覆盖 HTTP 面 + 组件 + 能力 + 域：四个 import 分支都会真实落盘。
	dir, _ := runGenAppInTemp(t, guardFixture())

	assemble, err := os.ReadFile(filepath.Join(dir, "internal", "bootstrap", "assemble.gen.go"))
	if err != nil {
		t.Fatalf("读 assemble.gen.go: %v", err)
	}
	src := string(assemble)

	for _, want := range []string{
		`"github.com/kalandramo/bald/app"`,
		"app.Standard()",
		"app.ConfigFile(",
		"app.WatchConfigFile(",
		"app.StrictContract()",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("生成的装配文件缺 %q——第一跳必须从 app 门面起步", want)
		}
	}
	for _, banned := range []string{
		"std.Standard()",
		`"github.com/kalandramo/bald/internal/appkit/std"`,
	} {
		if strings.Contains(src, banned) {
			t.Errorf("生成的装配文件仍出现 %q——词汇没跟着门面走", banned)
		}
	}

	// command.go 是「这个角色跑什么」的唯一入口，必须走 app.MustRun。
	entries, err := os.ReadDir(filepath.Join(dir, "cmd"))
	if err != nil {
		t.Fatalf("读 cmd 目录: %v", err)
	}
	found := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, "cmd", e.Name(), "app", "command.go"))
		if err != nil {
			t.Fatalf("读 %s 的 command.go: %v", e.Name(), err)
		}
		if !strings.Contains(string(b), "app.MustRun(") {
			t.Errorf("cmd/%s/app/command.go 未使用 app.MustRun——主入口仍停在 appkit.MustServe", e.Name())
		}
		found++
	}
	if found == 0 {
		t.Fatal("没有生成任何 cmd/<app>/app/command.go，判据空转")
	}
}
