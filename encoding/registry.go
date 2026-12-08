// registry.go 是编解码器注册表的**实例化**形态（ADR-0004 一期第 1 步）。
//
// 立规的因由：注册表此前只有包级一张全局表，于是「一个进程跑两个 App、各自
// 一套 codec」在结构上不可能；并行测试也会互相污染（先注册 json 的那个测试
// 决定了别的测试能取到什么）。实例化把表变成可持有对象，容器（App 作用域）
// 才有东西可持有。
//
// 兼容姿态（本步只做这一半）：
//
//   - 包级 MustRegister / GetCodec / Names **语义与签名完全不变**，改为「对默认
//     注册表的转发」——既有调用点零改动，删除面 0。
//   - 默认注册表就是 NewRegistry() 的一个实例：两套查表逻辑因此只有一份实现，
//     不会出现「实例说没有、全局说有」的双轨语义。
//   - 容器接线（查表优先走作用域、回退默认表）的**单点语义**在 broker 包
//     （`broker.CodecFromRegistry`）：r 非 nil 只看 r，r 为 nil 才看包级表。
//     单点实现在本包的 Resolve(name, r)；接上它的适配器是 broker 族
//     （kafka / rabbitmq）与 transport 族的 websocket / sse / asynq
//     （ADR-0004 一期覆盖范围，见该文实现记录）。
package encoding

import (
	"sort"
	"strings"
	"sync"
)

// Resolve 按名称解析 codec：r 非 nil 时**只看 r**（缺名返回 nil，不跨表回退），
// r 为 nil 时回退包级默认表。
//
// 这是「优先作用域、回退默认表」的**唯一实现**（ADR-0004 一期）：方向与
// 「缺名不回退」都收在这一处，适配器只负责决定「用哪张表」。各适配器自己写一遍
// 会让方向与回退规则随实现漂移。
func Resolve(name string, r *Registry) Codec {
	if r != nil {
		return r.Get(name)
	}
	return GetCodec(name)
}

// Registry 是编解码器注册表的一个实例。零值不可用——用 NewRegistry 构造。
//
// 并发契约与包级表一致：读写可并发，注册期写、查询期读是典型形态。
type Registry struct {
	mu     sync.RWMutex
	codecs map[string]Codec
}

// NewRegistry 构造一张空注册表。
func NewRegistry() *Registry {
	return &Registry{codecs: map[string]Codec{}}
}

// MustRegister 按 c.Name() 注册编解码器（名称大小写无关，统一小写存储）。
// nil codec、空名称、重复名称均 panic——注册期编程错误 fail-fast，与包级
// MustRegister 同一判据与同一文案。
func (r *Registry) MustRegister(c Codec) {
	if c == nil {
		panic("encoding: codec cannot be nil")
	}
	name := strings.ToLower(c.Name())
	if name == "" {
		panic("encoding: codec name cannot be empty")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.codecs == nil {
		r.codecs = map[string]Codec{}
	}
	if _, dup := r.codecs[name]; dup {
		panic("encoding: codec already registered: " + name)
	}
	r.codecs[name] = c
}

// Get 按名称返回已注册编解码器；未注册返回 nil。名称大小写无关。
func (r *Registry) Get(name string) Codec {
	if name == "" {
		return nil
	}
	name = strings.ToLower(name)
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.codecs[name]
}

// Names 返回本表全部已注册名称（升序），用于诊断与文档。
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.codecs))
	for n := range r.codecs {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// DefaultRegistry 返回包级默认注册表（包级函数转发到它）。容器未配置编码表时
// 的缺省回退点就是这里——它是「显式配置胜过全局默认」里的默认侧，不是第二套
// 语义。
func DefaultRegistry() *Registry { return defaultRegistry }

// defaultRegistry 是包级函数的作用对象：包级 MustRegister 写它，包级 GetCodec
// 读它。实例化注册表与它互不可见（隔离性由 registry_instance_test.go 钉住）。
var defaultRegistry = NewRegistry()