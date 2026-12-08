// provider.go —— 段驱动装配的加法式 Provider 导出（生态接入，范本
// broker/redis/contract 的 AppProvider 与 contrib/store-gorm）。既有构造逻辑
// （Provider 注册 func，Init + Connect）保留不动；本文件只**新增**对
// pkg/appkit 段驱动装配的接入面：AppProvider() 消费契约 broker.rabbitmq 段，
// 复用 Provider 的构造逻辑，产物落引擎 broker 资源面，cleanup 断开连接。
//
// 段驱动接入面由 broker/internal/brokerprovider 统一接入（S-5）：各族只声明
// 差异项，四段骨架与节点元数据经 pkg/appkit/segment 的 segment.New 派生。
package contract

import (
	"github.com/kalandramo/bald/broker"
	"github.com/kalandramo/bald/broker/internal/brokerprovider"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// AppProvider 返回消费契约 broker.rabbitmq 段的 api.Provider（段路径
// "broker.rabbitmq"；段缺失即被引擎跳过，合法）。
//
// 命名说明（store-gorm 同例）：本包既有 Provider（契约段构造 func）占用
// Provider 标识符且保留不动，故段驱动装配的导出名取 AppProvider。
//
// Build 语义：broker.rabbitmq 段在 → 经既有 Provider 构造（连接 fail-fast）
// → 产物 map[string]any{"rabbitmq": broker} 落引擎 broker 资源面 → cleanup
// 断开连接（停机逆序回放）。
func AppProvider() api.Provider {
	return brokerprovider.New(brokerprovider.Spec{
		Path:     "broker.rabbitmq",
		Resource: "rabbitmq",
		Label:    "broker/rabbitmq",
		Build:    Provider, // 签名一致，直接复用既有构造逻辑
		// 作用域 codec（ADR-0004 一期收口）：Build 闭包从 s.App.Codecs() 取表，
		// 让 WithCodecs 对本族真实生效；未配置时与 Build 分支同语义。
		BuildWithRegistry: ProviderWithRegistry,
	})
}

// RabbitMQKey 是 broker.rabbitmq 段产物的标准资源键（ADR-16）：map 形产物按
// "<top>.<子段>" 展开为 broker.rabbitmq.rabbitmq——消费者直接引用本常量，
// 不再手写魔法串。api.NewKey[broker.Broker] 的类型化包装。
var RabbitMQKey = api.NewKey[broker.Broker]("broker.rabbitmq.rabbitmq")
