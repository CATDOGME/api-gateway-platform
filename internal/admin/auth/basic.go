package auth

import (
	"context"
	"errors"
)

// BasicAuthenticator：basic 登录校验（用户名/密码）
type BasicAuthenticator interface {
	Authenticate(ctx context.Context, username, password string) (*AdminUser, error)
}

type AdminUser struct {
	ID       int64
	Username string
	Role     string // 后续 RBAC 用
	Enabled  bool
}

// AdminUserStore：加载管理员用户（通常 MySQL）
type AdminUserStore interface {
	FindByUsername(ctx context.Context, username string) (*AdminUserRecord, error)
}

type AdminUserRecord struct {
	ID           int64
	Username     string
	PasswordHash string
	Role         string
	Enabled      bool
}

type DefaultBasicAuthenticator struct {
	store  AdminUserStore
	hasher PasswordHasher
}

func NewBasicAuthenticator(store AdminUserStore, hasher PasswordHasher) *DefaultBasicAuthenticator {
	if hasher == nil {
		hasher = NewBcryptHasher(0)
	}
	return &DefaultBasicAuthenticator{store: store, hasher: hasher}
}

func (a *DefaultBasicAuthenticator) Authenticate(ctx context.Context, username, password string) (*AdminUser, error) {
	if username == "" || password == "" {
		return nil, errors.New("empty credentials")
	}
	if a.store == nil {
		return nil, errors.New("admin user store not configured")
	}
	rec, err := a.store.FindByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if rec == nil || !rec.Enabled {
		return nil, errors.New("user not found/disabled")
	}
	ok, err := a.hasher.Verify(rec.PasswordHash, password)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("invalid password")
	}
	return &AdminUser{
		ID:       rec.ID,
		Username: rec.Username,
		Role:     rec.Role,
		Enabled:  rec.Enabled,
	}, nil
}
