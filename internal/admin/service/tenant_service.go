package service

import (
	"context"
	"errors"
	"strings"

	"api-gateway-platform/internal/repo"
)

type TenantService struct {
	tenants repo.TenantRepository
}

func NewTenantService(tenants repo.TenantRepository) *TenantService {
	return &TenantService{tenants: tenants}
}

// ---------- Requests ----------

type CreateTenantReq struct {
	Name        string
	Description string
	ExternalKey string
	Enabled     *bool
}

type UpdateTenantReq struct {
	ID          int64
	ExpectedVer int64
	Name        string
	Description string
	ExternalKey string
	Enabled     *bool
}

type ListTenantReq struct {
	Page     int
	PageSize int
	Keyword  string
	Enabled  *bool
}

func (s *TenantService) Create(ctx context.Context, req CreateTenantReq) (*repo.Tenant, error) {
	if s == nil || s.tenants == nil {
		return nil, repo.ErrInvalidArgument
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, repo.ErrInvalidArgument
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	t := &repo.Tenant{
		Name:        name,
		Description: req.Description,
		ExternalKey: req.ExternalKey,
		Enabled:     enabled,
	}

	_, err := s.tenants.Create(ctx, t)
	if err != nil {
		// repo 已经做了 duplicate -> ErrConflict 映射
		return nil, err
	}
	return t, nil
}

func (s *TenantService) Get(ctx context.Context, id int64) (*repo.Tenant, error) {
	if s == nil || s.tenants == nil || id <= 0 {
		return nil, repo.ErrInvalidArgument
	}
	return s.tenants.GetByID(ctx, id)
}

func (s *TenantService) GetByName(ctx context.Context, name string) (*repo.Tenant, error) {
	if s == nil || s.tenants == nil {
		return nil, repo.ErrInvalidArgument
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, repo.ErrInvalidArgument
	}
	return s.tenants.GetByName(ctx, name)
}

func (s *TenantService) List(ctx context.Context, req ListTenantReq) ([]repo.Tenant, int64, error) {
	if s == nil || s.tenants == nil {
		return nil, 0, repo.ErrInvalidArgument
	}

	// 这里也可以不做强校验，完全交给 repo.List 去归一化 page/pageSize
	q := repo.TenantListQuery{
		Page:     req.Page,
		PageSize: req.PageSize,
		Keyword:  req.Keyword,
		Enabled:  req.Enabled,
	}
	return s.tenants.List(ctx, q)
}

func (s *TenantService) Update(ctx context.Context, req UpdateTenantReq) (*repo.Tenant, error) {
	if s == nil || s.tenants == nil || req.ID <= 0 || req.ExpectedVer <= 0 {
		return nil, repo.ErrInvalidArgument
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, repo.ErrInvalidArgument
	}

	// 先拿一份当前数据（可选，但推荐）
	cur, err := s.tenants.GetByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	// 乐观锁：要求客户端传 ExpectedVer，且必须与 cur.Version 一致（可提前给更明确的错误）
	if cur.Version != req.ExpectedVer {
		return nil, repo.ErrConflict
	}

	cur.Name = name
	cur.Description = req.Description
	cur.ExternalKey = req.ExternalKey
	if req.Enabled != nil {
		cur.Enabled = *req.Enabled
	}

	_, err = s.tenants.Update(ctx, cur, req.ExpectedVer)
	if err != nil {
		return nil, err
	}
	return cur, nil
}

// Enable/Disable：Update 的语法糖（同样必须 expectedVersion）
func (s *TenantService) SetEnabled(ctx context.Context, id int64, expectedVersion int64, enabled bool) (*repo.Tenant, error) {
	if s == nil || s.tenants == nil || id <= 0 || expectedVersion <= 0 {
		return nil, repo.ErrInvalidArgument
	}

	cur, err := s.tenants.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if cur.Version != expectedVersion {
		return nil, repo.ErrConflict
	}

	cur.Enabled = enabled
	_, err = s.tenants.Update(ctx, cur, expectedVersion)
	if err != nil {
		return nil, err
	}
	return cur, nil
}

func (s *TenantService) Delete(ctx context.Context, id int64, expectedVersion int64) error {
	if s == nil || s.tenants == nil || id <= 0 || expectedVersion <= 0 {
		return repo.ErrInvalidArgument
	}
	return s.tenants.Delete(ctx, id, expectedVersion)
}

// ---------- Helpers ----------

// IsNotFound/IsConflict：给 handler 做 error mapping 用（可选）
func IsNotFound(err error) bool { return errors.Is(err, repo.ErrNotFound) }
func IsConflict(err error) bool { return errors.Is(err, repo.ErrConflict) }
func IsBadReq(err error) bool   { return errors.Is(err, repo.ErrInvalidArgument) }
