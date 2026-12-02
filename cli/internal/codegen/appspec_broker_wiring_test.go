package codegen

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	appspecv1 "github.com/kalandramo/bald/bconf/gen/go/bald/appspec/v1"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// brokerWiringFact 是 broker 资源族接线的单一事实表（R-3 与 R-6 共用）。
// Face 是契约 broker.<face> 段名，Flag 是 treeView 上的接线开关字段名，
// Marker 是渲染产物里的 Provider 接线标记。新增 broker 面必须同时补三处，
// 否则下面两个守卫把漏项判红。
type brokerWiringFact struct {
	Face   string
	Flag   string
	Marker string
}

var brokerWiringFacts = []brokerWiringFact{
	{Face: "kafka", Flag: "HasBrokerKafka", Marker: "brokerkafkacontract.AppProvider("},
	{Face: "rabbitmq", Flag: "HasBrokerRabbitmq", Marker: "brokerrabbitmqcontract.AppProvider("},
}

// brokerFixture 构造声明了指定 broker 段的 AppSpec（server.http 保底过 Gate2）。
func brokerFixture(t *testing.T, kafka, rabbitmq bool) *appspecv1.AppSpec {
	t.Helper()
	as := guardFixture()
	bs := &bootstrapv1.Broker{}
	if kafka {
		bs.Kafka = &bootstrapv1.Broker_Kafka{Brokers: []string{"127.0.0.1:9092"}}
	}
	if rabbitmq {
		bs.Rabbitmq = &bootstrapv1.Broker_RabbitMQ{Url: "amqp://127.0.0.1:5672/"}
	}
	as.Bootstrap.Broker = bs
	return as
}

// checkBrokerWiring 是 broker 族的不变量守卫：每个已接线面必须有
// treeView bool flag 与渲染产物中的 Provider 接线标记。R-3/R-6 共用同一份
// 事实表；变异注入（加面不加接线）必须在这里报红。
func checkBrokerWiring(rendered string, facts []brokerWiringFact) []error {
	var errs []error
	tv := reflect.TypeOf(treeView{})
	for _, fact := range facts {
		field, ok := tv.FieldByName(fact.Flag)
		if !ok || field.Type.Kind() != reflect.Bool {
			errs = append(errs, fmt.Errorf("broker 面 %q: treeView 缺 bool 接线 flag %q", fact.Face, fact.Flag))
		}
		if !strings.Contains(rendered, fact.Marker) {
			errs = append(errs, fmt.Errorf("broker 面 %q: 渲染产物缺接线标记 %q", fact.Face, fact.Marker))
		}
	}
	return errs
}

// TestBrokerFacesWiredByTemplate 钉 R-3：broker.kafka 与 broker.rabbitmq
// 同形接线——声明任一段即生成对应 AppProvider；未声明的面不得交叉渲染。
func TestBrokerFacesWiredByTemplate(t *testing.T) {
	for _, tc := range []struct {
		name              string
		kafka, rabbitmq   bool
		wantKafka, wantMQ bool
	}{
		{name: "both", kafka: true, rabbitmq: true, wantKafka: true, wantMQ: true},
		{name: "kafka only", kafka: true, wantKafka: true},
		{name: "rabbitmq only", rabbitmq: true, wantMQ: true},
		{name: "neither"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, rendered := renderAppTree(t, brokerFixture(t, tc.kafka, tc.rabbitmq))
			if errs := checkBrokerWiring(rendered, brokerWiringFacts); len(errs) != 0 {
				// 只核对该用例声明了的面；未声明面单独判交叉渲染。
				for _, err := range errs {
					if strings.Contains(err.Error(), `"kafka"`) && !tc.kafka {
						continue
					}
					if strings.Contains(err.Error(), `"rabbitmq"`) && !tc.rabbitmq {
						continue
					}
					t.Errorf("%s", err)
				}
			}
			hasKafka := strings.Contains(rendered, "brokerkafkacontract.AppProvider(")
			hasMQ := strings.Contains(rendered, "brokerrabbitmqcontract.AppProvider(")
			if hasKafka != tc.wantKafka || hasMQ != tc.wantMQ {
				t.Errorf("接线交叉渲染: kafka=%v(want %v), rabbitmq=%v(want %v)",
					hasKafka, tc.wantKafka, hasMQ, tc.wantMQ)
			}
		})
	}
}

// TestBrokerProviderWiredOnceInSingleRole 钉住既有重复接线：模板在单角色
// 分支与公共区各渲染一次 broker AppProvider，单角色声明会注册两遍 Provider。
// broker 是全局段，接线只应落在公共区一次。
func TestBrokerProviderWiredOnceInSingleRole(t *testing.T) {
	as := brokerFixture(t, true, true)
	as.Meta.Roles = nil
	_, rendered := renderAppTree(t, as)
	for _, fact := range brokerWiringFacts {
		if n := strings.Count(rendered, fact.Marker); n != 1 {
			t.Errorf("单角色 broker 面 %q 的接线标记应恰好出现 1 次，got %d", fact.Face, n)
		}
	}
}

// TestBrokerProviderWiredOnceInMultiRole 覆盖多角色形态：broker 是全局段，
// 接线只在公共区出现一次；每个角色的契约 YAML 都必须继承该段，否则公共区
// AppProvider 的 Segments 匹配会落空（Gate2 放行、运行期报丧）。
func TestBrokerProviderWiredOnceInMultiRole(t *testing.T) {
	as := brokerFixture(t, true, true)
	as.Meta.Roles = []*appspecv1.RoleSpec{
		{Name: "api", Domains: []string{"greet"}, Server: &appspecv1.ServerSpec{Http: true, HttpAddr: ":18080"}},
		{Name: "worker", Domains: []string{"greet"}, Server: &appspecv1.ServerSpec{}},
	}
	files, rendered := renderAppTree(t, as)
	for _, fact := range brokerWiringFacts {
		if n := strings.Count(rendered, fact.Marker); n != 1 {
			t.Errorf("多角色 broker 面 %q 的接线标记应恰好出现 1 次，got %d", fact.Face, n)
		}
	}
	for _, role := range []string{"api", "worker"} {
		cfg := fileAt(t, files, "configs", "demoapp-"+role+".yaml")
		for _, key := range []string{"broker:", "kafka:", "rabbitmq:"} {
			if !strings.Contains(cfg, key) {
				t.Errorf("角色 %q 契约缺全局 broker 段键 %q，got:\n%s", role, key, cfg)
			}
		}
	}
}

// TestBrokerWiringGuardMutationRed 证明守卫不是假绿：往事实表注入一个
// 「只有段名、无 flag 无接线」的 broker 面，守卫必须报红。
func TestBrokerWiringGuardMutationRed(t *testing.T) {
	_, rendered := renderAppTree(t, brokerFixture(t, true, true))
	mutated := append(append([]brokerWiringFact{}, brokerWiringFacts...),
		brokerWiringFact{Face: "nats", Flag: "HasBrokerNats", Marker: "brokernatscontract.AppProvider("})
	errs := checkBrokerWiring(rendered, mutated)
	msg := joinErrs(errs)
	if !strings.Contains(msg, "nats") || !strings.Contains(msg, "接线 flag") || !strings.Contains(msg, "接线标记") {
		t.Fatalf("注入未接线的 broker 面必须同时报缺 flag 与缺标记，got: %s", msg)
	}
}

// TestBrokerFacesDoNotExpandAnyFace 固定 R-6 裁决：broker 是资源面不是
// server 传输面，不参与 AnyFace（健康探针装配由传输面决定）。该断言防止
// 后续误把 broker flag 并入 AnyFace 而让纯 broker 进程多装 HTTP 探针。
func TestBrokerFacesDoNotExpandAnyFace(t *testing.T) {
	as := brokerFixture(t, true, true) // 两个 broker 段都声明，server 段全空
	as.Bootstrap.Server = nil
	view := buildTreeView(as, contractBootstrap(as))
	if view.AnyFace {
		t.Error("仅声明 broker 段不得点亮 AnyFace（broker 是资源面）")
	}
}
