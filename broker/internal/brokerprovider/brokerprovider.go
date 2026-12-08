// Package brokerprovider 是 broker 族段驱动装配的共享 kernel（S-5）。
//
// 背景：`broker/{kafka,rabbitmq}/contract/provider.go` 曾各自实现一遍
// api.Provider 的段驱动接入面——Segments/Apply/Plan/Build 四段逻辑逐行同形，
// 差异只有段路径、产物键、错误前缀与构造函数。按 J2（重复税抽单一闸门），
// 各族只声明自己的 Spec，由本包统一实例化。
//
// 分工：四段逻辑的骨架由 pkg/appkit/segment 的 segment.New 提供——全仓段驱动
// Provider 的四段实现只有那一份，节点元数据（阶段、优先级、热更策略、停机
// Effect 名）按 broker 段族派生；本包只保留 broker 族特有的 Build 语义：产物
// 按 Resource 落子键、broker 段缺失时给出点名到族的可行动报错。
//
// 分层：本包位于 broker/internal，仅供 broker/<family>/contract 使用；
// 它依赖 pkg/appkit 的 Provider 协议与 bconf 契约类型，不反向被 appkit 依赖。
package brokerprovider

import (
	"context"

	"fmt"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/encoding"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
)

// BuildFunc 从 broker 契约段构造具体的 broker 产物并返回清理函数。
// 与各族既有的 `contract.Provider` 签名一致，可直接传函数值。
type BuildFunc func(ctx context.Context, cfg *bootstrapv1.Broker) (any, func(), error)

// Spec 描述一个 broker 族的段驱动接入面。四项之外不允许有别——需要别的
// 行为差异说明它不是同一个 kernel 的实例，应先回到 J2 重新裁决。
type Spec struct {
	// Path 是契约段路径，如 "broker.kafka"。同时用作计划节点 Key。
	Path string // 以 api.SegmentPath 传给 segment.New（ADR-0002 类型收紧；字段保持 string 便于各族字面量）
	// Resource 是产物 map 的子键，如 "kafka"：引擎按 "<top>.<子段>" 展开为
	// broker.kafka.kafka（ADR-16）。
	Resource string
	// Label 是错误消息里的主语，如 "broker/kafka"。
	Label string
	// Build 是各族既有的构造逻辑（保留在原包，不动其语义）。
	Build BuildFunc
	// BuildWithRegistry 是 Build 的「接受 App 作用域注册表」工厂变体（ADR-0004
	// 一期收口）：非 nil 时 Build 闭包先从 s.App.Codecs() 取表、调本工厂拿到
	// 真正的构造函数再执行；nil 时走 Build（包级默认表）。两者互斥，本字段优先。
	//
	// 用「工厂形」而不是给 BuildFunc 加参数：各族既有的 ProviderWithRegistry(r)
	// 正好是这个形状，Spec 里一行引用即可，不必为签名差异写适配闭包。
	// 返回类型写未命名形（不用命名类型 BuildFunc）：Go 里「返回命名函数类型的
	// 函数」与「返回同形未命名类型的函数」不可赋值，写成 BuildFunc 会让各族
	// 既有的 ProviderWithRegistry(r) 直接对不上。
	BuildWithRegistry func(codecs *encoding.Registry) func(context.Context, *bootstrapv1.Broker) (any, func(), error)
}

// New 返回消费 spec.Path 段的 api.Provider。
//
// 节点形状由 broker 段族派生：阶段 B、canonical broker 优先级、ReloadRestart；
// EffectName "appkit:broker-clients" 与旧手工装配表一致——各族共用同一个停机
// Effect 名，改它等于改停机日志与效应回放的分组口径，所以要改的是段族表而
// 不是这里。Kind 显式标为 broker，与各族此前手写的节点一致。
func New(spec Spec) api.Provider {
	return segment.New(api.SegmentPath(spec.Path),
		func(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
			brokerSec := s.Config.GetBroker()
			if brokerSec == nil {
				// 段匹配成功但契约里没有 broker 段：只可能是引擎侧 bug（匹配器与
				// 段路径不一致），用户配置改不动它。
				return api.Products{}, nil, fmt.Errorf("%s: broker section is missing "+
					"(provider matched by segment path; report this as a bug)", spec.Label)
			}
			out, cleanup, err := buildBroker(spec, ctx, brokerSec, s)
			if err != nil {
				return api.Products{}, nil, err
			}
			// 键 = "<段路径>.<子段>"（ADR-16 口径，与各族导出的资源键常量一致）。
			return api.NewProducts(api.Put[any](api.NewKey[any](spec.Path+"."+spec.Resource), out)), api.CleanupFrom(cleanup), nil
		},
		segment.Kind("broker"),
	)
}

// buildBroker 选择走 Build 还是 BuildWithRegistry，并把 App 作用域的注册表
// 交给后者。s.App 在测试与手工装配下可能为 nil（ApplyScope 不强制），此时
// 传 nil 表 = 回退包级默认表，与 Build 分支同语义。
func buildBroker(spec Spec, ctx context.Context, cfg *bootstrapv1.Broker, s api.ApplyScope) (any, func(), error) {
	if spec.BuildWithRegistry == nil {
		return spec.Build(ctx, cfg)
	}
	var reg *encoding.Registry
	if s.App != nil {
		reg = s.App.Codecs()
	}
	return spec.BuildWithRegistry(reg)(ctx, cfg)
}
