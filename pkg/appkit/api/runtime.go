// runtime.go 是 App 作用域运行时依赖的容器（ADR-0004 一期）。
//
// 立规的因由：Logger / Codecs / Auditor / Metrics 此前各自住在包级全局表里，
// 于是「一个进程两个 App、各自一套」在结构上不可能，并行测试也会互相污染
// （谁先 SetLogger，后面所有测试都跟着变）。容器把「这个 App 用哪一套」变成
// 可持有的对象，全局表降级为**兼容默认**。
//
// 一期的姿态（重要，写在类型旁边而不是藏在实现里）：
//
//   - 容器**只增读取口**：框架与域从 [Runtime] 取依赖，写侧不变——包级
//     `log.SetLogger`、`encoding.MustRegister` 仍是合法写法，语义与既往一致。
//   - 未显式配置时取**默认值**：Codecs 回退 [encoding.DefaultRegistry]、Logger
//     回退 `log.GetLogger()`、Auditor 回退 nop（`resolveAuditor` 的既有解析序）。
//     「显式配置胜过全局默认」方向单一，不出现第三种取值规则。
//   - 二期才把框架自有的全局写入迁为 App 生命周期（Effect 账本降级），一期
//     不动账本——那是一次单独的裁决（见 ADR-0004「决定」第 5 条）。
package api

import (
	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/audit"
	"github.com/kalandramo/bald/requestmetrics"
)

// RuntimeDeps 是一个 App 的运行时依赖容器。
//
// 四个字段都是**接口/契约类型**（spi 层与 kit 层），容器本身不引具体实现：
// 换后端是装配期的事（logger 段 Provider、metrics 段 Provider），容器只负责
// 让「这个 App 用哪个实例」有一处可问。
type RuntimeDeps struct {
	// Logger 是 appkit 自身与框架代码的日志后端（第三方向 log.GetLogger 取时
	// 仍走全局表，见包注释）。
	Logger log.Logger
	// Codecs 是编解码器注册表实例（未配置时为默认表）。
	Codecs *encoding.Registry
	// Auditor 是 appkit 自身审计事件的接收后端（解析序同 resolveAuditor，
	// 恒非 nil）。
	Auditor audit.Auditor
	// Metrics 是本 App 的指标记录器（otel 全局 provider 惰性解析，创建顺序
	// 无关）。
	Metrics requestmetrics.Recorder
}