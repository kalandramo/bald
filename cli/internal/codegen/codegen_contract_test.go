package codegen

import (
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	appspecv1 "github.com/kalandramo/bald/bconf/gen/go/bald/appspec/v1"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// 合成一个含全部标量类别（string/bytes/enum/map/repeated/duration/timestamp/
// 嵌套消息）的 proto 描述符，用 dynamicpb 驱动 messageToMap/scalarToConfig 的
// 每条派生分支——真实 BootstrapConfig 不含 bytes/enum 等字段，那些分支只能靠
// 合成描述符到达。Duration/Timestamp 依赖经 GlobalFiles 解析（well-known 已注册）。
func contractTestMessageDesc(t *testing.T) protoreflect.MessageDescriptor {
	t.Helper()
	opt := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()
	rep := descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
	str := descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum()
	byt := descriptorpb.FieldDescriptorProto_TYPE_BYTES.Enum()
	msg := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
	enum := descriptorpb.FieldDescriptorProto_TYPE_ENUM.Enum()
	field := func(name string, num int32, typ *descriptorpb.FieldDescriptorProto_Type, label *descriptorpb.FieldDescriptorProto_Label, typeName string) *descriptorpb.FieldDescriptorProto {
		f := &descriptorpb.FieldDescriptorProto{Name: proto.String(name), Number: proto.Int32(num), Type: typ, Label: label}
		if typeName != "" {
			f.TypeName = proto.String(typeName)
		}
		return f
	}
	entry := func(name, valType string) *descriptorpb.DescriptorProto {
		vt := str
		if valType == "bytes" {
			vt = byt
		}
		return &descriptorpb.DescriptorProto{
			Name:    proto.String(name),
			Options: &descriptorpb.MessageOptions{MapEntry: proto.Bool(true)},
			Field: []*descriptorpb.FieldDescriptorProto{
				field("key", 1, str, opt, ""),
				field("value", 2, vt, opt, ""),
			},
		}
	}
	fd := &descriptorpb.FileDescriptorProto{
		Name:       proto.String("contract_test.proto"),
		Package:    proto.String("ctest"),
		Syntax:     proto.String("proto3"),
		Dependency: []string{"google/protobuf/duration.proto", "google/protobuf/timestamp.proto"},
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name: proto.String("M"),
				Field: []*descriptorpb.FieldDescriptorProto{
					field("s", 1, str, opt, ""),
					field("b", 2, byt, opt, ""),
					field("e", 3, enum, opt, ".ctest.E"),
					field("mp", 4, msg, rep, ".ctest.M.MpEntry"),
					field("lst", 5, str, rep, ""),
					field("blst", 6, byt, rep, ""),
					field("dur", 7, msg, opt, ".google.protobuf.Duration"),
					field("ts", 8, msg, opt, ".google.protobuf.Timestamp"),
					field("child", 9, msg, opt, ".ctest.Child"),
					field("children", 10, msg, rep, ".ctest.Child"),
					field("mb", 11, msg, rep, ".ctest.M.MbEntry"),
				},
				NestedType: []*descriptorpb.DescriptorProto{
					entry("MpEntry", "string"),
					entry("MbEntry", "bytes"),
				},
			},
			{
				Name:  proto.String("Child"),
				Field: []*descriptorpb.FieldDescriptorProto{field("name", 1, str, opt, "")},
			},
		},
		EnumType: []*descriptorpb.EnumDescriptorProto{
			{
				Name: proto.String("E"),
				Value: []*descriptorpb.EnumValueDescriptorProto{
					{Name: proto.String("ZERO"), Number: proto.Int32(0)},
					{Name: proto.String("ONE"), Number: proto.Int32(1)},
				},
			},
		},
	}
	file, err := protodesc.NewFile(fd, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatalf("build descriptor: %v", err)
	}
	return file.Messages().ByName("M")
}

func TestContract_ScalarToConfig(t *testing.T) {
	md := contractTestMessageDesc(t)
	fd := func(n string) protoreflect.FieldDescriptor { return md.Fields().ByName(protoreflect.Name(n)) }

	// bytes → base64 字符串（protojson 与 bconf 装载器的 bytes 口径）；
	// inline PEM 因此能进契约 YAML。
	if got, err := scalarToConfig(fd("b"), protoreflect.ValueOfBytes([]byte("x"))); err != nil || got != "eA==" {
		t.Errorf("bytes: got=%v err=%v, want eA==", got, err)
	}
	// 枚举按名序列化。
	if got, err := scalarToConfig(fd("e"), protoreflect.ValueOfEnum(1)); err != nil || got != "ONE" {
		t.Errorf("enum: got=%v err=%v, want ONE", got, err)
	}
	// Duration → protojson 字面量 "10s"。
	if got, err := scalarToConfig(fd("dur"), protoreflect.ValueOfMessage(durationpb.New(10*time.Second).ProtoReflect())); err != nil || got != "10s" {
		t.Errorf("duration: got=%v err=%v, want 10s", got, err)
	}
	// Timestamp → RFC3339。
	ts := timestamppb.New(time.Unix(1700000000, 0).UTC())
	got, err := scalarToConfig(fd("ts"), protoreflect.ValueOfMessage(ts.ProtoReflect()))
	if err != nil || got != ts.AsTime().Format(time.RFC3339Nano) {
		t.Errorf("timestamp: got=%v err=%v, want %v", got, err, ts.AsTime().Format(time.RFC3339Nano))
	}
	// 无效消息值 → nil,nil（空段语义）。
	if got, err := scalarToConfig(fd("child"), protoreflect.ValueOfMessage(&dynamicpb.Message{})); err != nil || got != nil {
		t.Errorf("invalid message: got=%v err=%v, want nil,nil", got, err)
	}
	// 普通标量原样透传。
	if got, err := scalarToConfig(fd("s"), protoreflect.ValueOfString("hi")); err != nil || got != "hi" {
		t.Errorf("string: got=%v err=%v, want hi", got, err)
	}
}

func TestContract_MessageToMap(t *testing.T) {
	md := contractTestMessageDesc(t)
	m := dynamicpb.NewMessage(md)
	f := func(n string) protoreflect.FieldDescriptor { return md.Fields().ByName(protoreflect.Name(n)) }

	m.Set(f("s"), protoreflect.ValueOfString("hi"))
	m.Set(f("e"), protoreflect.ValueOfEnum(1))
	m.Mutable(f("mp")).Map().Set(protoreflect.ValueOfString("k").MapKey(), protoreflect.ValueOfString("v"))
	m.Mutable(f("lst")).List().Append(protoreflect.ValueOfString("a"))
	m.Mutable(f("lst")).List().Append(protoreflect.ValueOfString("b"))
	child := m.Mutable(f("child")).Message()
	child.Set(child.Descriptor().Fields().ByName("name"), protoreflect.ValueOfString("x"))
	kid := m.Mutable(f("children")).List().NewElement()
	kid.Message().Set(kid.Message().Descriptor().Fields().ByName("name"), protoreflect.ValueOfString("y"))
	m.Mutable(f("children")).List().Append(kid)

	tree, err := messageToMap(m.ProtoReflect())
	if err != nil {
		t.Fatalf("messageToMap: %v", err)
	}
	got := tree.(map[string]any)
	if got["s"] != "hi" || got["e"] != "ONE" {
		t.Errorf("scalars: %v", got)
	}
	if mp, ok := got["mp"].(map[string]any); !ok || mp["k"] != "v" {
		t.Errorf("map field: %v", got["mp"])
	}
	if lst, ok := got["lst"].([]any); !ok || len(lst) != 2 || lst[0] != "a" {
		t.Errorf("list field: %v", got["lst"])
	}
	if ch, ok := got["child"].(map[string]any); !ok || ch["name"] != "x" {
		t.Errorf("nested message: %v", got["child"])
	}
	if kids, ok := got["children"].([]any); !ok || len(kids) != 1 {
		t.Errorf("message list: %v", got["children"])
	}
}

func TestContract_MessageToMap_Bytes(t *testing.T) {
	md := contractTestMessageDesc(t)
	f := func(n string) protoreflect.FieldDescriptor { return md.Fields().ByName(protoreflect.Name(n)) }

	// 三种 bytes 形状（标量 / repeated / map 值）都投影成 base64 字符串：
	// 装载器只认 string，生成器写出其他形态就是一份跑不起来的配置。
	mb := dynamicpb.NewMessage(md)
	mb.Set(f("b"), protoreflect.ValueOfBytes([]byte("x")))
	tree, err := messageToMap(mb.ProtoReflect())
	if err != nil || tree.(map[string]any)["b"] != "eA==" {
		t.Errorf("singular bytes: tree=%v err=%v, want eA==", tree, err)
	}

	ml := dynamicpb.NewMessage(md)
	ml.Mutable(f("blst")).List().Append(protoreflect.ValueOfBytes([]byte("x")))
	tree, err = messageToMap(ml.ProtoReflect())
	if lst, ok := tree.(map[string]any)["blst"].([]any); err != nil || !ok || len(lst) != 1 || lst[0] != "eA==" {
		t.Errorf("list bytes: tree=%v err=%v, want [eA==]", tree, err)
	}

	mm := dynamicpb.NewMessage(md)
	mm.Mutable(f("mb")).Map().Set(protoreflect.ValueOfString("k").MapKey(), protoreflect.ValueOfBytes([]byte("x")))
	tree, err = messageToMap(mm.ProtoReflect())
	if mp, ok := tree.(map[string]any)["mb"].(map[string]any); err != nil || !ok || mp["k"] != "eA==" {
		t.Errorf("map bytes value: tree=%v err=%v, want k=eA==", tree, err)
	}
}

func TestContract_ContractTree_AppName(t *testing.T) {
	// meta.name 优先。
	as := &appspecv1.AppSpec{Meta: &appspecv1.AppMeta{Name: "from-meta"}}
	tree, err := contractTree(as, &bootstrapv1.BootstrapConfig{})
	if err != nil || tree["app"].(map[string]any)["name"] != "from-meta" {
		t.Errorf("meta name: tree=%v err=%v", tree, err)
	}
	// meta.name 空 → 回退 bs.app.name。
	as2 := &appspecv1.AppSpec{Meta: &appspecv1.AppMeta{}}
	bs2 := &bootstrapv1.BootstrapConfig{App: &bootstrapv1.App{Name: "from-bs"}}
	tree2, err := contractTree(as2, bs2)
	if err != nil || tree2["app"].(map[string]any)["name"] != "from-bs" {
		t.Errorf("bs app name fallback: tree=%v err=%v", tree2, err)
	}
}

// TestContract_Gate2_RealMapField 验活：真实 BootstrapConfig 含 map<string,string>
// 字段（metrics.otlp.headers 等），声明后经完整 Gate2 必须正常派生而非 panic。
// 回归 messageToMap 误把 map entry 描述符当值描述符（标量值走 v.Message() 崩溃）。
func TestContract_Gate2_RealMapField(t *testing.T) {
	as := &appspecv1.AppSpec{Meta: &appspecv1.AppMeta{Name: "map-demo", Module: "example.com/map-demo"}}
	bs := &bootstrapv1.BootstrapConfig{
		Metrics: &bootstrapv1.Metrics{
			Otlp: &bootstrapv1.Metrics_Otlp{Headers: map[string]string{"authorization": "Bearer tok"}},
		},
	}
	out, err := contractGate(as, bs)
	if err != nil {
		t.Fatalf("Gate2 with real map<string,string> field must not panic/fail: %v", err)
	}
	if !strings.Contains(string(out), "authorization") || !strings.Contains(string(out), "Bearer tok") {
		t.Errorf("generated config must carry the map entries, got:\n%s", out)
	}
}

// ADR-6 近期段：契约面多于实现——声明了 transport/ 未落地的 server 面，
// Gate2 生成期即报（点名 ADR-6），不再 gen 庆祝、启动期报丧。
func TestGate2RejectsUnimplementedFaces(t *testing.T) {
	// 白名单判据本身不依赖具体 proto 字段：直接喂面名列表。这样 ADR-6 大版本
	// 裁剪（删掉 mqtt 等 21 个待裁字段）时，本腿不需要跟着改。
	// 用**永不存在的**面名，不用某个具体待裁面（mqtt 之类）：后者在裁剪完成后
	// 会变白名单内，这条主腿就会自己红掉——那就等于把「未来要改测试」写回来了。
	const ghost = "no_such_face_xyz"
	if err := checkFacesImplemented([]string{ghost}); err == nil {
		t.Fatal("白名单外的面必须被拒")
	} else if !strings.Contains(err.Error(), "not implemented") || !strings.Contains(err.Error(), ghost) {
		t.Fatalf("报错须点名未实现面与主因, got %v", err)
	}
	// 已实现面 + 特判放行面都不受影响。
	ok := make([]string, 0, len(implementedServerFaces)+1)
	for _, f := range implementedServerFaces {
		ok = append(ok, f.name)
	}
	ok = append(ok, "unified_middleware")
	if err := checkFacesImplemented(ok); err != nil {
		t.Fatalf("已实现面被判未实现: %v", err)
	}
	// 混合列表：只报未实现的那几个。
	err := checkFacesImplemented([]string{"http", ghost})
	if err == nil || !strings.Contains(err.Error(), ghost) {
		t.Fatalf("混合列表应只点名未实现面, got %v", err)
	}
	if strings.Contains(err.Error(), "http") {
		t.Errorf("已实现的 http 不该出现在报错里: %v", err)
	}

	// 端到端腿：从当前 proto 里挑一个白名单外的面，走真实 Gate2。
	// 裁剪完成后这里一个都挑不到——不是静默跳过，而是显式确认「裁剪已完成」。
	probe := firstUnimplementedProtoFace(t)
	if probe == "" {
		t.Log("契约里已没有「声明有、实现无」的面（ADR-6 裁剪已完成）——端到端腿无对象")
		return
	}
	as := &appspecv1.AppSpec{
		Meta:      &appspecv1.AppMeta{Name: "x", Module: "example.com/x"},
		Bootstrap: &bootstrapv1.BootstrapConfig{Server: &bootstrapv1.Server{}},
	}
	setFace(t, as.Bootstrap.Server, probe)
	if _, err := contractGate(as, contractBootstrap(as)); err == nil {
		t.Fatalf("未实现面 %q 必须在 Gate2 被拒", probe)
	}
	// 已实现面不受影响。
	as.Bootstrap.Server = &bootstrapv1.Server{Http: &bootstrapv1.Server_Http{}}
	if _, err := contractGate(as, contractBootstrap(as)); err != nil {
		t.Fatalf("implemented face rejected: %v", err)
	}
}

// firstUnimplementedProtoFace 从 Server 描述符里找一个不在白名单的消息型字段名。
// 找不到（裁剪完成）返回空串。
func firstUnimplementedProtoFace(t *testing.T) string {
	t.Helper()
	fields := (&bootstrapv1.Server{}).ProtoReflect().Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if fd.Kind() != protoreflect.MessageKind || fd.IsList() {
			continue
		}
		name := fd.TextName()
		if !implementedServerFace(name) && name != "unified_middleware" {
			return name
		}
	}
	return ""
}

// setFace 用反射在 Server 上把指定消息型字段置位（即「声明了这个面」）。
func setFace(t *testing.T, srv *bootstrapv1.Server, face string) {
	t.Helper()
	m := srv.ProtoReflect()
	fd := m.Descriptor().Fields().ByName(protoreflect.Name(face))
	if fd == nil {
		t.Fatalf("proto 里没有面 %q", face)
	}
	m.Set(fd, protoreflect.ValueOfMessage(m.NewField(fd).Message()))
}
