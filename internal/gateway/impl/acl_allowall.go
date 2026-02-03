package impl

import (
	"context"

	"api-gateway-platform/internal/gateway/service"
)

// AllowAllACL：v0 默认放行（后续替换为 redis/mysql cache + 回源）
type AllowAllACL struct{}

func NewAllowAllACL() *AllowAllACL { return &AllowAllACL{} }

func (a *AllowAllACL) Allow(ctx context.Context, in service.ACLInput) (bool, error) {
	_ = ctx
	_ = in
	return true, nil
}

var _ service.ACLService = (*AllowAllACL)(nil)
