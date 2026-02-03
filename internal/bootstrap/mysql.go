package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"api-gateway-platform/internal/config"

	_ "github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	glogger "gorm.io/gorm/logger"
)

// OpenMySQL：创建连接池 + ping + pool 参数（保留，readiness/raw SQL 用）

func OpenMySQL(ctx context.Context, c config.MySQLConfig) (*sql.DB, error) {
	dsn := c.DSN
	if dsn == "" {
		// v0 阶段允许空（用 stub 跑通）；后续你要强制可改 validate.go
		dsn = "root:root@tcp(127.0.0.1:3306)/mysql?parseTime=true"
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	if c.MaxOpenConns > 0 {
		db.SetMaxOpenConns(c.MaxOpenConns)
	}
	if c.MaxIdleConns > 0 {
		db.SetMaxIdleConns(c.MaxIdleConns)
	}
	if c.ConnMaxLifetimeMS > 0 {
		db.SetConnMaxLifetime(c.ConnMaxLifetime())
	}
	if c.ConnMaxIdleTimeMS > 0 {
		db.SetConnMaxIdleTime(c.ConnMaxIdleTime())
	}

	// ping with timeout
	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := db.PingContext(pctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return db, nil
}

// OpenGormMySQLFromSQLDB：用同一个 *sql.DB 构建 *gorm.DB（最终 repo 用它）
//
//   推荐从 *sql.DB 构建：
// - 连接池参数由 OpenMySQL 统一设置
// - readiness 继续用 sql.DB，不需要改 check

func OpenGormMySQLFromSQLDB(
	ctx context.Context,
	db *sql.DB,
	c config.MySQLConfig,
	lg *zap.Logger,
) (*gorm.DB, error) {
	if db == nil {
		return nil, fmt.Errorf("nil sql db")
	}

	// gorm logger：生产建议 Warn；开发可改 Info
	var gl glogger.Interface = glogger.Default.LogMode(glogger.Warn)
	if lg != nil {
		// 这里不强绑定 zap 输出，保持最小侵入；后续你也可以实现自定义 writer
		_ = lg
	}

	gdb, err := gorm.Open(gmysql.New(gmysql.Config{
		Conn: db,
		// DefaultStringSize / DisableDatetimePrecision 等可按需要补
	}), &gorm.Config{
		Logger: gl,
	})
	if err != nil {
		return nil, fmt.Errorf("open gorm mysql: %w", err)
	}

	// 可选：再做一次轻量 ping（确保 gorm 层也可用）
	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("gorm db(): %w", err)
	}
	if err := sqlDB.PingContext(pctx); err != nil {
		return nil, fmt.Errorf("gorm ping mysql: %w", err)
	}

	return gdb, nil
}
