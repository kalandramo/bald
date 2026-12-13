// Package errcode 是启动期失败的**唯一错误码表**（P1-5）。
//
// 为什么需要它：`appkit: ...` 那一族消息此前只有散文，没有可引用的身份。使用者把
// 报错贴进工单、AI 想按类别处置、文档想挂锚点，都只能靠字符串匹配——而字符串会
// 随文案修订漂移。码是稳定的，文案可以改。
//
// 编码规则：`BALD-E` + 三位数字，首位是**域**，后两位是域内序号。
//
//	E1xx 启动与装配（serve 阶段：装配、构建、运行期拉起）
//	E2xx 契约与配置（装载、校验、段覆盖）
//	E3xx 生成与工具（gen / 检出形态 / 输入非法）
//
// 域只增不改：新域用下一个百位，不复用旧号段。码一旦发布就不改语义——改了等于
// 让所有历史工单指向别的故障；要区分新故障就加新码。
//
// 每一项必须同时给出四件事：码、人读标题、文档锚点、可执行的修复建议。缺一项的
// 条目等于没写完（由 internal/docscheck 的 TestErrorCodes 逐项核对）。
package errcode

import (
	"errors"
	"fmt"
)

// Code 是错误码本身（形如 BALD-E201）。
type Code string

// 错误码清单。新增码时同步在 docs/参考/错误码.md 的围栏表里加一行——
// 那份表是使用者查的地方，两边由判据对账。
const (
	// E1xx 启动与装配。
	CodeAssemblyFailed  Code = "BALD-E100" // 装配失败（配置装载之后的通用失败）
	CodePlanCompile     Code = "BALD-E101" // 计划编译失败（声明与契约冲突）
	CodeProviderBuild   Code = "BALD-E102" // Provider 构建失败（依赖/后端不可用）
	CodeEmptyAssembly   Code = "BALD-E103" // 装配为空（Options 一个都没给，或角色名写错）
	CodeStartupTopology Code = "BALD-E104" // 启动拓扑被完整快照改变（装配计划与终态计划节点形状不一致）

	// E2xx 契约与配置。
	CodeConfigLoad            Code = "BALD-E200" // 契约装载失败（文件缺失/解析错/源不可达）
	CodeUnknownKey            Code = "BALD-E201" // 未知契约键（StrictContract）
	CodeUnconsumedSeg         Code = "BALD-E202" // 顶层段声明了但无消费者（L3）
	CodeDuplicateSegment      Code = "BALD-E203" // 同一段被多个 Provider 声明且未授权覆盖
	CodeBadOverride           Code = "BALD-E204" // OverrideSegment 用法错误（空理由/重复/无人声明）
	CodeStrategyMixed         Code = "BALD-E205" // 策略混轴（strategy 声明了但 reload 不是 reconcile）
	CodeHotReloadRejected     Code = "BALD-E206" // 配置热更被拒绝（新契约装载/校验/计划编译失败）
	CodeLateLayerRewroteChain Code = "BALD-E207" // 后加载配置层改写了静态链已读的 middleware 段

	// E3xx 生成与工具。
	CodeGenSpecInvalid Code = "BALD-E300" // AppSpec 不合法（Gate1）
	CodeGenDrift       Code = "BALD-E301" // 生成物与声明不一致（--check）
	CodeUnknownRole    Code = "BALD-E302" // 角色名不在声明里
)

// Entry 是码表的一行。
type Entry struct {
	Code  Code
	Title string // 一句话说明这类失败是什么
	Doc   string // 仓库内文档路径（必须存在，判据核对）
	Fix   string // 可执行的下一步，不是安慰语
}

// entries 是唯一真相源：码 → 标题 / 文档 / 修复建议。
var entries = []Entry{
	{CodeAssemblyFailed, "装配失败", "docs/guide/zh-CN/Bald 装配计划与 doctor.md", "先看 `bald doctor` 的计划输出，确认失败发生在哪个节点；节点名会出现在原始错误里"},
	{CodePlanCompile, "计划编译失败", "docs/架构决策/ADR-0001-重复段默认报错.md", "按报错列出的声明者与段路径逐一核对；需要覆盖时加 `api.OverrideSegment`"},
	{CodeProviderBuild, "Provider 构建失败", "docs/guide/zh-CN/Provider 接入 - contract.AppProvider 与段 Provider.md", "检查该段的契约字段（地址、凭据、驱动）是否齐全；段缺失是合法的，构建失败不是"},
	{CodeEmptyAssembly, "装配为空", "docs/guide/zh-CN/排错.md", "确认把 `app.Standard()` 与至少一条能力/域声明传给了 MustRun；多角色树再确认传入的角色常量"},
	{CodeStartupTopology, "启动拓扑被完整快照改变", "docs/guide/zh-CN/Bald 装配计划与 doctor.md", "报错点名的节点在装配阶段没有被规划（或形状变了）：把决定拓扑的配置放进预装载可见的层，或把该节点改成 `reload: reconcile` 交给配置协调路径"},
	{CodeConfigLoad, "契约装载失败", "docs/guide/zh-CN/Bald 配置系统.md", "按报错里的路径检查文件是否存在、格式是否 yaml/json、远程源是否可达"},
	{CodeUnknownKey, "未知契约键", "docs/guide/zh-CN/Bald 配置系统.md", "键名拼错了：对照契约字段路径；确属自定义业务段时走 `StrictContract(段名…)` 显式放行"},
	{CodeUnconsumedSeg, "段无消费者", "docs/guide/zh-CN/Provider 接入 - contract.AppProvider 与段 Provider.md", "引入该段的 Provider，或 `api.WithUnimplementedSegments(\"<段>\")` 显式豁免，或从契约删掉该段"},
	{CodeDuplicateSegment, "同段多声明", "docs/架构决策/ADR-0001-重复段默认报错.md", "给接管方加一行 `api.OverrideSegment(\"<段路径>\", \"<理由>\")`，或删掉重复的那个 Provider"},
	{CodeBadOverride, "覆盖授权用法错误", "docs/架构决策/ADR-0001-重复段默认报错.md", "理由必须非空、每个段路径只能授权一次、且授权后必须真的有 Provider 声明该段"},
	{CodeStrategyMixed, "策略混轴", "docs/架构决策/ADR-0003-Reconcile五策略与Replace原子切换.md", "strategy 只在 reload=reconcile 的节点上有意义；改成 reload=reconcile 或删掉 strategy 声明"},
	{CodeHotReloadRejected, "配置热更被拒绝", "docs/guide/zh-CN/Bald 配置系统.md", "`bald doctor` 的 drift 会出现一条 `reload-rejected` 行并带本码；按该行的内层错误修配置，或回滚本次改动（旧配置仍在生效）"},
	{CodeLateLayerRewroteChain, "后加载配置层改写了静态链已读段", "docs/guide/zh-CN/Bald 配置系统.md", "把报错点名的 middleware 段放进预装载可见的层（本地配置文件 / env）：中间件链在装配期已按那份快照造好，热更里改它同样会被拒绝——要么改层，要么把链的构造挪出契约钩子"},
	{CodeGenSpecInvalid, "AppSpec 不合法", "docs/guide/zh-CN/用 bald CLI 起步新服务.md", "按 Gate1 报错改 `appspec.json` 对应字段；字段名后括号里是允许的取值"},
	{CodeGenDrift, "生成物漂移", "docs/guide/zh-CN/用 bald CLI 起步新服务.md", "改的是 owned 生成物：跑 `bald gen app --adopt` 重生成；改的是 seeded/user 文件则该调整声明"},
	{CodeUnknownRole, "未知角色", "docs/参考/公开门面.md", "角色名取自 AppSpec.meta.roles；用生成物里的 `bootstrap.ParseRole` 或角色常量，不要手写字符串"},
}

// All 返回码表的副本（判据与文档生成都从这里取，不写第二份）。
func All() []Entry {
	out := make([]Entry, len(entries))
	copy(out, entries)
	return out
}

// Lookup 按码取条目；未知码返回 false（判据用它发现「用了没登记的码」）。
func Lookup(c Code) (Entry, bool) {
	for _, e := range entries {
		if e.Code == c {
			return e, true
		}
	}
	return Entry{}, false
}

// Error 是把码挂到既有错误上的包装：原文一字不改，只在前面加码。
//
// 为什么不重写文案：真实故障的现场信息（路径、段名、两个 ProviderID）比任何
// 模板都准确；码的职责是「可引用」，不是「可概括」。
type Error struct {
	Code Code
	Err  error
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

// Wrap 给错误挂码；err 为 nil 时返回 nil（不制造「有码没错误」的幽灵）。
func Wrap(c Code, err error) error {
	if err == nil {
		return nil
	}
	return &Error{Code: c, Err: err}
}

// WrapIf 只在错误还没有码时挂码：边界处统一挂码（如「装配失败」）不能覆盖
// 更精确的内层码（如「同段多声明」）——否则报错里的码会随包装层数变化。
func WrapIf(c Code, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := From(err); ok {
		return err
	}
	return &Error{Code: c, Err: err}
}

// From 取出错误链上的第一个码。
func From(err error) (Code, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e.Code, true
	}
	return "", false
}

// MustLookup 供码表内部与判据使用：码必须已登记，否则 panic（只发生在开发期）。
func MustLookup(c Code) Entry {
	e, ok := Lookup(c)
	if !ok {
		panic(fmt.Sprintf("errcode: 未登记的码 %s——先在 entries 里登记，再使用", c))
	}
	return e
}
