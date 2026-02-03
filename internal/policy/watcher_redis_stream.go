package policy

import (
	"context"
	"fmt"
	"time"
)

// StreamVersionClient：抽象 Redis Stream 读取（后续由 internal/cache 适配 go-redis）
//
// 约定：
// - 每条消息包含字段 "v" = version string
// - watcher 负责 ack
type StreamVersionClient interface {
	ReadGroup(ctx context.Context, stream, group, consumer string, count int64, block time.Duration) ([]map[string]any, error)
	Ack(ctx context.Context, stream, group string, ids ...string) error
}

// RedisStreamWatcher：通过 Stream 订阅版本变更（可选）
type RedisStreamWatcher struct {
	Client   StreamVersionClient
	Stream   string
	Group    string
	Consumer string
	Block    time.Duration
	Count    int64
}

func NewRedisStreamWatcher(c StreamVersionClient, stream, group, consumer string) *RedisStreamWatcher {
	return &RedisStreamWatcher{
		Client:   c,
		Stream:   stream,
		Group:    group,
		Consumer: consumer,
		Block:    2 * time.Second,
		Count:    128,
	}
}

func (w *RedisStreamWatcher) Watch(ctx context.Context) (<-chan Version, error) {
	if w == nil || w.Client == nil {
		return nil, fmt.Errorf("stream watcher not configured")
	}
	if w.Stream == "" || w.Group == "" || w.Consumer == "" {
		return nil, fmt.Errorf("stream/group/consumer empty")
	}

	out := make(chan Version, 64)

	go func() {
		defer close(out)

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			msgs, err := w.Client.ReadGroup(ctx, w.Stream, w.Group, w.Consumer, w.Count, w.Block)
			if err != nil {
				// 让 supervisor 处理退避；这里直接退出
				return
			}
			if len(msgs) == 0 {
				continue
			}

			for _, m := range msgs {
				// v0：不强制消息结构；只要存在字段 v 即可
				raw, ok := m["v"]
				if !ok {
					continue
				}
				var vs string
				switch x := raw.(type) {
				case string:
					vs = x
				case []byte:
					vs = string(x)
				default:
					continue
				}
				v, err := ParseVersion(vs)
				if err != nil {
					continue
				}
				out <- v
				// Ack：如果实现提供 ids，可在 adapter 层补齐；此处不强制
			}
		}
	}()

	return out, nil
}
