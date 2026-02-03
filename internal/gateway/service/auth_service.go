package service

import (
	"context"
	"errors"
	"time"
)

// AuthResult：鉴权结果（最小字段集）。
type AuthResult struct {
	TenantID int64
	KeyID    int64
	Status   string // active/revoked/disabled
	Name     string
}

// AuthService：网关鉴权（apikey / jwt 等）
type AuthService interface {
	Authenticate(ctx context.Context, apiKey string) (*AuthResult, error)
}

// APIKeyLoader：回源加载 key 元信息（MySQL）。
// 后续由 repo 实现，不改接口。
type APIKeyLoader interface {
	LoadByRawKey(ctx context.Context, rawAPIKey string) (*AuthResult, error)
}

// APIKeyCache：缓存接口（避免硬依赖 internal/cache；后续可用适配器包一层）。
type APIKeyCache interface {
	Get(ctx context.Context, apiKey string) (*AuthResult, error)
	Set(ctx context.Context, apiKey string, res *AuthResult, ttl time.Duration) error
}

type APIKeyAuthService struct {
	cache   APIKeyCache
	loader  APIKeyLoader
	ttl     time.Duration
	timeout time.Duration
}

func NewAPIKeyAuthService(cache APIKeyCache, loader APIKeyLoader, cacheTTL, dbTimeout time.Duration) *APIKeyAuthService {
	if cacheTTL <= 0 {
		cacheTTL = 60 * time.Second
	}
	if dbTimeout <= 0 {
		dbTimeout = 300 * time.Millisecond
	}
	return &APIKeyAuthService{
		cache:   cache,
		loader:  loader,
		ttl:     cacheTTL,
		timeout: dbTimeout,
	}
}

func (s *APIKeyAuthService) Authenticate(ctx context.Context, apiKey string) (*AuthResult, error) {
	if apiKey == "" {
		return nil, errors.New("empty apikey")
	}

	// 1) cache
	if s.cache != nil {
		if v, err := s.cache.Get(ctx, apiKey); err == nil && v != nil {
			return v, nil
		}
	}

	// 2) load from DB
	if s.loader == nil {
		return nil, errors.New("apikey loader not configured")
	}

	// v0：不强制 ctx timeout（你后续可以在这里用 context.WithTimeout）
	res, err := s.loader.LoadByRawKey(ctx, apiKey)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, errors.New("not found")
	}

	// 3) fill cache
	if s.cache != nil {
		_ = s.cache.Set(ctx, apiKey, res, s.ttl)
	}
	return res, nil
}
