package service

import (
	"context"
	"errors"
	"net/http"

	"api-gateway-platform/internal/repo"

	"go.uber.org/zap"
)

type RouteService struct {
	routes repo.RouteRepository
	lg     *zap.Logger
}

func NewRouteService(routes repo.RouteRepository, lg *zap.Logger) *RouteService {
	return &RouteService{
		routes: routes,
		lg:     loggerOrNop(lg),
	}
}

func (s *RouteService) GetByID(ctx context.Context, routeID int64) (*repo.Route, error) {
	if s == nil || s.routes == nil {
		return nil, newSvcError(http.StatusServiceUnavailable, "route_unavailable", "route dependency unavailable", nil)
	}
	if routeID <= 0 {
		return nil, newSvcError(http.StatusBadRequest, "bad_request", "invalid route id", nil)
	}

	r, err := s.routes.Get(ctx, routeID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, newSvcError(http.StatusNotFound, "route_not_found", "route not found", err)
		}
		return nil, newSvcError(http.StatusServiceUnavailable, "route_unavailable", "route lookup failed", err)
	}
	if r == nil || !r.Enabled {
		return nil, newSvcError(http.StatusNotFound, "route_not_found", "route not found", nil)
	}
	return r, nil
}

// Match：按 tenant + method + path 做最长前缀匹配。
func (s *RouteService) Match(ctx context.Context, tenantID int64, method, path string) (*repo.Route, error) {
	if s == nil || s.routes == nil {
		return nil, newSvcError(http.StatusServiceUnavailable, "route_unavailable", "route dependency unavailable", nil)
	}
	if tenantID <= 0 {
		return nil, newSvcError(http.StatusBadRequest, "bad_request", "invalid tenant id", nil)
	}

	method = normalizeMethod(method)
	path = normalizePath(path)

	enabled := true
	q := repo.RouteListQuery{
		TenantID: tenantID,
		Method:   &method,
		Enabled:  &enabled,
		Limit:    500,
		Offset:   0,
	}

	routes, _, err := s.routes.List(ctx, q)
	if err != nil {
		return nil, newSvcError(http.StatusServiceUnavailable, "route_unavailable", "route list failed", err)
	}

	best := chooseLongestPrefix(path, routes)
	if best == nil {
		return nil, newSvcError(http.StatusNotFound, "route_not_found", "route not found", nil)
	}
	if !best.Enabled {
		return nil, newSvcError(http.StatusNotFound, "route_not_found", "route not found", nil)
	}
	return best, nil
}
