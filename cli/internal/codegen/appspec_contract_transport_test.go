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

// serverFaceMarkers 是 server 面接线标记的单一事实表（R-6 双向守卫的事实源）。
var serverFaceMarkers = map[string]string{
	"http": "api.WithHTTPContract(",
	// grpc 面用门面里的 app.WithGRPC 接线（P1-3 起生成树从 app 起步）；
	// http 面的契约钩子 WithHTTPContract 不在门面导出面内，仍是 api.*。
	"grpc":      "app.WithGRPC(",
	"gateway":   "gatewaycontract.HTTPProvider(",
	"cron":      "croncontract.AppProvider(",
	"asynq":     "asynqcontract.AppProvider(",
	"mcp":       "mcpcontract.AppProvider(",
	"sse":       "ssecontract.AppProvider(",
	"websocket": "wscontract.AppProvider(",
	"kafka":     "kafkacontract.AppProvider(",
	"rabbitmq":  "rabbitmqcontract.AppProvider(",
}

// serverFaceMarkerErrors 双向核对白名单与标记表：白名单 ⊆ 标记表（新增面漏
// 登记即红）、标记表 ⊆ 白名单（多登记面即红），并要求每个白名单面在渲染
// 产物里真的出现接线标记。R-6 前两个循环都只迭代 markers，白名单新增面
// 不会报红；这里改为双向后，变异注入可见。
func serverFaceMarkerErrors(markers map[string]string, rendered string) []error {
	var errs []error
	for face := range implementedServerFaces {
		want, ok := markers[face]
		if !ok {
			errs = append(errs, fmt.Errorf("白名单面 %q 无模板接线标记登记（新增面必须同时改白名单与标记表）", face))
			continue
		}
		if !strings.Contains(rendered, want) {
			errs = append(errs, fmt.Errorf("白名单面 %q 无模板接线（生成产物未出现 %q）", face, want))
		}
	}
	for face := range markers {
		if !implementedServerFaces[face] {
			errs = append(errs, fmt.Errorf("标记表含白名单外的面 %q（表与白名单需同源维护）", face))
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
	for _, err := range serverFaceMarkerErrors(serverFaceMarkers, renderAllServerFaces(t)) {
		t.Error(err)
	}
}

// TestServerFaceGuardRejectsUnwiredWhitelistEntry 证明 R-6 双向守卫有效：
// 往白名单注入一个「没有 marker、没有接线」的假面，守卫必须点名报红。
// 这是「新增契约面不加接线必红」的永久回归锁，不依赖人工临时改表。
func TestServerFaceGuardRejectsUnwiredWhitelistEntry(t *testing.T) {
	const ghost = "ghost_face"
	rendered := renderAllServerFaces(t)
	if errs := serverFaceMarkerErrors(serverFaceMarkers, rendered); len(errs) != 0 {
		t.Fatalf("基线守卫必须绿: %s", joinErrs(errs))
	}
	if implementedServerFaces[ghost] {
		t.Fatalf("%q 不能是既有白名单面（变异注入前提不成立）", ghost)
	}
	implementedServerFaces[ghost] = true
	defer delete(implementedServerFaces, ghost)
	msg := joinErrs(serverFaceMarkerErrors(serverFaceMarkers, rendered))
	if !strings.Contains(msg, ghost) || !strings.Contains(msg, "无模板接线标记登记") {
		t.Fatalf("白名单新增面漏登记必须点名报红，got: %s", msg)
	}
}

// TestServerFaceGuardRejectsStrayMarker 证明反向判据仍在：标记表多出白名单
// 外的面也必须报红（与新增面漏登记同属同源约束的两个方向）。
func TestServerFaceGuardRejectsStrayMarker(t *testing.T) {
	stray := map[string]string{"ghost_face": "ghostcontract.AppProvider("}
	for k, v := range serverFaceMarkers {
		stray[k] = v
	}
	msg := joinErrs(serverFaceMarkerErrors(stray, renderAllServerFaces(t)))
	if !strings.Contains(msg, "ghost_face") || !strings.Contains(msg, "白名单外") {
		t.Fatalf("标记表含白名单外的面必须点名报红，got: %s", msg)
	}
}
