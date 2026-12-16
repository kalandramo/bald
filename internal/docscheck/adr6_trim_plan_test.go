// adr6_trim_plan_test.go 钉住「ADR-6 大版本 proto 裁剪：执行清单」这份文件与代码的一致性。
//
// 为什么值得判据：这份清单是**裁剪作业的唯一依据**——大版本第一动作要照它删字段。清单与
// proto 一旦漂移，后果是「照清单执行 = 删错字段」或「漏删」，而两者都不可逆（reserved 不复用）。
// 历史层的冻结规格写死了 2026-11-27 的快照数字，但它不是可执行文件；这份现状清单才是。
//
// 三条判据：
//
//  1. 三张表（待裁 / 已实现 / 特判）**恰好覆盖** Server 的全部消息型字段：完备、无重复、
//     无遗漏，且每行字段号与 proto 描述符一致；
//  2. 字段号 30 仍处于 reserved（rocketmq 已退役，不许复活）；
//  3. 「已实现」那张表与 CLI 的 implementedServerFaces 白名单**双向相等**——跨 module，
//     用 AST 读字面量（cli 是零 replace 的独立 module，无法 import）。
package docscheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// protoServerFaces 返回 Server 的全部消息型字段（非列表）：名字 → 字段号。
//
// 用编译进来的描述符而不是解析 .proto 文本：这就是 bconf 实际发布出去的那份定义，
// 文本与生成产物若有偏差，以描述符为准才是对的（`TestGeneratedMatchesProto` 另有
// 一条腿管文本↔产物）。
func protoServerFaces(t *testing.T) map[string]int {
	t.Helper()
	fields := (&bootstrapv1.Server{}).ProtoReflect().Descriptor().Fields()
	out := make(map[string]int, fields.Len())
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if fd.Kind() != protoreflect.MessageKind || fd.IsList() {
			continue
		}
		out[fd.TextName()] = int(fd.Number())
	}
	if len(out) == 0 {
		t.Fatal("Server 没有消息型字段——判据失去对象")
	}
	return out
}

// parseFaceTable 解析 `名字|字段号` 形的围栏表。
func parseFaceTable(t *testing.T, doc, tag string) map[string]int {
	t.Helper()
	// 围栏必须存在；内容允许为空——待裁表在裁剪完成后就是空的（见下方
	// TestADR6TrimPlanMatchesProto 的空表分支）。区分「围栏缺失」与「围栏空」：
	// 前者是清单被删，后者是裁剪到位的合法终态。
	if !strings.Contains(doc, "```"+tag) {
		t.Fatalf("围栏 ```%s 不存在——裁剪清单缺这一节", tag)
	}
	lines := fencedLines(doc, tag)
	out := make(map[string]int, len(lines))
	for _, line := range lines {
		name, numStr, ok := strings.Cut(strings.TrimSpace(line), "|")
		if !ok {
			t.Fatalf("```%s 里 %q 不是 名字|字段号 形", tag, line)
		}
		num, err := strconv.Atoi(strings.TrimSpace(numStr))
		if err != nil {
			t.Fatalf("```%s 里 %q 的字段号不是整数", tag, line)
		}
		if _, dup := out[name]; dup {
			t.Errorf("```%s 重复列了面 %q——同一面不能归两类", tag, name)
		}
		out[name] = num
	}
	return out
}

// TestADR6TrimPlanMatchesProto 三张表恰好覆盖全部字段，且字段号一致。
func TestADR6TrimPlanMatchesProto(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "adr6-proto-trim-plan.md"))
	if err != nil {
		t.Fatalf("读裁剪清单: %v", err)
	}
	doc := string(raw)

	trim := parseFaceTable(t, doc, "adr6-trim-faces")
	kept := parseFaceTable(t, doc, "adr6-kept-faces")
	special := parseFaceTable(t, doc, "adr6-special-faces")

	if len(kept) == 0 || len(special) == 0 {
		t.Fatalf("「已实现」或「特判」表被清空（%d / %d）——这两张永远不该空",
			len(kept), len(special))
	}
	if len(trim) == 0 {
		// 裁剪到位的合法终态：proto 里无白名单外的面，由下方覆盖断言兜底
		// （任何实际字段都必须落在 kept/special 里）。
		t.Logf("待裁表为空：ADR-6 裁剪已完成")
	}

	// 汇总三表并按 proto 描述符逐项核对。
	declared := map[string]int{}
	for _, tbl := range []struct {
		tag   string
		faces map[string]int
	}{
		{"adr6-trim-faces", trim},
		{"adr6-kept-faces", kept},
		{"adr6-special-faces", special},
	} {
		for name, num := range tbl.faces {
			if prev, dup := declared[name]; dup {
				t.Errorf("面 %q 同时出现在多张表里（%d 与 %d 的归类冲突）", name, prev, num)
				continue
			}
			declared[name] = num
		}
	}

	actual := protoServerFaces(t)
	for name, num := range actual {
		got, ok := declared[name]
		if !ok {
			t.Errorf("proto 里有面 %q(=%d)，但三张表都没列它——裁剪清单漏了，照清单执行会漏删",
				name, num)
			continue
		}
		if got != num {
			t.Errorf("面 %q 的字段号在清单里是 %d，proto 里是 %d——清单已过期", name, got, num)
		}
	}
	for name, num := range declared {
		if _, ok := actual[name]; !ok {
			t.Errorf("清单列了面 %q(=%d)，但 proto 里没有这个字段——清单已过期（这类面若已删，要从表里移除）",
				name, num)
		}
	}
	if len(actual) != len(declared) {
		t.Errorf("字段数不一致：proto %d 个，清单 %d 个", len(actual), len(declared))
	}

	// 已退役的 rocketmq 字段号必须还在 reserved 里——bconf-r02「号不复用」是纪律，
	// 清单的「删字段 + reserved」那一步就是照它执行的。
	reserved := (&bootstrapv1.Server{}).ProtoReflect().Descriptor().ReservedRanges()
	found := false
	for i := 0; i < reserved.Len(); i++ {
		r := reserved.Get(i)
		if int(r[0]) <= 30 && 30 <= int(r[1]) {
			found = true
			break
		}
	}
	if !found {
		t.Error("字段号 30 不在 reserved 里——rocketmq 退役的号不许复活（bconf-r02）")
	}
}

// TestADR6KeptFacesMatchCLIWhitelist 「已实现」表与 CLI 白名单双向相等。
//
// 跨 module：cli 是零 replace 的独立 module，docscheck 不能 import 它的代码，只能读
// AST 里的字面量集合（与错误码表的跨 module 对账同型）。
func TestADR6KeptFacesMatchCLIWhitelist(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "adr6-proto-trim-plan.md"))
	if err != nil {
		t.Fatalf("读裁剪清单: %v", err)
	}
	kept := parseFaceTable(t, string(raw), "adr6-kept-faces")

	cliFaces := cliImplementedServerFaces(t, root)
	if len(cliFaces) == 0 {
		t.Fatal("CLI 白名单里没读到任何面——AST 解析失效，判据会空转")
	}

	for name := range kept {
		if !cliFaces[name] {
			t.Errorf("清单的「已实现」表列了 %q，但 CLI 的 implementedServerFaces 没有它"+
				"——文档与 Gate2 白名单漂移（照清单裁剪后 Gate2 会拒掉一个已实现面）", name)
		}
	}
	for name := range cliFaces {
		if _, ok := kept[name]; !ok {
			t.Errorf("CLI 白名单有 %q，但清单的「已实现」表没有它——新增已实现面必须同时进清单", name)
		}
	}
	if len(kept) != len(cliFaces) {
		t.Errorf("条目数不一致：清单 %d 个，CLI 白名单 %d 个", len(kept), len(cliFaces))
	}
}

// cliImplementedServerFaces 解析 cli/internal/codegen/appspec_contract.go 里
// `implementedServerFaces` 的 serverFaceSpec.name 字段。
func cliImplementedServerFaces(t *testing.T, root string) map[string]bool {
	t.Helper()
	path := filepath.Join(root, "cli", "internal", "codegen", "appspec_contract.go")
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("解析 %s: %v", path, err)
	}
	out := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, name := range vs.Names {
			if name.Name != "implementedServerFaces" || i >= len(vs.Values) {
				continue
			}
			lit, ok := vs.Values[i].(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, el := range lit.Elts {
				face, ok := el.(*ast.CompositeLit)
				if !ok {
					continue
				}
				for _, field := range face.Elts {
					kv, ok := field.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					key, ok := kv.Key.(*ast.Ident)
					if !ok || key.Name != "name" {
						continue
					}
					bl, ok := kv.Value.(*ast.BasicLit)
					if !ok || bl.Kind != token.STRING {
						continue
					}
					if s, err := strconv.Unquote(bl.Value); err == nil {
						out[s] = true
					}
				}
			}
		}
		return true
	})
	return out
}
