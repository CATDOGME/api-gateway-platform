package cache

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed scripts/quota_window.lua
var luaQuotaWindow string

// QuotaWindow：窗口配额计数器（按窗口 daily/hourly）。
type QuotaWindow struct {
	r      *redis.Client
	keys   Keys
	script *redis.Script

	stateTTL time.Duration
}

func NewQuotaWindow(r *redis.Client, keys Keys, stateTTL time.Duration) *QuotaWindow {
	return &QuotaWindow{
		r:        r,
		keys:     keys,
		script:   redis.NewScript(luaQuotaWindow),
		stateTTL: stateTTL,
	}
}

// Consume：消耗配额（count 通常=1）
// 返回：allowed / remaining / resetAfterMS
func (q *QuotaWindow) Consume(ctx context.Context, tenantID, routeID, keyID int64, window string, limit int64, count int64) (allowed bool, remaining int64, resetAfterMS int64, err error) {
	if q == nil || q.r == nil {
		return false, 0, 0, errors.New("quota nil")
	}
	if tenantID <= 0 || routeID <= 0 || keyID < 0 || window == "" || limit <= 0 || count <= 0 {
		return false, 0, 0, ErrInvalidArgument
	}

	key := q.keys.QuotaStateKey(tenantID, routeID, keyID, window)

	ttlMS := int64(q.stateTTL / time.Millisecond)
	if ttlMS <= 0 {
		ttlMS = 86_400_000 // 1d
	}

	nowMS := time.Now().UnixMilli()

	// Lua 返回：{allowed(0/1), remaining, resetAfterMs}
	res, err := q.script.Run(ctx, q.r, []string{key}, nowMS, window, limit, count, ttlMS).Result()
	if err != nil {
		return false, 0, 0, fmt.Errorf("quota lua run: %w", err)
	}
	arr, ok := res.([]any)
	if !ok || len(arr) < 3 {
		return false, 0, 0, fmt.Errorf("quota lua bad result: %T %v", res, res)
	}
	allowed = toInt64(arr[0]) == 1
	remaining = toInt64(arr[1])
	resetAfterMS = toInt64(arr[2])
	return allowed, remaining, resetAfterMS, nil
}
