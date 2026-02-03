package impl

import (
	"context"
)

// NoopAudit：审计占位（不阻塞主链路）
// 后期替换为：写 Redis Stream / Kafka / 文件等
type NoopAudit struct{}

func NewNoopAudit() *NoopAudit { return &NoopAudit{} }

// Enqueue：常见命名；你的 handler 里如果叫 Produce/Write/Emit，就把这里改成一致
func (n *NoopAudit) Enqueue(ctx context.Context, evt any) error {
	_ = ctx
	_ = evt
	return nil
}
