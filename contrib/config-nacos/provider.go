// Package confignacos 提供 nacos 配置源的契约装配：bootstrapv1 的 config.nacos
// 段 → []config.Layer（经 appkit 段驱动 Provider 接入）。
//
//	api.MustServe(ctx, std.Standard(), confignacos.AppProvider())
//
// 层语义与 bootstrap.NacosProvider 一致：nacos 源参与热更新（Watch=true），
// format 透传层格式；未配置 config.nacos 时返回空层列表（config 段 Provider
// 无条件构建，源可独立于该段存在）。
//
// 单独成包/module 的原因：bootstrap 与 bconfig 都被 appkit 依赖，把 Provider
// （需要 appkit）放回任一者会形成模块环；本包只做契约映射，后端细节仍在
// bconfig/nacos。
package confignacos

import (
	"context"
	"fmt"

	nacoscontract "github.com/kalandramo/bald/bconfig/nacos/contract"
	baldconfig "github.com/kalandramo/bald/bootstrap/config"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
)

// AppProvider 返回 nacos 配置源 Provider（config 段）。
func AppProvider() api.Provider {
	return segment.New("config", func(ctx context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		l, closer, err := nacoscontract.Provider()(ctx, s.Config)
		if err != nil {
			return api.Products{}, nil, fmt.Errorf("config source nacos: %w", err)
		}
		var layers []baldconfig.Layer
		if l != nil {
			layers = append(layers, *l)
		}
		return api.NewProducts(api.Put(api.NewKey[[]baldconfig.Layer]("config"), layers)), api.CleanupFrom(closer), nil
	}, segment.Kind("config"))
}
