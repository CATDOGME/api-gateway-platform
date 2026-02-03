package impl

import (
	"context"
	"errors"
	"strings"

	"api-gateway-platform/internal/gateway/service"
)

// ErrUnauthorized：可用于 stub/真实实现统一错误语义
var ErrUnauthorized = errors.New("unauthorized")

// AuthStub：v0 stub，实现 service.AuthService
// 规则：apikey 非空即通过；TenantID/KeyID 给默认值，便于后续链路跑通。
type AuthStub struct{}

func NewAuthStub() *AuthStub { return &AuthStub{} }

func (a *AuthStub) Authenticate(ctx context.Context, apiKey string) (*service.AuthResult, error) {
	_ = ctx
	k := strings.TrimSpace(apiKey)
	if k == "" {
		return nil, ErrUnauthorized
	}
	return &service.AuthResult{
		APIKey:     k,
		TenantID:   1,
		KeyID:      1,
		KeyName:    "stub",
		KeyEnabled: true,
	}, nil
}

var _ service.AuthService = (*AuthStub)(nil)
