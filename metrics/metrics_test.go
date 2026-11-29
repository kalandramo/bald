package metrics

import (
	"context"
	"testing"
)

// recordingMetrics 是契约测试桩：逐笔记录调用，供签名钉住与 label 键恒定规则演示。
type recordingMetrics struct {
	calls []string
	// seenKeys 按 name 记录首次出现的 label 键集——契约正文规定同一 name 的
	// 键集跨调用恒定（Prometheus 类后端首用即冻结维度，后补键静默丢弃）。
	seenKeys   map[string]map[string]struct{}
	violations []string
}

func newRecordingMetrics() *recordingMetrics {
	return &recordingMetrics{seenKeys: map[string]map[string]struct{}{}}
}

func (m *recordingMetrics) checkKeys(name string, labels map[string]string) {
	if m.seenKeys[name] == nil {
		keys := map[string]struct{}{}
		for k := range labels {
			keys[k] = struct{}{}
		}
		m.seenKeys[name] = keys
		return
	}
	for k := range labels {
		if _, ok := m.seenKeys[name][k]; !ok {
			m.violations = append(m.violations, name+" 新增了首用之后的键 "+k)
		}
	}
}

func (m *recordingMetrics) Counter(_ context.Context, name string, value float64, labels map[string]string) {
	m.checkKeys(name, labels)
	m.calls = append(m.calls, "counter:"+name)
	_ = value
}

func (m *recordingMetrics) Histogram(_ context.Context, name string, value float64, labels map[string]string) {
	m.checkKeys(name, labels)
	m.calls = append(m.calls, "histogram:"+name)
	_ = value
}

func (m *recordingMetrics) Gauge(_ context.Context, name string, value float64, labels map[string]string) {
	m.checkKeys(name, labels)
	m.calls = append(m.calls, "gauge:"+name)
	_ = value
}

func (m *recordingMetrics) GaugeAdd(_ context.Context, name string, delta float64, labels map[string]string) {
	m.checkKeys(name, labels)
	m.calls = append(m.calls, "gaugeadd:"+name)
	_ = delta
}

// 编译期钉住：实现方最小实现必须恰为四原语签名（ctx 首参、value/delta float64、
// labels map），签名漂移即测试失败。
var (
	_ Metrics = (*recordingMetrics)(nil)
	_ Closer  = (*stubCloser)(nil)
)

type stubCloser struct{ closed bool }

func (c *stubCloser) Close() error { c.closed = true; return nil }

// TestMetricsContractRecordsAllPrimitives 钉住四原语调用面与 Gauge 的 Set 语义
// 约定（Gauge=绝对值，GaugeAdd=增量）。
func TestMetricsContractRecordsAllPrimitives(t *testing.T) {
	ctx := context.Background()
	m := newRecordingMetrics()

	m.Counter(ctx, "requests_total", 1, map[string]string{"status": "200"})
	m.Histogram(ctx, "latency", 0.02, map[string]string{"route": "/x"})
	m.Gauge(ctx, "queue_depth", 7, nil)
	m.GaugeAdd(ctx, "inflight", 1, nil)

	want := []string{"counter:requests_total", "histogram:latency", "gauge:queue_depth", "gaugeadd:inflight"}
	for i, w := range want {
		if m.calls[i] != w {
			t.Fatalf("call[%d] = %s, want %s", i, m.calls[i], w)
		}
	}
}

// TestMetricsContractLabelKeysMustStayConstant 把正文里的 MUST 规则变成可执行
// 文档：同名指标在首用之后新增 label 键即违规（Prometheus 类后端会静默丢弃）。
func TestMetricsContractLabelKeysMustStayConstant(t *testing.T) {
	ctx := context.Background()
	m := newRecordingMetrics()

	m.Counter(ctx, "requests_total", 1, map[string]string{"status": "200"})
	m.Counter(ctx, "requests_total", 1, map[string]string{"status": "500"}) // 同键集：合法
	if len(m.violations) != 0 {
		t.Fatalf("同键集连续调用不应违规: %v", m.violations)
	}

	m.Counter(ctx, "requests_total", 1, map[string]string{"status": "200", "route": "/x"})
	if len(m.violations) != 1 {
		t.Fatalf("首用之后新增键必须记为违规，got %v", m.violations)
	}
}

// TestCloserExtendsMetrics 钉住 Closer 的可选扩展面（持有后台资源的 Provider
// 实现 Close 以冲刷 exporter/释放连接）。
func TestCloserExtendsMetrics(t *testing.T) {
	c := &stubCloser{}
	if err := c.Close(); err != nil {
		t.Fatalf("Close 返回 %v, want nil", err)
	}
	if !c.closed {
		t.Fatal("Close 应标记已关闭")
	}
	// Metrics + Closer 组合实现是持有后台资源 Provider 的标准形状。
	var _ Metrics = struct {
		*recordingMetrics
		*stubCloser
	}{}
}
