package testdb

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// OpenTestDB：用于 integration test（不依赖 docker；外部提供 DSN）。
// 环境变量：TEST_MYSQL_DSN
func OpenTestDB(ctx context.Context) (*sql.DB, func(), error) {
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		// 仅占位默认值，方便本地快速跑
		dsn = "root:root@tcp(127.0.0.1:3306)/gateway?parseTime=true&multiStatements=true"
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("open mysql: %w", err)
	}

	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := db.PingContext(pctx); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("ping mysql: %w", err)
	}

	cleanup := func() { _ = db.Close() }
	return db, cleanup, nil
}
