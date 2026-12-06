package appkit

import (
	"context"
	"strings"
	"testing"

	"github.com/kalandramo/bald/errcode"
)

// serve_failure_test.go 钉住「码真的带来处置信息」：光有码不算完成（P1-5）。
//
// 使用者看到的是 failureText 的输出，而不是 errcode 包里的结构体。码若只挂在
// error 上、最终文案里看不到，那它对排障没有任何帮助——这条判据盯的是
// 终端上真正出现的那段字。

// TestFailureText_CarriesCodeDocAndFix 用真实失败路径产生错误，核对最终文案。
//
// 不断言具体码：空声明的第一失败点是契约（缺 app.name → BALD-E200），而不是
// 「空装配」——契约问题优先于声明问题，这是刻意的先后。判据要证明的是「不论
// 哪个码，终端上都带文档锚点与修复建议」。
func TestFailureText_CarriesCodeDocAndFix(t *testing.T) {
	err := Serve(context.Background())
	if err == nil {
		t.Fatal("空声明应当失败")
	}
	code, ok := errcode.From(err)
	if !ok {
		t.Fatalf("失败没有码：%v", err)
	}
	entry, ok := errcode.Lookup(code)
	if !ok {
		t.Fatalf("码 %s 不在注册表里", code)
	}

	text := failureText(err)
	for _, want := range []string{string(code), "see: " + entry.Doc, "fix: "} {
		if !strings.Contains(text, want) {
			t.Errorf("最终文案缺 %q：\n%s", want, text)
		}
	}
	// 原文必须还在：现场信息（段名/路径/ID）比任何模板都准。
	if !strings.Contains(text, "appkit:") {
		t.Errorf("最终文案把原始信息弄丢了：\n%s", text)
	}
}

// TestFailureText_KeepsInnermostCode 钉住「边界不打散内层码」：装配失败的外层
// 包装不能把「同段多声明」这种精确码盖成通用码，否则使用者按码去查会查到错的
// 那条处置建议。
func TestFailureText_KeepsInnermostCode(t *testing.T) {
	inner := errcode.Wrap(errcode.CodeDuplicateSegment, errString("segment conflict"))
	outer := errcode.WrapIf(errcode.CodeAssemblyFailed, inner)
	if code, _ := errcode.From(outer); code != errcode.CodeDuplicateSegment {
		t.Fatalf("外层包装改变了码：%s（want %s）", code, errcode.CodeDuplicateSegment)
	}
	if got := failureText(outer); !strings.Contains(got, string(errcode.CodeDuplicateSegment)) {
		t.Errorf("最终文案里的码不是最内层那个：\n%s", got)
	}
}

// errString 是测试用的最小 error（避免引入额外的错误构造依赖）。
type errString string

func (e errString) Error() string { return string(e) }
