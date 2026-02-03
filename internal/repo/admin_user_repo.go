package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// 管理后台的用户认证与权限数据源

type AdminUser struct {
	ID           int64
	Username     string
	PasswordHash string // bcrypt/argon2（后续由 auth 包处理）
	Status       string
	RolesJSON    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type AdminUserRepository interface {
	Create(ctx context.Context, u *AdminUser) (int64, error)
	GetByID(ctx context.Context, id int64) (*AdminUser, error)
	GetByUsername(ctx context.Context, username string) (*AdminUser, error)
	List(ctx context.Context, limit, offset int) ([]AdminUser, error)
	Update(ctx context.Context, u *AdminUser) error
	Delete(ctx context.Context, id int64) error
}

type adminUserModel struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement"`
	Username     string    `gorm:"column:username;type:varchar(128);not null;uniqueIndex"`
	PasswordHash string    `gorm:"column:password_hash;type:varchar(255);not null"`
	Status       string    `gorm:"column:status;type:varchar(32);not null"`
	RolesJSON    *string   `gorm:"column:roles_json;type:longtext"`
	CreatedAt    time.Time `gorm:"column:created_at;not null"`
	UpdatedAt    time.Time `gorm:"column:updated_at;not null"`
}

func (adminUserModel) TableName() string { return "admin_users" }

type GormAdminUserRepo struct{ db *gorm.DB }

func NewAdminUserRepo(db *gorm.DB) *GormAdminUserRepo { return &GormAdminUserRepo{db: db} }

func (r *GormAdminUserRepo) Create(ctx context.Context, u *AdminUser) (int64, error) {
	if r == nil || r.db == nil || u == nil {
		return 0, ErrInvalidArgument
	}
	u.Username = strings.TrimSpace(u.Username)
	if u.Username == "" || strings.TrimSpace(u.PasswordHash) == "" {
		return 0, ErrInvalidArgument
	}

	now := time.Now().UTC()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	u.UpdatedAt = now

	var rolesPtr *string
	if strings.TrimSpace(u.RolesJSON) != "" {
		s := u.RolesJSON
		rolesPtr = &s
	}

	m := adminUserModel{
		Username:     u.Username,
		PasswordHash: u.PasswordHash,
		Status:       u.Status,
		RolesJSON:    rolesPtr,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		if IsDuplicateKeyError(err) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("insert admin_user: %w", err)
	}

	u.ID = m.ID
	return m.ID, nil
}

func (r *GormAdminUserRepo) GetByID(ctx context.Context, id int64) (*AdminUser, error) {
	if r == nil || r.db == nil || id <= 0 {
		return nil, ErrInvalidArgument
	}

	var m adminUserModel
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get admin_user: %w", err)
	}

	out := &AdminUser{
		ID:           m.ID,
		Username:     m.Username,
		PasswordHash: m.PasswordHash,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
	if m.RolesJSON != nil {
		out.RolesJSON = *m.RolesJSON
	}
	return out, nil
}

func (r *GormAdminUserRepo) GetByUsername(ctx context.Context, username string) (*AdminUser, error) {
	if r == nil || r.db == nil {
		return nil, ErrInvalidArgument
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, ErrInvalidArgument
	}

	var m adminUserModel
	if err := r.db.WithContext(ctx).
		Where("username = ?", username).
		Limit(1).
		First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get admin_user by username: %w", err)
	}

	out := &AdminUser{
		ID:           m.ID,
		Username:     m.Username,
		PasswordHash: m.PasswordHash,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
	if m.RolesJSON != nil {
		out.RolesJSON = *m.RolesJSON
	}
	return out, nil
}

func (r *GormAdminUserRepo) List(ctx context.Context, limit, offset int) ([]AdminUser, error) {
	if r == nil || r.db == nil {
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

	var ms []adminUserModel
	if err := r.db.WithContext(ctx).
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&ms).Error; err != nil {
		return nil, fmt.Errorf("list admin_users: %w", err)
	}

	out := make([]AdminUser, 0, len(ms))
	for _, m := range ms {
		u := AdminUser{
			ID:           m.ID,
			Username:     m.Username,
			PasswordHash: m.PasswordHash,
			Status:       m.Status,
			CreatedAt:    m.CreatedAt,
			UpdatedAt:    m.UpdatedAt,
		}
		if m.RolesJSON != nil {
			u.RolesJSON = *m.RolesJSON
		}
		out = append(out, u)
	}
	return out, nil
}

func (r *GormAdminUserRepo) Update(ctx context.Context, u *AdminUser) error {
	if r == nil || r.db == nil || u == nil || u.ID <= 0 {
		return ErrInvalidArgument
	}
	u.Username = strings.TrimSpace(u.Username)
	if u.Username == "" || strings.TrimSpace(u.PasswordHash) == "" {
		return ErrInvalidArgument
	}

	u.UpdatedAt = time.Now().UTC()

	var roles any
	if strings.TrimSpace(u.RolesJSON) == "" {
		roles = nil
	} else {
		roles = u.RolesJSON
	}

	updates := map[string]any{
		"username":      u.Username,
		"password_hash": u.PasswordHash,
		"status":        u.Status,
		"roles_json":    roles,
		"updated_at":    u.UpdatedAt,
	}

	res := r.db.WithContext(ctx).Model(&adminUserModel{}).Where("id = ?", u.ID).Updates(updates)
	if res.Error != nil {
		if IsDuplicateKeyError(res.Error) {
			return ErrConflict
		}
		return fmt.Errorf("update admin_user: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormAdminUserRepo) Delete(ctx context.Context, id int64) error {
	if r == nil || r.db == nil || id <= 0 {
		return ErrInvalidArgument
	}

	res := r.db.WithContext(ctx).Delete(&adminUserModel{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete admin_user: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

var _ AdminUserRepository = (*GormAdminUserRepo)(nil)
