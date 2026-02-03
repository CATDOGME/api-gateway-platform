package audit

import (
	"context"
	"errors"
	"time"
)

// Consumer：worker 侧消费接口（从 stream 拉取并 ack/claim）
type Consumer interface {
	Consume(ctx context.Context, handle func(ctx context.Context, e *Event) error) error
}

// StreamEntry：抽象消息
type StreamEntry struct {
	ID     string
	Fields map[string]any
}

// StreamGroupClient：抽象 stream group 操作（后续接 go-redis XREADGROUP/XACK/XGROUP）
type StreamGroupClient interface {
	ReadGroup(ctx context.Context, stream, group, consumer string, count int64, block time.Duration) ([]StreamEntry, error)
	Ack(ctx context.Context, stream, group string, ids ...string) error
	// 可选：将消息写入 DLQ
	AddToDLQ(ctx context.Context, stream string, values map[string]any, maxLenApprox int64) (string, error)
}

type StreamConsumerConfig struct {
	StreamKey string
	Group     string
	Consumer  string
	Block     time.Duration
	Count     int64

	Codec Codec

	// DLQ 可选
	DLQEnabled      bool
	DLQStreamKey    string
	DLQMaxLenApprox int64
}

type StreamConsumer struct {
	c   StreamGroupClient
	cfg StreamConsumerConfig
}

func NewStreamConsumer(c StreamGroupClient, cfg StreamConsumerConfig) *StreamConsumer {
	if cfg.Codec == nil {
		cfg.Codec = NewJSONCodec()
	}
	if cfg.Block <= 0 {
		cfg.Block = 2 * time.Second
	}
	if cfg.Count <= 0 {
		cfg.Count = 128
	}
	return &StreamConsumer{c: c, cfg: cfg}
}

func (s *StreamConsumer) Consume(ctx context.Context, handle func(ctx context.Context, e *Event) error) error {
	if s == nil || s.c == nil {
		return errors.New("stream consumer not configured")
	}
	if s.cfg.StreamKey == "" || s.cfg.Group == "" || s.cfg.Consumer == "" {
		return errors.New("stream/group/consumer is empty")
	}
	if handle == nil {
		return errors.New("nil handler")
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		entries, err := s.c.ReadGroup(ctx, s.cfg.StreamKey, s.cfg.Group, s.cfg.Consumer, s.cfg.Count, s.cfg.Block)
		if err != nil {
			// 上层 supervisor 做退避；这里直接返回让上层处理
			return err
		}
		if len(entries) == 0 {
			continue
		}

		for _, ent := range entries {
			ev, decErr := decodeEntry(s.cfg.Codec, ent.Fields)
			if decErr != nil {
				_ = s.handleFail(ctx, ent, decErr)
				_ = s.c.Ack(ctx, s.cfg.StreamKey, s.cfg.Group, ent.ID)
				continue
			}

			if err := handle(ctx, ev); err != nil {
				_ = s.handleFail(ctx, ent, err)
				// 是否 ack 由策略决定：v0 选择 ack + DLQ，避免无限 pending
				_ = s.c.Ack(ctx, s.cfg.StreamKey, s.cfg.Group, ent.ID)
				continue
			}
			_ = s.c.Ack(ctx, s.cfg.StreamKey, s.cfg.Group, ent.ID)
		}
	}
}

func decodeEntry(codec Codec, fields map[string]any) (*Event, error) {
	if codec == nil {
		codec = NewJSONCodec()
	}
	b, ok := fields["b"]
	if !ok {
		return nil, errors.New("missing body field")
	}

	switch v := b.(type) {
	case []byte:
		return codec.Decode(v)
	case string:
		return codec.Decode([]byte(v))
	default:
		return nil, errors.New("invalid body type")
	}
}

func (s *StreamConsumer) handleFail(ctx context.Context, ent StreamEntry, err error) error {
	if !s.cfg.DLQEnabled || s.cfg.DLQStreamKey == "" {
		return nil
	}
	_, _ = s.c.AddToDLQ(ctx, s.cfg.DLQStreamKey, map[string]any{
		"src_id": ent.ID,
		"err":    err.Error(),
		"ct":     s.cfg.Codec.ContentType(),
		"b":      ent.Fields["b"],
	}, s.cfg.DLQMaxLenApprox)
	return nil
}
