// facadegen 是 internal/facade 的命令行入口：把清单渲染成顶层转发壳（ADR-0008）。
//
// 用法：
//
//	go run ./tools/facadegen            # 生成全部（按 tools/facadegen/facades.txt）
//	go run ./tools/facadegen -check     # 只比对（判据走 internal/facade，不经过本命令）
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kalandramo/bald/internal/facade"
)

func main() {
	check := flag.Bool("check", false, "只比对不写盘")
	flag.Parse()

	entries, err := facade.LoadManifest("tools/facadegen/facades.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "facadegen:", err)
		os.Exit(1)
	}

	var changed []string
	for _, e := range entries {
		want, err := facade.Render(e, ".")
		if err != nil {
			fmt.Fprintf(os.Stderr, "facadegen: %s: %v\n", e.Name, err)
			os.Exit(1)
		}
		dst := filepath.Join(e.Name, "facade.go")
		got, err := os.ReadFile(dst)
		if err == nil && bytes.Equal(got, want) {
			continue
		}
		changed = append(changed, dst)
		if *check {
			fmt.Fprintf(os.Stderr, "facadegen: %s 与生成结果不一致（跑 `go run ./tools/facadegen` 重生成并让 diff 进评审）\n", dst)
			continue
		}
		if err := os.MkdirAll(e.Name, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "facadegen:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(dst, want, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "facadegen:", err)
			os.Exit(1)
		}
	}
	if *check && len(changed) > 0 {
		os.Exit(1)
	}
	if !*check {
		fmt.Printf("facadegen: 生成 %d 个壳，写入/更新 %d 个文件\n", len(entries), len(changed))
	}
}
