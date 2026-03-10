package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// ACLDecision：最小 ACL 表达。
// 这里先保持简单：method + path + allow。
// 未来如果要支持 prefix/regex/priority，再扩字段即可。
type ACLDecision struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Allow  bool   `json:"allow"`
}

// ACLSnapshot：缓存 tenant/key 的 ACL 快照。
// 生产版补了 Version，便于发布后比对与失效控制。
type ACLSnapshot struct {
	Version      int64         `json:"version"`
	UpdatedAt    int64         `json:"updated_at"`
	CacheWriteAt int64         `json:"cache_write_at"`
	Rules        []ACLDecision `json:"rules"`
}

// ACLCache：缓存 tenant/key 的 ACL 快照
type ACLCache struct {
	r   *redis.Client
	k   Keys
	ttl time.Duration
}

func NewACLCache(r *redis.Client, keys Keys, ttl time.Duration) *ACLCache {
	return &ACLCache{r: r, k: keys, ttl: ttl}
}

func (c *ACLCache) GetTenant(ctx context.Context, tenantID int64) (*ACLSnapshot, error) {
	if c == nil || c.r == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}

	b, err := c.r.Get(ctx, c.k.ACLTenantKey(tenantID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrCacheMiss
		}
		return nil, err
	}

	var s ACLSnapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (c *ACLCache) SetTenant(ctx context.Context, tenantID int64, snap *ACLSnapshot) error {
	if c == nil || c.r == nil || tenantID <= 0 || snap == nil {
		return ErrInvalidArgument
	}

	cp := *snap
	if cp.CacheWriteAt == 0 {
		cp.CacheWriteAt = time.Now().UTC().Unix()
	}

	b, err := json.Marshal(&cp)
	if err != nil {
		return err
	}

	return c.r.Set(ctx, c.k.ACLTenantKey(tenantID), b, c.ttlOrDefault()).Err()
}

func (c *ACLCache) GetKey(ctx context.Context, keyID int64) (*ACLSnapshot, error) {
	if c == nil || c.r == nil || keyID <= 0 {
		return nil, ErrInvalidArgument
	}

	b, err := c.r.Get(ctx, c.k.ACLKeyKey(keyID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrCacheMiss
		}
		return nil, err
	}

	var s ACLSnapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (c *ACLCache) SetKey(ctx context.Context, keyID int64, snap *ACLSnapshot) error {
	if c == nil || c.r == nil || keyID <= 0 || snap == nil {
		return ErrInvalidArgument
	}

	cp := *snap
	if cp.CacheWriteAt == 0 {
		cp.CacheWriteAt = time.Now().UTC().Unix()
	}

	b, err := json.Marshal(&cp)
	if err != nil {
		return err
	}

	return c.r.Set(ctx, c.k.ACLKeyKey(keyID), b, c.ttlOrDefault()).Err()
}

func (c *ACLCache) InvalidateTenant(ctx context.Context, tenantID int64) error {
	if c == nil || c.r == nil || tenantID <= 0 {
		return ErrInvalidArgument
	}
	return c.r.Del(ctx, c.k.ACLTenantKey(tenantID)).Err()
}

func (c *ACLCache) InvalidateKey(ctx context.Context, keyID int64) error {
	if c == nil || c.r == nil || keyID <= 0 {
		return ErrInvalidArgument
	}
	return c.r.Del(ctx, c.k.ACLKeyKey(keyID)).Err()
}

func (c *ACLCache) ttlOrDefault() time.Duration {
	if c.ttl > 0 {
		return c.ttl
	}
	return 60 * time.Second
}
