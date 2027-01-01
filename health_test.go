package oceanbase_storage

import (
	"context"
	"os"
	"testing"

	"github.com/storage-lock/go-storage"
	"github.com/stretchr/testify/assert"
)

// TestOceanBaseStorageHealth 连真实服务验证 HealthCheckable。OceanBase 兼容 MySQL
// 协议，本机没有独立 OceanBase 实例时按矩阵约定复用 sl-mariadb。
func TestOceanBaseStorageHealth(t *testing.T) {
	dsn := os.Getenv("STORAGE_LOCK_OCEANBASE_DSN")
	if dsn == "" {
		dsn = "root:rootpass@tcp(127.0.0.1:13310)/storage_lock_test?parseTime=true"
	}
	ctx := context.Background()
	cm := NewOceanBaseConnectionManagerFromDSN(dsn)
	s, err := NewOceanBaseStorage(ctx, NewOceanBaseStorageOptions().
		SetConnectionManager(cm).
		SetTableName("health_probe"))
	if err != nil {
		t.Skipf("OceanBase/MariaDB 不可用，跳过：%v", err)
	}
	var health storage.HealthCheckable = s
	assert.Nil(t, health.Health(ctx))

	// 连接池被 Shutdown 之后必须翻成不健康。
	assert.Nil(t, cm.Shutdown(ctx))
	assert.NotNil(t, health.Health(ctx))

	// 零值方言的嵌入指针是 nil，Health 不得 SIGSEGV（go-sql-based-storage v0.1.6 修）。
	var zero OceanBaseStorage
	assert.NotNil(t, zero.Health(ctx))
}
