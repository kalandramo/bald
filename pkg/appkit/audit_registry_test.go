// audit_registry_test.go —— audit 段装配契约（组装顺序/回滚/聚合错误由
// pkg/audit 的 Compose 单测承载；本文件保留 std 内置 audit Provider 的契约
// 与引擎全局注入的编排断言）。
package appkit

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	bconf "github.com/kalandramo/bald/bconf"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	log "github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/audit"
)

// taggedAuditor 带名字标记的桩后端。
type taggedAuditor struct {
	audit.Auditor
	tag string
}

// auditCfg 构造带 backends 列表的 audit 契约段。
func auditCfg(backends ...string) *bootstrapv1.Audit {
	return &bootstrapv1.Audit{Backends: backends}
}

// TestStdAuditProvider_Build std 内置 audit Provider 契约：log 内置零注册
// 即得 LoggerAuditor；backends 空/第三方项 fail-fast（教学文案直指 Provider
// 覆盖出口——原 AuditRegistry.Build 的「not registered」文案随注册表一并
// 退役，有意行为变更）。
func TestStdAuditProvider_Build(t *testing.T) {
	p := stdAuditProvider{}
	scope := api.ApplyScope{Config: &bootstrapv1.BootstrapConfig{}}

	// 段缺省：不装配。
	if pr, _, err := p.Build(context.Background(), scope, api.Node{}); pr.Entries() != 0 || err != nil {
		t.Fatalf("nil section: a=%v err=%v", pr, err)
	}

	// 空列表：fail-fast。
	scope.Config.Audit = &bootstrapv1.Audit{}
	if _, _, err := p.Build(context.Background(), scope, api.Node{}); err == nil {
		t.Fatal("empty backends should fail")
	}

	// [log]：内置 LoggerAuditor。
	scope.Config.Audit = auditCfg("log")
	pr, cleanup, err := p.Build(context.Background(), scope, api.Node{})
	if err != nil || pr.Entries() == 0 || cleanup != nil {
		t.Fatalf("log builtin: a=%v cleanup-set=%v err=%v", pr, cleanup != nil, err)
	}
	if _, ok := mustOneProduct(t, pr).(audit.LoggerAuditor); !ok {
		t.Fatalf("log builtin should return LoggerAuditor, got %T", mustOneProduct(t, pr))
	}

	// [store]：std 不含第三方后端，fail-fast 并指向 Provider 覆盖出口。
	scope.Config.Audit = auditCfg("store")
	_, _, err = p.Build(context.Background(), scope, api.Node{})
	if err == nil || !strings.Contains(err.Error(), "declare an audit Provider") {
		t.Fatalf("store should fail with provider guidance, got %v", err)
	}

	// 重复项：经 audit.Compose 重复检测 fail-fast。
	scope.Config.Audit = auditCfg("log", "log")
	if _, _, err = p.Build(context.Background(), scope, api.Node{}); err == nil {
		t.Fatal("duplicate backend should fail")
	}
}

// TestAssemble_AuditProductBecomesAppAuditor 引擎编排断言：audit 段 Provider
// 的产物落资源面（Resource("audit")）并成为 appkit 自身审计事件的兜底 sink
// （显式注入优先、不被产物覆盖），cleanup 经 canonical 槽位停机兑现
// （appkit:audit-restore 逆序回放最后执行；无「恢复装配前全局」步骤
// ——全局审计器已删除）。
func TestAssemble_AuditProductBecomesAppAuditor(t *testing.T) {
	var cleaned int
	prov := auditTestProvider(func(_ context.Context, _ *bootstrapv1.Audit, _ api.Runtime) (audit.Auditor, func(context.Context) error, error) {
		return taggedAuditor{Auditor: audit.NopAuditor(), tag: "contract"},
			func(context.Context) error { cleaned++; return nil }, nil
	})

	cfg := bconf.NewBootstrap() // 预填 server 段豁免（无能力 ⇒ 不绑端口，L3 不报错）
	cfg.Audit = auditCfg("log")

	a := assembleForTest(t, cfg, prov)

	// 产物接线发生在阶段 B（Run 期）——驱动 Run 后、停机前断言 sink 与资源面。
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	time.Sleep(100 * time.Millisecond)
	if _, isContract := a.auditorValue().(taggedAuditor); !isContract {
		t.Fatalf("app auditor should be the contract backend during Run, got %T", a.auditorValue())
	}
	if v, ok := a.lookup("audit"); !ok {
		t.Fatal("audit product missing from resource face")
	} else if _, isAud := v.(audit.Auditor); !isAud {
		t.Fatalf("Resource(\"audit\") = %T, want audit.Auditor", v)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run: %v", err)
	}

	if cleaned != 1 {
		t.Fatalf("audit cleanup called %d times, want 1 (stop replay)", cleaned)
	}
}

// TestAssemble_AuditProviderSeesDatabases：audit Provider 构造时经 scope.App
// 取到已就绪的 database 客户端——audit 段 canonical 序必须排在 database 之后。
func TestAssemble_AuditProviderSeesDatabases(t *testing.T) {
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })

	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Database = &bootstrapv1.Database{
		Sql: &bootstrapv1.Database_SQL{Driver: "sqlite", Source: ":memory:"},
	}
	cfg.Audit = auditCfg("probe")

	const wantDB = "probe-db"
	dbProv := stubDomainProvider("database", "sql",
		func(c *bootstrapv1.BootstrapConfig) bool { return c.GetDatabase().GetSql() != nil },
		wantDB, nil)

	var sawDB bool
	prov := auditTestProvider(func(_ context.Context, _ *bootstrapv1.Audit, res api.Runtime) (audit.Auditor, func(context.Context) error, error) {
		if res == nil {
			return nil, nil, errProbe("res is nil")
		}
		if v, ok := res.LookupResource("database.sql"); ok && v == wantDB {
			sawDB = true
		}
		return audit.NewLoggerAuditor(), nil, nil
	})

	a := assembleForTest(t, cfg, api.WithHTTP(new(http.ServeMux)),
		stubStandardHTTPProvider(), stubStandardGRPCProvider(), dbProv, prov)
	runBriefly(t, a, 50*time.Millisecond)

	if !sawDB {
		t.Fatal("audit provider 构造时未取到 database 客户端——audit 段 canonical 序必须在 database 之后")
	}
}

type errProbe string

func (e errProbe) Error() string { return string(e) }
