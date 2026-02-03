package policy

import (
	"context"
	"fmt"
)

// PubSubClient：抽象 Redis PubSub（后续由 internal/cache 适配 go-redis）
//
// 约定：Subscribe 返回一个只读 channel（消息为 string 或 []byte）
// 这里使用 string，便于把 version 直接 publish 为纯数字字符串。
type PubSubClient interface {
	Subscribe(ctx context.Context, channel string) (<-chan string, func() error, error)
}

// RedisPubSubWatcher：订阅版本变更（pubsub）
type RedisPubSubWatcher struct {
	Client  PubSubClient
	Channel string
}

func NewRedisPubSubWatcher(c PubSubClient, channel string) *RedisPubSubWatcher {
	return &RedisPubSubWatcher{Client: c, Channel: channel}
}

func (w *RedisPubSubWatcher) Watch(ctx context.Context) (<-chan Version, error) {
	if w == nil || w.Client == nil {
		return nil, fmt.Errorf("pubsub watcher not configured")
	}
	ch, closeFn, err := w.Client.Subscribe(ctx, w.Channel)
	if err != nil {
		return nil, err
	}

	out := make(chan Version, 64)

	go func() {
		defer func() {
			_ = closeFn()
			close(out)
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				v, err := ParseVersion(msg)
				if err != nil {
					// 忽略非法消息
					continue
				}
				out <- v
			}
		}
	}()

	return out, nil
}
