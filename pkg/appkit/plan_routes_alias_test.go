// plan_routes_alias_test.go 钉住根包 Route 与 api.Route 的**类型同一性**。
//
// 立规的因由：词汇下沉时本包曾留下一条独立定义，`[]appkit.Route` 与
// `[]api.Route` 于是成了两个不兼容的类型。仓内测试看不见这个问题——
// 生成物的 routes 清单在消费者侧才与 Domain.RouteTable 相遇，真实消费者
// bald-admin 升级时当场编译失败。本判据把「等号丢了」钉在编译期之外再加一道。
package appkit

import (
	"reflect"
	"testing"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

func TestRouteIsAliasOfAPI(t *testing.T) {
	if got, want := reflect.TypeOf(Route{}), reflect.TypeOf(api.Route{}); got != want {
		t.Fatalf("pkg/appkit.Route(%v) 与 api.Route(%v) 不是同一类型——根包定义必须是别名（type Route = api.Route）", got, want)
	}
}
