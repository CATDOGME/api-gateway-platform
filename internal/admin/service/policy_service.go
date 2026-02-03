package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	policyRepo repo.PolicyRepository
	aclRepo    repo.ACLRepository
	tenantRepo repo.TenantRepository
	keyRepo    repo.KeyRepository
	routeRepo  repo.RouteRepository
}

func NewPolicyService(
	policyRepo repo.PolicyRepository,
	aclRepo repo.ACLRepository,
	tenantRepo repo.TenantRepository,
	keyRepo repo.KeyRepository,
	routeRepo repo.RouteRepository,
) *PolicyService {
	return &PolicyService{
		policyRepo: policyRepo,
		aclRepo:    aclRepo,
		tenantRepo: tenantRepo,
		keyRepo:    keyRepo,
		routeRepo:  routeRepo,
	}
}

// UpsertACL：批量 upsert（幂等、last-write-wins），acl_repo 里会 version+1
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

	// key 存在性 + tenant 归属校验（推荐）
	if in.KeyID > 0 && s.keyRepo != nil {
		k, err := s.keyRepo.Get(ctx, in.KeyID)
		if err != nil {
			return err
		}
		if k.TenantID != in.TenantID {
			return repo.ErrInvalidArgument
		}
	}

	for _, rr := range in.Rules {
		method := strings.ToUpper(strings.TrimSpace(rr.Method))
		path := strings.TrimSpace(rr.Path)
		if method == "" || path == "" {
			return repo.ErrInvalidArgument
		}
		_, err := s.aclRepo.Upsert(ctx, &repo.ACLRule{
			TenantID: in.TenantID,
			KeyID:    in.KeyID,
			Method:   method,
			Path:     path,
			Allow:    rr.Allow,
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
	// 可选：校验 key 属于 tenant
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
	if s == nil || s.policyRepo == nil || s.tenantRepo == nil || s.keyRepo == nil || s.routeRepo == nil || s.aclRepo == nil {
		return 0, nil, "", fmt.Errorf("policy service not configured")
	}
	if tenantID <= 0 || version <= 0 {
		return 0, nil, "", repo.ErrInvalidArgument
	}

	// tenant 校验
	if _, err := s.tenantRepo.GetByID(ctx, tenantID); err != nil {
		return 0, nil, "", err
	}

	// 1) keys（分页拉齐 + 只取快照需要字段）
	keys, err := s.listAllKeys(ctx, tenantID)
	if err != nil {
		return 0, nil, "", err
	}

	// 2) routes（分页拉齐）
	routes, err := s.listAllRoutes(ctx, tenantID)
	if err != nil {
		return 0, nil, "", err
	}

	// 3) ACL（一次拉齐 + 分桶）
	tenantACL, keyACL, err := s.listAndBucketACL(ctx, tenantID)
	if err != nil {
		return 0, nil, "", err
	}

	// 4) 组装 snapshot（顺序稳定：便于 hash & diff）
	publishedAt := time.Now().UTC()

	type snapshot struct {
		TenantID    int64                       `json:"tenant_id"`
		Version     int64                       `json:"version"`
		PublishedAt time.Time                   `json:"published_at"`
		Keys        []SnapshotKey               `json:"keys"`
		Routes      []SnapshotRoute             `json:"routes"`
		TenantACL   []SnapshotACLRule           `json:"tenant_acl"`
		KeyACL      map[int64][]SnapshotACLRule `json:"key_acl"`
	}

	ss := snapshot{
		TenantID:    tenantID,
		Version:     version,
		PublishedAt: publishedAt,
		Keys:        keys,
		Routes:      routes,
		TenantACL:   tenantACL,
		KeyACL:      keyACL,
	}

	raw, err := json.Marshal(ss)
	if err != nil {
		return 0, nil, "", fmt.Errorf("marshal snapshot: %w", err)
	}

	sum := sha256.Sum256(raw)
	blobHash := hex.EncodeToString(sum[:])

	// 5) 写 MySQL 快照
	snapID, err := s.policyRepo.SaveSnapshot(ctx, tenantID, version, string(raw))
	if err != nil {
		return 0, nil, "", err
	}
	return snapID, raw, blobHash, nil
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
	ID       int64           `json:"id"`
	TenantID int64           `json:"tenant_id"`
	Method   string          `json:"method"`
	Path     string          `json:"path"`
	Upstream string          `json:"upstream"`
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
				ID:        r.ID,
				TenantID:  r.TenantID,
				Method:    r.Method,
				Path:      r.Path,
				Upstream:  r.Upstream,
				Enabled:   r.Enabled,
				MetaJSON:  meta,
				CreatedAt: r.CreatedAt,
				UpdatedAt: r.UpdatedAt,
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
		return out[i].Path < out[j].Path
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
			return nil, nil, fmt.Errorf("list all acl tenant: %w", err)
		}

		for _, r := range rules {
			rr := SnapshotACLRule{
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
				tenantACL = append(tenantACL, rr)
			} else {
				keyACL[r.KeyID] = append(keyACL[r.KeyID], rr)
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
		return tenantACL[i].Path < tenantACL[j].Path
	})
	for k := range keyACL {
		sort.Slice(keyACL[k], func(i, j int) bool {
			if keyACL[k][i].Method != keyACL[k][j].Method {
				return keyACL[k][i].Method < keyACL[k][j].Method
			}
			return keyACL[k][i].Path < keyACL[k][j].Path
		})
	}

	return tenantACL, keyACL, nil
}
