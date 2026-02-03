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
	TenantID int64
	Method   string
	Path     string
	Upstream string
	Enabled  *bool  // nil => default true
	MetaJSON string // "" => NULL（是否落 NULL 取决于 repo 实现）
}

type UpsertRouteReq struct {
	TenantID int64
	Method   string
	Path     string
	Upstream string
	Enabled  *bool  // nil => default true
	MetaJSON string // "" => NULL（是否落 NULL 取决于 repo 实现）
}

type ListRouteReq struct {
	TenantID int64
	Enabled  *bool
	Method   *string // 可选：筛 method
	PathLike string  // 可选：path LIKE（例如 "/api/%"）
	Limit    int
	Offset   int
}

// Patch：对齐 repo.RoutePatch（Upstream/Enabled/MetaJSON 可选）
type PatchRouteReq struct {
	ID       int64
	Upstream *string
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

	method := strings.TrimSpace(req.Method)
	path := strings.TrimSpace(req.Path)
	up := strings.TrimSpace(req.Upstream)
	if method == "" || path == "" || up == "" {
		return nil, repo.ErrInvalidArgument
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	meta := strings.TrimSpace(req.MetaJSON)

	r := &repo.Route{
		TenantID: req.TenantID,
		Method:   method,
		Path:     path,
		Upstream: up,
		Enabled:  enabled,
		MetaJSON: meta,
	}

	_, err := s.routes.Create(ctx, r)
	if err != nil {
		return nil, err
	}
	return r, nil
}

// Upsert：tenant+method+path 冲突则更新 upstream/enabled/meta_json（last-write-wins）
func (s *RouteService) Upsert(ctx context.Context, req UpsertRouteReq) (*repo.Route, error) {
	if s == nil || s.routes == nil {
		return nil, repo.ErrInvalidArgument
	}
	if req.TenantID <= 0 {
		return nil, repo.ErrInvalidArgument
	}

	method := strings.TrimSpace(req.Method)
	path := strings.TrimSpace(req.Path)
	up := strings.TrimSpace(req.Upstream)
	if method == "" || path == "" || up == "" {
		return nil, repo.ErrInvalidArgument
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	meta := strings.TrimSpace(req.MetaJSON)

	r := &repo.Route{
		TenantID: req.TenantID,
		Method:   method,
		Path:     path,
		Upstream: up,
		Enabled:  enabled,
		MetaJSON: meta,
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

func (s *RouteService) GetByUnique(ctx context.Context, tenantID int64, method, path string) (*repo.Route, error) {
	if s == nil || s.routes == nil || tenantID <= 0 {
		return nil, repo.ErrInvalidArgument
	}
	method = strings.TrimSpace(method)
	path = strings.TrimSpace(path)
	if method == "" || path == "" {
		return nil, repo.ErrInvalidArgument
	}
	return s.routes.GetByUnique(ctx, tenantID, method, path)
}

func (s *RouteService) List(ctx context.Context, req ListRouteReq) ([]repo.Route, int64, error) {
	if s == nil || s.routes == nil || req.TenantID <= 0 {
		return nil, 0, repo.ErrInvalidArgument
	}

	// method 指针也 trim 一下（避免 handler 传 " GET "）
	var methodPtr *string
	if req.Method != nil {
		m := strings.TrimSpace(*req.Method)
		if m != "" {
			methodPtr = &m
		}
	}

	q := repo.RouteListQuery{
		TenantID: req.TenantID,
		Enabled:  req.Enabled,
		Method:   methodPtr,
		PathLike: strings.TrimSpace(req.PathLike),
		Limit:    req.Limit,
		Offset:   req.Offset,
	}
	return s.routes.List(ctx, q)
}

// Patch：按 ID 更新（Upstream/Enabled/MetaJSON 任选）
// UpdateByID 不做乐观锁，last-write-wins。
func (s *RouteService) Patch(ctx context.Context, req PatchRouteReq) error {
	if s == nil || s.routes == nil || req.ID <= 0 {
		return repo.ErrInvalidArgument
	}

	var upPtr *string
	if req.Upstream != nil {
		up := strings.TrimSpace(*req.Upstream)
		if up == "" {
			return repo.ErrInvalidArgument
		}
		upPtr = &up
	}

	var metaPtr *string
	if req.MetaJSON != nil {
		m := strings.TrimSpace(*req.MetaJSON)
		// 注意：这里不把 "" 强行变 nil，避免与你 repo 的 NULL 语义冲突
		// 如果你希望 patch 传 "" 表示置空为 NULL，需要 repo.UpdateByID 支持 updates["meta_json"]=nil
		metaPtr = &m
	}

	patch := repo.RoutePatch{
		Upstream: upPtr,
		Enabled:  req.Enabled,
		MetaJSON: metaPtr,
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
