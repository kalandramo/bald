package bconfig

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/kalandramo/bald/log"
)

// FallbackReader 按照优先级顺序尝试多个 [Reader] 配置源。
//
// 执行 Load 读取时，会按顺序逐个尝试各个配置源；第一个返回非空数据且无错误的源即为结果。
// 该类型实现了级联回退模式：高优先级配置源会覆盖低优先级配置源。
//
// FallbackReader 同时还实现以下接口：
//   - [Closer]       — 关闭所有实现了 [Closer] 的子配置源。
//   - [ValueWatcher] — 合并所有实现 [ValueWatcher] 的子配置源的变更通知。
//
//     任意子配置源推送变更事件时，会通过 Load（遵循优先级规则）重新读取有效配置值，
//     并转发到合并后的输出通道。
type FallbackReader struct {
	readers []Reader
}

// NewFallbackReader 根据传入的多个读取器创建 [FallbackReader]。
// 读取器会按照传入顺序依次尝试；第一个传入的读取器优先级最高。
// 必须至少传入一个读取器实例。
func NewFallbackReader(readers ...Reader) (*FallbackReader, error) {
	if len(readers) == 0 {
		return nil, errors.New("fallback: at least one reader is required")
	}
	return &FallbackReader{readers: readers}, nil
}

// Load 实现 [Reader] 接口。按优先级顺序依次尝试各个子配置源，返回第一个执行成功且返回非空数据的配置源的数据。
// 如果所有配置源均失败或都返回 nil，则返回合并后的错误信息。
//
// 「非空」判据是 len(data) > 0 而非 data != nil：高优先级源可能对空内容返回
// 非 nil 空切片（如 nacos 对空内容返回 []byte("")）——空字节按「有数据」放行
// 会让回退链不回退，层静默为空。
func (f *FallbackReader) Load(ctx context.Context, key string) ([]byte, error) {
	var errs []error
	for _, r := range f.readers {
		data, err := r.Load(ctx, key)
		if err == nil && len(data) > 0 {
			return data, nil
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return nil, fmt.Errorf("fallback: no source could resolve key %q", key)
}

// Close 实现 [Closer] 接口。关闭所有实现了 [Closer] 的子配置源，返回聚合后的错误；若无错误则返回 nil。
func (f *FallbackReader) Close() error {
	var errs []error
	for _, r := range f.readers {
		if c, ok := r.(Closer); ok {
			if err := c.Close(); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

// WatchValue 实现 [ValueWatcher] 接口。监听所有实现了 [ValueWatcher] 的子配置源，
// 并将它们的变更通知合并到同一个通道。当任意子配置源检测到变更时，
// 会调用 Load 重新读取生效配置值（遵循优先级规则），再将结果转发出去。
//
// 注意：本方法只合并实现了 [ValueWatcher] 的子源（不识别 [Watcher]）。这是刻意选择——
// 不引入适配器层去兼容信号源，转换责任下沉到 provider（见 [Watcher] 注释）：
// 既能避免每次变更多一次无谓的 [Reader.Load]，也消除了「信号源在组合层被静默忽略」的误导。
//
// 当上下文被取消，或是所有子配置源的监听器全部结束时，返回的通道会被关闭。
func (f *FallbackReader) WatchValue(ctx context.Context, key string) (<-chan []byte, error) {
	// 筛选出支持 ValueWatcher 的子配置源。
	var watchers []ValueWatcher
	for _, r := range f.readers {
		if vw, ok := r.(ValueWatcher); ok {
			watchers = append(watchers, vw)
		}
	}
	if len(watchers) == 0 {
		return nil, fmt.Errorf("fallback: none of the sub-sources implement ValueWatcher")
	}

	// 在启动协程之前先收集全部子通道，这样即便某个监听器启动失败，也不会造成协程泄漏。
	var subs []<-chan []byte
	for _, w := range watchers {
		ch, err := w.WatchValue(ctx, key)
		if err != nil {
			return nil, fmt.Errorf("fallback: sub-source WatchValue failed: %w", err)
		}
		if ch != nil {
			subs = append(subs, ch)
		}
	}
	if len(subs) == 0 {
		return nil, fmt.Errorf("fallback: all sub-source WatchValue returned nil channels")
	}

	out := make(chan []byte, 1)
	var wg sync.WaitGroup

	for _, ch := range subs {
		wg.Add(1)
		go func(ch <-chan []byte) {
			defer wg.Done()
			for {
				select {
				case _, ok := <-ch:
					if !ok {
						// 单个子源 watch 永久死亡：其余子源仍活跃时 out 保持
						// 打开——Store 的单源重连路径以「通道关闭」为信号，提前
						// 关闭会让其余子源热更一并失效。补偿一次 Load 拉取当前
						// 生效值并留观测点；完全重订阅归 provider 层职责。
						f.compensateAfterSourceDeath(ctx, key, out)
						return
					}
					// 重新读取，获取遵循优先级规则的生效配置值。
					effective, err := f.Load(ctx, key)
					if err != nil || len(effective) == 0 {
						continue
					}
					select {
					case out <- effective:
					case <-ctx.Done():
						return
					}
				case <-ctx.Done():
					return
				}
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out, nil
}

// compensateAfterSourceDeath 是子源 watch 死亡的兜底：做一次补偿 Load 并把
// 当前生效值推给下游（否则该源的变更通道断了也无任何回执，热更局部静默
// 停摆）。失败仅记录——完全重订阅（带退避重建子源监听）归 provider 层。
func (f *FallbackReader) compensateAfterSourceDeath(ctx context.Context, key string, out chan<- []byte) {
	effective, err := f.Load(ctx, key)
	if err != nil || len(effective) == 0 {
		log.Warn(ctx, "fallback: sub-source watch died, compensation load failed",
			"key", key, "error", fmt.Sprint(err))
		return
	}
	log.Warn(ctx, "fallback: sub-source watch died, compensated with current effective value", "key", key)
	select {
	case out <- effective:
	case <-ctx.Done():
	}
}

// 编译期接口断言。
var (
	_ Reader       = (*FallbackReader)(nil)
	_ Closer       = (*FallbackReader)(nil)
	_ ReadCloser   = (*FallbackReader)(nil)
	_ ValueWatcher = (*FallbackReader)(nil)
)
