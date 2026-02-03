package repo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Policy：某租户某次发布的完整快照
type Policy struct {
	ID        int64
	TenantID  int64
	Version   int64 // business version number == policy_versions.version
	BlobJSON  string
	BlobHash  string // sha256(blob_json), empty if NULL
	CreatedAt time.Time
	UpdatedAt time.Time
}

type PolicyRepository interface {
	SaveSnapshot(ctx context.Context, tenantID int64, version int64, blobJSON string) (int64, error)
	GetLatestSnapshot(ctx context.Context, tenantID int64) (*Policy, error)
	GetByVersion(ctx context.Context, tenantID int64, version int64) (*Policy, error)
}

// gorm model（仅表映射）
type policySnapshotModel struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID  int64     `gorm:"column:tenant_id;not null;index"`
	Version   int64     `gorm:"column:version;not null;index"`
	BlobJSON  string    `gorm:"column:blob_json;type:longtext;not null"`
	BlobHash  *string   `gorm:"column:blob_hash;type:char(64)"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}

func (policySnapshotModel) TableName() string { return "policy_snapshots" }

type GormPolicyRepo struct{ db *gorm.DB }

func NewPolicyRepo(db *gorm.DB) *GormPolicyRepo { return &GormPolicyRepo{db: db} }

func (r *GormPolicyRepo) SaveSnapshot(ctx context.Context, tenantID int64, version int64, blobJSON string) (int64, error) {
	if r == nil || r.db == nil || tenantID <= 0 || version <= 0 {
		return 0, ErrInvalidArgument
	}
	blobJSON = strings.TrimSpace(blobJSON)
	if blobJSON == "" {
		return 0, ErrInvalidArgument
	}

	sum := sha256.Sum256([]byte(blobJSON))
	hash := hex.EncodeToString(sum[:])

	now := time.Now().UTC()
	m := policySnapshotModel{
		TenantID:  tenantID,
		Version:   version,
		BlobJSON:  blobJSON,
		BlobHash:  &hash,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		if IsDuplicateKeyError(err) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("insert policy_snapshot: %w", err)
	}
	return m.ID, nil
}

func (r *GormPolicyRepo) GetLatestSnapshot(ctx context.Context, tenantID int64) (*Policy, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}

	var m policySnapshotModel
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("version DESC").
		Limit(1).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get latest policy_snapshot: %w", err)
	}

	out := &Policy{
		ID:        m.ID,
		TenantID:  m.TenantID,
		Version:   m.Version,
		BlobJSON:  m.BlobJSON,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
	if m.BlobHash != nil {
		out.BlobHash = *m.BlobHash
	}
	return out, nil
}

func (r *GormPolicyRepo) GetByVersion(ctx context.Context, tenantID int64, version int64) (*Policy, error) {
	if r == nil || r.db == nil || tenantID <= 0 || version <= 0 {
		return nil, ErrInvalidArgument
	}

	var m policySnapshotModel
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND version = ?", tenantID, version).
		Limit(1).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get policy_snapshot by version: %w", err)
	}

	out := &Policy{
		ID:        m.ID,
		TenantID:  m.TenantID,
		Version:   m.Version,
		BlobJSON:  m.BlobJSON,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
	if m.BlobHash != nil {
		out.BlobHash = *m.BlobHash
	}
	return out, nil
}

var _ PolicyRepository = (*GormPolicyRepo)(nil)
