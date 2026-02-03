package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ErrCacheMiss = errors.New("cache: miss")
)

// APIKeyMeta：网关鉴权用的 key 元信息（最小字段集）。
// 后续字段扩展不影响现有读写；JSON 序列化即可。
type APIKeyMeta struct {
	KeyID    int64  `json:"key_id"`
	TenantID int64  `json:"tenant_id"`
	Status   string `json:"status"` // active/revoked/disabled
	Name     string `json:"name"`
}

// APIKeyCache：缓存 APIKey meta（减少 DB/QPS）。
type APIKeyCache struct {
	r   *redis.Client
	k   Keys
	ttl time.Duration
}

func NewAPIKeyCache(r *redis.Client, keys Keys, ttl time.Duration) *APIKeyCache {
	return &APIKeyCache{r: r, k: keys, ttl: ttl}
}

func (c *APIKeyCache) GetByHash(ctx context.Context, keyHash string) (*APIKeyMeta, error) {
	if c == nil || c.r == nil || keyHash == "" {
		return nil, ErrInvalidArgument
	}
	b, err := c.r.Get(ctx, c.k.APIKeyMetaKey(keyHash)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrCacheMiss
		}
		return nil, err
	}
	var m APIKeyMeta
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func (c *APIKeyCache) SetByHash(ctx context.Context, keyHash string, meta *APIKeyMeta) error {
	if c == nil || c.r == nil || keyHash == "" || meta == nil {
		return ErrInvalidArgument
	}
	b, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	ttl := c.ttl
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	return c.r.Set(ctx, c.k.APIKeyMetaKey(keyHash), b, ttl).Err()
}

func (c *APIKeyCache) DeleteByHash(ctx context.Context, keyHash string) error {
	if c == nil || c.r == nil || keyHash == "" {
		return ErrInvalidArgument
	}
	return c.r.Del(ctx, c.k.APIKeyMetaKey(keyHash)).Err()
}

// ErrInvalidArgument：cache 层通用参数错误
var ErrInvalidArgument = errors.New("cache: invalid argument")
