// newapp_test.go 钉住 `bald new` 的四个面：一步起项目的完整闭环（声明替换 →
// 生成树 → --check 零差异）、空目录守卫、名字派生白名单、未知预设报错带候选。
//
// 与 TestPresetsPassGates 同一纪律：判据用 runGenAppSpec --check 实跑，不靠
// 「文件存在」这种弱断言——生成的树若不自洽，用户的第一条命令就红。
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

// TestScaffoldNewApp 一步起项目的闭环：module 位置参数 → 目录派生 → 声明替换
// → 整树生成 → --check 零差异。
func TestScaffoldNewApp(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "demo")
	var out, errOut bytes.Buffer
	streams := ioStreams{Out: &out, ErrOut: &errOut}
	if err := ScaffoldNewApp(dir, "example.com/demo", "", "webserver", streams); err != nil {
		t.Fatalf("ScaffoldNewApp: %v\nstdout: %s\nstderr: %s", err, out.String(), errOut.String())
	}

	// 1) 声明：meta.name 取 module 末段，meta.module 原样；能被 protojson 回读。
	raw, err := os.ReadFile(filepath.Join(dir, "appspec.json"))
	if err != nil {
		t.Fatalf("read appspec.json: %v", err)
	}
	as := &appspecv1.AppSpec{}
	if err := protojson.Unmarshal(raw, as); err != nil {
		t.Fatalf("parse appspec.json: %v", err)
	}
	if got := as.GetMeta().GetName(); got != "demo" {
		t.Errorf("meta.name = %q, want demo (derived from module basename)", got)
	}
	if got := as.GetMeta().GetModule(); got != "example.com/demo" {
		t.Errorf("meta.module = %q, want example.com/demo", got)
	}

	// 2) go.mod 由生成流水线的 seedGoMod 落盘（含根模块 require 锚点）。
	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.Contains(string(gomod), "module example.com/demo") {
		t.Errorf("go.mod missing `module example.com/demo`:\n%s", gomod)
	}
	if _, err := os.Stat(filepath.Join(dir, "cmd", "demo-api", "main.go")); err != nil {
		t.Fatalf("cmd/demo-api/main.go not generated: %v", err)
	}

	// 4) 输出带下一步（README 5 分钟路径同口径的命令链）——在 --check 之前取，
	// 校验跑用独立缓冲区，不污染本命令的输出断言。
	got := out.String()
	for _, want := range []string{"go mod tidy", "go build", "go run ./cmd/demo-api"} {
		if !strings.Contains(got, want) {
			t.Errorf("next-steps output missing %q:\n%s", want, got)
		}
	}

	// 3) 整树自洽：同一份声明回跑 --check 零差异。
	var checkOut bytes.Buffer
	checkStreams := ioStreams{Out: &checkOut, ErrOut: &errOut}
	if err := runGenAppSpec(filepath.Join(dir, "appspec.json"), dir, false, true, false, checkStreams); err != nil {
		t.Fatalf("fresh scaffold fails --check: %v\nstdout: %s", err, checkOut.String())
	}
}

// TestScaffoldNewApp_Refusals 四个拒绝面：非空目录、名字不合规、未知预设、空 module。
func TestScaffoldNewApp_Refusals(t *testing.T) {
	t.Run("non-empty dir", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		streams := ioStreams{Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}}
		err := ScaffoldNewApp(dir, "example.com/demo", "", "webserver", streams)
		if err == nil || !strings.Contains(err.Error(), "not empty") {
			t.Fatalf("non-empty dir: err = %v, want refusal mentioning not empty", err)
		}
		if _, statErr := os.Stat(filepath.Join(dir, "appspec.json")); statErr == nil {
			t.Fatal("refused scaffold must not write appspec.json")
		}
	})
	t.Run("invalid derived name", func(t *testing.T) {
		streams := ioStreams{Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}}
		err := ScaffoldNewApp(filepath.Join(t.TempDir(), "Demo"), "example.com/Demo", "", "webserver", streams)
		if err == nil || !strings.Contains(err.Error(), "--name") {
			t.Fatalf("invalid name: err = %v, want error pointing at --name", err)
		}
	})
	t.Run("unknown preset", func(t *testing.T) {
		streams := ioStreams{Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}}
		err := ScaffoldNewApp(filepath.Join(t.TempDir(), "demo"), "example.com/demo", "", "nope", streams)
		if err == nil || !strings.Contains(err.Error(), "available:") {
			t.Fatalf("unknown preset: err = %v, want available list", err)
		}
	})
	t.Run("empty module", func(t *testing.T) {
		streams := ioStreams{Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}}
		if err := ScaffoldNewApp(filepath.Join(t.TempDir(), "demo"), "", "", "webserver", streams); err == nil {
			t.Fatal("empty module must be rejected")
		}
	})
}

// TestNewAppCommand 钉住命令面行为：--dir 覆盖缺省目录、--preset/--name 透传。
func TestNewAppCommand(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "svc-dir")
	var out, errOut bytes.Buffer
	cmd := NewNewAppCommand(ioStreams{Out: &out, ErrOut: &errOut})
	cmd.SetArgs([]string{"example.com/jobs", "--dir", dir, "--name", "jobs-api", "--preset", "worker"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v\nstdout: %s\nstderr: %s", err, out.String(), errOut.String())
	}
	raw, err := os.ReadFile(filepath.Join(dir, "appspec.json"))
	if err != nil {
		t.Fatalf("read appspec.json: %v", err)
	}
	as := &appspecv1.AppSpec{}
	if err := protojson.Unmarshal(raw, as); err != nil {
		t.Fatalf("parse appspec.json: %v", err)
	}
	if got := as.GetMeta().GetName(); got != "jobs-api" {
		t.Errorf("meta.name = %q, want jobs-api (explicit --name overrides derivation)", got)
	}
	if got := as.GetMeta().GetModule(); got != "example.com/jobs" {
		t.Errorf("meta.module = %q, want example.com/jobs", got)
	}
}