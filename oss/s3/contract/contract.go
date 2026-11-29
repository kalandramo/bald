// Package contract 提供 s3 后端的契约装配：bootstrapv1.Storage 的 s3 段 →
// bald/oss/s3 Config 映射 + 构造 func（供段驱动 Provider 的 Build 复用）。
//
// 单独成包的原因：s3 包保持零契约依赖（纯 SDK 封装），
// 只有本包 import bconf——业务按需 import，依赖图全程可见。
package contract

import (
	"context"
	"fmt"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"

	s3 "github.com/kalandramo/bald/oss/s3"
)

// Type 是契约 storage 段中 s3 后端的段名。
const Type = "s3"

// Provider 按契约 storage.s3 段构造 S3 兼容（AWS S3 / Ceph / MinIO 等）
// 客户端与 Storage 门面。
// 返回的 cleanup 为 nil（aws-sdk 客户端无显式 Close 语义）。
// 同包 AppProvider 的 Build 复用本函数；自定义 Provider 的 Build 也可直接调用。
func Provider(ctx context.Context, cfg *bootstrapv1.Storage) (any, func(), error) {
	sec := cfg.GetS3()
	if sec == nil {
		return nil, nil, fmt.Errorf("storage: type=%q but s3 section is missing", Type)
	}
	if sec.GetRegion() == "" {
		return nil, nil, fmt.Errorf("storage: s3.region is required")
	}

	// fail-closed：NewStorage 现在自身返回 error（配置缺失/SDK 加载失败在
	// 构造期 fail-fast，直连调用方与契约层同一口径）——不再有 log+nil 的
	// 静默门面需要在此兜底。
	client, err := s3.NewStorage(&s3.Config{
		Endpoint:       sec.GetEndpoint(),
		Region:         sec.GetRegion(),
		AccessKey:      sec.GetAccessKey(),
		SecretKey:      sec.GetSecretKey(),
		Token:          sec.GetToken(),
		UseSsl:         sec.GetUseSsl(),
		ForcePathStyle: sec.GetForcePathStyle(),
		Bucket:         sec.GetBucket(),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("storage: s3 client for region %q: %w", sec.GetRegion(), err)
	}
	return client, nil, nil
}

// 类型守卫：Provider 保持构造 func 形状（供 Provider.Build 复用）。
var _ func(context.Context, *bootstrapv1.Storage) (any, func(), error) = Provider
