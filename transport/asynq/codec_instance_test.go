// codec_instance_test.go 钉住 WithCodecInstance 的语义（ADR-0004 一期）。
package asynq

import "testing"

type asynqProbeCodec struct{ tag string }

func (asynqProbeCodec) Marshal(v any) ([]byte, error)   { return nil, nil }
func (asynqProbeCodec) Unmarshal(b []byte, v any) error { return nil }
func (c asynqProbeCodec) Name() string                  { return "probe-" + c.tag }

func TestWithCodecInstance_SetsCodec(t *testing.T) {
	mine := asynqProbeCodec{tag: "instance"}
	srv := NewServer(WithCodecInstance(mine))
	if srv.codec != mine {
		t.Fatalf("codec = %#v, want the injected instance", srv.codec)
	}
}
