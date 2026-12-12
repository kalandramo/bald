// segment_path.go 是契约段路径的类型词汇（ADR-0002）。
//
// SegmentPath 是**新命名类型**（`type SegmentPath string`），不是语义别名：
// 段名拼错在编译期就该被发现，而不是等到启动期报「段无消费者」——这是它从
// `= string` 别名升级的原因。字符串字面量仍可直接传入（无类型常量隐式转换），
// 所以既有调用点里「写裸字符串」的地方零改动即编译；被收紧的是**变量**：
// 拿一个 string 变量当段路径用，必须在类型上表态（`api.SegmentPath(cfg.path)`），
// 拼错与误用由此在编译期显形。
//
// 序列化边界保持 string：`--plan` JSON 的 segments 字段、doctor 输出、AppSpec
// 都不为类型洁癖付出兼容代价（Node.Segments 仍是 []string）。
//
// 框架自有稳定段常量见 zsegment.gen.go（由 bconf proto 描述符派生，
// TestSegmentConstantsMatchBootstrapProto 对账）；业务段（biz.<path>）走
// assembly.BizSegment 构造器，后端族子段随能力包演进、不固定成常量。
package api

// SegmentPathsToStrings 把段路径切片转回 []string：供序列化边界（Node.Segments、
// plan JSON、doctor 输出）与接收 []string 的既有管道使用。这是命名类型 → string
// 的唯一转换出口；反向（string → SegmentPath）不需要助手——字面量隐式转换，
// 变量显式 `api.SegmentPath(s)` 本身就是类型表态。
func SegmentPathsToStrings(paths []SegmentPath) []string {
	if paths == nil {
		return nil
	}
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = string(p)
	}
	return out
}

// SegmentPath 是契约段路径："server.http"、"logger"、"biz.audit.policy"。
//
// 形状约束（计划期校验，见 pkg/appkit 的 segmentPathKnown / bizSegmentPath）：
// 框架段必须是 BootstrapConfig 的真实字段路径；业务段必须带 "biz." 前缀。
type SegmentPath string
