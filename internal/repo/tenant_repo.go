package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Tenant 对应 tenants 表的一行记录。
type Tenant struct {
	ID          int64
	Name        string
	Description string
	ExternalKey string
	Enabled     bool
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TenantListQuery 用于分页 + 条件查询。
type TenantListQuery struct {
	Page     int
	PageSize int
	Keyword  string // name LIKE %keyword%
	Enabled  *bool  // nil 不筛选；非 nil 则筛选 enabled
}

type TenantRepository interface {
	Create(ctx context.Context, t *Tenant) (int64, error)
	GetByID(ctx context.Context, id int64) (*Tenant, error)
	GetByName(ctx context.Context, name string) (*Tenant, error)
	List(ctx context.Context, q TenantListQuery) ([]Tenant, int64, error)
	Update(ctx context.Context, t *Tenant, expectedVersion int64) (newVersion int64, err error)
	Delete(ctx context.Context, id int64, expectedVersion int64) error
}

// gorm model
type tenantModel struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Name        string `gorm:"column:name;type:varchar(128);not null;uniqueIndex"`
	Description string `gorm:"column:description;type:text"`
	ExternalKey string `gorm:"column:external_key;type:varchar(128)"`
	Enabled     bool   `gorm:"column:enabled;not null;default:true;index"`

	Version int64 `gorm:"column:version;not null;default:1"`

	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}

func (tenantModel) TableName() string { return "tenants" }

type GormTenantRepo struct{ db *gorm.DB }

func NewTenantRepo(db *gorm.DB) *GormTenantRepo { return &GormTenantRepo{db: db} }

func (r *GormTenantRepo) Create(ctx context.Context, t *Tenant) (int64, error) {
	if r == nil || r.db == nil || t == nil {
		return 0, ErrInvalidArgument
	}
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return 0, ErrInvalidArgument
	}

	now := time.Now().UTC()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now

	m := tenantModel{
		Name:        t.Name,
		Description: t.Description,
		ExternalKey: t.ExternalKey,
		Enabled:     t.Enabled,
		Version:     1, // 新建从 1 开始（也可依赖 DB default）
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		if IsDuplicateKeyError(err) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("insert tenant: %w", err)
	}

	t.ID = m.ID
	t.Version = m.Version
	return m.ID, nil
}

func (r *GormTenantRepo) GetByID(ctx context.Context, id int64) (*Tenant, error) {
	if r == nil || r.db == nil || id <= 0 {
		return nil, ErrInvalidArgument
	}

	var m tenantModel
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get tenant: %w", err)
	}

	return &Tenant{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		ExternalKey: m.ExternalKey,
		Enabled:     m.Enabled,
		Version:     m.Version,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}, nil
}

func (r *GormTenantRepo) GetByName(ctx context.Context, name string) (*Tenant, error) {
	if r == nil || r.db == nil {
		return nil, ErrInvalidArgument
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidArgument
	}

	var m tenantModel
	err := r.db.WithContext(ctx).
		Where("name = ?", name).
		Limit(1).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get tenant by name: %w", err)
	}

	return &Tenant{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		ExternalKey: m.ExternalKey,
		Enabled:     m.Enabled,
		Version:     m.Version,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}, nil
}

func (r *GormTenantRepo) List(ctx context.Context, q TenantListQuery) ([]Tenant, int64, error) {
	if r == nil || r.db == nil {
		return nil, 0, ErrInvalidArgument
	}

	page := q.Page
	if page <= 0 {
		page = 1
	}
	size := q.PageSize
	if size <= 0 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	offset := (page - 1) * size

	dbq := r.db.WithContext(ctx).Model(&tenantModel{})

	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		dbq = dbq.Where("name LIKE ?", "%"+kw+"%")
	}
	if q.Enabled != nil {
		dbq = dbq.Where("enabled = ?", *q.Enabled)
	}

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count tenants: %w", err)
	}

	var ms []tenantModel
	if err := dbq.Order("id DESC").Limit(size).Offset(offset).Find(&ms).Error; err != nil {
		return nil, 0, fmt.Errorf("list tenants: %w", err)
	}

	out := make([]Tenant, 0, len(ms))
	for _, m := range ms {
		out = append(out, Tenant{
			ID:          m.ID,
			Name:        m.Name,
			Description: m.Description,
			ExternalKey: m.ExternalKey,
			Enabled:     m.Enabled,
			Version:     m.Version, // 列表也带版本，编辑页可少一次 GET
			CreatedAt:   m.CreatedAt,
			UpdatedAt:   m.UpdatedAt,
		})
	}
	return out, total, nil
}

// Update：强制乐观锁（可预测并发写）
// 规则：只有当 version == expectedVersion 才允许更新，并且 version 自增
func (r *GormTenantRepo) Update(ctx context.Context, t *Tenant, expectedVersion int64) (int64, error) {
	if r == nil || r.db == nil || t == nil || t.ID <= 0 || expectedVersion <= 0 {
		return 0, ErrInvalidArgument
	}
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return 0, ErrInvalidArgument
	}

	now := time.Now().UTC()

	updates := map[string]any{
		"name":         t.Name,
		"description":  t.Description,
		"external_key": t.ExternalKey,
		"enabled":      t.Enabled,
		"updated_at":   now,
		"version":      gorm.Expr("version + 1"),
	}

	res := r.db.WithContext(ctx).
		Model(&tenantModel{}).
		Where("id = ? AND version = ?", t.ID, expectedVersion).
		Updates(updates)

	if res.Error != nil {
		if IsDuplicateKeyError(res.Error) {
			return 0, ErrConflict // name 唯一冲突
		}
		return 0, fmt.Errorf("update tenant: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		// 不存在 或 version 不匹配（并发冲突）
		// 这里统一返回 ErrConflict，更贴近“请刷新后重试”
		// 如果你想区分 NotFound，可再查一次 id 是否存在
		return 0, ErrConflict
	}

	newV := expectedVersion + 1
	t.Version = newV
	t.UpdatedAt = now
	return newV, nil
}

// Delete：强制乐观锁删除
func (r *GormTenantRepo) Delete(ctx context.Context, id int64, expectedVersion int64) error {
	if r == nil || r.db == nil || id <= 0 || expectedVersion <= 0 {
		return ErrInvalidArgument
	}

	res := r.db.WithContext(ctx).
		Where("id = ? AND version = ?", id, expectedVersion).
		Delete(&tenantModel{})

	if res.Error != nil {
		return fmt.Errorf("delete tenant: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrConflict // 不存在 或 version 不匹配
	}
	return nil
}

var _ TenantRepository = (*GormTenantRepo)(nil)
