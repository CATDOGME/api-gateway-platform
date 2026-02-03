package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type AuditEvent struct {
	TS        time.Time
	LatencyMS int64

	RequestID string
	Method    string
	Path      string

	TenantID int64
	KeyID    int64
	RouteID  int64

	Upstream string
	ClientIP string

	// 可扩展字段（JSON 字符串）
	ExtraJSON string
}

type AuditService interface {
	Enqueue(ctx context.Context, ev AuditEvent) error
}

// RedisStreamAudit：审计事件写入 Redis Stream（异步链路）。
type RedisStreamAudit struct {
	r         *redis.Client
	streamKey string
	maxLen    int64
	onFail    string // drop/retry-block（v0 先 drop）
}

func NewRedisStreamAudit(r *redis.Client, streamKey string, maxLen int64, onFail string) *RedisStreamAudit {
	return &RedisStreamAudit{
		r:         r,
		streamKey: streamKey,
		maxLen:    maxLen,
		onFail:    onFail,
	}
}

func (a *RedisStreamAudit) Enqueue(ctx context.Context, ev AuditEvent) error {
	if a == nil || a.r == nil {
		return errors.New("audit: redis nil")
	}
	if a.streamKey == "" {
		return errors.New("audit: empty stream key")
	}

	payload, _ := json.Marshal(ev)

	args := &redis.XAddArgs{
		Stream: a.streamKey,
		Values: map[string]any{
			"payload": string(payload),
		},
	}
	if a.maxLen > 0 {
		args.MaxLenApprox = a.maxLen
	}

	return a.r.XAdd(ctx, args).Err()
}
