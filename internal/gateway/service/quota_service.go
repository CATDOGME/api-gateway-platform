package service

import (
	"context"
	"net/http"
	"strings"
	"time"

	"api-gateway-platform/internal/cache"
	"api-gateway-platform/internal/repo"

	"go.uber.org/zap"
)

type QuotaService struct {
	routes RouteLookupService
	keys   repo.KeyRepository
	keyc   *cache.APIKeyCache
	quota  *cache.QuotaWindow
	lg     *zap.Logger
}

func NewQuotaService(
	routes RouteLookupService,
	keys repo.KeyRepository,
	keyCache *cache.APIKeyCache,
	quota *cache.QuotaWindow,
	lg *zap.Logger,
) *QuotaService {
	return &QuotaService{
		routes: routes,
		keys:   keys,
		keyc:   keyCache,
		quota:  quota,
		lg:     loggerOrNop(lg),
	}
}

// Consume implements middleware.QuotaService.
func (s *QuotaService) Consume(ctx context.Context, tenantID int64, apiKey string, routeID int64) (bool, int64, time.Duration, error) {
	if s == nil || s.routes == nil || s.keys == nil || s.quota == nil {
		return false, 0, 0, newSvcError(http.StatusServiceUnavailable, "quota_unavailable", "quota dependency unavailable", nil)
	}
	if tenantID <= 0 || routeID <= 0 {
		return false, 0, 0, newSvcError(http.StatusBadRequest, "bad_request", "invalid quota args", nil)
	}

	r, err := s.routes.GetByID(ctx, routeID)
	if err != nil {
		return false, 0, 0, err
	}
	if r == nil || !r.Enabled {
		return false, 0, 0, newSvcError(http.StatusNotFound, "route_not_found", "route not found", nil)
	}

	// 未配置 quota => 放行
	if r.QuotaWindow == nil || r.DailyQuota == nil || strings.TrimSpace(*r.QuotaWindow) == "" || *r.DailyQuota <= 0 {
		return true, -1, 0, nil
	}

	keyID, _, err := resolveKeyFromRaw(ctx, apiKey, s.keys, s.keyc)
	if err != nil {
		return false, 0, 0, err
	}

	allowed, remaining, resetAfterMS, err := s.quota.Consume(ctx, tenantID, routeID, keyID, *r.QuotaWindow, *r.DailyQuota, 1)
	if err != nil {
		return false, 0, 0, newSvcError(http.StatusServiceUnavailable, "quota_unavailable", "quota lua failed", err)
	}

	return allowed, remaining, time.Duration(resetAfterMS) * time.Millisecond, nil
}
