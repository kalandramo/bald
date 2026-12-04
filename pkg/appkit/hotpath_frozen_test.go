package appkit

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"
	"time"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"google.golang.org/protobuf/types/known/durationpb"
)

// TestRefreshIdentity_DerivedBudgetsFollowStopTimeout 钉 S-3：停机预算来自最终
// 契约时，由它派生的效应/组件预算必须同步重算。此前只在 newFromDecl 里按
// 预装载值派生一次，stop_timeout 只经 env/flag/远程层到达时，Dispose 与效应
// 撤销仍按旧预算执行（J9：配置取值只有契约一条通道）。
func TestRefreshIdentity_DerivedBudgetsFollowStopTimeout(t *testing.T) {
	a := NewApp(api.Name("bald-test"), api.StopTimeout(10*time.Second))
	// 预装载派生值：phaseBudgetFor(10s)。
	if got, want := a.effects.timeout, phaseBudgetFor(10*time.Second); got != want {
		t.Fatalf("初始 effectTimeout = %v, want %v", got, want)
	}

	cfg := &bootstrapv1.BootstrapConfig{
		App: &bootstrapv1.App{StopTimeout: durationpb.New(40 * time.Second)},
	}
	a.refreshIdentityFromContract(cfg)

	if got, want := a.stopTimeout, 40*time.Second; got != want {
		t.Fatalf("stopTimeout = %v, want %v", got, want)
	}
	if got, want := a.effects.timeout, phaseBudgetFor(40*time.Second); got != want {
		t.Errorf("effectTimeout = %v, want %v（派生预算必须随 stop_timeout 重算）", got, want)
	}
	if got, want := a.components.timeout, phaseBudgetFor(40*time.Second); got != want {
		t.Errorf("componentTimeout = %v, want %v（派生预算必须随 stop_timeout 重算）", got, want)
	}
}

// TestRefreshIdentity_ExplicitBudgetsNotOverwritten 钉另一半语义：显式声明的
// 预算优先于派生，契约里的 stop_timeout 不得覆盖它——否则 S-3 的修复会变成
// 「契约总是赢」的新回归。
func TestRefreshIdentity_ExplicitBudgetsNotOverwritten(t *testing.T) {
	a := NewApp(api.Name("bald-test"),
		api.StopTimeout(10*time.Second),
		effectTimeoutOpt(3*time.Second),
		componentTimeoutOpt(4*time.Second),
	)
	cfg := &bootstrapv1.BootstrapConfig{
		App: &bootstrapv1.App{StopTimeout: durationpb.New(40 * time.Second)},
	}
	a.refreshIdentityFromContract(cfg)

	if got, want := a.stopTimeout, 40*time.Second; got != want {
		t.Fatalf("stopTimeout = %v, want %v", got, want)
	}
	if got, want := a.effects.timeout, 3*time.Second; got != want {
		t.Errorf("effectTimeout = %v, want %v（显式声明不得被契约覆盖）", got, want)
	}
	if got, want := a.components.timeout, 4*time.Second; got != want {
		t.Errorf("componentTimeout = %v, want %v（显式声明不得被契约覆盖）", got, want)
	}
}

// guardedFields 是「写方在 Run goroutine、读方在 watch goroutine」的字段：
// 热更路径读它们就是无同步读写（AR-12 审阅 A1）。effectTimeout/componentTimeout
// 自 S-3 起也在启动期被写（随 stop_timeout 重算），故一并在守卫内。
// refreshIdentityFromContract 是唯一被授权的写方，且只在 Run 串行的首次同步调用。
var guardedFields = []string{"id", "version", "stopTimeout"}

// guardedBudgetOwners 是携带受守卫预算的子系统字段：两项预算不住在 App 顶层，
// 而是各随其子系统（a.effects.timeout / a.components.timeout），按二级选择子识别。
var guardedBudgetOwners = []string{"effects", "components"}

// hotPathFiles 是跑在 watch goroutine 上的热更路径文件。
var hotPathFiles = []string{"hotreload.go", "drift.go"}

// hotPathWriteOwner 是唯一允许触碰三字段的函数（首次同步刷新）。
const hotPathWriteOwner = "refreshIdentityFromContract"

// TestHotReloadPathDoesNotReadFrozenFields 钉 S-3 的另一半：热更路径不得读取
// 身份/停机预算三字段。修复派生预算只解决值的新旧，解决不了并发——写方在
// Run goroutine、读方在 watch goroutine，读一次就是数据竞争。本判据用 AST
// 取「读」而排除赋值左侧，避免把被授权的写入误判为读。
func TestHotReloadPathDoesNotReadFrozenFields(t *testing.T) {
	fset := token.NewFileSet()
	scanned := 0
	for _, name := range hotPathFiles {
		src, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatalf("读取 %s: %v", name, err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatalf("解析 %s: %v", name, err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Name.Name == hotPathWriteOwner {
				continue
			}
			scanned++
			for _, line := range frozenFieldReads(fset, fn) {
				t.Errorf("%s:%d %s 读取了冻结字段（写方在 Run goroutine，读需先加同步）",
					name, line, fn.Name.Name)
			}
		}
	}
	// 验活：没扫到函数说明文件改名或解析口径失效，此时「零命中」是假绿。
	if scanned < 5 {
		t.Fatalf("只扫描了 %d 个函数，判据空转", scanned)
	}
}

// frozenFieldReads 收集函数内对 a.<guarded> 的**读**位置（行号）。
//
// 只有纯赋值（`=`）的左侧算写、不报：`a.id = x` 不与读者竞争。复合赋值
// （`a.id += 1`）既读又写，按读处理（保守）；`&a.id` 同样是触碰，按读处理。
// 已知盲区：经别名（`app := a; app.id`）或指针间接（`(*a).id`）的访问不在
// 本判据内——这两类在包内现有代码中并不出现，出现时应改用同步而非绕过判据。
func frozenFieldReads(fset *token.FileSet, fn *ast.FuncDecl) []int {
	// 先收集纯赋值的写目标节点，按指针身份排除。
	writes := make(map[ast.Expr]bool)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.ASSIGN {
			return true
		}
		for _, lhs := range as.Lhs {
			writes[lhs] = true
		}
		return true
	})

	var lines []int
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || writes[sel] {
			return true
		}
		switch x := sel.X.(type) {
		case *ast.Ident:
			// 一级：a.<冻结字段>。
			if x.Name != "a" {
				return true
			}
			for _, f := range guardedFields {
				if sel.Sel.Name == f {
					lines = append(lines, fset.Position(sel.Pos()).Line)
					break
				}
			}
		case *ast.SelectorExpr:
			// 二级：a.<子系统>.timeout。
			owner, ok := x.X.(*ast.Ident)
			if !ok || owner.Name != "a" || sel.Sel.Name != "timeout" {
				return true
			}
			for _, o := range guardedBudgetOwners {
				if x.Sel.Name == o {
					lines = append(lines, fset.Position(sel.Pos()).Line)
					break
				}
			}
		}
		return true
	})
	return lines
}
