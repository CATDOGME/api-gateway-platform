package service

import (
	"context"
	"errors"
)

// RouteMatchInput：路由匹配输入（后续可扩展 host/sni/tenant/canary 等）。
type RouteMatchInput struct {
	Method    string
	Path      string
	Host      string
	Headers   map[string][]string
	Auth      *AuthResult
	RequestID string
}

// RouteMatchResult：匹配结果（最小字段集）。
type RouteMatchResult struct {
	RouteID  int64
	Upstream string // "http://127.0.0.1:18080"
	// 配额窗口（daily/hourly）
	QuotaWindow string
}

type RouteService interface {
	Match(ctx context.Context, in RouteMatchInput) (*RouteMatchResult, error)
}

// RouteMatcher：你现在的 impl.NewTableMatcherFromConfig(...) 可以适配这个接口。
// 不需要硬依赖 impl 包。
type RouteMatcher interface {
	Match(ctx context.Context, in RouteMatchInput) (*RouteMatchResult, error)
}

type DefaultRouteService struct {
	m RouteMatcher
}

func NewRouteService(m RouteMatcher) *DefaultRouteService {
	return &DefaultRouteService{m: m}
}

func (s *DefaultRouteService) Match(ctx context.Context, in RouteMatchInput) (*RouteMatchResult, error) {
	if s == nil || s.m == nil {
		return nil, errors.New("route matcher not configured")
	}
	if in.Path == "" {
		return nil, errors.New("empty path")
	}
	return s.m.Match(ctx, in)
}
