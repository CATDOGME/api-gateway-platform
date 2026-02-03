package service

import (
	"context"
	"errors"
	"strings"

	"api-gateway-platform/internal/repo"
)

type Permission string

// handler 可映射：400 / 403
var (
	ErrInvalidUser = errors.New("invalid user")
	ErrInvalidPerm = errors.New("invalid permission")
)

type RBACService struct {
	rbac      repo.RBACRepository
	adminRole string
}

func NewRBACService(r repo.RBACRepository, opts ...func(*RBACService)) *RBACService {
	s := &RBACService{
		rbac:      r,
		adminRole: "admin",
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func WithAdminRole(role string) func(*RBACService) {
	return func(s *RBACService) {
		role = strings.TrimSpace(role)
		if role != "" {
			s.adminRole = role
		}
	}
}

// Authorize：判断 user 是否拥有 perm（通过任意 role）
// adminRole：如果该用户拥有 adminRole，则全放行（通过 ListUserRoles 验证）
func (s *RBACService) Authorize(ctx context.Context, userID int64, perm Permission) (bool, error) {
	if userID <= 0 {
		return false, ErrInvalidUser
	}
	p := strings.TrimSpace(string(perm))
	if p == "" {
		return false, ErrInvalidPerm
	}
	if s == nil || s.rbac == nil {
		// 安全默认：无后端直接拒绝
		return false, nil
	}

	// admin 全放行：必须通过 DB 映射表证明用户确实有该角色
	if s.adminRole != "" {
		roles, err := s.rbac.ListUserRoles(ctx, userID)
		if err != nil {
			return false, err
		}
		for _, r := range roles {
			if strings.TrimSpace(r) == s.adminRole {
				return true, nil
			}
		}
	}

	// 常规：权限判断（AnyRole）
	return s.rbac.HasPermission(ctx, userID, p)
}
