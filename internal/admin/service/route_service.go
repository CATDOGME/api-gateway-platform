package service

import (
	"context"
	"errors"
	"strings"

	"api-gateway-platform/internal/repo"
)

// RouteService：admin 控制面 - 路由管理业务
// routes 表无 version 字段：UpdateByID/Upsert 都是 last-write-wins（并发写不可预测）
type RouteService struct {
	routes repo.RouteRepository
}

func NewRouteService(routes repo.RouteRepository) *RouteService {
	return &RouteService{routes: routes}
}

// ---------- Requests ----------

type CreateRouteReq struct {
	TenantID    int64
	Name        string
	Method      string
	PathPrefix  string
	UpstreamURL string

	QuotaWindow *string
	DailyQuota  *int64
	QPS         *int
	Burst       *int

	Enabled  *bool  // nil => default true
	MetaJSON string // "" => NULL（是否落 NULL 取决于 repo 实现）
}

type UpsertRouteReq struct {
	TenantID    int64
	Name        string
	Method      string
	PathPrefix  string
	UpstreamURL string

	QuotaWindow *string
	DailyQuota  *int64
	QPS         *int
	Burst       *int

	Enabled  *bool  // nil => default true
	MetaJSON string // "" => NULL（是否落 NULL 取决于 repo 实现）
}

type ListRouteReq struct {
	TenantID       int64
	Enabled        *bool
	Method         *string // 可选：筛 method
	PathPrefixLike string  // 可选：path_prefix LIKE（例如 "/api/%"）
	Limit          int
	Offset         int
}

// Patch：对齐 repo.RoutePatch
type PatchRouteReq struct {
	ID          int64
	Name        *string
	UpstreamURL *string

	QuotaWindow *string
	DailyQuota  *int64
	QPS         *int
	Burst       *int

	Enabled  *bool
	MetaJSON *string
}

// ---------- Methods ----------

func (s *RouteService) Create(ctx context.Context, req CreateRouteReq) (*repo.Route, error) {
	if s == nil || s.routes == nil {
		return nil, repo.ErrInvalidArgument
	}
	if req.TenantID <= 0 {
		return nil, repo.ErrInvalidArgument
	}

	name := strings.TrimSpace(req.Name)
	method := strings.TrimSpace(req.Method)
	pathPrefix := strings.TrimSpace(req.PathPrefix)
	upstreamURL := strings.TrimSpace(req.UpstreamURL)

	if name == "" || method == "" || pathPrefix == "" || upstreamURL == "" {
		return nil, repo.ErrInvalidArgument
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	meta := strings.TrimSpace(req.MetaJSON)

	r := &repo.Route{
		TenantID:    req.TenantID,
		Name:        name,
		Method:      method,
		PathPrefix:  pathPrefix,
		UpstreamURL: upstreamURL,
		QuotaWindow: req.QuotaWindow,
		DailyQuota:  req.DailyQuota,
		QPS:         req.QPS,
		Burst:       req.Burst,
		Enabled:     enabled,
		MetaJSON:    meta,
	}

	_, err := s.routes.Create(ctx, r)
	if err != nil {
		return nil, err
	}
	return r, nil
}

// Upsert：tenant+method+path_prefix 冲突则更新 name/upstream_url/quota_window/daily_quota/qps/burst/enabled/meta_json
func (s *RouteService) Upsert(ctx context.Context, req UpsertRouteReq) (*repo.Route, error) {
	if s == nil || s.routes == nil {
		return nil, repo.ErrInvalidArgument
	}
	if req.TenantID <= 0 {
		return nil, repo.ErrInvalidArgument
	}

	name := strings.TrimSpace(req.Name)
	method := strings.TrimSpace(req.Method)
	pathPrefix := strings.TrimSpace(req.PathPrefix)
	upstreamURL := strings.TrimSpace(req.UpstreamURL)

	if name == "" || method == "" || pathPrefix == "" || upstreamURL == "" {
		return nil, repo.ErrInvalidArgument
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	meta := strings.TrimSpace(req.MetaJSON)

	r := &repo.Route{
		TenantID:    req.TenantID,
		Name:        name,
		Method:      method,
		PathPrefix:  pathPrefix,
		UpstreamURL: upstreamURL,
		QuotaWindow: req.QuotaWindow,
		DailyQuota:  req.DailyQuota,
		QPS:         req.QPS,
		Burst:       req.Burst,
		Enabled:     enabled,
		MetaJSON:    meta,
	}

	_, err := s.routes.Upsert(ctx, r)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (s *RouteService) Get(ctx context.Context, id int64) (*repo.Route, error) {
	if s == nil || s.routes == nil || id <= 0 {
		return nil, repo.ErrInvalidArgument
	}
	return s.routes.Get(ctx, id)
}

func (s *RouteService) GetByUnique(ctx context.Context, tenantID int64, method, pathPrefix string) (*repo.Route, error) {
	if s == nil || s.routes == nil || tenantID <= 0 {
		return nil, repo.ErrInvalidArgument
	}
	method = strings.TrimSpace(method)
	pathPrefix = strings.TrimSpace(pathPrefix)
	if method == "" || pathPrefix == "" {
		return nil, repo.ErrInvalidArgument
	}
	return s.routes.GetByUnique(ctx, tenantID, method, pathPrefix)
}

func (s *RouteService) List(ctx context.Context, req ListRouteReq) ([]repo.Route, int64, error) {
	if s == nil || s.routes == nil || req.TenantID <= 0 {
		return nil, 0, repo.ErrInvalidArgument
	}

	var methodPtr *string
	if req.Method != nil {
		m := strings.TrimSpace(*req.Method)
		if m != "" {
			methodPtr = &m
		}
	}

	q := repo.RouteListQuery{
		TenantID:       req.TenantID,
		Enabled:        req.Enabled,
		Method:         methodPtr,
		PathPrefixLike: strings.TrimSpace(req.PathPrefixLike),
		Limit:          req.Limit,
		Offset:         req.Offset,
	}
	return s.routes.List(ctx, q)
}

// Patch：按 ID 更新
// UpdateByID 不做乐观锁，last-write-wins。
func (s *RouteService) Patch(ctx context.Context, req PatchRouteReq) error {
	if s == nil || s.routes == nil || req.ID <= 0 {
		return repo.ErrInvalidArgument
	}

	var namePtr *string
	if req.Name != nil {
		v := strings.TrimSpace(*req.Name)
		if v == "" {
			return repo.ErrInvalidArgument
		}
		namePtr = &v
	}

	var upstreamURLPtr *string
	if req.UpstreamURL != nil {
		v := strings.TrimSpace(*req.UpstreamURL)
		if v == "" {
			return repo.ErrInvalidArgument
		}
		upstreamURLPtr = &v
	}

	var quotaWindowPtr *string
	if req.QuotaWindow != nil {
		v := strings.TrimSpace(*req.QuotaWindow)
		quotaWindowPtr = &v
	}

	var metaPtr *string
	if req.MetaJSON != nil {
		m := strings.TrimSpace(*req.MetaJSON)
		metaPtr = &m
	}

	patch := repo.RoutePatch{
		Name:        namePtr,
		UpstreamURL: upstreamURLPtr,
		QuotaWindow: quotaWindowPtr,
		DailyQuota:  req.DailyQuota,
		QPS:         req.QPS,
		Burst:       req.Burst,
		Enabled:     req.Enabled,
		MetaJSON:    metaPtr,
	}
	return s.routes.UpdateByID(ctx, req.ID, patch)
}

func (s *RouteService) SetEnabled(ctx context.Context, id int64, enabled bool) error {
	if s == nil || s.routes == nil || id <= 0 {
		return repo.ErrInvalidArgument
	}
	return s.routes.UpdateByID(ctx, id, repo.RoutePatch{Enabled: &enabled})
}

func (s *RouteService) Delete(ctx context.Context, id int64) error {
	if s == nil || s.routes == nil || id <= 0 {
		return repo.ErrInvalidArgument
	}
	return s.routes.Delete(ctx, id)
}

// ---------- Helpers (for handler mapping) ----------

func RouteIsNotFound(err error) bool { return errors.Is(err, repo.ErrNotFound) }
func RouteIsConflict(err error) bool { return errors.Is(err, repo.ErrConflict) }
func RouteIsBadReq(err error) bool   { return errors.Is(err, repo.ErrInvalidArgument) }
