// codec_instance_test.go 钉住 WithCodecInstance 的语义（ADR-0004 一期）。
package sse

import "testing"

type sseProbeCodec struct{ tag string }

func (sseProbeCodec) Marshal(v any) ([]byte, error)   { return nil, nil }
func (sseProbeCodec) Unmarshal(b []byte, v any) error { return nil }
func (c sseProbeCodec) Name() string                  { return "probe-" + c.tag }

func TestWithCodecInstance_SetsCodec(t *testing.T) {
	mine := sseProbeCodec{tag: "instance"}
	srv := NewServer("127.0.0.1:19811", WithCodecInstance(mine))
	if srv.codec != mine {
		t.Fatalf("codec = %#v, want the injected instance", srv.codec)
	}
}
