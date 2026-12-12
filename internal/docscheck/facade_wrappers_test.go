// facade_wrappers_test.go 钉住 pkg/ 能力包的顶层转发壳（ADR-0008）。
//
// 两条判据，方向相反、缺一不可：
//
//	TestFacadeWrappersMatchPackage  磁盘上的壳 == 真身导出面的渲染结果（逐字节）
//	TestPkgPackagesHaveFacade       pkg/ 下每个能力包都必须有壳（新增子包不建壳即红）
//
// 为什么用「渲染结果逐字节比对」而不是「数导出符号数量」：数量对得上但签名改错
// （参数互换、返回类型变了）是最容易漏的一类——那正是 app/assembly 门面用
// `type X = pkg.X` 而不是复制定义时要防的。渲染用的是**与生成器同一份**
// internal/facade 代码（不是 exec go run），两侧不可能悄悄分叉。
//
// 为什么这些壳**不进**门面 API 快照：快照的语义是「Stable 档的承诺」，而
// `snapshotPackages` 有 TestSnapshotScopeIsStableTier 强制该口径。壳的签名集合
// 由本文件逐字节钉住，强度等价，且不把 17 个新包提前升成 Stable（它们随下个
// 发布窗口观察后再定档）。
package docscheck

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kalandramo/bald/internal/facade"
)

// facadeManifestPath 是清单的唯一位置（生成器与判据都读它）。
const facadeManifestPath = "tools/facadegen/facades.txt"

// facadeExempt 是不建壳的 pkg 一级目录，附带理由（判据会核对理由非空）。
//
// 两条豁免都不是"暂时没做"，而是设计结论（ADR-0008「刻意不归位」）：
//   - appkit 家族是装配引擎，app / assembly 已是它的门面；把引擎摆到顶层等于给
//     「一门面」开第二个总入口。
//   - metrics 与顶层 bald/metrics 同名不同义（请求级 vs 传输级），合成一条路径
//     会让两个语义重叠。
var facadeExempt = map[string]string{
	"appkit":  "装配引擎；app / assembly 是它的门面（ADR-0008 刻意不归位①）",
	"metrics": "与顶层 bald/metrics 同名不同义，请求级 vs 传输级（ADR-0008 刻意不归位②）",
}

// TestFacadeWrappersMatchPackage 对账「磁盘壳 == 渲染结果」。
func TestFacadeWrappersMatchPackage(t *testing.T) {
	root := repoRoot(t)
	entries, err := facade.LoadManifest(filepath.Join(root, facadeManifestPath))
	if err != nil {
		t.Fatalf("读清单: %v", err)
	}
	// 防空转：清单被改坏（比如整段注释掉）时本判据什么也不判。
	// 迁移窗口（ADR-0009）内清单会逐批缩短，下限放到 1；判据主体是逐条对账，
	// 只要有条目就会真的检查。迁移完成后本判据与 facadegen 一并退役。
	if len(entries) < 1 {
		t.Fatalf("清单解析到 0 条——清单格式变了会让本判据静默空转")
	}

	for _, e := range entries {
		e := e
		want, err := facade.Render(e, root)
		if err != nil {
			t.Errorf("%s: 渲染失败: %v", e.Name, err)
			continue
		}
		path := filepath.Join(root, e.Name, "facade.go")
		got, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: 读 %s: %v（缺壳，或目录名与清单不一致）", e.Name, path, err)
			continue
		}
		if bytes.Equal(got, want) {
			continue
		}
		// 分三种原因点名，修法不同：漏声明 / 多声明 / 签名漂移。
		t.Errorf("%s: 壳与真身导出面不一致——跑 `go run ./tools/facadegen` 重生成并让 diff 进评审。\n"+
			"  常见原因：① %s 新增/删除/改了导出签名没重生成；② 手改了生成文件。", e.Name, e.Src)
	}
}

// TestPkgPackagesHaveFacade 反向：pkg/ 下每个能力包都必须有顶层壳。
//
// 这条防的是「新增了 pkg/foo 却没人建壳」——那种情况下使用者没有正名路径可用，
// 而清单看上去还是完整的（因为它只列了旧的）。
func TestPkgPackagesHaveFacade(t *testing.T) {
	root := repoRoot(t)
	entries, err := facade.LoadManifest(filepath.Join(root, facadeManifestPath))
	if err != nil {
		t.Fatalf("读清单: %v", err)
	}

	covered := map[string]bool{}
	nestedFamily := map[string]bool{}
	for _, e := range entries {
		covered[e.Src] = true
		// pkg/appkit/segment 这类「族内单点归位」：让 appkit 整个一级目录不被判缺。
		if rest, ok := strings.CutPrefix(e.Src, "pkg/"); ok {
			if i := strings.Index(rest, "/"); i > 0 {
				nestedFamily[rest[:i]] = true
			}
		}
		// 反向完整性：清单里的真身必须真实存在（否则重命名后清单在指向空处）。
		if fi, err := os.Stat(filepath.Join(root, e.Src)); err != nil || !fi.IsDir() {
			t.Errorf("清单列了 %s，但该目录不存在——真身被改名/删除后清单没跟着改", e.Src)
		}
	}

	pkgDir := filepath.Join(root, "pkg")
	items, err := os.ReadDir(pkgDir)
	if err != nil {
		t.Fatalf("读 pkg/: %v", err)
	}
	checked := 0
	for _, it := range items {
		if !it.IsDir() {
			continue
		}
		name := it.Name()
		checked++
		if reason, exempt := facadeExempt[name]; exempt {
			if strings.TrimSpace(reason) == "" {
				t.Errorf("豁免 %s 没有理由——豁免必须写明为什么（ADR-0008 刻意不归位）", name)
			}
			if covered["pkg/"+name] {
				t.Errorf("%s 在豁免表里，但清单又给它建了壳——两边必须选一个", name)
			}
			continue
		}
		if covered["pkg/"+name] || nestedFamily[name] {
			continue
		}
		t.Errorf("pkg/%s 没有顶层转发壳——在 %s 里加一行（<src> <name> <说明>）并跑 `go run ./tools/facadegen`；"+
			"确实是内部件的，在 facadeExempt 里登记理由", name, facadeManifestPath)
	}
	// 防空转：pkg/ 下一级目录数少了说明遍历坏了。
	// 同上：pkg/ 会逐批缩短，下限放到 1（主体是逐包检查）。
	if checked < 1 {
		t.Fatalf("pkg/ 下扫到 0 个一级目录——判据可能已空转")
	}
}
