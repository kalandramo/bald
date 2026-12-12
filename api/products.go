// products.go 定义 Build 的类型化产物（v2 词汇）。
//
// 背景（SEG9-A3 的收口）：旧形态 Build 返回 any，引擎按「map[string]any 的
// 键=子段名」的约定展开资源键——约定只活在文档里，写错子键编译器不响、
// 资源静默缺失。Products 把键的构造点收进 [Put]（参数是 [Key[T]]，与消费侧
// 同一句柄类型），写侧字符串从此消失。
//
// 服务器段是例外：产物不是资源面条目而是引擎的停机序列输入，用
// [ServersProduct] 显式标记（键留空，引擎按节点阶段消费）。
package api

import (
	"reflect"

	"github.com/kalandramo/bald/transport"
)

// Product 是一条已登记的产物：稳定资源键 + 值。实现只有 [Put] 与
// [ServersProduct]——不提供第三方实现口，键的类型化构造是本包的职责。
type Product interface {
	productKey() ResourceKey
	productValue() any
}

type product struct {
	key   ResourceKey
	value any
}

func (p product) productKey() ResourceKey { return p.key }
func (p product) productValue() any       { return p.value }

// Put 以类型化句柄登记一条产物（nil 值跳过——「构造了空产物」等价于无产物）。
// nil 判定走 reflect 而不是接口相等比较：T 可能是切片/映射等不可比较类型，
// `v == zero` 会在运行期 panic。
//
//	k := api.NewKey[*gorm.DB]("database.sql")
//	api.Put(k, db)
func Put[T any](k Key[T], v T) Product {
	rv := reflect.ValueOf(any(v))
	if !rv.IsValid() {
		return nil // nil 接口
	}
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if rv.IsNil() {
			return nil
		}
	}
	return product{key: k.name, value: v}
}

// ServersProduct 登记 server 段的服务器产物。键留空：服务器不进资源面，
// 由引擎按节点的 server 阶段直接消费（并入停机序列）。nil 服务器逐个剔除
// （工厂在子段缺失时的合法返回），全空返回 nil（零产物 = 跳过）。
func ServersProduct(servers ...transport.Server) Product {
	out := make([]transport.Server, 0, len(servers))
	for _, s := range servers {
		if s != nil {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return product{key: "", value: out}
}

// Products 是单次 Build 的产物清单（值对象；零值 = 无产物）。
type Products struct {
	entries []Product
}

// NewProducts 汇总若干 [Put]/[ServersProduct] 条目（nil 条目剔除）。
func NewProducts(ps ...Product) Products {
	out := make([]Product, 0, len(ps))
	for _, p := range ps {
		if p != nil {
			out = append(out, p)
		}
	}
	return Products{entries: out}
}

// Entries 返回条目数（0 = 无产物，合法）。
func (p Products) Entries() int { return len(p.entries) }

// List 逐条读出 (键, 值)（引擎入库循环用；值断言失败按引擎错误处理）。
func (p Products) List() []Product { return p.entries }

// ProductKey/ProductValue 暴露给引擎的读取口（引擎在 api 包外，无法调
// 未导出方法——接口方法保持未导出以封实现，读取走这两个包级函数）。
func ProductKey(pr Product) ResourceKey { return pr.productKey() }
func ProductValue(pr Product) any       { return pr.productValue() }
