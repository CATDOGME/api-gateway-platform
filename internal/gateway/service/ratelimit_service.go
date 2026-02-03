package service

import (
	"context"
	"time"
)

type RateLimitInput struct {
	TenantID int64
	KeyID    int64
	RouteID  int64
}

type RateLimitResult struct {
	Allowed      bool
	Remaining    int64
	RetryAfterMS int64
}

// RateLimitService：分布式限流。
type RateLimitService interface {
	Allow(ctx context.Context, in RateLimitInput) (bool, *RateLimitResult, error)
}

// TokenBucketLimiter：适配 internal/cache 的 Lua limiter（避免硬依赖）。
type TokenBucketLimiter interface {
	Allow(ctx context.Context, tenantID, routeID, keyID int64, qps, burst int) (allowed bool, remaining int64, retryAfterMS int64, err error)
}

type DefaultRateLimitService struct {
	limiter TokenBucketLimiter

	defaultQPS   int
	defaultBurst int
	degradeOpen  bool // redis 错误是否放行
}

func NewRateLimitService(limiter TokenBucketLimiter, qps, burst int, degradeOpen bool) *DefaultRateLimitService {
	if qps <= 0 {
		qps = 100
	}
	if burst <= 0 {
		burst = 200
	}
	return &DefaultRateLimitService{
		limiter:      limiter,
		defaultQPS:   qps,
		defaultBurst: burst,
		degradeOpen:  degradeOpen,
	}
}

func (s *DefaultRateLimitService) Allow(ctx context.Context, in RateLimitInput) (bool, *RateLimitResult, error) {
	if s == nil || s.limiter == nil {
		return true, &RateLimitResult{Allowed: true}, nil
	}

	allowed, remaining, retryAfterMS, err := s.limiter.Allow(ctx, in.TenantID, in.RouteID, in.KeyID, s.defaultQPS, s.defaultBurst)
	if err != nil {
		if s.degradeOpen {
			return true, &RateLimitResult{Allowed: true}, nil
		}
		return false, nil, err
	}

	return allowed, &RateLimitResult{
		Allowed:      allowed,
		Remaining:    remaining,
		RetryAfterMS: retryAfterMS,
	}, nil
}

// 预留：你后续可以按 route 维度覆盖 qps/burst，不改签名。
var _ = time.Second
