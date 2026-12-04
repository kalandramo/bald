package baldgorm

// provider_opts_test.go —— AppProvider 的变参 Option 透传 Open 生效的钉子。
//   1. 零变参（nil opts）行为与透传前完全一致：空 Source 段按「未设置」处理，
//      落缺省 SQLite 内存库；
//   2. WithEnv 透传生效：env 命中即覆盖契约段 Source（如 bald-admin 的
//      BALD_ADMIN_DB_DSN）；
//   3. 业务 opts 在 WithConfig 之后应用，可覆盖契约段（WithDSN > Source）；
//      Apply 落声明不丢透传的 Option。

import (
	"context"
	"path/filepath"
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// buildAppProvider 包装 AppProvider 产物 Build：断言产物形状并注册连接池清理。
func buildAppProvider(t *testing.T, p api.Provider, sec *bootstrapv1.Database_SQL) *gorm.DB {
	t.Helper()
	scope := api.ApplyScope{Config: &bootstrapv1.BootstrapConfig{
		Database: &bootstrapv1.Database{Sql: sec},
	}}
	product, cleanup, err := p.Build(context.Background(), scope, api.Node{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = cleanup(context.Background()) })
	require.Equal(t, 1, product.Entries(), "want single product")
	e := product.List()[0]
	require.Equal(t, api.ResourceKey("database.sql"), api.ProductKey(e))
	db, ok := api.ProductValue(e).(*gorm.DB)
	require.True(t, ok, "product value type = %T, want *gorm.DB", api.ProductValue(e))
	return db
}

// TestAppProvider_NilOptsUnchanged 零变参：与透传前行为完全一致。
func TestAppProvider_NilOptsUnchanged(t *testing.T) {
	db := buildAppProvider(t, AppProvider(), &bootstrapv1.Database_SQL{})
	require.NoError(t, db.AutoMigrate(&User{}))
	require.NoError(t, db.Create(&User{ID: "prov-nil", Name: "default-memory"}).Error)

	var got User
	require.NoError(t, db.First(&got, "id = ?", "prov-nil").Error)
	assert.Equal(t, "default-memory", got.Name)
}

// TestAppProvider_WithEnvPassthrough WithEnv 透传生效：env 覆盖契约段 Source。
// 契约段故意指向未注册驱动 postgres——不透传（或透传不生效）时 Build 必败。
func TestAppProvider_WithEnvPassthrough(t *testing.T) {
	fileA := filepath.Join(t.TempDir(), "a.db")
	seed := openTestDB(t, WithDSN(fileA), WithDriver("sqlite"))
	require.NoError(t, seed.AutoMigrate(&User{}))
	require.NoError(t, seed.Create(&User{ID: "prov-env", Name: "from-env"}).Error)

	t.Setenv("BALDGORM_TEST_APP_DSN", fileA)
	sec := &bootstrapv1.Database_SQL{Driver: "postgres", Source: "host=from-config"}

	// 反证：零变参沿契约段打开 postgres，未注册驱动 fail-fast。
	_, _, err := AppProvider().Build(context.Background(), api.ApplyScope{
		Config: &bootstrapv1.BootstrapConfig{Database: &bootstrapv1.Database{Sql: sec}},
	}, api.Node{})
	require.ErrorContains(t, err, "unregistered database driver")

	db := buildAppProvider(t,
		AppProvider(WithEnv("BALDGORM_TEST_APP_DSN"), WithDriver("sqlite")), sec)
	var got User
	require.NoError(t, db.First(&got, "id = ?", "prov-env").Error)
	assert.Equal(t, "from-env", got.Name)
}

// TestAppProvider_WithDSNPassthrough 业务 opts 在 WithConfig 之后应用：可覆盖契约段。
func TestAppProvider_WithDSNPassthrough(t *testing.T) {
	fileB := filepath.Join(t.TempDir(), "b.db")
	seed := openTestDB(t, WithDSN(fileB), WithDriver("sqlite"))
	require.NoError(t, seed.AutoMigrate(&User{}))
	require.NoError(t, seed.Create(&User{ID: "prov-dsn", Name: "from-dsn"}).Error)

	sec := &bootstrapv1.Database_SQL{Driver: "postgres", Source: "host=from-config"}
	db := buildAppProvider(t,
		AppProvider(WithDSN(fileB), WithDriver("sqlite")), sec)

	var got User
	require.NoError(t, db.First(&got, "id = ?", "prov-dsn").Error)
	assert.Equal(t, "from-dsn", got.Name)
}

// TestAppProvider_ApplyKeepsOpts Apply 落声明不丢透传的 Option（cron 同款钉子）。
func TestAppProvider_ApplyKeepsOpts(t *testing.T) {
	file := filepath.Join(t.TempDir(), "apply-env.db")
	seed, err := Open(WithDSN(file), WithDriver("sqlite"))
	require.NoError(t, err)
	require.NoError(t, seed.AutoMigrate(&User{}))
	require.NoError(t, seed.Create(&User{ID: "apply-1", Name: "kept-opt"}).Error)
	sqlDB, err := seed.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	t.Setenv("BALDGORM_TEST_APPLY", file)
	p := AppProvider(WithEnv("BALDGORM_TEST_APPLY"), WithDriver("sqlite"))
	d := &api.Decl{}
	p.Apply(d)
	require.Len(t, d.Providers, 1)

	db := buildAppProvider(t, d.Providers[0], &bootstrapv1.Database_SQL{Driver: "sqlite", Source: ":memory:"})
	var got User
	require.NoError(t, db.First(&got, "id = ?", "apply-1").Error)
	assert.Equal(t, "kept-opt", got.Name)
}
