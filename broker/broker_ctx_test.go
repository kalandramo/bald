package broker

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestWithCtxConnectReturnsUnderlyingError(t *testing.T) {
	want := errors.New("dial failed")
	b := WithCtx(blockingBroker{err: want, block: time.Millisecond})
	got := b.Connect(context.Background())
	if !errors.Is(got, want) {
		t.Fatalf("Connect 必须透传底层错误：got %v, want %v", got, want)
	}
}

func TestWithCtxConnectHonorsCancelledContext(t *testing.T) {
	// 拨号挂起 10s（模拟无响应 broker）；取消必须抢在它前面返回。
	release := make(chan struct{})
	b := WithCtx(blockingBroker{block: 10 * time.Second, release: release})
	defer close(release)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := b.Connect(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("取消后的 Connect 必须返回 ctx.Err()：got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("取消后的 Connect 耗时 %v——等待侧未兑现取消", elapsed)
	}
}

func TestWithCtxDisconnectHonorsCancelledContext(t *testing.T) {
	release := make(chan struct{})
	b := WithCtx(blockingBroker{block: 10 * time.Second, release: release})
	defer close(release)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := b.Disconnect(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("取消后的 Disconnect 必须返回 ctx.Err()：got %v", err)
	}
}

// blockingBroker 把 Connect/Disconnect 挂起 block 时长（或直到 release），
// 用于验证等待侧取消与错误透传两条语义。经内嵌接口满足 Broker 形状。
type blockingBroker struct {
	Broker
	err     error
	block   time.Duration
	release chan struct{}
}

func (b blockingBroker) Connect() error    { return b.wait() }
func (b blockingBroker) Disconnect() error { return b.wait() }

func (b blockingBroker) wait() error {
	if b.release != nil {
		select {
		case <-b.release:
		case <-time.After(b.block):
		}
		return b.err
	}
	time.Sleep(b.block)
	return b.err
}
