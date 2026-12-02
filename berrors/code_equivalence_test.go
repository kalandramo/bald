package berrors

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
)

// TestCodesMatchGRPC 钉住 code.go 头注的承诺：17 个 berrors 语义码与 gRPC
// codes.Code 一一对应。三处生产直传（grpcerr.ToStatus/FromStatus 与
// selector/circuitbreaker.isFailureDoneErr）都依赖这个等价；改任一常量值
// 而不同步 gRPC 侧，本用例立即红——此前包内测试无 codes 断言，删改无闸。
//
// 校验是双向的：断言表必须覆盖 code.go 里的每一个 Code* 常量，否则新增
// 第 18 个码却不补断言时，表长校验（仍是 17）也拦不住。
func TestCodesMatchGRPC(t *testing.T) {
	cases := []struct {
		name string
		got  uint32
		want codes.Code
	}{
		{"OK", CodeOK, codes.OK},
		{"Canceled", CodeCanceled, codes.Canceled},
		{"Unknown", CodeUnknown, codes.Unknown},
		{"InvalidArgument", CodeInvalidArgument, codes.InvalidArgument},
		{"DeadlineExceeded", CodeDeadlineExceeded, codes.DeadlineExceeded},
		{"NotFound", CodeNotFound, codes.NotFound},
		{"AlreadyExists", CodeAlreadyExists, codes.AlreadyExists},
		{"PermissionDenied", CodePermissionDenied, codes.PermissionDenied},
		{"ResourceExhausted", CodeResourceExhausted, codes.ResourceExhausted},
		{"FailedPrecondition", CodeFailedPrecondition, codes.FailedPrecondition},
		{"Aborted", CodeAborted, codes.Aborted},
		{"OutOfRange", CodeOutOfRange, codes.OutOfRange},
		{"Unimplemented", CodeUnimplemented, codes.Unimplemented},
		{"Internal", CodeInternal, codes.Internal},
		{"Unavailable", CodeUnavailable, codes.Unavailable},
		{"DataLoss", CodeDataLoss, codes.DataLoss},
		{"Unauthenticated", CodeUnauthenticated, codes.Unauthenticated},
	}
	if len(cases) != 17 {
		t.Fatalf("码值表只有 %d 项，want 17——漏一项就让「一一对应」失去意义", len(cases))
	}
	// 反向校验：表必须与 code.go 的常量集合等势，防止新增码后表悄悄漏一项。
	if n := codeConstCount(t); n != len(cases) {
		t.Fatalf("code.go 有 %d 个 Code* 常量，断言表只有 %d 项——新增码必须补断言", n, len(cases))
	}
	seen := map[uint32]string{}
	for _, c := range cases {
		if c.got != uint32(c.want) {
			t.Errorf("%s: berrors=%d, grpc codes=%d——生产直传会静默错码", c.name, c.got, uint32(c.want))
		}
		if prev, dup := seen[c.got]; dup {
			t.Errorf("%s 与 %s 共用码值 %d，gRPC 码必须唯一", c.name, prev, c.got)
		}
		seen[c.got] = c.name
	}
}

// codeConstCount 从 code.go 源码数出 Code* 常量个数。解析源码而非另立名单，
// 使「常量集合」只有 code.go 一个事实来源。
func codeConstCount(t *testing.T) int {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "code.go", nil, 0)
	if err != nil {
		t.Fatalf("解析 code.go: %v", err)
	}
	n := 0
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range vs.Names {
				if strings.HasPrefix(name.Name, "Code") {
					n++
				}
			}
		}
	}
	return n
}
