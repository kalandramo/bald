package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	appspecv1 "github.com/kalandramo/bald/bconf/gen/go/bald/appspec/v1"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestImplementedServerFacesHaveTransportModules 钉住 ADR-6 近期段白名单与
// transport/ 目录的同源约束：白名单里每一项都必须有同名 transport 模块。
//
// 2026-11-15 的 dc22ec49 删掉了 transport/{http3,graphql,tcp,redis,webrtc}
// 五个模块，白名单却停在 68668447 没同步——那五个面在 Gate2 被当作已实现
// 放行。本测试是那次漂移的回归锁：实现下线而白名单未摘除时直接判红。
// 使用相对路径（Go 测试工作目录恒为包目录）而非硬编码绝对路径，兼容 Windows。
func TestImplementedServerFacesHaveTransportModules(t *testing.T) {
	transportDir := filepath.Join("..", "..", "..", "transport")
	st, err := os.Stat(transportDir)
	if err != nil {
		wd, _ := os.Getwd()
		t.Fatalf("transport dir %s not found: %v (working dir = %s)", transportDir, err, wd)
	}
	if !st.IsDir() {
		t.Fatalf("transport dir %s is not a directory", transportDir)
	}
	for face := range implementedServerFaces {
		dir := filepath.Join(transportDir, face)
		st, err := os.Stat(dir)
		if err != nil {
			t.Errorf("implementedServerFaces[%q]: transport/%s missing: %v", face, face, err)
			continue
		}
		if !st.IsDir() {
			t.Errorf("implementedServerFaces[%q]: transport/%s is not a directory", face, face)
		}
	}
}

// TestImplementedServerFacesProjectable 钉 N-7 守卫缺口第一条：白名单每一项
// 都必须在 appspec.proto 的 ServerSpec 上有同名开关字段（按描述符判，字段
// 改名/删除都会在这里爆红）。没有开关，多角色投影（projectServer 整段覆盖）
// 就把该面裁掉——「Gate2 放行、角色树却表达不了」正是评审 N-7 的病灶。
func TestImplementedServerFacesProjectable(t *testing.T) {
	fd := (&appspecv1.ServerSpec{}).ProtoReflect().Descriptor()
	for face := range implementedServerFaces {
		if fd.Fields().ByName(protoreflect.Name(face)) == nil {
			t.Errorf("白名单面 %q 在 ServerSpec 无同名开关字段（不可按角色投影）", face)
		}
	}
}

// TestImplementedServerFacesWiredByTemplate 钉 N-7 守卫缺口第二条：白名单每一
// 项都必须有生成接线（模板渲染实测，不是注释承诺）。http 与 gateway 是同端口
// 互斥形态（driver=grpc-gateway 时 http 面由转码承载），分别渲染两个夹具取并集。
func TestImplementedServerFacesWiredByTemplate(t *testing.T) {
	markers := map[string]string{
		"http":      "appkit.WithHTTPContract(",
		"grpc":      "appkit.WithGRPC(",
		"gateway":   "gatewaycontract.HTTPProvider(",
		"cron":      "croncontract.AppProvider(",
		"asynq":     "asynqcontract.AppProvider(",
		"mcp":       "mcpcontract.AppProvider(",
		"sse":       "ssecontract.AppProvider(",
		"websocket": "wscontract.AppProvider(",
		"kafka":     "kafkacontract.AppProvider(",
		"rabbitmq":  "rabbitmqcontract.AppProvider(",
	}
	for face := range markers {
		if !implementedServerFaces[face] {
			t.Errorf("标记表含白名单外的面 %q（表与白名单需同源维护）", face)
		}
	}
	plain := guardFixture()
	plain.Bootstrap.Server = &bootstrapv1.Server{
		Http:      &bootstrapv1.Server_Http{Addr: ":18080"},
		Grpc:      &bootstrapv1.Server_Grpc{Addr: ":19090"},
		Cron:      &bootstrapv1.Server_Cron{Location: "Asia/Shanghai"},
		Asynq:     &bootstrapv1.Server_Asynq{RedisAddress: "127.0.0.1:6379"},
		Mcp:       &bootstrapv1.Server_Mcp{Name: "demo", Version: "v0.1.0", Address: ":19092"},
		Sse:       &bootstrapv1.Server_Sse{Addr: ":18091", Path: "/events"},
		Websocket: &bootstrapv1.Server_Websocket{Addr: ":18092", Path: "/ws"},
		Kafka:     &bootstrapv1.Server_Kafka{Addrs: []string{"127.0.0.1:9092"}, Codec: "json"},
		Rabbitmq:  &bootstrapv1.Server_Rabbitmq{Addrs: []string{"amqp://127.0.0.1:5672"}},
	}
	_, rPlain := renderAppTree(t, plain)
	gw := guardFixture()
	gw.Bootstrap.Server = &bootstrapv1.Server{
		Http: &bootstrapv1.Server_Http{Addr: ":18080", Driver: gatewayDriver},
		Grpc: &bootstrapv1.Server_Grpc{Addr: ":19090"},
	}
	_, rGw := renderAppTree(t, gw)
	combined := rPlain + "\n" + rGw
	for face, want := range markers {
		if !strings.Contains(combined, want) {
			t.Errorf("白名单面 %q 无模板接线（生成产物未出现 %q）", face, want)
		}
	}
}
