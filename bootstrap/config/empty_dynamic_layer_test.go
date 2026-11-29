package config

import (
	"strings"
	"testing"
)

// 动态层空文档 fail-fast（接线审计 2026-11-29 F15，产品裁决从严）：声明了
// watch 的源装载到空文档属装配矛盾——路径/dataId 指错环境与「源未初始化」
// 都产生空层，静默缺失让配置错误在启动期无感（与 nacos public-namespace
// 已修危害同形）。静态层空文档仍合法。

func TestLoad_EmptyDynamicLayerFailsFast(t *testing.T) {
	_, err := Load(Options{
		Name: "bald-demo",
		Layers: []Layer{
			{Name: "remote", Reader: newStubLayerReader(""), Watch: true},
		},
	})
	if err == nil {
		t.Fatal("动态层空文档应 fail-fast（此前静默空层）")
	}
	if !strings.Contains(err.Error(), `layer "remote"`) {
		t.Fatalf("错误应点名层名，got: %v", err)
	}
	if !strings.Contains(err.Error(), "empty document") {
		t.Fatalf("错误应说明空文档语义，got: %v", err)
	}
}

func TestLoad_EmptyStaticLayerStillLegal(t *testing.T) {
	s, err := Load(Options{
		Name: "bald-demo",
		Layers: []Layer{
			{Name: "remote-static", Reader: newStubLayerReader(""), Watch: false},
			{Name: "base", Reader: newStubLayerReader("log:\n  level: info")},
		},
	})
	if err != nil {
		t.Fatalf("静态层空文档应视为无配置（合法），got: %v", err)
	}
	defer s.Close()
	if got := s.GetString("log.level"); got != "info" {
		t.Fatalf("log.level = %q, want info", got)
	}
}
