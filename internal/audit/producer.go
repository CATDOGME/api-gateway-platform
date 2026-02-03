package audit

import (
	"context"
	"errors"
	"time"
)

// Producer：网关侧异步 enqueue（写入 Redis Stream / Kafka / NATS 等）
//
// 设计点：
// - 网关主链路：尽量不阻塞（失败可 drop）
// - Producer 只做 “入队”，不做复杂 retry
type Producer interface {
	Enqueue(ctx context.Context, e *Event) error
}

// EnqueueFailPolicy：入队失败策略
type EnqueueFailPolicy string

const (
	EnqueueDrop       EnqueueFailPolicy = "drop"
	EnqueueRetryBlock EnqueueFailPolicy = "retry-block" // 不推荐：可能阻塞网关
)

// StreamClient：抽象的 Stream 写入客户端（后续接 go-redis XADD）
// 只保留最小方法集，避免 audit 包直接依赖 redis。
type StreamClient interface {
	XAdd(ctx context.Context, stream string, values map[string]any, maxLenApprox int64) (string, error)
}

// StreamProducer：基于 Stream 的 Producer
type StreamProducer struct {
	c       StreamClient
	stream  string
	maxLen  int64
	codec   Codec
	onFail  EnqueueFailPolicy
	timeout time.Duration
}

type StreamProducerConfig struct {
	StreamKey    string
	MaxLenApprox int64
	OnFail       EnqueueFailPolicy
	Codec        Codec
	Timeout      time.Duration
}

func NewStreamProducer(c StreamClient, cfg StreamProducerConfig) *StreamProducer {
	if cfg.Codec == nil {
		cfg.Codec = NewJSONCodec()
	}
	if cfg.OnFail == "" {
		cfg.OnFail = EnqueueDrop
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 50 * time.Millisecond // 网关侧默认短超时
	}
	return &StreamProducer{
		c:       c,
		stream:  cfg.StreamKey,
		maxLen:  cfg.MaxLenApprox,
		codec:   cfg.Codec,
		onFail:  cfg.OnFail,
		timeout: cfg.Timeout,
	}
}

func (p *StreamProducer) Enqueue(ctx context.Context, e *Event) error {
	if p == nil || p.c == nil {
		return errors.New("stream producer not configured")
	}
	if e == nil {
		return errors.New("nil event")
	}
	if p.stream == "" {
		return errors.New("empty stream key")
	}

	payload, err := p.codec.Encode(e)
	if err != nil {
		return err
	}

	cctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	_, err = p.c.XAdd(cctx, p.stream, map[string]any{
		"ct": p.codec.ContentType(), // content-type
		"b":  payload,               // body bytes
	}, p.maxLen)

	if err != nil && p.onFail == EnqueueDrop {
		// drop：返回 nil 代表主链路继续（也可以返回 err 让上层记录指标）
		return nil
	}
	return err
}

// NoopProducer：禁用审计时使用
type NoopProducer struct{}

func NewNoopProducer() *NoopProducer { return &NoopProducer{} }

func (p *NoopProducer) Enqueue(ctx context.Context, e *Event) error {
	_ = ctx
	_ = e
	return nil
}
