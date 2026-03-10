package service

import (
	"context"
	"net/http"
	"time"

	"api-gateway-platform/internal/cache"
	"api-gateway-platform/internal/repo"

	"go.uber.org/zap"
)

type RateLimitService struct {
	routes  RouteLookupService
	keys    repo.KeyRepository
	keyc    *cache.APIKeyCache
	limiter *cache.TokenBucketLimiter
	lg      *zap.Logger
}

func NewRateLimitService(
	routes RouteLookupService,
	keys repo.KeyRepository,
	keyCache *cache.APIKeyCache,
	limiter *cache.TokenBucketLimiter,
	lg *zap.Logger,
) *RateLimitService {
	return &RateLimitService{
		routes:  routes,
		keys:    keys,
		keyc:    keyCache,
		limiter: limiter,
		lg:      loggerOrNop(lg),
	}
}

// Allow implements middleware.RateLimitService.
func (s *RateLimitService) Allow(ctx context.Context, tenantID int64, apiKey string, routeID int64) (bool, int64, time.Duration, error) {
	if s == nil || s.routes == nil || s.keys == nil || s.limiter == nil {
		return false, 0, 0, newSvcError(http.StatusServiceUnavailable, "ratelimit_unavailable", "ratelimit dependency unavailable", nil)
	}
	if tenantID <= 0 || routeID <= 0 {
		return false, 0, 0, newSvcError(http.StatusBadRequest, "bad_request", "invalid rate limit args", nil)
	}

	r, err := s.routes.GetByID(ctx, routeID)
	if err != nil {
		return false, 0, 0, err
	}
	if r == nil || !r.Enabled {
		return false, 0, 0, newSvcError(http.StatusNotFound, "route_not_found", "route not found", nil)
	}

	// 未配置限流 => 放行
	if r.QPS == nil || r.Burst == nil || *r.QPS <= 0 || *r.Burst <= 0 {
		return true, -1, 0, nil
	}

	keyID, _, err := resolveKeyFromRaw(ctx, apiKey, s.keys, s.keyc)
	if err != nil {
		return false, 0, 0, err
	}

	allowed, remaining, retryAfterMS, err := s.limiter.Allow(ctx, tenantID, routeID, keyID, *r.QPS, *r.Burst)
	if err != nil {
		return false, 0, 0, newSvcError(http.StatusServiceUnavailable, "ratelimit_unavailable", "ratelimit lua failed", err)
	}

	return allowed, remaining, time.Duration(retryAfterMS) * time.Millisecond, nil
}
