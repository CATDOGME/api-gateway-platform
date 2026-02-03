package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 实现细粒度权限控制。可为租户默认或特定密钥设置允许/拒绝规则
// 2026-01-23
// 设计约定：
// - tenant 默认 ACL：key_id=0
// - key 专属 ACL：key_id>0
// - Upsert 依赖唯一键：UNIQUE(tenant_id, key_id, method, path)

type ACLRule struct {
	ID        int64
	TenantID  int64
	KeyID     int64 // 0 表示 tenant 默认；>0 表示 key 专属
	Method    string
	Path      string
	Allow     bool
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ACLRepository interface {
	GetByUnique(ctx context.Context, tenantID, keyID int64, method, path string) (*ACLRule, error)
	UpdateAllowCAS(ctx context.Context, tenantID, keyID int64, method, path string, allow bool, expectedVersion int64) (newVersion int64, err error)
	Upsert(ctx context.Context, rule *ACLRule) (int64, error)
	ListByTenant(ctx context.Context, tenantID int64, limit, offset int) ([]ACLRule, error)
	ListByKey(ctx context.Context, keyID int64, limit, offset int) ([]ACLRule, error)
	ListAllByTenant(ctx context.Context, tenantID int64, limit, offset int) ([]ACLRule, error)
	Delete(ctx context.Context, id int64) error
}

// gorm model
type aclRuleModel struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID  int64     `gorm:"column:tenant_id;not null;uniqueIndex:uk_acl,priority:1;index:idx_acl_tenant,priority:1;index:idx_acl_tenant_key,priority:1"`
	KeyID     int64     `gorm:"column:key_id;not null;uniqueIndex:uk_acl,priority:2;index:idx_acl_tenant_key,priority:2"`
	Method    string    `gorm:"column:method;type:varchar(16);not null;uniqueIndex:uk_acl,priority:3"`
	Path      string    `gorm:"column:path;type:varchar(512);not null;uniqueIndex:uk_acl,priority:4"`
	Allow     bool      `gorm:"column:allow;not null"`
	Version   int64     `gorm:"column:version;not null;default:1"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}

func (aclRuleModel) TableName() string { return "acl_rules" }

type GormACLRepo struct{ db *gorm.DB }

func NewACLRepo(db *gorm.DB) *GormACLRepo { return &GormACLRepo{db: db} }

func (r *GormACLRepo) Upsert(ctx context.Context, rule *ACLRule) (int64, error) {
	if r == nil || r.db == nil || rule == nil || rule.TenantID <= 0 {
		return 0, ErrInvalidArgument
	}

	rule.Method = strings.TrimSpace(rule.Method)
	rule.Path = strings.TrimSpace(rule.Path)
	rule.Method = strings.ToUpper(strings.TrimSpace(rule.Method))
	rule.Path = strings.TrimSpace(rule.Path)

	if rule.Method == "" || rule.Path == "" {
		return 0, ErrInvalidArgument
	}

	now := time.Now().UTC()
	if rule.CreatedAt.IsZero() {
		rule.CreatedAt = now
	}
	rule.UpdatedAt = now

	m := aclRuleModel{
		TenantID:  rule.TenantID,
		KeyID:     rule.KeyID,
		Method:    rule.Method,
		Path:      rule.Path,
		Allow:     rule.Allow,
		CreatedAt: rule.CreatedAt,
		UpdatedAt: rule.UpdatedAt,
	}

	// 说明：
	// - Upsert 需要表上唯一键，例如 UNIQUE(tenant_id, key_id, method, path)
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "tenant_id"},
				{Name: "key_id"},
				{Name: "method"},
				{Name: "path"},
			},
			DoUpdates: clause.Assignments(map[string]any{
				"allow":      m.Allow,
				"updated_at": m.UpdatedAt,
				"version":    gorm.Expr("version + 1"),
			}),
		}).
		Create(&m).Error
	if err != nil {
		// 正常来说 OnConflict 不会再抛 1062，但部分场景（无唯一键/DDL 不一致）可能发生
		if IsDuplicateKeyError(err) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("upsert acl_rule: %w", err)
	}

	// 若发生冲突更新，m.ID 可能为 0；补查一次拿到 id（让上层更稳）
	if m.ID == 0 {
		var exist aclRuleModel
		q := r.db.WithContext(ctx).
			Where("tenant_id=? AND key_id=? AND method=? AND path=?", rule.TenantID, rule.KeyID, rule.Method, rule.Path).
			Limit(1).
			First(&exist)
		if q.Error == nil {
			m.ID = exist.ID
		}
	}

	rule.ID = m.ID
	return m.ID, nil
}

func (r *GormACLRepo) GetByUnique(ctx context.Context, tenantID, keyID int64, method, path string) (*ACLRule, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	path = strings.TrimSpace(path)
	if method == "" || path == "" {
		return nil, ErrInvalidArgument
	}

	var m aclRuleModel
	err := r.db.WithContext(ctx).
		Where("tenant_id=? AND key_id=? AND method=? AND path=?", tenantID, keyID, method, path).
		Limit(1).
		First(&m).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get acl by unique: %w", err)
	}

	out := ACLRule{
		ID: m.ID, TenantID: m.TenantID, KeyID: m.KeyID,
		Method: m.Method, Path: m.Path, Allow: m.Allow,
		Version:   m.Version,
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
	return &out, nil
}

func (r *GormACLRepo) UpdateAllowCAS(
	ctx context.Context,
	tenantID, keyID int64,
	method, path string,
	allow bool,
	expectedVersion int64,
) (int64, error) {
	if r == nil || r.db == nil || tenantID <= 0 || expectedVersion <= 0 {
		return 0, ErrInvalidArgument
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	path = strings.TrimSpace(path)
	if method == "" || path == "" {
		return 0, ErrInvalidArgument
	}

	now := time.Now().UTC()

	tx := r.db.WithContext(ctx).
		Model(&aclRuleModel{}).
		Where("tenant_id=? AND key_id=? AND method=? AND path=? AND version=?",
			tenantID, keyID, method, path, expectedVersion).
		Updates(map[string]any{
			"allow":      allow,
			"updated_at": now,
			"version":    gorm.Expr("version + 1"),
		})

	if tx.Error != nil {
		return 0, fmt.Errorf("update acl cas: %w", tx.Error)
	}
	if tx.RowsAffected == 0 {
		// version 不匹配或不存在：并发冲突（可预测）
		return 0, ErrConflict
	}

	return expectedVersion + 1, nil
}

// ListByTenant：仅 tenant 默认 ACL（key_id=0）
func (r *GormACLRepo) ListByTenant(ctx context.Context, tenantID int64, limit, offset int) ([]ACLRule, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}
	if limit <= 0 {
		limit = 200
	}
	if limit > 500 {
		limit = 500
	}
	if offset < 0 {
		offset = 0
	}

	var ms []aclRuleModel
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND key_id = 0", tenantID).
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&ms).Error; err != nil {
		return nil, fmt.Errorf("list acl tenant: %w", err)
	}

	return mapACLModels(ms), nil
}

// ListByKey：按 key_id 查询（key 专属 ACL）
func (r *GormACLRepo) ListByKey(ctx context.Context, keyID int64, limit, offset int) ([]ACLRule, error) {
	if r == nil || r.db == nil || keyID <= 0 {
		return nil, ErrInvalidArgument
	}
	if limit <= 0 {
		limit = 200
	}
	if limit > 500 {
		limit = 500
	}
	if offset < 0 {
		offset = 0
	}

	var ms []aclRuleModel
	if err := r.db.WithContext(ctx).
		Where("key_id = ?", keyID).
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&ms).Error; err != nil {
		return nil, fmt.Errorf("list acl key: %w", err)
	}

	return mapACLModels(ms), nil
}

// ListAllByTenant：一次拉齐 tenant 下所有 ACL（key_id=0 + key_id>0）
// 用于发布快照，避免按 key N+1 查询。
func (r *GormACLRepo) ListAllByTenant(ctx context.Context, tenantID int64, limit, offset int) ([]ACLRule, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}
	if limit <= 0 {
		limit = 1000
	}
	// ACL 条目通常不会特别多，这里允许更大页，减少 round-trip
	if limit > 2000 {
		limit = 2000
	}
	if offset < 0 {
		offset = 0
	}

	var ms []aclRuleModel
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&ms).Error; err != nil {
		return nil, fmt.Errorf("list all acl tenant: %w", err)
	}

	return mapACLModels(ms), nil
}

func (r *GormACLRepo) Delete(ctx context.Context, id int64) error {
	if r == nil || r.db == nil || id <= 0 {
		return ErrInvalidArgument
	}

	res := r.db.WithContext(ctx).Delete(&aclRuleModel{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete acl_rule: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func mapACLModels(ms []aclRuleModel) []ACLRule {
	out := make([]ACLRule, 0, len(ms))
	for _, m := range ms {
		out = append(out, ACLRule{
			ID:        m.ID,
			TenantID:  m.TenantID,
			KeyID:     m.KeyID,
			Method:    m.Method,
			Path:      m.Path,
			Allow:     m.Allow,
			Version:   m.Version,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}
	return out
}

var _ ACLRepository = (*GormACLRepo)(nil)

// 防止某些构建标签组合导致 errors 未使用（通常不需要，但保留你原来的习惯）
// 如果你项目里 lint 没这个问题，可以删掉下面两行。
var _ = errors.Is
