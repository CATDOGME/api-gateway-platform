package consumer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// StreamConsumer 负责从 Redis Stream 读取审计事件（consumer group）。
// 生产建议：
// - 使用 XREADGROUP + BLOCK 控制拉取节奏
// - 定期 Claim Pending（处理死掉 consumer 遗留的消息）
type StreamConsumer struct {
	lg *zap.Logger
	r  *redis.Client

	streamKey string
	group     string
	consumer  string

	block time.Duration
	count int64
}

type StreamConsumerConfig struct {
	StreamKey string
	Group     string
	Consumer  string

	Block time.Duration
	Count int64
}

func NewStreamConsumer(lg *zap.Logger, r *redis.Client, cfg StreamConsumerConfig) *StreamConsumer {
	if lg == nil {
		lg = zap.NewNop()
	}
	return &StreamConsumer{
		lg:        lg,
		r:         r,
		streamKey: cfg.StreamKey,
		group:     cfg.Group,
		consumer:  cfg.Consumer,
		block:     cfg.Block,
		count:     cfg.Count,
	}
}

// EnsureGroup 确保 consumer group 存在。
// STREAM 不存在时使用 MKSTREAM 创建。
func (c *StreamConsumer) EnsureGroup(ctx context.Context) error {
	if c == nil || c.r == nil {
		return errors.New("stream consumer: redis nil")
	}
	if c.streamKey == "" || c.group == "" {
		return errors.New("stream consumer: empty streamKey/group")
	}

	// "$" 表示从最新开始；历史数据由 ClaimPending / 手工回放处理
	err := c.r.XGroupCreateMkStream(ctx, c.streamKey, c.group, "$").Err()
	if err == nil {
		c.lg.Info("redis stream group created",
			zap.String("stream", c.streamKey),
			zap.String("group", c.group),
		)
		return nil
	}

	// BUSYGROUP 代表已存在
	if isBusyGroup(err) {
		return nil
	}
	return fmt.Errorf("xgroup create: %w", err)
}

func isBusyGroup(err error) bool {
	if err == nil {
		return false
	}
	// go-redis 返回的是 error string；这里做兼容匹配
	// 例：BUSYGROUP Consumer Group name already exists
	return contains(err.Error(), "BUSYGROUP")
}

func contains(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && (func() bool {
		// 简单 contains，避免额外依赖 strings（也可直接用 strings.Contains）
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

// ReadNew 使用 ">" 拉取新消息。
func (c *StreamConsumer) ReadNew(ctx context.Context) ([]redis.XMessage, error) {
	if c == nil || c.r == nil {
		return nil, errors.New("stream consumer: redis nil")
	}
	if c.count <= 0 {
		c.count = 100
	}
	args := &redis.XReadGroupArgs{
		Group:    c.group,
		Consumer: c.consumer,
		Streams:  []string{c.streamKey, ">"}, // new messages only
		Count:    c.count,
		Block:    c.block, // 0 => no block
		NoAck:    false,
	}
	res, err := c.r.XReadGroup(ctx, args).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("xreadgroup: %w", err)
	}
	if len(res) == 0 {
		return nil, nil
	}
	return res[0].Messages, nil
}

// Ack 确认已处理消息。
func (c *StreamConsumer) Ack(ctx context.Context, ids ...string) error {
	if c == nil || c.r == nil {
		return errors.New("stream consumer: redis nil")
	}
	if len(ids) == 0 {
		return nil
	}
	return c.r.XAck(ctx, c.streamKey, c.group, ids...).Err()
}

// Del 可选：从 stream 删除消息（通常不建议默认删除，便于追溯）。
func (c *StreamConsumer) Del(ctx context.Context, ids ...string) error {
	if c == nil || c.r == nil {
		return errors.New("stream consumer: redis nil")
	}
	if len(ids) == 0 {
		return nil
	}
	return c.r.XDel(ctx, c.streamKey, ids...).Err()
}

func (c *StreamConsumer) StreamKey() string { return c.streamKey }
func (c *StreamConsumer) Group() string     { return c.group }
func (c *StreamConsumer) Consumer() string  { return c.consumer }
