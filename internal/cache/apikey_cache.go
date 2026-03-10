package cache

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ErrCacheMiss       = errors.New("cache: miss")
	ErrInvalidArgument = errors.New("cache: invalid argument")
)

// APIKeyMeta：网关鉴权用的 key 元信息。
// 相比最小字段集，生产版补齐了 expires/key_prefix/meta/scopes 等，
// 避免 auth service 频繁回源 DB。
type APIKeyMeta struct {
	KeyID        int64           `json:"key_id"`
	TenantID     int64           `json:"tenant_id"`
	Status       string          `json:"status"` // active / disabled / revoked
	Name         string          `json:"name"`
	KeyPrefix    string          `json:"key_prefix,omitempty"`
	HashAlgo     string          `json:"hash_algo,omitempty"`
	MetaJSON     json.RawMessage `json:"meta_json,omitempty"`
	ScopesJSON   json.RawMessage `json:"scopes_json,omitempty"`
	ExpiresAt    *time.Time      `json:"expires_at,omitempty"`
	RevokedAt    *time.Time      `json:"revoked_at,omitempty"`
	LastUsedAt   *time.Time      `json:"last_used_at,omitempty"`
	UpdatedAt    time.Time       `json:"updated_at"`
	CacheWriteAt time.Time       `json:"cache_write_at"`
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
	if c == nil || c.r == nil || strings.TrimSpace(keyHash) == "" {
		return nil, ErrInvalidArgument
	}
	keyHash = strings.TrimSpace(keyHash)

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
	if c == nil || c.r == nil || strings.TrimSpace(keyHash) == "" || meta == nil {
		return ErrInvalidArgument
	}
	keyHash = strings.TrimSpace(keyHash)

	cp := *meta
	if cp.CacheWriteAt.IsZero() {
		cp.CacheWriteAt = time.Now().UTC()
	}

	b, err := json.Marshal(&cp)
	if err != nil {
		return err
	}

	ttl := c.ttlOrDefault()
	pipe := c.r.TxPipeline()
	pipe.Set(ctx, c.k.APIKeyMetaKey(keyHash), b, ttl)

	// 额外按 key_id 建一个映射，方便后续按 id 失效；没有则跳过。
	if cp.KeyID > 0 {
		pipe.Set(ctx, c.k.APIKeyMetaIDKey(cp.KeyID), b, ttl)
	}

	_, err = pipe.Exec(ctx)
	return err
}

func (c *APIKeyCache) DeleteByHash(ctx context.Context, keyHash string) error {
	if c == nil || c.r == nil || strings.TrimSpace(keyHash) == "" {
		return ErrInvalidArgument
	}
	keyHash = strings.TrimSpace(keyHash)
	return c.r.Del(ctx, c.k.APIKeyMetaKey(keyHash)).Err()
}

func (c *APIKeyCache) GetByID(ctx context.Context, keyID int64) (*APIKeyMeta, error) {
	if c == nil || c.r == nil || keyID <= 0 {
		return nil, ErrInvalidArgument
	}

	b, err := c.r.Get(ctx, c.k.APIKeyMetaIDKey(keyID)).Bytes()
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

func (c *APIKeyCache) DeleteByID(ctx context.Context, keyID int64) error {
	if c == nil || c.r == nil || keyID <= 0 {
		return ErrInvalidArgument
	}
	return c.r.Del(ctx, c.k.APIKeyMetaIDKey(keyID)).Err()
}

func (c *APIKeyCache) DeleteByHashAndID(ctx context.Context, keyHash string, keyID int64) error {
	if c == nil || c.r == nil || strings.TrimSpace(keyHash) == "" || keyID <= 0 {
		return ErrInvalidArgument
	}
	keyHash = strings.TrimSpace(keyHash)
	return c.r.Del(ctx, c.k.APIKeyMetaKey(keyHash), c.k.APIKeyMetaIDKey(keyID)).Err()
}

func (c *APIKeyCache) ttlOrDefault() time.Duration {
	if c.ttl > 0 {
		return c.ttl
	}
	return 60 * time.Second
}
