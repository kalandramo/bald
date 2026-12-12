// testmsg_home_test.go 钉住「跨适配器共享的测试消息模型只有一个家」（J2）。
//
// 立规因由（2026-12-12）：`transport/{kafka,rabbitmq}/testapi` 曾各有一份
// **逐字节相同**的 `Hygrothermograph`，且两处的**包名都叫 `api`**——
//
//   - 同一结构体两处重复：改一处忘另一处，两个适配器的测试就悄悄测了不同的
//     消息形状，而那正是集成测试唯一想验的东西；
//   - 目录叫 testapi、包名叫 api：`api.X` 指哪个要看 import 来路，且与
//     `pkg/appkit/api`（装配词汇层）撞名。
//
// 两处都已并入 `transport/internal/testmsg`。本判据防的是「下一个适配器又抄一份」。
package archgate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoPerAdapterTestMessagePackages 扫 transport/ 下所有目录，禁止出现名为
// `testapi` 的包目录。
//
// 为什么连名字都禁：这轮的问题恰好是「名字」（目录 testapi / 包名 api）。留下
// 名字就等于留下同一个入口，下一个人看到 `transport/x/testapi` 会以为那是惯例。
// 需要共享消息模型就往 `transport/internal/testmsg` 加，需要适配器私有的测试
// 数据就放在该包的 *_test.go 里（同包可见，不对外）。
func TestNoPerAdapterTestMessagePackages(t *testing.T) {
	root := repoRoot(t)
	base := filepath.Join(root, "transport")
	scanned := 0
	err := filepath.WalkDir(base, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		scanned++
		if d.Name() != "testapi" {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		t.Errorf("%s 又出现了 testapi 包——跨适配器的测试消息模型统一放 transport/internal/testmsg（J2：同一结构体两处重复 = 重复税）；"+
			"适配器私有的测试数据放该包的 *_test.go 里，不必新开包", rel)
		return nil
	})
	if err != nil {
		t.Fatalf("扫 transport/: %v", err)
	}
	// 防空转：transport/ 下的目录数少了说明遍历范围被改坏。
	if scanned < 20 {
		t.Fatalf("只扫到 %d 个目录（want ≥ 20）——判据可能已空转", scanned)
	}

	// 另一向：testmsg 必须真的被至少两个适配器用着。若哪天只剩一个引用，
	// 说明共享模型事实上退化成某个适配器的私有件，`internal/testmsg` 这个位置
	// 就名不副实了（应当并回那个适配器，而不是留一个空壳）。
	users := 0
	for _, dir := range []string{"kafka", "rabbitmq"} {
		matches, _ := filepath.Glob(filepath.Join(base, dir, "*_test.go"))
		for _, f := range matches {
			raw, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			if strings.Contains(string(raw), "transport/internal/testmsg") {
				users++
				break
			}
		}
	}
	if users < 2 {
		t.Errorf("transport/internal/testmsg 只被 %d 个适配器引用（want ≥ 2）——"+
			"共享模型退化成私有件时应并回该适配器，别留空壳", users)
	}
}
