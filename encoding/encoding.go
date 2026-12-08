// Package encoding 定义 bald 统一编解码抽象：Codec 契约与全局编解码器注册表。
//
// 为所有传输面（HTTP/gRPC/TCP/WebSocket/SSE…）提供可拔插的序列化能力：
// 业务与传输层通过名称取用编解码器，格式切换不改业务代码。
//
// 注册语义与框架原则一致——显式注册，不用 init() + blank import：
// 各格式包（encoding/json、encoding/proto …）导出 New() 构造器，
// 由应用在装配期显式 encoding.MustRegister(jsoncodec.New())。
// 未注册的格式在 GetCodec 查表时返回 nil，由调用方 fail-fast。
package encoding

import (
	"sort"
)

// Codec 定义报文体编解码契约，所有具体编解码器（json/proto/yaml…）必须满足。
type Codec interface {
	Marshal(v any) ([]byte, error)
	Unmarshal(data []byte, v any) error
	Name() string
}

// 包级函数是**默认注册表**的转发（ADR-0004 一期）：签名与语义与既往完全一致，
// 既有调用点零改动；实现只有一份（[Registry] 的方法），所以不会出现「实例表说
// 没有、包级表说有」的双轨语义。新代码若要「每个 App 一套 codec」，持有
// [NewRegistry] 的实例并把它交给容器，而不是再读写包级表。

// MustRegister 按 c.Name() 注册编解码器（名称大小写无关，统一小写存储）。
// nil codec、空名称、重复名称均 panic——注册期编程错误 fail-fast。
func MustRegister(c Codec) { defaultRegistry.MustRegister(c) }

// GetCodec 按名称返回已注册编解码器；未注册返回 nil。名称大小写无关。
func GetCodec(name string) Codec { return defaultRegistry.Get(name) }

// Names 返回全部已注册编解码器名称（升序），用于诊断与文档。
func Names() []string {
	names := defaultRegistry.Names()
	sort.Strings(names)
	return names
}
