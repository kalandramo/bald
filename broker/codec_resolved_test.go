// codec_resolved_test.go 钉住 broker 的「优先作用域表、回退默认表」语义
// （ADR-0004 一期收口的最后一条）。
//
// 为什么值得判据：这条语义的全部价值在**方向**——配了 WithCodecs 的 App 必须
// 真的用上自己的 codec，否则 WithCodecs 就是「配了不生效」的静默谎言（J9）。
// 而「回退」这一半同样重要：不配时必须与旧行为逐字节一致，否则每个既有应用
// 都在升级时换了一次 codec。
package broker

import (
	"testing"

	"github.com/kalandramo/bald/encoding"
)

// resolvedCodec 是本文件专用 codec：名字固定 json，用来探测「哪张表被查了」。
type resolvedCodec struct{ tag string }

func (resolvedCodec) Marshal(v any) ([]byte, error)   { return nil, nil }
func (resolvedCodec) Unmarshal(b []byte, v any) error { return nil }
func (c resolvedCodec) Name() string                  { return "json" }

// TestWithCodecResolved_RegistryFirst 配了作用域表就用表里的 codec，且不写全局。
func TestWithCodecResolved_RegistryFirst(t *testing.T) {
	reg := encoding.NewRegistry()
	mine := resolvedCodec{tag: "instance"}
	reg.MustRegister(mine)

	o := NewOptionsAndApply(WithCodecResolved(reg))
	if o.Codec != mine {
		t.Fatalf("Codec = %#v, want the instance registry's json", o.Codec)
	}

	// 反向不变量：实例表注册不得污染包级默认表。否则「每 App 一套 codec」
	// 会变成「第一个注册的 App 决定所有人的 codec」。
	if got := encoding.GetCodec("json"); got == mine {
		t.Fatal("注册到实例表却出现在包级默认表——两表串了")
	}
}

// TestWithCodecResolved_NilFallsBack 不配表时与旧口径完全一致（回退默认表）。
func TestWithCodecResolved_NilFallsBack(t *testing.T) {
	want := encoding.GetCodec("json") // 包级表当前状态（其他测试可能注册过）
	o := NewOptionsAndApply(WithCodecResolved(nil))
	if o.Codec != want {
		t.Fatalf("Codec = %#v, want default table's json (%#v)", o.Codec, want)
	}
}

// TestCodecFromRegistry_Direction 单点语义：r 非 nil 只看 r，r 为 nil 才看包级表。
func TestCodecFromRegistry_Direction(t *testing.T) {
	reg := encoding.NewRegistry()
	mine := resolvedCodec{tag: "instance"}
	reg.MustRegister(mine)

	if got := CodecFromRegistry(reg, "json"); got != mine {
		t.Fatalf("CodecFromRegistry(reg) = %#v, want instance codec", got)
	}
	if got, want := CodecFromRegistry(nil, "json"), encoding.GetCodec("json"); got != want {
		t.Fatalf("CodecFromRegistry(nil) = %#v, want %#v", got, want)
	}
	// 表里没有的名字不得被默认表「补上」——作用域表是权威，不回落到另一张表。
	if got := CodecFromRegistry(reg, "not-registered"); got != nil {
		t.Fatalf("CodecFromRegistry(reg, missing) = %#v, want nil (no cross-table fallback)", got)
	}
}
