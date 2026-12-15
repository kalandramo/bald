package standard

// timeout_streaming_test.go 覆盖 W-12 收口后的缓冲上限 / 流式退化 / Flush 透传
// 与并发安全。回归项（小响应 200、小响应超时 503、自定义 504、超时后迟到写入
// 丢弃）由 middleware_config_test.go 既有测试覆盖。

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// flushCountingRecorder 记录底层 http.ResponseWriter 被请求的 Flush 次数与
// WriteHeader 序列，用于断言 Flush 真透传、以及流式后超时没有 superfluous
// WriteHeader。嵌入 httptest.ResponseRecorder 以满足 gin.ResponseWriter 的底层
// http.ResponseWriter 需要。
type flushCountingRecorder struct {
	*httptest.ResponseRecorder
	mu          sync.Mutex
	flushCount  int
	headerCalls []int
}

func newFlushCountingRecorder() *flushCountingRecorder {
	return &flushCountingRecorder{ResponseRecorder: httptest.NewRecorder()}
}

func (r *flushCountingRecorder) Flush() {
	r.mu.Lock()
	r.flushCount++
	r.mu.Unlock()
	r.ResponseRecorder.Flush()
}

func (r *flushCountingRecorder) WriteHeader(code int) {
	r.mu.Lock()
	r.headerCalls = append(r.headerCalls, code)
	r.mu.Unlock()
	r.ResponseRecorder.WriteHeader(code)
}

func (r *flushCountingRecorder) flushes() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.flushCount
}

func (r *flushCountingRecorder) headers() []int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]int(nil), r.headerCalls...)
}

// --- 超限转流式：body 完整不截断（端到端）---

func TestTimeout_OverflowSwitchesToStreamingCompleteBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Timeout(TimeoutConfig{DefaultTimeoutMs: 5000, MaxBufferBytes: 1024}))
	payload := strings.Repeat("x", 64*1024+257) // 远超默认 64KiB，也远超显式 1KiB
	r.GET("/big", func(c *gin.Context) {
		c.Status(http.StatusOK)
		_, _ = c.Writer.WriteString(payload)
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/big", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("未超时且 handler 显式 200，got %d", w.Code)
	}
	if w.Body.Len() != len(payload) || w.Body.String() != payload {
		t.Fatalf("超限转流式后 body 应完整：got %d bytes want %d", w.Body.Len(), len(payload))
	}
}

// --- 超限转流式：状态机层面断言单向切换、已缓冲内容先落盘、本次写入不丢 ---

func TestBufferedResponseWriter_OverflowSwitchState(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	bw := &bufferedResponseWriter{
		ResponseWriter: c.Writer,
		body:           &bytes.Buffer{},
		hdr:            make(http.Header),
		maxBufferBytes: 8,
	}

	bw.Header().Set("X-Test", "1")
	bw.WriteHeader(http.StatusOK)
	if _, err := bw.Write([]byte("1234")); err != nil {
		t.Fatalf("缓冲内写入失败: %v", err)
	}
	if bw.IsStreaming() {
		t.Fatal("未超限不应切流式")
	}

	// 已缓冲 4 + 本次 9 > 8 → 切流式：先提交 "1234"，再直写 "123456789"。
	n, err := bw.Write([]byte("123456789"))
	if err != nil || n != 9 {
		t.Fatalf("超限写入: n=%d err=%v", n, err)
	}
	if !bw.IsStreaming() {
		t.Fatal("超限后应切流式")
	}
	if got := rec.Body.String(); got != "1234123456789" {
		t.Fatalf("已缓冲 + 本次应按序到达: got %q", got)
	}
	if rec.Code != http.StatusOK || rec.Header().Get("X-Test") != "1" {
		t.Fatalf("提交应携带 code/header: code=%d X-Test=%q", rec.Code, rec.Header().Get("X-Test"))
	}

	// 流式单向不可逆，后续写入直接透传。
	_, _ = bw.Write([]byte("Z"))
	if got := rec.Body.String(); !strings.HasSuffix(got, "Z") {
		t.Fatalf("流式后写入应透传: got %q", got)
	}

	// 流式后超时：放弃改写 503，只断流。
	if bw.timeoutResponse(http.StatusServiceUnavailable) {
		t.Fatal("流式后超时不应写超时响应")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("流式后状态码应保持 200，got %d", rec.Code)
	}
	_, _ = bw.Write([]byte("LATE"))
	if strings.Contains(rec.Body.String(), "LATE") {
		t.Fatal("超时断流后写入应被丢弃")
	}
}

// --- Flush 透传：两次写中间 Flush，Flush 后数据已到 recorder，且 Flush 次数被记录 ---

func TestTimeout_FlushPassesThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Timeout(TimeoutConfig{DefaultTimeoutMs: 5000}))
	rec := newFlushCountingRecorder()

	var bodyAtFlush string
	r.GET("/sse", func(c *gin.Context) {
		c.Status(http.StatusOK)
		_, _ = c.Writer.WriteString("first")
		c.Writer.Flush()
		// Flush 后立刻观察底层 recorder：数据应已透传，不必等 handler 返回。
		bodyAtFlush = rec.Body.String()
		_, _ = c.Writer.WriteString("second")
	})
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sse", nil))

	if bodyAtFlush != "first" {
		t.Fatalf("Flush 后数据应已到 recorder，got %q", bodyAtFlush)
	}
	if rec.flushes() < 1 {
		t.Fatalf("Flush 应透传到真实 writer，flushCount=%d", rec.flushes())
	}
	if rec.Body.String() != "firstsecond" {
		t.Fatalf("完整 body 应为 firstsecond，got %q", rec.Body.String())
	}
	if hs := rec.headers(); len(hs) != 1 || hs[0] != http.StatusOK {
		t.Fatalf("应只有一次 WriteHeader(200)，got %v", hs)
	}
}

// --- 流式后超时：状态码保持 handler 的 200，无 superfluous WriteHeader ---

func TestTimeout_StreamingThenTimeoutKeepsStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Timeout(TimeoutConfig{DefaultTimeoutMs: 40}))
	rec := newFlushCountingRecorder()
	r.GET("/sse", func(c *gin.Context) {
		c.Status(http.StatusOK)
		_, _ = c.Writer.WriteString("hello")
		c.Writer.Flush() // 切流式，状态码 200 上线
		time.Sleep(300 * time.Millisecond)
		_, _ = c.Writer.WriteString("late") // 超时后应断流丢弃
	})
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sse", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("流式后超时不应改写状态码为 503，got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "late") {
		t.Fatalf("超时后写入应被丢弃，body=%q", rec.Body.String())
	}
	if hs := rec.headers(); len(hs) != 1 || hs[0] != http.StatusOK {
		t.Fatalf("无 superfluous WriteHeader：应只有一次 WriteHeader(200)，got %v", hs)
	}
}

// --- 并发写 / Flush / 超时：-race 下无数据竞争、无 panic ---

func TestTimeout_ConcurrentWriteFlushTimeoutRace(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Timeout(TimeoutConfig{DefaultTimeoutMs: 15}))
	rec := newFlushCountingRecorder()
	r.GET("/race", func(c *gin.Context) {
		c.Status(http.StatusOK)
		cw := c.Writer // 只读取一次，goroutine 内不再碰 gin.Context
		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 64; j++ {
					_, _ = cw.Write([]byte("x"))
					if j%8 == 0 {
						cw.Flush()
					}
				}
			}()
		}
		wg.Wait()
	})
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/race", nil))

	if rec.Code != http.StatusOK && rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("并发路径状态码应为 200 或 503，got %d", rec.Code)
	}
}

// TestTimeout_NonPositiveIsDeterministic 钉住「DefaultTimeoutMs <= 0 立即超时」
// 的**确定性**（不是概率）。
//
// 为什么样本量要上千：修复前 timer(0) 与 done 会竞速，而 select 在多个就绪
// case 间随机选。命中「done 先就绪」的窗口很窄——实测（去掉确定性分支的
// 变异体）约在 1300 次请求量级才出现一次。窗口窄不代表不存在：CI 上就是这么
// 偶发红的（go test -short ./... 包级并行，调度更拥挤）。所以本判据把
// rounds 设到 3000：修复后 100% 绿；修复前有极高概率被抽中（变异验活见测试
// 提交说明）。路由只建一次、循环里只发请求，3000 次开销仍在毫秒级。
//
// 两个 handler 都要判：
//   - immediate：最容易「done 先就绪」，是命中窗口的主力；
//   - sleeping(1ms)：让 done 明显晚于 timer，确认慢 handler 也照样 503。
func TestTimeout_NonPositiveIsDeterministic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// 样本量按 handler 的耗时分别定：immediate 是竞态主力（每请求微秒级，
	// 用大样本才抓得住 1/1300 的窗口）；sleeping 每请求 1ms，只用于确认
	// 「慢 handler 也照样立即超时」，50 次足够且不拖慢测试。
	cases := []struct {
		name   string
		rounds int
		h      func(*gin.Context)
	}{
		{"immediate", 10000, func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) }},
		{"sleeping", 50, func(c *gin.Context) {
			time.Sleep(time.Millisecond)
			c.JSON(http.StatusOK, gin.H{"ok": true})
		}},
	}
	for _, tc := range cases {
		name, rounds, h := tc.name, tc.rounds, tc.h
		r := gin.New() // 路由建一次：循环里只发请求，避免路由构造成本盖过竞态窗口
		r.Use(Timeout(TimeoutConfig{DefaultTimeoutMs: 0}))
		r.GET("/x", h)
		for i := 0; i < rounds; i++ {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
			if w.Code != DefaultTimeoutStatusCode {
				t.Fatalf("%s: 第 %d 轮得 %d，want 确定性 %d——非正超时必须立即超时，不能与 done 竞速",
					name, i+1, w.Code, DefaultTimeoutStatusCode)
			}
		}
	}
}

// TestTimeout_PositiveStillPassesThrough 修非正超时不能把正常路径带坏：
// 正预算 + 瞬时 handler 仍必须 200。
func TestTimeout_PositiveStillPassesThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Timeout(TimeoutConfig{DefaultTimeoutMs: 50}))
	r.GET("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("正预算下瞬时 handler 得 %d，want 200", w.Code)
	}
}

// TestTimeout_ParentCancelIsNotTimeout 钉住「越预算判定用**自己的**预算终点」
// 这一设计选择。
//
// 父 ctx 比预算更早取消（客户端断开、上游撤销）时，handler 会跟着返回。这种
// 返回属于「被取消」而非「超预算」，不该改写成 503。若实现改用 ctx 实际
// deadline（context.WithDeadline 会取父与子中更早者）当判定基准，这里就会
// 误判成超时 —— 本判据即为该错误的探针。
func TestTimeout_ParentCancelIsNotTimeout(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// 预算 5s（远大于下面的父取消），确保判定基准若取错会立刻显形。
	r.Use(Timeout(TimeoutConfig{DefaultTimeoutMs: 5000}))
	r.GET("/parent-cancel", func(c *gin.Context) {
		<-c.Request.Context().Done() // 只等取消，不写响应
	})

	// 父 ctx 带 20ms **deadline**（不是 cancel：WithCancel 的 ctx.Deadline() 为
	// 空，构造不出口径差异，探针就失效了 —— 这一点实测踩过）。
	parent, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "/parent-cancel", nil).WithContext(parent)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code == DefaultTimeoutStatusCode {
		t.Fatalf("父 ctx 的 deadline 被误判成超时 503——判定基准必须是本中间件的预算终点(5s)，不是 context.WithDeadline 取到的更早者")
	}
}
