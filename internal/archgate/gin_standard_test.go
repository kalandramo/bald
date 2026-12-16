package archgate

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestStandardGinDependencyBoundary 保证轻量 Gin 中间件路径不引入可选后端依赖。
//
// 它检查生产导入闭包而不是源码 import 字符串，防止间接依赖重新把 Sentinel
// 或 Prometheus 带回默认 HTTP 装配。
//
// TestStandardGinDependencyBoundary protects the default HTTP assembly path:
// production imports must not re-enter the legacy Gin package or a concrete
// breaker/metrics backend, including through an indirect dependency.
func TestStandardGinDependencyBoundary(t *testing.T) {
	const standard = "github.com/kalandramo/bald/middleware/gin/standard"
	const bundle = "github.com/kalandramo/bald/middleware/bundle/standard"
	cmd := exec.Command("go", "list", "-deps", standard, bundle)
	cmd.Dir = repoRoot(t)
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps: %v\n%s", err, out)
	}
	foundStandard, foundBundle := false, false
	for dep := range strings.FieldsSeq(string(out)) {
		foundStandard = foundStandard || dep == standard
		foundBundle = foundBundle || dep == bundle
		if dep == "github.com/kalandramo/bald/middleware/gin" ||
			dep == "github.com/kalandramo/bald-crud/viewer" ||
			inPrefix(dep, "github.com/kalandramo/bald/circuitbreaker/sentinel") ||
			inPrefix(dep, "github.com/alibaba/sentinel-golang") ||
			inPrefix(dep, "github.com/prometheus/client_golang") {
			t.Errorf("standard Gin middleware imports optional backend: %s", dep)
		}
	}
	if !foundStandard || !foundBundle {
		t.Fatalf("go list missing measured package(s): standard=%t bundle=%t", foundStandard, foundBundle)
	}
}
