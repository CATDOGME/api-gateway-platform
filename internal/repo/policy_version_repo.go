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

// VersionRepo：生成版本号（同租户单调递增）

type PolicyVersion struct {
	ID        int64
	TenantID  int64
	Version   int64
	Comment   string
	Actor     string
	CreatedAt time.Time
}

type PolicyVersionRepository interface {
	NextVersion(ctx context.Context, tenantID int64, comment, actor string) (*PolicyVersion, error)
	GetLatest(ctx context.Context, tenantID int64) (*PolicyVersion, error)
	List(ctx context.Context, tenantID int64, limit, offset int) ([]PolicyVersion, error)
}

type policyVersionModel struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID  int64     `gorm:"column:tenant_id;not null;index"`
	Version   int64     `gorm:"column:version;not null;index"`
	Comment   *string   `gorm:"column:comment"`
	Actor     *string   `gorm:"column:actor"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
}

func (policyVersionModel) TableName() string { return "policy_versions" }

type GormPolicyVersionRepo struct{ db *gorm.DB }

func NewPolicyVersionRepo(db *gorm.DB) *GormPolicyVersionRepo { return &GormPolicyVersionRepo{db: db} }

func (r *GormPolicyVersionRepo) NextVersion(ctx context.Context, tenantID int64, comment, actor string) (*PolicyVersion, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}
	comment = strings.TrimSpace(comment)
	actor = strings.TrimSpace(actor)

	var out *PolicyVersion
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 关键：对该 tenant 的版本集合加锁，避免并发冲突
		// 写法：SELECT MAX(version) FROM policy_versions WHERE tenant_id=? FOR UPDATE
		var maxV int64
		if err := tx.Model(&policyVersionModel{}).
			Select("COALESCE(MAX(version), 0)").
			Where("tenant_id = ?", tenantID).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Scan(&maxV).Error; err != nil {
			return fmt.Errorf("select max(version) for update: %w", err)
		}

		next := maxV + 1
		now := time.Now().UTC()

		var cPtr *string
		if comment != "" {
			cc := comment
			cPtr = &cc
		}
		var aPtr *string
		if actor != "" {
			aa := actor
			aPtr = &aa
		}

		m := policyVersionModel{
			TenantID:  tenantID,
			Version:   next,
			Comment:   cPtr,
			Actor:     aPtr,
			CreatedAt: now,
		}

		if err := tx.Create(&m).Error; err != nil {
			if IsDuplicateKeyError(err) {
				return ErrConflict
			}
			return fmt.Errorf("insert policy_version: %w", err)
		}

		out = &PolicyVersion{
			ID:        m.ID,
			TenantID:  tenantID,
			Version:   next,
			Comment:   comment,
			Actor:     actor,
			CreatedAt: now,
		}
		return nil
	})

	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return out, nil
}

func (r *GormPolicyVersionRepo) GetLatest(ctx context.Context, tenantID int64) (*PolicyVersion, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}

	var m policyVersionModel
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("version DESC").
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get latest policy_version: %w", err)
	}

	var c, a string
	if m.Comment != nil {
		c = *m.Comment
	}
	if m.Actor != nil {
		a = *m.Actor
	}

	return &PolicyVersion{
		ID:        m.ID,
		TenantID:  m.TenantID,
		Version:   m.Version,
		Comment:   c,
		Actor:     a,
		CreatedAt: m.CreatedAt,
	}, nil
}

func (r *GormPolicyVersionRepo) List(ctx context.Context, tenantID int64, limit, offset int) ([]PolicyVersion, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	var ms []policyVersionModel
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("version DESC").
		Limit(limit).
		Offset(offset).
		Find(&ms).Error
	if err != nil {
		return nil, fmt.Errorf("list policy_versions: %w", err)
	}

	out := make([]PolicyVersion, 0, len(ms))
	for _, m := range ms {
		var c, a string
		if m.Comment != nil {
			c = *m.Comment
		}
		if m.Actor != nil {
			a = *m.Actor
		}
		out = append(out, PolicyVersion{
			ID:        m.ID,
			TenantID:  m.TenantID,
			Version:   m.Version,
			Comment:   c,
			Actor:     a,
			CreatedAt: m.CreatedAt,
		})
	}
	return out, nil
}

var _ PolicyVersionRepository = (*GormPolicyVersionRepo)(nil)
