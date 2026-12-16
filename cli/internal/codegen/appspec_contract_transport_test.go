package codegen

import (
	"fmt"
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
	for _, face := range implementedServerFaces {
		dir := filepath.Join(transportDir, face.name)
		st, err := os.Stat(dir)
		if err != nil {
			t.Errorf("implementedServerFaces[%q]: transport/%s missing: %v", face.name, face.name, err)
			continue
		}
		if !st.IsDir() {
			t.Errorf("implementedServerFaces[%q]: transport/%s is not a directory", face.name, face.name)
		}
	}
}

// TestImplementedServerFacesProjectable 钉 N-7 守卫缺口第一条：白名单每一项
// 都必须在 appspec.proto 的 ServerSpec 上有同名开关字段（按描述符判，字段
// 改名/删除都会在这里爆红）。没有开关，多角色投影（projectServer 整段覆盖）
// 就把该面裁掉——「Gate2 放行、角色树却表达不了」正是评审 N-7 的病灶。
func TestImplementedServerFacesProjectable(t *testing.T) {
	fd := (&appspecv1.ServerSpec{}).ProtoReflect().Descriptor()
	for _, face := range implementedServerFaces {
		if fd.Fields().ByName(protoreflect.Name(face.name)) == nil {
			t.Errorf("白名单面 %q 在 ServerSpec 无同名开关字段（不可按角色投影）", face.name)
		}
	}
}

// serverFaceMarkerErrors 核对注册表中的每个面都有接线标记，且标记确实出现在
// 渲染产物里。注册表是唯一事实源，渲染测试独立验证模板接线。
func serverFaceMarkerErrors(faces []serverFaceSpec, rendered string) []error {
	var errs []error
	for _, face := range faces {
		if face.marker == "" {
			errs = append(errs, fmt.Errorf("白名单面 %q 无模板接线标记登记", face.name))
		} else if !strings.Contains(rendered, face.marker) {
			errs = append(errs, fmt.Errorf("白名单面 %q 无模板接线（生成产物未出现 %q）", face.name, face.marker))
		}
	}
	return errs
}

// renderAllServerFaces 渲染覆盖全部已实现 server 面的产物：http 与 gateway
// 同端口互斥，分别渲染普通夹具与网关夹具取并集。守卫正例与两个变异注入用例
// 共用这一份夹具，避免「基线只声明一个面却要求十个标记」的假红/假绿。
func renderAllServerFaces(t *testing.T) string {
	t.Helper()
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
	return rPlain + "\n" + rGw
}

// TestImplementedServerFacesWiredByTemplate 钉 N-7 守卫缺口第二条：白名单每一
// 项都必须有生成接线（模板渲染实测，不是注释承诺）。
func TestImplementedServerFacesWiredByTemplate(t *testing.T) {
	for _, err := range serverFaceMarkerErrors(implementedServerFaces, renderAllServerFaces(t)) {
		t.Error(err)
	}
}

// TestServerFaceGuardRejectsUnwiredWhitelistEntry 证明 R-6 双向守卫有效：
// 往白名单注入一个「没有 marker、没有接线」的假面，守卫必须点名报红。
// 这是「新增契约面不加接线必红」的永久回归锁，不依赖人工临时改表。
func TestServerFaceGuardRejectsUnwiredWhitelistEntry(t *testing.T) {
	const ghost = "ghost_face"
	rendered := renderAllServerFaces(t)
	if errs := serverFaceMarkerErrors(implementedServerFaces, rendered); len(errs) != 0 {
		t.Fatalf("基线守卫必须绿: %s", joinErrs(errs))
	}
	if implementedServerFace(ghost) {
		t.Fatalf("%q 不能是既有白名单面（变异注入前提不成立）", ghost)
	}
	mutated := append(append([]serverFaceSpec(nil), implementedServerFaces...), serverFaceSpec{name: ghost})
	msg := joinErrs(serverFaceMarkerErrors(mutated, rendered))
	if !strings.Contains(msg, ghost) || !strings.Contains(msg, "无模板接线标记登记") {
		t.Fatalf("白名单新增面漏登记必须点名报红，got: %s", msg)
	}
}

func TestServerFaceGuardRejectsWrongMarker(t *testing.T) {
	mutated := append([]serverFaceSpec(nil), implementedServerFaces...)
	mutated[0].marker = "missingcontract.AppProvider("
	msg := joinErrs(serverFaceMarkerErrors(mutated, renderAllServerFaces(t)))
	if !strings.Contains(msg, mutated[0].name) || !strings.Contains(msg, "无模板接线（") {
		t.Fatalf("wrong marker must identify the unwired face, got: %s", msg)
	}
}
