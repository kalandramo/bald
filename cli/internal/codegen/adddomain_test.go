// adddomain_test.go 钉住 `bald add domain` 的两个面：
//
//  1. 一步加域的完整闭环（声明追加 → proto 骨架 → gen domain 重派生 →
//     gen app --check 仍干净）——判据是 runGenAppSpec --check 与文件内容
//     断言，不靠「文件存在」这种弱断言；
//  2. 拒绝面（形状 / 重名 / 多角色未指名 / 未知角色 / 漂移树 / 既有 proto）。
//
// 与 TestScaffoldNewApp 同一纪律：add 面对的是新服务的第二条命令，它坏了
// 用户当场就断在半成品树上。
package codegen

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	appspecv1 "github.com/kalandramo/bald/bconf/gen/go/bald/appspec/v1"
)

// TestAddDomain 闭环：webserver 预设脚手架（单角色 api、零域）→ add domain
// greet → 声明、proto、域产物、域包骨架四处逐项断言，最后 gen app --check
// 零差异（gen app 与 gen domain 共写 domains.gen.go，两命令必须字节一致）。
func TestAddDomain(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	streams := ioStreams{Out: &out, ErrOut: &errOut}
	if err := ScaffoldNewApp(dir, "example.com/demo", "", "webserver", streams); err != nil {
		t.Fatalf("scaffold: %v\nstdout: %s", err, out.String())
	}

	o := &addDomainOptions{ioStreams: streams, Name: "greet", Dir: dir, NoBind: true}
	if err := o.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := o.Run(); err != nil {
		t.Fatalf("add domain greet: %v\nstdout: %s\nstderr: %s", err, out.String(), errOut.String())
	}

	// 1) 声明：一条新域，派生字段符合约定；角色 api 的 domains 补位。
	raw, err := os.ReadFile(filepath.Join(dir, "appspec.json"))
	if err != nil {
		t.Fatal(err)
	}
	as := &appspecv1.AppSpec{}
	if err := protojson.Unmarshal(raw, as); err != nil {
		t.Fatal(err)
	}
	if len(as.GetDomains()) != 1 {
		t.Fatalf("domains = %d entries, want exactly 1 (greet)", len(as.GetDomains()))
	}
	d := as.GetDomains()[0]
	for got, want := range map[string]string{
		d.GetName():         "greet",
		d.GetProtoPackage(): "greet.v1",
		d.GetService():      "greet.v1.GreetService",
		d.GetGoPackage():    "example.com/demo/greetv1",
	} {
		if got != want {
			t.Errorf("declared domain mismatch: got %q, want %q", got, want)
		}
	}
	if len(as.GetMeta().GetRoles()) != 1 || as.GetMeta().GetRoles()[0].GetDomains()[0] != "greet" {
		t.Errorf("role domains not updated: %v", as.GetMeta().GetRoles())
	}

	// 2) proto 骨架：包名 / service 与声明派生一致（Gate1 对账的前提）。
	proto, err := os.ReadFile(filepath.Join(dir, "api", "proto", "greet.proto"))
	if err != nil {
		t.Fatalf("proto skeleton not written: %v", err)
	}
	for _, want := range []string{"package greet.v1;", "service GreetService {", "/v1/greets"} {
		if !bytes.Contains(proto, []byte(want)) {
			t.Errorf("proto skeleton missing %q", want)
		}
	}

	// 3) 域产物：域包骨架 seeded、domains.gen.go 含新域。
	if _, err := os.Stat(filepath.Join(dir, "greetv1", "domain.gen.go")); err != nil {
		t.Errorf("domain value skeleton not seeded: %v", err)
	}
	domainsGen, err := os.ReadFile(filepath.Join(dir, "internal", "bootstrap", "domains.gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`greetv1 "example.com/demo/greetv1"`, "greetv1.Domain"} {
		if !bytes.Contains(domainsGen, []byte(want)) {
			t.Errorf("domains.gen.go does not wire greet (%q missing):\n%s", want, domainsGen)
		}
	}

	// 4) gen app --check 仍干净（同模板源，两命令字节一致）。
	var checkOut bytes.Buffer
	if err := runGenAppSpec(filepath.Join(dir, "appspec.json"), dir, false, true, false,
		ioStreams{Out: &checkOut, ErrOut: &errOut}); err != nil {
		t.Fatalf("gen app --check dirty after add domain: %v\n%s", err, checkOut.String())
	}

	// 5) 下一步指引指向域包。
	if out := out.String(); !strings.Contains(out, "greetv1") {
		t.Errorf("next-steps output missing domain package hint:\n%s", out)
	}
}

// TestAddDomain_Hyphenated 连字符域名正确处理：goName 驼峰化，goPkgSeg 下划线化。
func TestAddDomain_Hyphenated(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	streams := ioStreams{Out: &out, ErrOut: &errOut}
	if err := ScaffoldNewApp(dir, "example.com/demo", "", "webserver", streams); err != nil {
		t.Fatalf("scaffold: %v", err)
	}
	o := &addDomainOptions{ioStreams: streams, Name: "my-thing", Dir: dir, NoBind: true}
	if err := o.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := o.Run(); err != nil {
		t.Fatalf("hyphenated name should be handled, got %v", err)
	}
	// appspec.json 里 domain 名保留原样，proto/service 走清洗后的标识符。
	as := &appspecv1.AppSpec{}
	raw, _ := os.ReadFile(filepath.Join(dir, "appspec.json"))
	_ = protojson.Unmarshal(raw, as)
	if len(as.GetDomains()) != 1 {
		t.Fatalf("domains = %d, want 1", len(as.GetDomains()))
	}
	d := as.GetDomains()[0]
	if d.GetName() != "my-thing" {
		t.Errorf("domain name = %q, want my-thing", d.GetName())
	}
	if d.GetProtoPackage() != "my_thing.v1" {
		t.Errorf("proto package = %q, want my_thing.v1", d.GetProtoPackage())
	}
	if d.GetService() != "my_thing.v1.MyThingService" {
		t.Errorf("service = %q, want my_thing.v1.MyThingService", d.GetService())
	}
}

// TestAddDomain_Refusals 守卫面：形状 / 重名 / 多角色未指名 / 未知角色 / 漂移树。
func TestAddDomain_Refusals(t *testing.T) {
	scaffold := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		var out, errOut bytes.Buffer
		if err := ScaffoldNewApp(dir, "example.com/demo", "", "webserver", ioStreams{Out: &out, ErrOut: &errOut}); err != nil {
			t.Fatalf("scaffold: %v", err)
		}
		return dir
	}
	t.Run("invalid name shape", func(t *testing.T) {
		dir := scaffold(t)
		o := &addDomainOptions{Name: "MyThing", Dir: dir}
		if err := o.Validate(); err != nil {
			t.Fatal(err)
		}
		if err := o.Run(); err == nil || !strings.Contains(err.Error(), "is not valid") {
			t.Fatalf("Run = %v, want name-shape error", err)
		}
	})
	t.Run("duplicate domain", func(t *testing.T) {
		dir := scaffold(t)
		var out, errOut bytes.Buffer
		streams := ioStreams{Out: &out, ErrOut: &errOut}
		o := &addDomainOptions{ioStreams: streams, Name: "greet", Dir: dir, NoBind: true}
		_ = o.Validate()
		if err := o.Run(); err != nil {
			t.Fatalf("first add: %v", err)
		}
		// 第二次同名：拒绝并指路 gen domain --adopt。
		var out2, errOut2 bytes.Buffer
		o2 := &addDomainOptions{ioStreams: ioStreams{Out: &out2, ErrOut: &errOut2}, Name: "greet", Dir: dir, NoBind: true}
		_ = o2.Validate()
		err := o2.Run()
		if err == nil || !strings.Contains(err.Error(), "already declared") {
			t.Fatalf("duplicate add = %v, want refusal", err)
		}
	})
	t.Run("multi-role requires --role", func(t *testing.T) {
		dir := scaffold(t)
		specPath := filepath.Join(dir, "appspec.json")
		// 手工补第二个角色（runner，无传输面），触发多角色必答。protojson
		// 往返与 add 的写回同一序列化，不依赖文本形状。
		raw, err := os.ReadFile(specPath)
		if err != nil {
			t.Fatal(err)
		}
		as := &appspecv1.AppSpec{}
		if err := protojson.Unmarshal(raw, as); err != nil {
			t.Fatal(err)
		}
		as.GetMeta().Roles = append(as.GetMeta().GetRoles(), &appspecv1.RoleSpec{Name: "runner"})
		out, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(as)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(specPath, append(out, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		var runOut, errOut bytes.Buffer
		o := &addDomainOptions{ioStreams: ioStreams{Out: &runOut, ErrOut: &errOut}, Name: "greet", Dir: dir}
		_ = o.Validate()
		err = o.Run()
		if err == nil || !strings.Contains(err.Error(), "--role") {
			t.Fatalf("multi-role without --role must refuse with guidance, got %v", err)
		}
		// 指名不存在的角色：拒绝。
		o2 := &addDomainOptions{ioStreams: ioStreams{Out: &runOut, ErrOut: &errOut}, Name: "greet", Dir: dir, Role: "nope"}
		_ = o2.Validate()
		if err := o2.Run(); err == nil || !strings.Contains(err.Error(), "not declared") {
			t.Fatalf("unknown --role must refuse, got %v", err)
		}
	})
	t.Run("dirty tree refused", func(t *testing.T) {
		dir := scaffold(t)
		// 弄脏一份 owned 产物（模拟有人在树上叠过未 adopt 的改动）。
		dg := filepath.Join(dir, "internal", "bootstrap", "domains.gen.go")
		src, err := os.ReadFile(dg)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "internal", "bootstrap", "domains.gen.go"), append(src, []byte("\n// drift\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		o := &addDomainOptions{ioStreams: ioStreams{Out: &out, ErrOut: &errOut}, Name: "greet", Dir: dir}
		if err := o.Validate(); err != nil {
			t.Fatal(err)
		}
		err = o.Run()
		if err == nil || !strings.Contains(err.Error(), "not clean") {
			t.Fatalf("dirty tree must refuse before mutation, got %v", err)
		}
		// appspec.json 不得被改动（守卫先于一切变更）。
		as := &appspecv1.AppSpec{}
		raw, _ := os.ReadFile(filepath.Join(dir, "appspec.json"))
		_ = protojson.Unmarshal(raw, as)
		if len(as.GetDomains()) != 0 {
			t.Errorf("refused add must not mutate the spec, domains = %d", len(as.GetDomains()))
		}
	})
}
