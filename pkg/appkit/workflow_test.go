package appkit

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	bconf "github.com/kalandramo/bald/bconf"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

// 约定装配：阶段 B 构建 → Workflow 取用 → 停机 cleanup。

func TestAssemble_ContractWorkflowLifecycle(t *testing.T) {
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })

	type stubClient struct{ name string }
	cleaned := false
	prov := stubDomainProvider("workflow", "argo",
		func(c *bootstrapv1.BootstrapConfig) bool { return c.GetWorkflow().GetArgo() != nil },
		&stubClient{name: "argo"}, func() { cleaned = true })

	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Workflow = &bootstrapv1.Workflow{
		Argo: &bootstrapv1.Workflow_Argo{ServerUrl: "http://127.0.0.1:2746", Namespace: "ci"},
	}

	a := assembleForTest(t, cfg, api.WithHTTP(new(http.ServeMux)), prov)
	if _, ok := a.lookup("workflow.argo"); ok {
		t.Fatal("Workflow should be empty before Run (phase B not reached)")
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	time.Sleep(300 * time.Millisecond)

	cli, ok := a.lookup("workflow.argo")
	if !ok {
		t.Fatal("workflow instance not built from contract")
	}
	if c, ok := cli.(*stubClient); !ok || c.name != "argo" {
		t.Fatalf("instance type mismatch: %T", cli)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return within 5s")
	}
	if !cleaned {
		t.Fatal("workflow cleanup should run on shutdown")
	}
}

// 契约 workflow 段存在但无 workflow Provider → 阶段 B fail-fast。
func TestAssemble_WorkflowSectionWithoutTable(t *testing.T) {
	old := log.GetLogger()
	t.Cleanup(func() { log.SetLogger(old) })

	cfg := bconf.NewBootstrap()
	dynamicAddr(cfg)
	cfg.Workflow = &bootstrapv1.Workflow{
		Argo: &bootstrapv1.Workflow_Argo{ServerUrl: "http://127.0.0.1:2746"},
	}

	a := assembleForTest(t, cfg, api.WithHTTP(new(http.ServeMux)))
	err := a.Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no consumer") || !strings.Contains(err.Error(), "workflow") {
		t.Fatalf("expected no-consumer error for workflow, got %v", err)
	}
}
