package nacos

import (
	"context"
	"fmt"

	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/v2/model"
	v2vo "github.com/nacos-group/nacos-sdk-go/v2/vo"

	registry "github.com/kalandramo/bald/registry"
)

var _ registry.Watcher = (*watcher)(nil)

// watcher 订阅 nacos 服务变更：Subscribe 回调推信号，Next 拉取最新实例。
type watcher struct {
	serviceName    string
	clusters       []string
	groupName      string
	ctx            context.Context
	cancel         context.CancelFunc
	watchChan      chan struct{}
	cli            naming_client.INamingClient
	kind           string
	subscribeParam *v2vo.SubscribeParam
}

func newWatcher(ctx context.Context, cli naming_client.INamingClient, serviceName, groupName, kind string, clusters []string) (*watcher, error) {
	w := &watcher{
		serviceName: serviceName,
		clusters:    clusters,
		groupName:   groupName,
		cli:         cli,
		kind:        kind,
		watchChan:   make(chan struct{}, 1),
	}
	w.ctx, w.cancel = context.WithCancel(ctx)

	w.subscribeParam = &v2vo.SubscribeParam{
		ServiceName: serviceName,
		Clusters:    clusters,
		GroupName:   groupName,
		SubscribeCallback: func([]model.Instance, error) {
			select {
			case w.watchChan <- struct{}{}:
			default:
			}
		},
	}
	e := w.cli.Subscribe(w.subscribeParam)
	select {
	case w.watchChan <- struct{}{}:
	default:
	}
	return w, e
}

// Next 阻塞至变更信号或 ctx 结束，返回最新实例列表。
func (w *watcher) Next(ctx context.Context) ([]*registry.ServiceInstance, error) {
	select {
	case <-w.ctx.Done():
		return nil, w.ctx.Err()
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-w.watchChan:
	}
	// 健康口径与拉面 SelectInstances 的 HealthyOnly: true 同源（接线审计
	// 2026-11-29 D5）：推送侧按 in.Healthy 客户端过滤——摘除中/不健康实例
	// 不进候选集。这里必须保持 GetService 的订阅缓存读（v2 SDK 的
	// SelectInstances 是无订阅直查）：「服务不存在 → 报错」的语义是 resolver
	// 退避重建收敛的前提（TestGatewayDiscoveryNacosWatchPush 的 45s deadline
	// 注释明说依赖它），直查对缺失服务返回空集不报错，实测整轮解析 45s
	// 打不通（CI 2026-11-29 实证，见 risk-review #60 邻近记录）。
	res, err := w.cli.GetService(v2vo.GetServiceParam{
		ServiceName: w.serviceName,
		GroupName:   w.groupName,
		Clusters:    w.clusters,
	})
	if err != nil {
		return nil, err
	}
	items := make([]*registry.ServiceInstance, 0, len(res.Hosts))
	for _, in := range res.Hosts {
		if !in.Healthy {
			continue
		}
		kind := w.kind
		if k, ok := in.Metadata["kind"]; ok {
			kind = k
		}
		items = append(items, &registry.ServiceInstance{
			ID:        in.InstanceId,
			Name:      w.serviceName,
			Version:   in.Metadata["version"],
			Metadata:  in.Metadata,
			Endpoints: []string{fmt.Sprintf("%s://%s:%d", kind, in.Ip, in.Port)},
		})
	}
	return items, nil
}

// Stop 取消订阅并释放 watcher。
func (w *watcher) Stop() error {
	err := w.cli.Unsubscribe(w.subscribeParam)
	w.cancel()
	return err
}
