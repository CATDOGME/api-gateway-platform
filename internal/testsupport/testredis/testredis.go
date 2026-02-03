package testredis

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// OpenTestRedis：用于 integration test（外部提供地址/密码）。
// 环境变量：TEST_REDIS_ADDR / TEST_REDIS_PASSWORD
func OpenTestRedis(ctx context.Context) (*redis.Client, func(), error) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	pwd := os.Getenv("TEST_REDIS_PASSWORD")

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: pwd,
		DB:       0,
	})

	pctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
	defer cancel()
	if err := rdb.Ping(pctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, nil, fmt.Errorf("ping redis: %w", err)
	}

	cleanup := func() { _ = rdb.Close() }
	return rdb, cleanup, nil
}
