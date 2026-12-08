// codec_instance_test.go 钉住 WithCodecInstance 的语义（ADR-0004 一期）：
// 它直接接收实例、不经名称查表，且优先于 NewServer 的默认兜底。
package websocket

import "testing"

// probeCodec 是本文件专用 codec（名字无关，实例本身可比较）。
type probeCodec struct{ tag string }

func (probeCodec) Marshal(v any) ([]byte, error)   { return nil, nil }
func (probeCodec) Unmarshal(b []byte, v any) error { return nil }
func (c probeCodec) Name() string                  { return "probe-" + c.tag }

func TestWithCodecInstance_SetsCodec(t *testing.T) {
	mine := probeCodec{tag: "instance"}
	srv := NewServer("127.0.0.1:19801", WithCodecInstance(mine))
	if srv.codec != mine {
		t.Fatalf("codec = %#v, want the injected instance", srv.codec)
	}
}

// TestWithCodecInstance_WinsOverFallback 注入的实例不被默认兜底覆盖。
func TestWithCodecInstance_WinsOverFallback(t *testing.T) {
	mine := probeCodec{tag: "instance"}
	srv := NewServer("127.0.0.1:19802", WithCodecInstance(mine))
	if _, ok := srv.codec.(probeCodec); !ok {
		t.Fatalf("codec = %T, want probeCodec (fallback must not overwrite)", srv.codec)
	}
}
