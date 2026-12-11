// codec_empty_test.go 钉住 broker 族「空 codec 名 = 不表态」的跨族一致性
// （2026-12-11 跨族体检命中）。
//
// 实测差异（修复前）：
//
//	broker.WithCodec("")          → 无条件查表，Codec 被清成 nil（运行期首包才炸）
//	sse/websocket/asynq 的 WithCodec("") → 空名忽略，保留默认
//
// 「清空编解码器」不是有意义的操作（没有 codec 就无法编解码），只会把配置层的
// 空值变成运行期故障；而 contract 层为此已经自己加了一道守卫
// （transport/rabbitmq/contract 的 TestProvider_EmptyCodecKeepsBrokerDefault）——
// 框架把非法值静默吃掉、逼每个上层各自守卫，是重复税。
package broker

import (
	"sync"
	"testing"

	"github.com/kalandramo/bald/encoding"
)

// probeCodec 是本文件专用的最小 codec。
type probeCodec struct{ name string }

func (c probeCodec) Marshal(any) ([]byte, error) { return nil, nil }
func (c probeCodec) Unmarshal([]byte, any) error { return nil }
func (c probeCodec) Name() string                { return c.name }

var probeOnce sync.Once

// registerProbeCodec 在全局部注册表登记一个唯一名字的 codec（只做一次——
// 重复注册会 panic，而其他测试可能并发跑）。
func registerProbeCodec() string {
	const name = "probe-broker-codec"
	probeOnce.Do(func() { encoding.MustRegister(probeCodec{name: name}) })
	return name
}

// TestWithCodec_EmptyNameKeepsCurrent 空名不得清空已设置的 codec。
func TestWithCodec_EmptyNameKeepsCurrent(t *testing.T) {
	name := registerProbeCodec()
	o := NewOptionsAndApply(WithCodec(name), WithCodec(""))
	if o.Codec == nil {
		t.Fatal("WithCodec(\"\") 把已设置的 codec 清成了 nil——空名应视为「不表态」")
	}
	if got := o.Codec.Name(); got != name {
		t.Fatalf("Codec.Name() = %q, want %q（空名不该覆盖前一次设置）", got, name)
	}
}

// TestWithCodec_EmptyNameOnDefaultKeepsDefault 空名单独使用时不改动默认值。
func TestWithCodec_EmptyNameOnDefaultKeepsDefault(t *testing.T) {
	def := NewOptionsAndApply()
	empty := NewOptionsAndApply(WithCodec(""))
	if (def.Codec == nil) != (empty.Codec == nil) {
		t.Fatalf("空名改变了默认语义：默认 nil=%v，空名后 nil=%v", def.Codec == nil, empty.Codec == nil)
	}
}

// TestWithCodec_UnregisteredStillNil 反向保护：未注册的名字仍解析为 nil
// （encoding.GetCodec 的既有契约，调用方 fail-fast）——「空名忽略」不能顺手
// 把「未注册也忽略」一起改掉，那会让拼错的 codec 名静默回落到默认。
func TestWithCodec_UnregisteredStillNil(t *testing.T) {
	o := NewOptionsAndApply(WithCodec("definitely-not-registered"))
	if o.Codec != nil {
		t.Fatal("未注册的 codec 名应为 nil（调用方 fail-fast），实际拿到了非 nil")
	}
}
