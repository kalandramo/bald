// Copyright 2026 Lingfei Kong <colin404@foxmail.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

// authn.go 是统一形态的认证中间件（自两链合并；方案 S 批次 2）。

package middleware

import (
	"context"
	"strings"

	"github.com/kalandramo/bald/audit"
	"github.com/kalandramo/bald/authn"
	"github.com/kalandramo/bald/berrors"
	"github.com/kalandramo/bald/contextx"
	"github.com/kalandramo/bald/log"
)

// AuthnOption 配置统一认证中间件。
type AuthnOption func(*authnOptions)

type authnOptions struct {
	// auditor 指定认证失败审计事件的接收后端；nil 时退化为 NopAuditor。
	// 由 bundle 注入（与请求审计同一后端），保证 authn 路径与业务审计同源。
	auditor audit.Auditor
	// contextEnrichers add optional integration data after core identity has been
	// written. CRUD viewer integration lives in crudbridge/middleware.
	contextEnrichers []func(context.Context, *authn.AuthClaims) context.Context
}

// AuthnWithAuditor 指定认证失败审计后端；缺省 NopAuditor（显式注入是唯一通道）。
func AuthnWithAuditor(a audit.Auditor) AuthnOption {
	return func(o *authnOptions) { o.auditor = a }
}

// AuthnWithContextEnricher adds an optional context integration after core
// auth claims and tenant identity have been installed. The enricher must return
// a non-nil context. Use integration packages such as crudbridge/middleware to
// adapt claims without adding those dependencies to the default middleware path.
func AuthnWithContextEnricher(enrich func(context.Context, *authn.AuthClaims) context.Context) AuthnOption {
	return func(o *authnOptions) {
		if enrich != nil {
			o.contextEnrichers = append(o.contextEnrichers, enrich)
		}
	}
}

// Authn 是统一认证中间件：从 Transporter 的请求头抽取 Bearer token 存入 ctx，
// 交由注入的 Authenticator 校验并把 AuthClaims 写入 ctx（含租户/用户键，供
// 下游 pkg/store 多租户自动隔离）。CRUD viewer 等可选身份投影通过 AuthnOption
// 显式接入，不属于默认认证链。
//
// 一次实现双协议：token 经 Transporter.RequestHeader().Get("authorization")
// 读取（HTTP 头大小写无关、metadata 经大小写归一——调用方零感知）；失败经
// 统一链返回 berrors.Unauthenticated，gRPC 面由桥的 grpcerr 收口保全语义、
// gin 面由桥渲染 401。
//
// 认证失败（缺 token / 校验失败）时发送一条 ResultDeny 审计事件（审计注册在
// Authn 内侧，失败后不再执行，必须由本层显式留痕）。
//
// authenticator 为 nil 时中间件退化为空操作（不认证，等同于公开服务）。
func Authn(authenticator authn.Authenticator, opts ...AuthnOption) Middleware {
	cfg := &authnOptions{}
	for _, opt := range opts {
		opt(cfg)
	}
	auditor := cfg.auditor
	if auditor == nil {
		auditor = audit.NopAuditor()
	}
	return func(next Handler) Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			if authenticator == nil {
				return next(ctx, req)
			}
			token, err := bearerFromTransporter(ctx)
			if err != nil {
				e := berrors.Unauthenticated("MISSING_TOKEN").WithMessage("%s", err.Error())
				log.Error(ctx, "authentication failed", "error", err)
				auditAuthnFailure(ctx, auditor, e.Reason)
				return nil, e
			}
			ctx = authn.ContextWithToken(ctx, token)

			claims, err := authenticator.Authenticate(ctx)
			if err != nil {
				e := berrors.Unauthenticated("UNAUTHENTICATED").WithMessage("%s", err.Error())
				log.Error(ctx, "authentication failed", "error", err)
				auditAuthnFailure(ctx, auditor, e.Reason)
				return nil, e
			}
			// 过期校验已下沉至 Authenticator.Authenticate（实现契约必须校验
			// ExpiresAt），中间件不再重复判断。

			ctx = authn.ContextWithAuthClaims(ctx, claims)
			// 租户 ID 写入 contextx 供 pkg/store 多租户自动隔离——认证层是唯一
			// 可信的租户来源。claims.TenantID 为空时**不写入**：那属「身份不完整」，
			// 由 store 层返回 ErrMissingTenant 拒绝（fail-closed），而不是按空租户
			// 过滤——后者看着更"宽松"，实际是跨租户可见。
			//
			// 下面注入的 Viewer 只负责**把身份搬到 context**，本仓不消费它的租户判定：
			// crudbridge/viewer 的 EnforceTenant / DataScope 全仓零生产调用（仅注释与
			// 测试），真正的隔离由 pkg/store 的租户注册表完成。这段话写在这里，是为了
			// 不再让人把这行读成「authn 中间件已经做完租户校验」。
			if claims.TenantID != "" {
				ctx = contextx.WithTenantID(ctx, claims.TenantID)
			}
			for _, enrich := range cfg.contextEnrichers {
				if enriched := enrich(ctx, claims); enriched != nil {
					ctx = enriched
				}
			}
			return next(ctx, req)
		}
	}
}

// auditAuthnFailure 在 authn 失败路径显式发一条 ResultDeny 审计事件（旁路
// 语义，绝不影响 Unauthenticated 返回本身）。operation 取自 Transporter
// （gRPC 完整方法名或 "METHOD /路由模板"，双协议同源）。Subject 为空
// （认证失败无 claims）。meta 的 path 键仅 HTTP 面携带（Transporter.Path
// 非空时；gRPC 无 path 概念，meta 形状保持不含该键）。
func auditAuthnFailure(ctx context.Context, auditor audit.Auditor, reason string) {
	operation := "unknown"
	meta := map[string]any{
		"reason":     reason,
		"operation":  operation,
		"request_id": contextx.RequestIDFromContext(ctx),
	}
	if tr, ok := FromServerContext(ctx); ok {
		operation = tr.Operation()
		meta["operation"] = operation
		if p := tr.Path(); p != "" {
			meta["path"] = p
		}
	}
	recordSafely(auditor, ctx, audit.AuditEvent{
		Object: "authn",
		Action: "authenticate",
		Result: audit.ResultDeny,
		Error:  reason,
		Meta:   meta,
	})
}

// bearerFromTransporter 从 Transporter 请求头的 Authorization 取 Bearer token。
func bearerFromTransporter(ctx context.Context) (string, error) {
	tr, ok := FromServerContext(ctx)
	if !ok {
		return "", errNoToken
	}
	vals := tr.RequestHeader().Values("authorization")
	if len(vals) == 0 || vals[0] == "" {
		return "", errNoToken
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(vals[0], prefix) {
		return "", errNoToken
	}
	return strings.TrimPrefix(vals[0], prefix), nil
}

type tokenErr struct{ s string }

func (e tokenErr) Error() string { return e.s }

var errNoToken = tokenErr{"missing or malformed Authorization bearer token"}
