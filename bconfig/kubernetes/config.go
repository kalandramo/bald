package kubernetes

import (
	"context"
	"errors"
	"fmt"
	"strings"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/kalandramo/bald/bconfig"
)

var (
	_ bconfig.Reader       = (*kube)(nil)
	_ bconfig.ValueWatcher = (*kube)(nil)
)

type kube struct {
	opts   options
	client kubernetes.Interface
}

// New new a kubernetes config source.
func New(opts ...Option) *kube {
	op := options{}
	for _, o := range opts {
		o(&op)
	}
	return &kube{
		opts: op,
	}
}

func (k *kube) init() (err error) {
	var c *rest.Config
	if k.opts.KubeConfig != "" {
		if c, err = clientcmd.BuildConfigFromFlags(k.opts.Master, k.opts.KubeConfig); err != nil {
			return err
		}
	} else {
		if k.opts.Master != "" {
			// 只配 master 不配 kube_config：InClusterConfig 不消费 master，
			// 字段静默无效（J8 契约不超承诺）——fail-fast 点名矛盾声明。
			return fmt.Errorf("kubernetes: master requires kube_config (in-cluster config ignores master)")
		}
		if c, err = rest.InClusterConfig(); err != nil {
			return err
		}
	}
	if k.client, err = kubernetes.NewForConfig(c); err != nil {
		return err
	}
	return nil
}

// resolveKey parses a key of the form "namespace/name/dataKey" and returns the
// parts. If the key does not contain slashes, the configured namespace is used
// and the key is treated as the ConfigMap name (returning all data merged).
// An empty key falls back to the configured defaults (契约装配路径：
// WithNamespace/WithConfigMapName/WithDataKey).
func (k *kube) resolveKey(key string) (namespace, name, dataKey string) {
	parts := strings.SplitN(key, "/", 3)
	switch len(parts) {
	case 3:
		return parts[0], parts[1], parts[2]
	case 2:
		return parts[0], parts[1], ""
	default:
		name, dataKey := key, ""
		if name == "" {
			name, dataKey = k.opts.ConfigMapName, k.opts.DataKey
		}
		return k.opts.Namespace, name, dataKey
	}
}

// configMapData extracts the value for dataKey from a ConfigMap. If dataKey is
// empty, all data entries are merged into a single JSON object.
func (k *kube) configMapData(cm v1.ConfigMap, dataKey string) ([]byte, error) {
	if dataKey != "" {
		val, ok := cm.Data[dataKey]
		if !ok {
			return nil, fmt.Errorf("key %q not found in configmap %s/%s", dataKey, cm.Namespace, cm.Name)
		}
		return []byte(val), nil
	}

	// merge all data entries：用 YAML 文档分隔符连接各片段——下游
	// decodeDocument 的多文档路径按片段解码后深合并。裸 "\n" 连接会静默丢
	// 配置（两个 JSON 对象拼接只留第一个；接线审计 2026-11-29 F4）。
	var parts []string
	for _, v := range cm.Data {
		parts = append(parts, v)
	}
	return []byte(strings.Join(parts, "\n---\n")), nil
}

// Load implements [baseConfig.Reader].
// The key should be "namespace/name/dataKey" or "namespace/name" (returns all
// merged data) or just "name" (uses the configured namespace).
func (k *kube) Load(ctx context.Context, key string) ([]byte, error) {
	if k.client == nil {
		if err := k.init(); err != nil {
			return nil, err
		}
	}

	ns, name, dataKey := k.resolveKey(key)
	if ns == "" {
		return nil, errors.New("namespace not specified")
	}

	cm, err := k.client.CoreV1().ConfigMaps(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return k.configMapData(*cm, dataKey)
}

// WatchValue implements [baseConfig.ValueWatcher].
// It watches the ConfigMap identified by key for changes and delivers the new
// value on the returned channel.
func (k *kube) WatchValue(ctx context.Context, key string) (<-chan []byte, error) {
	if k.client == nil {
		if err := k.init(); err != nil {
			return nil, err
		}
	}

	ns, name, dataKey := k.resolveKey(key)
	if ns == "" {
		return nil, errors.New("namespace not specified")
	}

	w, err := k.client.CoreV1().ConfigMaps(ns).Watch(ctx, metav1.ListOptions{
		LabelSelector: k.opts.LabelSelector,
		FieldSelector: k.opts.FieldSelector,
	})
	if err != nil {
		return nil, err
	}

	out := make(chan []byte, 1)
	go func() {
		defer close(out)
		defer w.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case ev, ok := <-w.ResultChan():
				if !ok {
					return
				}
				if ev.Object == nil {
					return
				}
				cm, ok := ev.Object.(*v1.ConfigMap)
				if !ok {
					continue
				}
				if cm.Name != name {
					continue
				}
				if ev.Type == watch.Deleted {
					// 与 etcd DELETE 同语义：推送 nil 清层回退低优先级层，不静默
					// 保留陈旧值；watch 继续跟踪（后续重建同名 CM 仍要消费）。
					// 旧实现直接 return——watch 死、层缓存不清、OnChange 不发。
					select {
					case out <- nil:
					case <-ctx.Done():
						return
					}
					continue
				}
				data, err := k.configMapData(*cm, dataKey)
				if err != nil {
					continue
				}
				select {
				case out <- data:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return out, nil
}
