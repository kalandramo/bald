// Package testmsg 提供跨 broker 适配器的**示例消息体**，供集成测试共用。
//
// 为什么单独成包（原本每个适配器目录下各有一份 testapi，且**包名都叫 api**）：
//
//   - 同一个结构体在两处重复是重复税（J2）：改一处忘另一处，两个适配器的测试
//     就悄悄测了不同的消息形状。
//   - 目录 testapi / 包名 api 不一致，且与 `pkg/appkit/api`（装配词汇层）同名，
//     读代码时「api.X」指哪个要看来路。
//   - 它只在**本仓的集成测试**里用（kafka / rabbitmq 的 server_test.go），不是
//     消费者 API，所以放进 internal：外部要用就自己定义消息体，这本来就是
//     业务数据形状，框架不该替用户规定。
package testmsg

// Hygrothermograph 是示例消息体（温湿度计读数）。
//
// 选它是因为字段有浮点、有 json tag，能顺带覆盖编解码路径上「tag 与数值」的
// 基本形状；不承载任何业务语义。
type Hygrothermograph struct {
	Humidity    float64 `json:"humidity"`
	Temperature float64 `json:"temperature"`
}
