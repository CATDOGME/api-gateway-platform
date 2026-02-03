package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// ACLDecision：最小 ACL 表达（后续可替换成更复杂结构）。
type ACLDecision struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Allow  bool   `json:"allow"`
}

type ACLSnapshot struct {
	UpdatedAt int64         `json:"updated_at"`
	Rules     []ACLDecision `json:"rules"`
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
	b, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	ttl := c.ttl
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	return c.r.Set(ctx, c.k.ACLTenantKey(tenantID), b, ttl).Err()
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
	b, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	ttl := c.ttl
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	return c.r.Set(ctx, c.k.ACLKeyKey(keyID), b, ttl).Err()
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
