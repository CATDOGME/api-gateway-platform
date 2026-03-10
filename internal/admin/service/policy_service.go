package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"api-gateway-platform/internal/repo"
)

type PolicySnapshotPublisher interface {
	PublishAndGetSnapshot(ctx context.Context, tenantID int64, version int64) (snapID int64, raw []byte, blobHash string, err error)
}

// ============= inputs =============

type ACLRuleInput struct {
	Method string
	Path   string
	Allow  bool
}

type UpsertACLInput struct {
	TenantID int64
	KeyID    int64 // 0 tenant default; >0 key-specific
	Rules    []ACLRuleInput
}

// ============= service =============

type PolicyService struct {
	policyRepo      repo.PolicyRepository
	aclRepo         repo.ACLRepository
	tenantRepo      repo.TenantRepository
	keyRepo         repo.KeyRepository
	routeRepo       repo.RouteRepository
	featureFlagRepo repo.FeatureFlagRepository
}

func NewPolicyService(
	policyRepo repo.PolicyRepository,
	aclRepo repo.ACLRepository,
	tenantRepo repo.TenantRepository,
	keyRepo repo.KeyRepository,
	routeRepo repo.RouteRepository,
	featureFlagRepo repo.FeatureFlagRepository,
) *PolicyService {
	return &PolicyService{
		policyRepo:      policyRepo,
		aclRepo:         aclRepo,
		tenantRepo:      tenantRepo,
		keyRepo:         keyRepo,
		routeRepo:       routeRepo,
		featureFlagRepo: featureFlagRepo,
	}
}

// UpsertACL：批量 upsert。
// 说明：
// 1. 先做输入去重，避免同一批里重复 method+path 导致 version 多次递增。
// 2. last-write-wins：同一批内若重复，最后一条覆盖前面。
// 3. 这里仍然不是 DB 事务性的“全成全败”；若你后面想强一致，再把 repo 层改成显式事务。
func (s *PolicyService) UpsertACL(ctx context.Context, in UpsertACLInput) error {
	if s == nil || s.aclRepo == nil || s.tenantRepo == nil {
		return fmt.Errorf("policy service not configured")
	}
	if in.TenantID <= 0 || in.KeyID < 0 || len(in.Rules) == 0 {
		return repo.ErrInvalidArgument
	}

	// tenant 存在性
	if _, err := s.tenantRepo.GetByID(ctx, in.TenantID); err != nil {
		return err
	}

	// key 存在性 + tenant 归属校验
	if in.KeyID > 0 {
		if s.keyRepo == nil {
			return fmt.Errorf("policy service not configured: keyRepo is nil")
		}
		k, err := s.keyRepo.Get(ctx, in.KeyID)
		if err != nil {
			return err
		}
		if k.TenantID != in.TenantID {
			return repo.ErrInvalidArgument
		}
	}

	// 去重：同一批内 method+path 重复时，最后一条覆盖前面
	type dedupItem struct {
		method string
		path   string
		allow  bool
	}
	dedup := make(map[string]dedupItem, len(in.Rules))
	order := make([]string, 0, len(in.Rules))

	for _, rr := range in.Rules {
		method := strings.ToUpper(strings.TrimSpace(rr.Method))
		path := strings.TrimSpace(rr.Path)
		if method == "" || path == "" {
			return repo.ErrInvalidArgument
		}

		k := method + "\x00" + path
		if _, ok := dedup[k]; !ok {
			order = append(order, k)
		}
		dedup[k] = dedupItem{
			method: method,
			path:   path,
			allow:  rr.Allow,
		}
	}

	for _, k := range order {
		item := dedup[k]
		_, err := s.aclRepo.Upsert(ctx, &repo.ACLRule{
			TenantID: in.TenantID,
			KeyID:    in.KeyID,
			Method:   item.method,
			Path:     item.path,
			Allow:    item.allow,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *PolicyService) ListACL(ctx context.Context, tenantID int64, keyID int64, limit, offset int) ([]repo.ACLRule, error) {
	if s == nil || s.aclRepo == nil {
		return nil, fmt.Errorf("policy service not configured")
	}
	if tenantID <= 0 || keyID < 0 {
		return nil, repo.ErrInvalidArgument
	}

	if keyID == 0 {
		return s.aclRepo.ListByTenant(ctx, tenantID, limit, offset)
	}

	if s.keyRepo != nil {
		k, err := s.keyRepo.Get(ctx, keyID)
		if err != nil {
			return nil, err
		}
		if k.TenantID != tenantID {
			return nil, repo.ErrInvalidArgument
		}
	}

	return s.aclRepo.ListByKey(ctx, keyID, limit, offset)
}

// PublishAndGetSnapshot：全量构建 -> 写 policy_snapshots -> 返回 raw + hash
func (s *PolicyService) PublishAndGetSnapshot(ctx context.Context, tenantID int64, version int64) (int64, []byte, string, error) {
	if s == nil ||
		s.policyRepo == nil ||
		s.tenantRepo == nil ||
		s.keyRepo == nil ||
		s.routeRepo == nil ||
		s.aclRepo == nil ||
		s.featureFlagRepo == nil {
		return 0, nil, "", fmt.Errorf("policy service not configured")
	}
	if tenantID <= 0 || version <= 0 {
		return 0, nil, "", repo.ErrInvalidArgument
	}

	// tenant 校验
	if _, err := s.tenantRepo.GetByID(ctx, tenantID); err != nil {
		return 0, nil, "", err
	}

	// 1) keys
	keys, err := s.listAllKeys(ctx, tenantID)
	if err != nil {
		return 0, nil, "", err
	}

	// 2) routes
	routes, err := s.listAllRoutes(ctx, tenantID)
	if err != nil {
		return 0, nil, "", err
	}

	// 3) ACL
	tenantACL, keyACL, err := s.listAndBucketACL(ctx, tenantID)
	if err != nil {
		return 0, nil, "", err
	}

	// 4) feature flags
	flags, err := s.listAllFeatureFlags(ctx, tenantID)
	if err != nil {
		return 0, nil, "", err
	}

	// 5) 组装 snapshot（顺序稳定：便于 diff/hash）
	publishedAt := time.Now().UTC()

	type snapshot struct {
		TenantID     int64                       `json:"tenant_id"`
		Version      int64                       `json:"version"`
		PublishedAt  time.Time                   `json:"published_at"`
		Keys         []SnapshotKey               `json:"keys"`
		Routes       []SnapshotRoute             `json:"routes"`
		TenantACL    []SnapshotACLRule           `json:"tenant_acl"`
		KeyACL       map[int64][]SnapshotACLRule `json:"key_acl"`
		FeatureFlags []SnapshotFeatureFlag       `json:"feature_flags"`
	}

	ss := snapshot{
		TenantID:     tenantID,
		Version:      version,
		PublishedAt:  publishedAt,
		Keys:         keys,
		Routes:       routes,
		TenantACL:    tenantACL,
		KeyACL:       keyACL,
		FeatureFlags: flags,
	}

	raw, err := json.Marshal(ss)
	if err != nil {
		return 0, nil, "", fmt.Errorf("marshal snapshot: %w", err)
	}

	// 6) 写 MySQL 快照
	snapID, err := s.policyRepo.SaveSnapshot(ctx, tenantID, version, string(raw))
	if err != nil {
		return 0, nil, "", err
	}

	// 7) 直接读回 repo 已计算好的 blob_hash，避免 service 重复算 hash
	pol, err := s.policyRepo.GetByVersion(ctx, tenantID, version)
	if err != nil {
		return 0, nil, "", err
	}

	return snapID, raw, pol.BlobHash, nil
}

// ============= snapshot types =============

type SnapshotKey struct {
	ID       int64             `json:"id"`
	TenantID int64             `json:"tenant_id"`
	Name     string            `json:"name"`
	Status   repo.APIKeyStatus `json:"status"`

	KeyHash   string `json:"key_hash"`
	KeyPrefix string `json:"key_prefix"`
	HashAlgo  string `json:"hash_algo"`

	MetaJSON   json.RawMessage `json:"meta_json,omitempty"`
	ScopesJSON json.RawMessage `json:"scopes_json,omitempty"`

	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	RevokedAt     *time.Time `json:"revoked_at,omitempty"`
	RevokedReason string     `json:"revoked_reason,omitempty"`

	Version   int64     `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SnapshotRoute struct {
	ID       int64  `json:"id"`
	TenantID int64  `json:"tenant_id"`
	Name     string `json:"name"`
	Method   string `json:"method"`
	Path     string `json:"path"`
	Upstream string `json:"upstream"`

	QuotaWindow *string `json:"quota_window,omitempty"`
	DailyQuota  *int64  `json:"daily_quota,omitempty"`
	QPS         *int    `json:"qps,omitempty"`
	Burst       *int    `json:"burst,omitempty"`

	Enabled  bool            `json:"enabled"`
	MetaJSON json.RawMessage `json:"meta_json,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SnapshotACLRule struct {
	ID       int64  `json:"id"`
	TenantID int64  `json:"tenant_id"`
	KeyID    int64  `json:"key_id"`
	Method   string `json:"method"`
	Path     string `json:"path"`
	Allow    bool   `json:"allow"`
	Version  int64  `json:"version"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SnapshotFeatureFlag struct {
	ID        int64           `json:"id"`
	TenantID  int64           `json:"tenant_id"`
	Key       string          `json:"key"`
	Enabled   bool            `json:"enabled"`
	RulesJSON json.RawMessage `json:"rules_json,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// ============= helpers =============

func (s *PolicyService) listAllKeys(ctx context.Context, tenantID int64) ([]SnapshotKey, error) {
	const pageSize = 200

	out := make([]SnapshotKey, 0, 256)
	offset := 0

	for {
		keys, total, err := s.keyRepo.List(ctx, repo.KeyListQuery{
			TenantID: tenantID,
			Limit:    pageSize,
			Offset:   offset,
		})
		if err != nil {
			return nil, fmt.Errorf("list keys: %w", err)
		}

		for _, k := range keys {
			out = append(out, SnapshotKey{
				ID:            k.ID,
				TenantID:      k.TenantID,
				Name:          k.Name,
				Status:        k.Status,
				KeyHash:       k.KeyHash,
				KeyPrefix:     k.KeyPrefix,
				HashAlgo:      k.HashAlgo,
				MetaJSON:      k.MetaJSON,
				ScopesJSON:    k.ScopesJSON,
				ExpiresAt:     k.ExpiresAt,
				RevokedAt:     k.RevokedAt,
				RevokedReason: k.RevokedReason,
				Version:       k.Version,
				CreatedAt:     k.CreatedAt,
				UpdatedAt:     k.UpdatedAt,
			})
		}

		offset += len(keys)
		if len(keys) == 0 || int64(offset) >= total || len(keys) < pageSize {
			break
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *PolicyService) listAllRoutes(ctx context.Context, tenantID int64) ([]SnapshotRoute, error) {
	const pageSize = 200

	out := make([]SnapshotRoute, 0, 256)
	offset := 0

	for {
		rs, total, err := s.routeRepo.List(ctx, repo.RouteListQuery{
			TenantID: tenantID,
			Limit:    pageSize,
			Offset:   offset,
		})
		if err != nil {
			return nil, fmt.Errorf("list routes: %w", err)
		}

		for _, r := range rs {
			var meta json.RawMessage
			if strings.TrimSpace(r.MetaJSON) != "" {
				meta = json.RawMessage([]byte(r.MetaJSON))
			}

			out = append(out, SnapshotRoute{
				ID:          r.ID,
				TenantID:    r.TenantID,
				Name:        r.Name,
				Method:      r.Method,
				Path:        r.PathPrefix,
				Upstream:    r.UpstreamURL,
				QuotaWindow: r.QuotaWindow,
				DailyQuota:  r.DailyQuota,
				QPS:         r.QPS,
				Burst:       r.Burst,
				Enabled:     r.Enabled,
				MetaJSON:    meta,
				CreatedAt:   r.CreatedAt,
				UpdatedAt:   r.UpdatedAt,
			})
		}

		offset += len(rs)
		if len(rs) == 0 || int64(offset) >= total || len(rs) < pageSize {
			break
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Method != out[j].Method {
			return out[i].Method < out[j].Method
		}
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].ID < out[j].ID
	})

	return out, nil
}

func (s *PolicyService) listAndBucketACL(ctx context.Context, tenantID int64) ([]SnapshotACLRule, map[int64][]SnapshotACLRule, error) {
	const pageSize = 1000

	tenantACL := make([]SnapshotACLRule, 0, 64)
	keyACL := make(map[int64][]SnapshotACLRule, 128)

	offset := 0
	for {
		rules, err := s.aclRepo.ListAllByTenant(ctx, tenantID, pageSize, offset)
		if err != nil {
			return nil, nil, fmt.Errorf("list all acl: %w", err)
		}

		for _, r := range rules {
			item := SnapshotACLRule{
				ID:        r.ID,
				TenantID:  r.TenantID,
				KeyID:     r.KeyID,
				Method:    r.Method,
				Path:      r.Path,
				Allow:     r.Allow,
				Version:   r.Version,
				CreatedAt: r.CreatedAt,
				UpdatedAt: r.UpdatedAt,
			}

			if r.KeyID == 0 {
				tenantACL = append(tenantACL, item)
			} else {
				keyACL[r.KeyID] = append(keyACL[r.KeyID], item)
			}
		}

		offset += len(rules)
		if len(rules) == 0 || len(rules) < pageSize {
			break
		}
	}

	sort.Slice(tenantACL, func(i, j int) bool {
		if tenantACL[i].Method != tenantACL[j].Method {
			return tenantACL[i].Method < tenantACL[j].Method
		}
		if tenantACL[i].Path != tenantACL[j].Path {
			return tenantACL[i].Path < tenantACL[j].Path
		}
		return tenantACL[i].ID < tenantACL[j].ID
	})

	for keyID := range keyACL {
		sort.Slice(keyACL[keyID], func(i, j int) bool {
			if keyACL[keyID][i].Method != keyACL[keyID][j].Method {
				return keyACL[keyID][i].Method < keyACL[keyID][j].Method
			}
			if keyACL[keyID][i].Path != keyACL[keyID][j].Path {
				return keyACL[keyID][i].Path < keyACL[keyID][j].Path
			}
			return keyACL[keyID][i].ID < keyACL[keyID][j].ID
		})
	}

	return tenantACL, keyACL, nil
}

func (s *PolicyService) listAllFeatureFlags(ctx context.Context, tenantID int64) ([]SnapshotFeatureFlag, error) {
	const pageSize = 200

	out := make([]SnapshotFeatureFlag, 0, 64)
	offset := 0

	for {
		flags, total, err := s.featureFlagRepo.List(ctx, repo.FeatureFlagListQuery{
			TenantID: tenantID,
			Limit:    pageSize,
			Offset:   offset,
		})
		if err != nil {
			return nil, fmt.Errorf("list feature flags: %w", err)
		}

		for _, f := range flags {
			var rules json.RawMessage
			if strings.TrimSpace(f.RulesJSON) != "" {
				rules = json.RawMessage([]byte(f.RulesJSON))
			}

			out = append(out, SnapshotFeatureFlag{
				ID:        f.ID,
				TenantID:  f.TenantID,
				Key:       f.Key,
				Enabled:   f.Enabled,
				RulesJSON: rules,
				CreatedAt: f.CreatedAt,
				UpdatedAt: f.UpdatedAt,
			})
		}

		offset += len(flags)
		if len(flags) == 0 || int64(offset) >= total || len(flags) < pageSize {
			break
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Key != out[j].Key {
			return out[i].Key < out[j].Key
		}
		return out[i].ID < out[j].ID
	})

	return out, nil
}
