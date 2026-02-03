package audit

import (
	"context"
	"time"
)

// DLQPolicy：死信策略（v0：定义稳定结构，后续可扩展重放/告警）
type DLQPolicy struct {
	Enabled    bool
	StreamKey  string
	MaxRetries int
}

// DLQItem：死信记录（用于查询/重放）
type DLQItem struct {
	SrcID     string
	Err       string
	CreatedAt time.Time
	Payload   []byte
}

// DLQStore：存放死信（可以是 Redis Stream / MySQL / S3）
type DLQStore interface {
	Put(ctx context.Context, item DLQItem) error
}

// NoopDLQStore：占位实现
type NoopDLQStore struct{}

func NewNoopDLQStore() *NoopDLQStore { return &NoopDLQStore{} }

func (s *NoopDLQStore) Put(ctx context.Context, item DLQItem) error {
	_ = ctx
	_ = item
	return nil
}
