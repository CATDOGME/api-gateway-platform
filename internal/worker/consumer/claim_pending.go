package consumer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ClaimPending 使用 XAUTOCLAIM 抢占 pending 消息（处理 consumer 崩溃遗留）。
// 返回：抢占到的消息列表。
// 说明：XAUTOCLAIM 需要 Redis 6.2+。
func ClaimPending(
	ctx context.Context,
	r *redis.Client,
	streamKey string,
	group string,
	consumer string,
	minIdle time.Duration,
	count int64,
) ([]redis.XMessage, error) {
	if r == nil {
		return nil, errors.New("claim pending: redis nil")
	}
	if streamKey == "" || group == "" || consumer == "" {
		return nil, errors.New("claim pending: empty args")
	}
	if count <= 0 {
		count = 100
	}
	if minIdle <= 0 {
		minIdle = 30 * time.Second
	}

	// start 从 "0-0" 开始，逐步遍历；生产可把 start 游标持久化
	res, _, err := r.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream:   streamKey,
		Group:    group,
		Consumer: consumer,
		MinIdle:  minIdle,
		Start:    "0-0",
		Count:    count,
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("xautoclaim: %w", err)
	}
	return res, nil
}
