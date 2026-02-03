package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// RBACRepository：干净语义：user -> roles -> perms
type RBACRepository interface {
	// HasPermission：用户是否拥有某权限（通过任意 role）
	HasPermission(ctx context.Context, userID int64, perm string) (bool, error)

	// 授权/回收
	AssignRole(ctx context.Context, userID int64, role string) error
	RevokeRole(ctx context.Context, userID int64, role string) error
	GrantPerm(ctx context.Context, role string, perm string) error
	RevokePerm(ctx context.Context, role string, perm string) error

	// 查询
	ListUserRoles(ctx context.Context, userID int64) ([]string, error)
	ListRolePerms(ctx context.Context, role string) ([]string, error)
	ListUserPerms(ctx context.Context, userID int64) ([]string, error)
}

type GormRBACRepo struct{ db *gorm.DB }

func NewRBACRepo(db *gorm.DB) *GormRBACRepo { return &GormRBACRepo{db: db} }

// ====== models (仅映射表；不依赖 AutoMigrate) ======

type rbacUserRoleModel struct {
	UserID   int64  `gorm:"column:user_id;primaryKey"`
	RoleName string `gorm:"column:role_name;primaryKey"`
}

func (rbacUserRoleModel) TableName() string { return "rbac_user_roles" }

type rbacRolePermModel struct {
	RoleName string `gorm:"column:role_name;primaryKey"`
	Perm     string `gorm:"column:perm;primaryKey"`
}

func (rbacRolePermModel) TableName() string { return "rbac_role_perms" }

// ====== permission check ======

func (r *GormRBACRepo) HasPermission(ctx context.Context, userID int64, perm string) (bool, error) {
	if r == nil || r.db == nil || userID <= 0 {
		return false, ErrInvalidArgument
	}
	perm = strings.TrimSpace(perm)
	if perm == "" {
		return false, ErrInvalidArgument
	}

	// 用 LIMIT 1，比 EXISTS 更直观；MySQL 下性能等价
	const q = `
SELECT 1
FROM rbac_user_roles ur
JOIN rbac_role_perms rp ON rp.role_name = ur.role_name
WHERE ur.user_id = ? AND rp.perm = ?
LIMIT 1
`
	var one int
	if err := r.db.WithContext(ctx).Raw(q, userID, perm).Scan(&one).Error; err != nil {
		return false, fmt.Errorf("rbac has permission: %w", err)
	}
	return one == 1, nil
}

// ====== assign/revoke role ======

func (r *GormRBACRepo) AssignRole(ctx context.Context, userID int64, role string) error {
	if r == nil || r.db == nil || userID <= 0 {
		return ErrInvalidArgument
	}
	role = strings.TrimSpace(role)
	if role == "" {
		return ErrInvalidArgument
	}

	m := rbacUserRoleModel{UserID: userID, RoleName: role}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		if IsDuplicateKeyError(err) {
			return nil // 幂等
		}
		return fmt.Errorf("assign role: %w", err)
	}
	return nil
}

func (r *GormRBACRepo) RevokeRole(ctx context.Context, userID int64, role string) error {
	if r == nil || r.db == nil || userID <= 0 {
		return ErrInvalidArgument
	}
	role = strings.TrimSpace(role)
	if role == "" {
		return ErrInvalidArgument
	}

	res := r.db.WithContext(ctx).
		Where("user_id = ? AND role_name = ?", userID, role).
		Delete(&rbacUserRoleModel{})
	if res.Error != nil {
		return fmt.Errorf("revoke role: %w", res.Error)
	}
	return nil // 幂等：不存在也不报错
}

// ====== grant/revoke perm ======

func (r *GormRBACRepo) GrantPerm(ctx context.Context, role string, perm string) error {
	if r == nil || r.db == nil {
		return ErrInvalidArgument
	}
	role = strings.TrimSpace(role)
	perm = strings.TrimSpace(perm)
	if role == "" || perm == "" {
		return ErrInvalidArgument
	}

	m := rbacRolePermModel{RoleName: role, Perm: perm}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		if IsDuplicateKeyError(err) {
			return nil // 幂等
		}
		return fmt.Errorf("grant perm: %w", err)
	}
	return nil
}

func (r *GormRBACRepo) RevokePerm(ctx context.Context, role string, perm string) error {
	if r == nil || r.db == nil {
		return ErrInvalidArgument
	}
	role = strings.TrimSpace(role)
	perm = strings.TrimSpace(perm)
	if role == "" || perm == "" {
		return ErrInvalidArgument
	}

	res := r.db.WithContext(ctx).
		Where("role_name = ? AND perm = ?", role, perm).
		Delete(&rbacRolePermModel{})
	if res.Error != nil {
		return fmt.Errorf("revoke perm: %w", res.Error)
	}
	return nil // 幂等
}

// ====== list ======

func (r *GormRBACRepo) ListUserRoles(ctx context.Context, userID int64) ([]string, error) {
	if r == nil || r.db == nil || userID <= 0 {
		return nil, ErrInvalidArgument
	}

	var roles []string
	if err := r.db.WithContext(ctx).
		Model(&rbacUserRoleModel{}).
		Select("role_name").
		Where("user_id = ?", userID).
		Order("role_name ASC").
		Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("list user roles: %w", err)
	}
	return roles, nil
}

func (r *GormRBACRepo) ListRolePerms(ctx context.Context, role string) ([]string, error) {
	if r == nil || r.db == nil {
		return nil, ErrInvalidArgument
	}
	role = strings.TrimSpace(role)
	if role == "" {
		return nil, ErrInvalidArgument
	}

	var perms []string
	if err := r.db.WithContext(ctx).
		Model(&rbacRolePermModel{}).
		Select("perm").
		Where("role_name = ?", role).
		Order("perm ASC").
		Find(&perms).Error; err != nil {
		return nil, fmt.Errorf("list role perms: %w", err)
	}
	return perms, nil
}

func (r *GormRBACRepo) ListUserPerms(ctx context.Context, userID int64) ([]string, error) {
	if r == nil || r.db == nil || userID <= 0 {
		return nil, ErrInvalidArgument
	}

	// DISTINCT：用户可能多个 role 授予同一 perm
	const q = `
SELECT DISTINCT rp.perm
FROM rbac_user_roles ur
JOIN rbac_role_perms rp ON rp.role_name = ur.role_name
WHERE ur.user_id = ?
ORDER BY rp.perm ASC
`
	var perms []string
	if err := r.db.WithContext(ctx).Raw(q, userID).Scan(&perms).Error; err != nil {
		return nil, fmt.Errorf("list user perms: %w", err)
	}
	return perms, nil
}

var _ RBACRepository = (*GormRBACRepo)(nil)

// 兼容某些文件里 errors 未使用（避免 lint 报错）
var _ = errors.Is
