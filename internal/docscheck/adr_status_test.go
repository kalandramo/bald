// adr_status_test.go 钉住 ADR 状态与 CHANGELOG 的一致性（P1-7）：
package docscheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	adrHashRe = regexp.MustCompile(`\b[0-9a-f]{8}\b`)
	adrTagRe  = regexp.MustCompile(`\bv[0-9]+\.[0-9]+\.[0-9]+\b`)
)

// TestADRStatusMatchesChangelog 核两件事：
//
//  1. 状态=已发布 的 ADR，状态行里声明的 tag（形如 v0.68.0）必须真实存在；
//     若同时给了 tag → hash，该 tag 指向的提交须以该 hash 开头（防止写错版本出处）。
//  2. 状态含「待发布」的 ADR，正文里的实现 hash 不能出现在 CHANGELOG 任何版本节。
//
// 为什么第 1 条不核「hash 出现在 CHANGELOG」：版本节只列**功能提交**，发布提交
// 本身（`chore(release): 发布 …`）被刻意越过，所以拿它去 CHANGELOG 里找必然找
// 不到。核「tag 存在 + 指向一致」才是那条信息的真实含义。
func TestADRStatusMatchesChangelog(t *testing.T) {
	root := repoRoot(t)
	clRaw, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	cl := string(clRaw)
	tags := repoTags(t, root)

	files, _ := filepath.Glob(filepath.Join(root, "docs", "架构决策", "ADR-*.md"))
	if len(files) == 0 {
		t.Fatal("no ADR files found")
	}

	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		doc := string(raw)
		base := filepath.Base(f)

		var statusLine string
		for _, line := range strings.Split(doc, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "> 状态：") {
				statusLine = trimmed
				break
			}
		}
		if statusLine == "" {
			continue
		}

		if strings.Contains(statusLine, "已发布") {
			// 声明的 tag 必须真实存在
			for _, tag := range adrTagRe.FindAllString(statusLine, -1) {
				if _, ok := tags[tag]; !ok {
					t.Errorf("%s: 状态=已发布并声明 tag %s，但该 tag 在仓库里不存在", base, tag)
				}
			}
			// tag → hash 形式时，核对指向
			if m := regexp.MustCompile(`\bv[0-9]+\.[0-9]+\.[0-9]+\b` + "`?\\s*→\\s*`?" + `([0-9a-f]{8})`).FindStringSubmatch(statusLine); m != nil {
				want := m[1]
				owner := m[0][:strings.Index(m[0], want)]
				tag := adrTagRe.FindString(owner)
				if full, ok := tags[tag]; ok && !strings.HasPrefix(full, want) {
					t.Errorf("%s: 状态行称 %s 指向 %s，实际指向 %s", base, tag, want, full[:8])
				}
			}
			continue
		}

		if strings.Contains(statusLine, "待发布") {
			hashes := adrHashRe.FindAllString(doc, -1)
			if len(hashes) == 0 {
				// 没有出处 = 无以核对「是否已经该改状态」，等于静默放行。
				t.Errorf("%s: 状态含「待发布」却没写实现提交号——无从核对，补上 hash 或直接改状态", base)
				continue
			}
			for _, h := range hashes {
				if strings.Contains(cl, h) {
					t.Errorf("%s: 状态含「待发布」，但实现 hash %s 已出现在 CHANGELOG——状态该改为已发布", base, h)
					break
				}
			}
		}
	}
}

// repoTags 读 git tag 清单（tag → 提交全 hash）。无版本库时返回空表并跳过。
func repoTags(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	cmd := exec.Command("git", "-C", root, "show-ref", "--tags")
	raw, err := cmd.Output()
	if err != nil {
		t.Skip("无 git 版本库（仓外副本），tag 判据显式跳过")
	}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		out[strings.TrimPrefix(fields[1], "refs/tags/")] = fields[0]
	}
	return out
}
