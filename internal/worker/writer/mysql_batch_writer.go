package writer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	// 依赖后续由你项目的 internal/audit 补齐
	// 约定：audit.Event 至少包含：ID/TS/TenantID/KeyID/RouteID/Method/Path/Status/LatencyMS/RequestID/Upstream/ClientIP/Body(optional)
	"api-gateway-platform/internal/audit"
)

// MySQLBatchWriter 将审计事件批量写入 MySQL。
// 生产要点：
// - 批量 INSERT（减少 round-trip）
// - flush interval（低流量下也能落盘）
// - 错误回退与退避（backoff）
// - 表路由（single/daily）
type MySQLBatchWriter struct {
	lg *zap.Logger
	db *sql.DB

	router TableRouter

	batchSize     int
	flushInterval time.Duration
	backoff       time.Duration
}

type MySQLBatchWriterConfig struct {
	BatchSize     int
	FlushInterval time.Duration
	Backoff       time.Duration
	TableStrategy string // "daily" | "single"
}

func NewMySQLBatchWriter(lg *zap.Logger, db *sql.DB, router TableRouter, cfg MySQLBatchWriterConfig) *MySQLBatchWriter {
	if lg == nil {
		lg = zap.NewNop()
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 500
	}
	if cfg.FlushInterval <= 0 {
		cfg.FlushInterval = 500 * time.Millisecond
	}
	if cfg.Backoff <= 0 {
		cfg.Backoff = 200 * time.Millisecond
	}
	if router == nil {
		router = NewSingleTableRouter("audit_events")
	}
	return &MySQLBatchWriter{
		lg:            lg,
		db:            db,
		router:        router,
		batchSize:     cfg.BatchSize,
		flushInterval: cfg.FlushInterval,
		backoff:       cfg.Backoff,
	}
}

func (w *MySQLBatchWriter) BatchSize() int               { return w.batchSize }
func (w *MySQLBatchWriter) FlushInterval() time.Duration { return w.flushInterval }

// WriteBatch 写入一批事件。
// v0：给出稳定签名；SQL 细节后续可根据 schema 调整。
func (w *MySQLBatchWriter) WriteBatch(ctx context.Context, events []audit.Event) error {
	if w == nil || w.db == nil {
		return errors.New("mysql writer: db nil")
	}
	if len(events) == 0 {
		return nil
	}

	// 以首条事件时间决定表（若你的事件可能跨天，可按天拆分再写）
	table := w.router.TableFor(events[0].TS)

	// 占位 schema：后续以 scripts/migrate/*.sql 为准
	// 建议字段（示例）：
	// id, ts, tenant_id, key_id, route_id, method, path, status, latency_ms, request_id, upstream, client_ip, extra_json
	q := fmt.Sprintf(
		"INSERT INTO %s (ts, tenant_id, key_id, route_id, method, path, status, latency_ms, request_id, upstream, client_ip, extra_json) VALUES ",
		table,
	)

	// 批量拼接 placeholders
	args := make([]any, 0, len(events)*12)
	vals := ""
	for i, e := range events {
		if i > 0 {
			vals += ","
		}
		vals += "(?,?,?,?,?,?,?,?,?,?,?,?)"
		args = append(args,
			e.TS,
			e.TenantID,
			e.KeyID,
			e.RouteID,
			e.Method,
			e.Path,
			e.Status,
			e.LatencyMS,
			e.RequestID,
			e.Upstream,
			e.ClientIP,
			e.ExtraJSON,
		)
	}
	q = q + vals

	_, err := w.db.ExecContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("mysql insert batch: %w", err)
	}
	return nil
}

func (w *MySQLBatchWriter) Backoff() time.Duration { return w.backoff }
