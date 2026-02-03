package cache

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed scripts/ratelimit_token_bucket.lua
var luaTokenBucket string

// TokenBucketLimiter：Redis Lua token-bucket 限流器（分布式）。
type TokenBucketLimiter struct {
	r      *redis.Client
	keys   Keys
	script *redis.Script

	// 状态 TTL（避免长期占用）
	stateTTL time.Duration
}

func NewTokenBucketLimiter(r *redis.Client, keys Keys, stateTTL time.Duration) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		r:        r,
		keys:     keys,
		script:   redis.NewScript(luaTokenBucket),
		stateTTL: stateTTL,
	}
}

// Allow：核心调用。
// 返回：allowed / remaining / retryAfter(毫秒)。
// key：由上层决定（tenant/route/key），这里用 Keys 统一拼。
func (l *TokenBucketLimiter) Allow(ctx context.Context, tenantID, routeID, keyID int64, qps, burst int) (allowed bool, remaining int64, retryAfterMS int64, err error) {
	if l == nil || l.r == nil {
		return false, 0, 0, errors.New("ratelimiter nil")
	}
	if tenantID <= 0 || routeID <= 0 || keyID < 0 || qps <= 0 || burst <= 0 {
		return false, 0, 0, ErrInvalidArgument
	}

	key := l.keys.RateLimitStateKey(tenantID, routeID, keyID)
	nowMS := time.Now().UnixMilli()

	ttlMS := int64(l.stateTTL / time.Millisecond)
	if ttlMS <= 0 {
		ttlMS = 60_000
	}

	// Lua 返回数组：{allowed(0/1), remaining, retryAfterMs}
	res, err := l.script.Run(ctx, l.r, []string{key}, nowMS, qps, burst, ttlMS).Result()
	if err != nil {
		return false, 0, 0, fmt.Errorf("ratelimit lua run: %w", err)
	}

	arr, ok := res.([]any)
	if !ok || len(arr) < 3 {
		return false, 0, 0, fmt.Errorf("ratelimit lua bad result: %T %v", res, res)
	}

	allowed = toInt64(arr[0]) == 1
	remaining = toInt64(arr[1])
	retryAfterMS = toInt64(arr[2])
	return allowed, remaining, retryAfterMS, nil
}
