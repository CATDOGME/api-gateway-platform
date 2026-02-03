package bootstrap

import (
	"context"
	"fmt"
	"time"

	"api-gateway-platform/internal/config"

	"github.com/redis/go-redis/v9"
)

// NewRedis：创建 redis client + ping

func NewRedis(ctx context.Context, c config.RedisConfig) (*redis.Client, error) {
	addr := c.Addr
	if addr == "" {
		// v0 阶段允许空（用 stub 跑通）
		addr = "127.0.0.1:6379"
	}

	opt := &redis.Options{
		Addr:     addr,
		Username: c.Username,
		Password: c.Password,
		DB:       c.DB,
	}

	if c.DialTimeoutMS > 0 {
		opt.DialTimeout = c.DialTimeout()
	}
	if c.ReadTimeoutMS > 0 {
		opt.ReadTimeout = c.ReadTimeout()
	}
	if c.WriteTimeoutMS > 0 {
		opt.WriteTimeout = c.WriteTimeout()
	}
	if c.PoolSize > 0 {
		opt.PoolSize = c.PoolSize
	}

	rdb := redis.NewClient(opt)

	pctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
	defer cancel()
	if err := rdb.Ping(pctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return rdb, nil
}
