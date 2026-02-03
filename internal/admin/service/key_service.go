package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"api-gateway-platform/internal/repo"
)

// KeyService：admin 控制面 - API Key 管理业务（api_keys 表）
type KeyService struct {
	keys    repo.KeyRepository
	tenants repo.TenantRepository
}

func NewKeyService(keys repo.KeyRepository, tenants repo.TenantRepository) *KeyService {
	return &KeyService{keys: keys, tenants: tenants}
}

// ---------- Requests ----------

type CreateKeyReq struct {
	TenantID   int64
	Name       string
	Note       string
	MetaJSON   json.RawMessage
	ScopesJSON json.RawMessage
	ExpiresAt  *time.Time
}

type ListKeyReq struct {
	TenantID int64
	Keyword  string
	Status   *repo.APIKeyStatus
	Limit    int
	Offset   int
}

// PatchKeyReq：对齐 repo.KeyPatch（字段可选）
// ExpiresAt 语义：
// - Keep：不传（ExpiresAt=nil 且 ClearExpires=false）
// - Set：传 ExpiresAt!=nil
// - Clear：ClearExpires=true（置 NULL）
type PatchKeyReq struct {
	ID              int64
	ExpectedVersion int64

	Name       *string
	Note       *string
	Status     *repo.APIKeyStatus
	MetaJSON   *json.RawMessage
	ScopesJSON *json.RawMessage

	ExpiresAt    *time.Time
	ClearExpires bool
}

type RevokeKeyReq struct {
	ID              int64
	ExpectedVersion int64
	Reason          string // <=256
}

type DeleteKeyReq struct {
	ID              int64
	ExpectedVersion int64
}

// ---------- Methods ----------

// Create：创建 Key，返回（db记录 + rawKey）
// rawKey 只返回这一次（repo.generateAPIKeyV1 设计如此）
func (s *KeyService) Create(ctx context.Context, req CreateKeyReq) (*repo.APIKey, string, error) {
	if s == nil || s.keys == nil || s.tenants == nil {
		return nil, "", repo.ErrInvalidArgument
	}
	if req.TenantID <= 0 {
		return nil, "", repo.ErrInvalidArgument
	}

	// tenant 存在性校验（建议保留）
	if _, err := s.tenants.GetByID(ctx, req.TenantID); err != nil {
		return nil, "", err
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, "", repo.ErrInvalidArgument
	}

	id, rawKey, err := s.keys.Create(ctx, repo.KeyCreateReq{
		TenantID:   req.TenantID,
		Name:       req.Name,
		Note:       strings.TrimSpace(req.Note),
		MetaJSON:   req.MetaJSON,
		ScopesJSON: req.ScopesJSON,
		ExpiresAt:  req.ExpiresAt,
	})
	if err != nil {
		return nil, "", err
	}

	k, err := s.keys.Get(ctx, id)
	if err != nil {
		// 极少数情况下：创建成功但读取失败，把 rawKey 仍返回（方便你排障）
		return nil, rawKey, err
	}
	return k, rawKey, nil
}

func (s *KeyService) Get(ctx context.Context, id int64) (*repo.APIKey, error) {
	if s == nil || s.keys == nil || id <= 0 {
		return nil, repo.ErrInvalidArgument
	}
	return s.keys.Get(ctx, id)
}

func (s *KeyService) List(ctx context.Context, req ListKeyReq) ([]repo.APIKey, int64, error) {
	if s == nil || s.keys == nil {
		return nil, 0, repo.ErrInvalidArgument
	}
	if req.TenantID <= 0 {
		return nil, 0, repo.ErrInvalidArgument
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := req.Offset
	if offset < 0 {
		offset = 0
	}

	return s.keys.List(ctx, repo.KeyListQuery{
		TenantID: req.TenantID,
		Keyword:  strings.TrimSpace(req.Keyword),
		Status:   req.Status,
		Limit:    limit,
		Offset:   offset,
	})
}

// Patch：乐观锁更新（expectedVersion 必传）
func (s *KeyService) Patch(ctx context.Context, req PatchKeyReq) (newVersion int64, err error) {
	if s == nil || s.keys == nil {
		return 0, repo.ErrInvalidArgument
	}
	if req.ID <= 0 || req.ExpectedVersion <= 0 {
		return 0, repo.ErrInvalidArgument
	}

	patch := repo.KeyPatch{
		Name:       trimPtr(req.Name),
		Note:       trimPtr(req.Note),
		Status:     req.Status,
		MetaJSON:   req.MetaJSON,
		ScopesJSON: req.ScopesJSON,
		ExpiresAt:  nil, // 下面单独处理三态
	}

	// ExpiresAt 三态
	if req.ClearExpires {
		var nilTime *time.Time = nil
		patch.ExpiresAt = &nilTime
	} else if req.ExpiresAt != nil {
		t := req.ExpiresAt.UTC()
		tp := &t
		patch.ExpiresAt = &tp
	}

	return s.keys.Update(ctx, req.ID, req.ExpectedVersion, patch)
}

func (s *KeyService) Revoke(ctx context.Context, req RevokeKeyReq) (newVersion int64, err error) {
	if s == nil || s.keys == nil {
		return 0, repo.ErrInvalidArgument
	}
	if req.ID <= 0 || req.ExpectedVersion <= 0 {
		return 0, repo.ErrInvalidArgument
	}
	req.Reason = strings.TrimSpace(req.Reason)
	return s.keys.Revoke(ctx, req.ID, req.ExpectedVersion, req.Reason)
}

func (s *KeyService) Delete(ctx context.Context, req DeleteKeyReq) error {
	if s == nil || s.keys == nil {
		return repo.ErrInvalidArgument
	}
	if req.ID <= 0 || req.ExpectedVersion <= 0 {
		return repo.ErrInvalidArgument
	}
	return s.keys.Delete(ctx, req.ID, req.ExpectedVersion)
}

// ---------- Helpers (for handler mapping) ----------

func KeyIsNotFound(err error) bool { return errors.Is(err, repo.ErrNotFound) }
func KeyIsConflict(err error) bool { return errors.Is(err, repo.ErrConflict) }
func KeyIsBadReq(err error) bool   { return errors.Is(err, repo.ErrInvalidArgument) }

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	x := strings.TrimSpace(*s)
	return &x
}

// 需要时你也可以加：KeyStatus 校验（active/disabled/revoked）
// 我这里不强行限制：因为 repo 层已有 enum 约束，非法值会报错。
var _ = fmt.Sprintf
