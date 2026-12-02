// Package brokerprovider 是 broker 族段驱动装配的共享 kernel（S-5）。
//
// 背景：`broker/{kafka,rabbitmq}/contract/provider.go` 曾各自实现一遍
// appkit.Provider 的段驱动接入面——Segments/Apply/Plan/Build 四段逻辑逐行同形，
// 差异只有段路径、产物键、错误前缀与构造函数。按 J2（重复税抽单一闸门），
// 把这四段抽到本包，各族只声明自己的 Spec。
//
// 分层：本包位于 broker/internal，仅供 broker/<family>/contract 使用；
// 它依赖 pkg/appkit 的 Provider 协议与 bconf 契约类型，不反向被 appkit 依赖。
package brokerprovider

import (
	"context"
	"fmt"

	"github.com/kalandramo/bald/pkg/appkit"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// BuildFunc 从 broker 契约段构造具体的 broker 产物并返回清理函数。
// 与各族既有的 `contract.Provider` 签名一致，可直接传函数值。
type BuildFunc func(ctx context.Context, cfg *bootstrapv1.Broker) (any, func(), error)

// Spec 描述一个 broker 族的段驱动接入面。四项之外不允许有别——需要别的
// 行为差异说明它不是同一个 kernel 的实例，应先回到 J2 重新裁决。
type Spec struct {
	// Path 是契约段路径，如 "broker.kafka"。同时用作计划节点 Key。
	Path string
	// Resource 是产物 map 的子键，如 "kafka"：引擎按 "<top>.<子段>" 展开为
	// broker.kafka.kafka（ADR-16）。
	Resource string
	// Label 是错误消息里的主语，如 "broker/kafka"。
	Label string
	// Build 是各族既有的构造逻辑（保留在原包，不动其语义）。
	Build BuildFunc
}

// New 返回消费 spec.Path 段的 appkit.Provider。
func New(spec Spec) appkit.Provider { return provider{spec: spec} }

// provider 是 kernel 的唯一实现；各族通过 Spec 实例化，不再各写一份。
type provider struct{ spec Spec }

// Segments 声明消费的契约段路径。
func (p provider) Segments() []string { return []string{p.spec.Path} }

// Apply 把自身追加进声明（Provider 即 Option，可直接作为 MustServe 变参项）。
func (p provider) Apply(d *appkit.Decl) { d.Providers = append(d.Providers, p) }

// Plan 声明 broker 节点：阶段 B、canonical broker 优先级。EffectName 与旧
// 手工装配表一致——各族共用同一个停机 Effect 名，改它等于改停机日志与
// 效应回放的分组口径。
func (p provider) Plan(context.Context, appkit.PlanScope) ([]appkit.Node, error) {
	return []appkit.Node{{
		Key:        appkit.ResourceKey(p.spec.Path),
		Kind:       "broker",
		Segments:   []string{p.spec.Path},
		Phase:      appkit.PhaseBootstrap,
		Priority:   appkit.PriorityBroker,
		Reload:     appkit.ReloadRestart,
		EffectName: "appkit:broker-clients",
	}}, nil
}

// Build 调用各族构造逻辑，产物按 Resource 落引擎 broker 资源面。
func (p provider) Build(ctx context.Context, s appkit.ApplyScope, _ appkit.Node) (any, appkit.Cleanup, error) {
	brokerSec := s.Config.GetBroker()
	if brokerSec == nil {
		// 段匹配成功但契约里没有 broker 段：只可能是引擎侧 bug（匹配器与
		// 段路径不一致），用户配置改不动它。
		return nil, nil, fmt.Errorf("%s: broker section is missing "+
			"(provider matched by segment path; report this as a bug)", p.spec.Label)
	}
	out, cleanup, err := p.spec.Build(ctx, brokerSec)
	if err != nil {
		return nil, nil, err
	}
	return map[string]any{p.spec.Resource: out}, appkit.CleanupFrom(cleanup), nil
}

// 编译期断言：provider 满足 appkit.Provider（含 Option 嵌入面）。
var _ appkit.Provider = provider{}
