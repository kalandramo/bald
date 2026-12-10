// judgments_index_test.go 钉住「判据索引」与判据源码一致。
//
// 立规因由：仓库有 60+ 条 docscheck 判据，`--- FAIL: TestXxx` 印出来后，贡献者需要
// 一个地方查「这条盯住什么」。手写这份清单等于维护第二份事实（`docs/参考/README.md`
// 准入规则第 3 条禁止），所以索引由 `scripts/judgments.py` 从判据源码的紧邻注释派生，
// 本判据对账「文件内容 == 生成结果」。
//
// 两条约束因此自动生效：
//
//  1. 新增判据不写紧邻注释 → 索引里出现「（缺注释）」→ 本判据红；
//  2. 改了判据注释 / 增删判据没重生成 → 文件与生成结果不一致 → 本判据红。
package docscheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestJudgmentsIndexMatchesCode 把 docs/devel/zh-CN/判据索引.md 与脚本生成结果逐字对账。
//
// 脚本用 python3 跑：与 syft/dup-ratio 同源，仓里已经是「度量/派生工具用 python」
// 的既有分工，不为一个生成器引入 Go 依赖树。python3 不可用时**跳过而非失败**——
// 判据缺席要显式（t.Skip 带原因），不能伪装成绿。
func TestJudgmentsIndexMatchesCode(t *testing.T) {
	root := repoRoot(t)
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 不在 PATH，跳过判据索引对账（生成器 scripts/judgments.py 需要它）")
	}

	cmd := exec.Command(python, filepath.Join("scripts", "judgments.py"))
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("跑 scripts/judgments.py: %v", err)
	}
	want := string(out)

	path := filepath.Join(root, "docs", "devel", "zh-CN", "判据索引.md")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读 %s: %v（删掉索引不能把判据变成空转，用 python3 scripts/judgments.py --write 重建）", path, err)
	}

	if string(got) != want {
		// 两种原因修法不同，分别点名：缺注释要补注释，其余是忘重生成。
		if strings.Contains(want, "（缺注释）") {
			t.Errorf("生成结果里有判据缺紧邻注释——索引会把它们显示为「（缺注释）」，读者查不到它盯什么。\n" +
				"补一条紧邻注释（`// TestXxx 盯住什么。` 的形式），再 `python3 scripts/judgments.py --write` 重生成。")
		}
		t.Errorf("判据索引与生成结果不一致——用 `python3 scripts/judgments.py --write` 重生成并让 diff 进评审。\n"+
			"常见原因：① 新增判据没写紧邻注释；② 改了判据注释；③ 增删判据后忘重生成。\n"+
			"文件 %d 行，生成结果 %d 行", len(strings.Split(string(got), "\n")), len(strings.Split(want, "\n")))
	}

	// 防空转：索引必须真的收录了判据（生成器坏掉时上面两条会「一致地空」，形同没判）。
	if !strings.Contains(want, "共 **") {
		t.Fatalf("生成结果缺少判据计数行——生成器或扫描范围失效，判据已空转")
	}
	if n := strings.Count(want, "| `Test"); n < 40 {
		t.Fatalf("索引只收录 %d 条判据（< 40）——扫描范围被改坏或路径失效", n)
	}
}
