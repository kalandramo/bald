// resource.go 是统一资源面的内部实现：段驱动 Provider 的产物按**契约段路径**
// 存取，访问统一走类型化句柄 Key[T]（key.go）；不提供字符串入口，
// lookup 仅对包内与 Key[T] 可见。
//
// 分工（契约段 → 实例的构造归 Provider，运行期编排归 appkit）：
//   - Provider（范本：contrib/store-gorm 的 Provider）：按契约子段构建；
//   - 引擎（storeProduct）：产物按段路径落库（域段 map 按 "<顶层段>.<子段>"
//     展开，registry/audit 等整产物落 "<顶层段>"，表外段同构，见
//     bootstrap.go storeProduct）；
//   - appkit：lookup 供 Key[T] 与 deprecated Resource 取用；cleanup 挂停机
//     Effect——域段注册序在 servers 之前，逆序回放保证「服务器先 drain、
//     数据库连接最后关」。database/cache/storage/workflow/broker 段不
//     支持热更新。
//
// 用法（Provider 导出 Key，消费侧依赖 Key 而非字符串）：
//
//	appkit.MustServe(ctx, std.Standard(), storegorm.AppProvider(), ...)
//	cli, ok := storegorm.SQL.Resource(app) // *gorm.DB
//	// 集合遍历（副本快照，取代原 Databases() 的副本语义）：
//	all, ok := appkit.NewKey[map[string]any]("database").Resource(app)
package appkit

import (
	"strings"

	"github.com/kalandramo/bald/api"
)

// LookupResource 实现 api.Runtime：按稳定资源键取产物。这是 [api.Key] 的
// 取值管道——业务代码不直接调本方法，一律经类型化句柄（约定卡 assembly-r03）。
func (a *App) LookupResource(key api.ResourceKey) (any, bool) { return a.lookup(string(key)) }

// lookup 按契约段路径取阶段 B Provider 的装配产物（阶段 B 后、Run 期可用；
// 装配构造期尚未装载契约，恒 (nil, false)）。segment 为段路径：
//   - 子段精确路径（"database.sql"）→ 该实例本身；
//   - 顶层段（"database"）→ map[string]any 副本快照（键=子段名）——副本
//     语义沿用原 Databases() 的既有取舍（调用方可安全遍历/留存，
//     不暴露内部 map）；registry/audit 等整产物段返回产物本身；
//   - 表外（第三方）段：map 产物按 "<顶层段>.<子段>" 展开、非 map 产物落
//     "<顶层段>"（引擎 storeProduct 的统一约定）。
//
// 未装配或段缺失返回 (nil, false)。tracer/metrics 产物刻意不落资源面
// （shutdown/暴露端由 Provider 自持，cleanup 槽位承担停机回收）。
//
// 仅 Key[T].Resource 与包内测试调用：公开的字符串入口（App.Resource）已删除。
func (a *App) lookup(segment string) (any, bool) {
	if a == nil || segment == "" {
		return nil, false
	}
	a.resourcesMu.RLock()
	defer a.resourcesMu.RUnlock()
	if v, ok := a.resources[segment]; ok {
		return v, true
	}
	// 顶层段读取：从 "<segment>.*" 子段键聚合出副本快照（拷贝内部 map，
	// 沿用原 Xs() 访问器的副本取舍）。
	var snap map[string]any
	for key, v := range a.resources {
		if len(key) > len(segment) && strings.HasPrefix(key, segment) && key[len(segment)] == '.' {
			if snap == nil {
				snap = make(map[string]any)
			}
			snap[key[len(segment)+1:]] = v
		}
	}

	if snap == nil {
		return nil, false
	}
	return snap, true
}
