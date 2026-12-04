package config

import (
	"context"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// ConfigProvider 是配置源工厂：从契约读取一个子配置，构造并返回一个命名配置层。
//
// 返回值语义：
//   - layer 为 nil 表示「该源未在契约中配置」，调用方跳过（非错误）；
//   - layer.Reader 应为整文档源（Load(ctx, "") 返回整份配置文档），实现
//     bconfig.ValueWatcher 时可参与 Store 热更新（layer.Watch 置 true）；
//   - cleanup 释放 provider 持有的资源（含 reader 本身，Store 不重复关闭），可为 nil；
//   - 出错返回 error，调用方短路并回滚已构造的源。
//
// 典型用法是自己实现 config 段 Provider，按需组合这些工厂（仓内消费者：
// `contrib/config-nacos` 的 AppProvider 在 Build 里调 `nacoscontract.Provider()`（bconfig/nacos/contract）），
// 而不是交给框架隐式装配。
type ConfigProvider func(ctx context.Context, cfg *bootstrapv1.BootstrapConfig) (*Layer, func(), error)
