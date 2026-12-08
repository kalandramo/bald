// nacos_snapshot_docs_test.go 钉住 ADR-0006 的关闭判据第 3 条：用户文档必须有
// 「怎么判断读到的是旧快照」这一节，且说清三件事。
//
// 为什么文档也要判据：ADR-0006 的裁决是「保留离线快照能力、把不可观测性显式化」——
// 显式化的**唯一载体**就是这节文档。文档一删，裁决就退化成「静默 + 没人知道它静默」，
// 与裁决前完全一样。代码侧那半由 `TestNacosSnapshotCapabilityStaysEnabled` 守，
// 文档这半由本判据守，两半合起来才是完整的关闭判据。
//
// 只判三个关键信息在不在，不判措辞：
//
//  1. 「旧快照」这个说法（读者得知道有这回事）；
//  2. `is using failover content`（真出事时他能去 SDK 日志里搜什么）；
//  3. `DisableUseSnapShot`（为什么不能简单关掉——否则下一个人会以为这是遗漏）。
package docscheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNacosSnapshotDocsExplainSilence 用户文档解释「读到旧快照」这件事。
func TestNacosSnapshotDocsExplainSilence(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, "docs", "guide", "zh-CN", "Bald 配置系统.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读 %s: %v", path, err)
	}
	doc := string(raw)

	// 防空转：整篇文档得真有内容，切片式断言才有意义。
	if len(doc) < 5000 {
		t.Fatalf("文档只有 %d 字节——读错文件或内容被截断，判据会空转", len(doc))
	}

	for _, want := range []struct {
		needle string
		why    string
	}{
		{"旧快照", "读者得先知道「读到的可能是旧值」这回事存在"},
		{"is using failover content", "真出事时他得知道去 SDK 日志里搜哪一句"},
		{"DisableUseSnapShot", "必须写清为什么不能简单关掉，否则下一个人会当成遗漏顺手改"},
	} {
		if !strings.Contains(doc, want.needle) {
			t.Errorf("配置系统 guide 缺少 %q——%s（ADR-0006 的裁决就是靠这节文档落地的）",
				want.needle, want.why)
		}
	}
}
