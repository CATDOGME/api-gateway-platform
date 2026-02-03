package service

import (
	"context"
	"errors"
	"time"
)

type ACLInput struct {
	TenantID int64
	KeyID    int64
	RouteID  int64
	Method   string
	Path     string
}

// ACLService：判断是否允许访问。
type ACLService interface {
	Allow(ctx context.Context, in ACLInput) (bool, error)
}

// ACLLoader：回源加载 ACL（MySQL）。
type ACLLoader interface {
	LoadACL(ctx context.Context, tenantID, keyID int64) (*ACLPolicy, error)
}

// ACLCache：缓存接口（避免硬依赖）。
type ACLCache interface {
	Get(ctx context.Context, tenantID, keyID int64) (*ACLPolicy, error)
	Set(ctx context.Context, tenantID, keyID int64, p *ACLPolicy, ttl time.Duration) error
}

type ACLRule struct {
	Method string
	Prefix string
	Allow  bool
}

type ACLPolicy struct {
	UpdatedAt time.Time
	Rules     []ACLRule
}

type DefaultACLService struct {
	cache  ACLCache
	loader ACLLoader
	ttl    time.Duration
}

func NewACLService(cache ACLCache, loader ACLLoader, ttl time.Duration) *DefaultACLService {
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	return &DefaultACLService{cache: cache, loader: loader, ttl: ttl}
}

func (s *DefaultACLService) Allow(ctx context.Context, in ACLInput) (bool, error) {
	// 没配置 ACL：默认放行（上层可决定是否启用 ACLService）
	if s == nil {
		return true, nil
	}
	if in.TenantID <= 0 {
		return false, errors.New("missing tenant")
	}

	// cache
	if s.cache != nil {
		if p, err := s.cache.Get(ctx, in.TenantID, in.KeyID); err == nil && p != nil {
			return evalACL(p, in.Method, in.Path), nil
		}
	}

	// load
	if s.loader == nil {
		return true, errors.New("acl loader not configured")
	}
	p, err := s.loader.LoadACL(ctx, in.TenantID, in.KeyID)

	if err != nil {
		return false, err
	}
	if p == nil {
		// 无规则：默认拒绝更安全（也可改为默认放行）
		return false, nil
	}
	if s.cache != nil {
		_ = s.cache.Set(ctx, in.TenantID, in.KeyID, p, s.ttl)
	}
	return evalACL(p, in.Method, in.Path), nil
}

func evalACL(p *ACLPolicy, method, path string) bool {
	// 最小匹配：method + prefix
	for _, r := range p.Rules {
		if r.Method != "" && r.Method != method {
			continue
		}
		if r.Prefix != "" && len(path) >= len(r.Prefix) && path[:len(r.Prefix)] == r.Prefix {
			return r.Allow
		}
	}
	// 默认 deny（更安全）
	return false
}
