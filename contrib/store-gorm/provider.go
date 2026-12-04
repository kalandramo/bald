// provider.go —— 段驱动装配的加法式 Provider 导出（第三方后端集成范本）。
// 既有构造函数（NewGormProvider / Open 等）保留不动；本文件
// 只**新增**对 pkg/appkit 段驱动装配的接入面：AppProvider(opts...) 消费契约
// database.sql 段，经既有 Open(WithConfig, opts...) 打开 *gorm.DB 并落资源容器，
// cleanup 释放连接池。
//
// 接入形态（目标 main.go）：
//
//	api.MustServe(ctx,
//	    std.Standard(),
//	    baldgorm.AppProvider(baldgorm.WithEnv("BALD_ADMIN_DB_DSN")),
//	                                            // 契约 database.sql → *gorm.DB（env 覆盖通道；零变参即纯契约轨）
//	    ...) // 域 Wire/业务钩子内经 baldgorm.SQL.Resource(app) 取用
//
// 驱动解析复用 conn.go 的注册表：sqlite 内置（glebarez 纯 Go，本模块既有
// 依赖），postgres/mysql 等由业务 import 驱动后 RegisterDialector 注册——
// 「未 import 的后端零编译成本、依赖图可见」哲学不变。
package baldgorm

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/segment"
)

// SQL 是 database.sql 资源的类型化句柄（消费侧经 SQL.Resource(app) 取 *gorm.DB）。
var SQL = api.NewKey[*gorm.DB]("database.sql")

// AppProvider 返回消费契约 database.sql 段的 api.Provider（段路径
// "database.sql"；段缺失即被引擎跳过，合法）。
//
// 命名说明：gorm.go 既有泛型
// Provider[T]（store.DBProvider 的 GORM 实现）占用了 Provider 标识符且原
// 构造函数保留不动，故段驱动装配的导出名取 AppProvider。
//
// Option 透传（transport/cron 等同款先例）：
// opts 原样透传 Open 并在 WithConfig 之后应用——业务 Option（WithEnv /
// WithDSN / WithDriver / WithGormConfig）沿 Open 既有优先级覆盖契约段
// （连接串 env > WithDSN > WithConfig.Source）。AppProvider() 零变参与
// 透传前行为完全一致。典型用法（bald-admin 的 BALD_ADMIN_DB_DSN env）：
//
//	baldgorm.AppProvider(baldgorm.WithEnv("BALD_ADMIN_DB_DSN"))
//
// Build 语义：按契约段（driver/source/连接池参数）经 Open(WithConfig, opts...)
// 打开 *gorm.DB → 产物经引擎 storeProduct 的六资源域约定落资源面（Run 后经
// SQL.Resource(app) 取用）→ cleanup 关闭连接池
// （停机逆序回放：数据库最后关）。未注册的 driver 沿用 Open 的 fail-fast。
func AppProvider(opts ...Option) api.Provider {
	copied := append([]Option(nil), opts...)
	return segment.New("database.sql", func(_ context.Context, s api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		sec := s.Config.GetDatabase().GetSql()
		if sec == nil {
			return api.Products{}, nil, fmt.Errorf("baldgorm: database.sql section is missing " +
				"(provider matched by segment path; report this as a bug)")
		}
		// 透传序：WithConfig 在前、业务 opts 在后——沿 Open 的「后应用者覆盖」
		// 语义，业务 Option 可覆盖契约段；零 opts 时退化为 Open(WithConfig(sec))，
		// 与透传前逐字段等价。
		db, err := Open(append([]Option{WithConfig(sec)}, copied...)...)
		if err != nil {
			return api.Products{}, nil, err
		}
		return api.NewProducts(api.Put(SQL, db)), func(context.Context) error {
			if sqlDB, err := db.DB(); err == nil {
				return sqlDB.Close()
			}
			return nil
		}, nil
	})
}
