package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 存储灰度发布、特性开关的配置，支持按规则（如百分比、用户群）启用功能。

type FeatureFlag struct {
	ID        int64
	TenantID  int64
	Key       string
	Enabled   bool
	RulesJSON string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type FeatureFlagListQuery struct {
	TenantID int64
	Keyword  string
	Enabled  *bool
	Limit    int
	Offset   int
}

type FeatureFlagRepository interface {
	Upsert(ctx context.Context, ff *FeatureFlag) (int64, error)
	Get(ctx context.Context, tenantID int64, key string) (*FeatureFlag, error)
	List(ctx context.Context, q FeatureFlagListQuery) ([]FeatureFlag, int64, error)
	Delete(ctx context.Context, id int64) error
}

type featureFlagModel struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID  int64     `gorm:"column:tenant_id;not null;index"`
	FlagKey   string    `gorm:"column:flag_key;type:varchar(128);not null"`
	Enabled   bool      `gorm:"column:enabled;not null;index"`
	RulesJSON *string   `gorm:"column:rules_json;type:longtext"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}

func (featureFlagModel) TableName() string {
	return "feature_flags"
}

type GormFeatureFlagRepo struct {
	db *gorm.DB
}

func NewFeatureFlagRepo(db *gorm.DB) *GormFeatureFlagRepo {
	return &GormFeatureFlagRepo{db: db}
}

func (r *GormFeatureFlagRepo) Upsert(ctx context.Context, ff *FeatureFlag) (int64, error) {
	if r == nil || r.db == nil || ff == nil || ff.TenantID <= 0 {
		return 0, ErrInvalidArgument
	}

	ff.Key = strings.TrimSpace(ff.Key)
	if ff.Key == "" {
		return 0, ErrInvalidArgument
	}

	rulesPtr, err := normalizeJSONPtr(ff.RulesJSON) // "" => nil；非空 => 校验+规范化
	if err != nil {
		return 0, ErrInvalidArgument
	}

	now := time.Now().UTC()

	// 注意：INSERT 部分不要带 ID（保持 0），避免主键冲突
	m := featureFlagModel{
		TenantID:  ff.TenantID,
		FlagKey:   ff.Key,
		Enabled:   ff.Enabled,
		RulesJSON: rulesPtr,
		UpdatedAt: now,
	}

	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "tenant_id"},
				{Name: "flag_key"},
			},
			DoUpdates: clause.Assignments(map[string]any{
				"enabled":    m.Enabled,
				"rules_json": m.RulesJSON,
				"updated_at": m.UpdatedAt, // 也可省略，让 DB ON UPDATE 生效
			}),
		}).
		Create(&m).Error; err != nil {
		return 0, fmt.Errorf("upsert feature_flag: %w", err)
	}

	// MySQL 冲突更新不会回填 m.ID，补查一次拿 ID/时间戳
	var exist featureFlagModel
	if err := r.db.WithContext(ctx).
		Where("tenant_id=? AND flag_key=?", ff.TenantID, ff.Key).
		First(&exist).Error; err != nil {
		return 0, fmt.Errorf("get feature_flag after upsert: %w", err)
	}

	ff.ID = exist.ID
	ff.CreatedAt = exist.CreatedAt
	ff.UpdatedAt = exist.UpdatedAt
	ff.Enabled = exist.Enabled
	if exist.RulesJSON != nil {
		ff.RulesJSON = *exist.RulesJSON
	} else {
		ff.RulesJSON = ""
	}

	return ff.ID, nil
}

func (r *GormFeatureFlagRepo) Get(ctx context.Context, tenantID int64, key string) (*FeatureFlag, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}

	key = strings.TrimSpace(key)
	if key == "" {
		return nil, ErrInvalidArgument
	}

	var m featureFlagModel
	if err := r.db.WithContext(ctx).
		Where("tenant_id=? AND flag_key=?", tenantID, key).
		First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get feature_flag: %w", err)
	}

	out := &FeatureFlag{
		ID:        m.ID,
		TenantID:  m.TenantID,
		Key:       m.FlagKey,
		Enabled:   m.Enabled,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
	if m.RulesJSON != nil {
		out.RulesJSON = *m.RulesJSON
	}

	return out, nil
}

func (r *GormFeatureFlagRepo) List(ctx context.Context, q FeatureFlagListQuery) ([]FeatureFlag, int64, error) {
	if r == nil || r.db == nil || q.TenantID <= 0 {
		return nil, 0, ErrInvalidArgument
	}

	if q.Limit <= 0 {
		q.Limit = 20
	}
	if q.Limit > 200 {
		q.Limit = 200
	}
	if q.Offset < 0 {
		q.Offset = 0
	}

	dbq := r.db.WithContext(ctx).
		Model(&featureFlagModel{}).
		Where("tenant_id=?", q.TenantID)

	if q.Enabled != nil {
		dbq = dbq.Where("enabled=?", *q.Enabled)
	}
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		dbq = dbq.Where("(flag_key LIKE ? OR rules_json LIKE ?)", like, like)
	}

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count feature_flags: %w", err)
	}

	var ms []featureFlagModel
	if err := dbq.Order("id DESC").Limit(q.Limit).Offset(q.Offset).Find(&ms).Error; err != nil {
		return nil, 0, fmt.Errorf("list feature_flags: %w", err)
	}

	out := make([]FeatureFlag, 0, len(ms))
	for _, m := range ms {
		ff := FeatureFlag{
			ID:        m.ID,
			TenantID:  m.TenantID,
			Key:       m.FlagKey,
			Enabled:   m.Enabled,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		}
		if m.RulesJSON != nil {
			ff.RulesJSON = *m.RulesJSON
		}
		out = append(out, ff)
	}

	return out, total, nil
}

func (r *GormFeatureFlagRepo) Delete(ctx context.Context, id int64) error {
	if r == nil || r.db == nil || id <= 0 {
		return ErrInvalidArgument
	}

	res := r.db.WithContext(ctx).Delete(&featureFlagModel{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete feature_flag: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

var _ FeatureFlagRepository = (*GormFeatureFlagRepo)(nil)

func normalizeJSONPtr(s string) (*string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}

	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return nil, err
	}

	b, err := json.Marshal(v) // minified
	if err != nil {
		return nil, err
	}

	out := string(b)
	return &out, nil
}
