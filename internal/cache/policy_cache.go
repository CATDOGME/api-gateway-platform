package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// PolicyCache：策略快照缓存（redis）
// v0：直接存 bytes（json/gzip 由上层决定）；本层只负责 get/set + ttl。
type PolicyCache struct {
	r   *redis.Client
	k   Keys
	ttl time.Duration
}

func NewPolicyCache(r *redis.Client, keys Keys, ttl time.Duration) *PolicyCache {
	return &PolicyCache{r: r, k: keys, ttl: ttl}
}

func (c *PolicyCache) GetSnapshot(ctx context.Context, tenantID int64, version int64) ([]byte, error) {
	if c == nil || c.r == nil || tenantID <= 0 || version <= 0 {
		return nil, ErrInvalidArgument
	}
	b, err := c.r.Get(ctx, c.k.PolicySnapshotKey(tenantID, version)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrCacheMiss
		}
		return nil, err
	}
	return b, nil
}

func (c *PolicyCache) SetSnapshot(ctx context.Context, tenantID int64, version int64, blob []byte) error {
	if c == nil || c.r == nil || tenantID <= 0 || version <= 0 || len(blob) == 0 {
		return ErrInvalidArgument
	}
	ttl := c.ttl
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return c.r.Set(ctx, c.k.PolicySnapshotKey(tenantID, version), blob, ttl).Err()
}

func (c *PolicyCache) DeleteSnapshot(ctx context.Context, tenantID int64, version int64) error {
	if c == nil || c.r == nil || tenantID <= 0 || version <= 0 {
		return ErrInvalidArgument
	}
	return c.r.Del(ctx, c.k.PolicySnapshotKey(tenantID, version)).Err()
}
