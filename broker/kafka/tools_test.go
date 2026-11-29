package kafka

import (
	"context"
	"testing"
	"time"
)

// TestCreateTopicRefusedAddrFailsFast 钉住 J3 收口后的 fail-fast 语义：拒连地址
// 立刻返回错误，不再有无超时上限的裸拨号路径。
func TestCreateTopicRefusedAddrFailsFast(t *testing.T) {
	start := time.Now()
	err := CreateTopic(context.Background(), "127.0.0.1:1", "tools-test-topic", 1, 1)
	if err == nil {
		t.Fatal("refused addr must return an error, got nil")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("refused addr took %v to fail — dial timeout floor missing", elapsed)
	}
}

// TestCreateTopicCancelledCtxDoesNotBlock 钉住 ctx 取消语义：调用方取消后等待侧
// 必须立即返回，不阻塞在拨号上（后台连接受 defaultCreateTopicDialTimeout 约束自灭）。
// 地址用不可路由黑洞使拨号挂起直到拨号超时，取消必须抢在它前面返回。
func TestCreateTopicCancelledCtxDoesNotBlock(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := CreateTopic(ctx, "10.255.255.1:9092", "tools-test-topic", 1, 1)
	if err == nil {
		t.Fatal("cancelled ctx must return an error, got nil")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("cancelled ctx took %v to return — wait side not honoring ctx", elapsed)
	}
}
