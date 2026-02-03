package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"api-gateway-platform/internal/repo"
)

// FeatureFlagService：admin 控制面 - 特性开关/灰度规则管理
type FeatureFlagService struct {
	repo repo.FeatureFlagRepository
}

func NewFeatureFlagService(r repo.FeatureFlagRepository) *FeatureFlagService {
	return &FeatureFlagService{repo: r}
}

// ---------- Requests ----------

type UpsertFeatureFlagReq struct {
	TenantID  int64
	Key       string
	Enabled   *bool   // nil => 不改（如果你希望 nil=>默认 false，可自行改）
	RulesJSON *string // nil => 不改；非 nil 且 "" => 置 NULL；非空 => 写入
}

type GetFeatureFlagReq struct {
	TenantID int64
	Key      string
}

type ListFeatureFlagReq struct {
	TenantID int64
	Keyword  string
	Enabled  *bool
	Limit    int
	Offset   int
}

type DeleteFeatureFlagReq struct {
	ID int64
}

// ---------- Methods ----------

// Upsert：存在则更新 enabled/rules_json；不存在则创建。
// 注意：repo.Upsert 需要你表上 UNIQUE(tenant_id, flag_key)。
func (s *FeatureFlagService) Upsert(ctx context.Context, req UpsertFeatureFlagReq) (*repo.FeatureFlag, error) {
	if s == nil || s.repo == nil {
		return nil, repo.ErrInvalidArgument
	}
	if req.TenantID <= 0 {
		return nil, repo.ErrInvalidArgument
	}
	key := normalizeFlagKey(req.Key)
	if key == "" {
		return nil, repo.ErrInvalidArgument
	}

	// 先读旧值（为了支持 “nil => 不改”）
	var cur *repo.FeatureFlag
	var err error
	cur, err = s.repo.Get(ctx, req.TenantID, key)
	if err != nil && !errors.Is(err, repo.ErrNotFound) {
		return nil, err
	}

	ff := &repo.FeatureFlag{
		TenantID: req.TenantID,
		Key:      key,
	}

	// enabled：nil => 不改；不存在记录时 nil => 默认 false（你也可以改默认 true）
	if req.Enabled != nil {
		ff.Enabled = *req.Enabled
	} else if cur != nil {
		ff.Enabled = cur.Enabled
	} else {
		ff.Enabled = false
	}

	// rules_json：nil => 不改；"" => NULL；非空 => 校验 JSON 后写入
	if req.RulesJSON != nil {
		rj := strings.TrimSpace(*req.RulesJSON)
		if rj == "" {
			ff.RulesJSON = "" // repo 里会转成 NULL
		} else {
			if !isValidJSON(rj) {
				return nil, repo.ErrInvalidArgument
			}
			ff.RulesJSON = rj
		}
	} else if cur != nil {
		ff.RulesJSON = cur.RulesJSON
	} else {
		ff.RulesJSON = ""
	}

	_, err = s.repo.Upsert(ctx, ff)
	if err != nil {
		return nil, err
	}
	return ff, nil
}

func (s *FeatureFlagService) Get(ctx context.Context, req GetFeatureFlagReq) (*repo.FeatureFlag, error) {
	if s == nil || s.repo == nil {
		return nil, repo.ErrInvalidArgument
	}
	if req.TenantID <= 0 {
		return nil, repo.ErrInvalidArgument
	}
	key := normalizeFlagKey(req.Key)
	if key == "" {
		return nil, repo.ErrInvalidArgument
	}
	return s.repo.Get(ctx, req.TenantID, key)
}

func (s *FeatureFlagService) List(ctx context.Context, req ListFeatureFlagReq) ([]repo.FeatureFlag, int64, error) {
	if s == nil || s.repo == nil {
		return nil, 0, repo.ErrInvalidArgument
	}
	if req.TenantID <= 0 {
		return nil, 0, repo.ErrInvalidArgument
	}

	q := repo.FeatureFlagListQuery{
		TenantID: req.TenantID,
		Keyword:  strings.TrimSpace(req.Keyword),
		Enabled:  req.Enabled,
		Limit:    req.Limit,
		Offset:   req.Offset,
	}
	return s.repo.List(ctx, q)
}

func (s *FeatureFlagService) Delete(ctx context.Context, req DeleteFeatureFlagReq) error {
	if s == nil || s.repo == nil || req.ID <= 0 {
		return repo.ErrInvalidArgument
	}
	return s.repo.Delete(ctx, req.ID)
}

// ---------- Helpers (for handler mapping) ----------

func FeatureFlagIsNotFound(err error) bool { return errors.Is(err, repo.ErrNotFound) }
func FeatureFlagIsConflict(err error) bool { return errors.Is(err, repo.ErrConflict) }
func FeatureFlagIsBadReq(err error) bool   { return errors.Is(err, repo.ErrInvalidArgument) }

// flag_key 统一规则：trim + 原样（可按你偏好改成 strings.ToLower）
func normalizeFlagKey(s string) string {
	return strings.TrimSpace(s)
}

func isValidJSON(raw string) bool {
	var v any
	return json.Unmarshal([]byte(raw), &v) == nil
}

// 如果你想在 service 层强制更新时间，这里给你留个钩子（repo 里已经会设置 UpdatedAt）：
var _ = time.Now
