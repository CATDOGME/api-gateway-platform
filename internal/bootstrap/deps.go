package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"api-gateway-platform/internal/config"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Deps 聚合进程依赖，便于 cmd/* 统一初始化与关闭。
type Deps struct {
	Logger *zap.Logger

	// DB：保留给 readiness / 极少量 raw SQL 使用（最终 repo 用 Gorm）
	DB   *sql.DB
	Gorm *gorm.DB

	Redis    *redis.Client
	Registry *prometheus.Registry

	Ready *Readiness
	Live  *Liveness
}

// DepsWithConfig：在 Deps 基础上携带对应进程配置。
type DepsWithConfig[T any] struct {
	*Deps
	Cfg *T
}

// Close 负责释放外部资源（连接池等）。
// 注意：Gorm 复用 DB 的连接池，关闭 DB 即可。
func (d *Deps) Close(ctx context.Context) error {
	_ = ctx

	var firstErr error

	if d.Redis != nil {
		if err := d.Redis.Close(); err != nil {
			firstErr = fmt.Errorf("close redis: %w", err)
		}
	}

	if d.DB != nil {
		if err := d.DB.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("close mysql: %w", err)
		}
	}

	if d.Logger != nil {
		_ = d.Logger.Sync()
	}
	return firstErr
}

// BuildCommonDeps 初始化 logger/mysql/redis/metrics/readiness
func BuildCommonDeps(
	ctx context.Context,
	logCfg config.LoggingConfig,
	mysqlCfg config.MySQLConfig,
	redisCfg config.RedisConfig,
	obs config.ObservabilityConfig,
) (*Deps, error) {
	lg, err := NewLogger(logCfg)
	if err != nil {
		return nil, err
	}

	// 1) 打开底层 *sql.DB（连接池、Ping、readiness 使用它）
	db, err := OpenMySQL(ctx, mysqlCfg)
	if err != nil {
		_ = lg.Sync()
		return nil, err
	}

	// 2) 基于同一个连接池构建 *gorm.DB（repo 最终使用它）
	gdb, err := OpenGormMySQLFromSQLDB(ctx, db, mysqlCfg, lg)
	if err != nil {
		_ = db.Close()
		_ = lg.Sync()
		return nil, err
	}

	// 3) Redis
	rc, err := NewRedis(ctx, redisCfg)
	if err != nil {
		_ = db.Close()
		_ = lg.Sync()
		return nil, err
	}

	reg := NewMetricsRegistry(obs)

	ready := NewReadiness().
		WithCheck("mysql", NewMySQLCheck(db)).
		WithCheck("redis", NewRedisCheck(rc))

	live := NewLiveness()

	return &Deps{
		Logger:   lg,
		DB:       db,
		Gorm:     gdb,
		Redis:    rc,
		Registry: reg,
		Ready:    ready,
		Live:     live,
	}, nil
}

// NewHTTPServerWithDeps 用于统一创建 http.Server。
func NewHTTPServerWithDeps(serverCfg config.ServerConfig, handler http.Handler) *http.Server {
	return NewHTTPServer(serverCfg, handler)
}
