package impl

import (
	"context"
	"net/url"
	"os"
	"strings"

	"api-gateway-platform/internal/gateway/service"
)

// TableRoute：v0 仅支持 prefix match
type TableRoute struct {
	RouteID     int64
	Method      string // "*" or "GET/POST/..."
	PathPrefix  string // e.g. "/"
	Upstream    string // e.g. "http://127.0.0.1:18080"
	QuotaWindow string // "daily/hourly" 可选
}

type TableRouteService struct {
	routes []TableRoute
}

// NewTableRouteServiceFromEnv：最小可运行：全部转发到一个 upstream
// 你也可以把它改成从 cfg 读 routes（不改对外接口）。
func NewTableRouteServiceFromEnv() *TableRouteService {
	up := os.Getenv("GATEWAY_UPSTREAM")
	if up == "" {
		up = "http://127.0.0.1:18080"
	}
	return &TableRouteService{
		routes: []TableRoute{
			{RouteID: 1, Method: "*", PathPrefix: "/", Upstream: up, QuotaWindow: "daily"},
		},
	}
}

func (s *TableRouteService) Match(ctx context.Context, in service.RouteMatchInput) (*service.RouteMatchResult, error) {
	_ = ctx
	m := strings.ToUpper(strings.TrimSpace(in.Method))
	p := in.Path
	if p == "" {
		p = "/"
	}

	for i := range s.routes {
		rt := s.routes[i]
		if rt.Method != "*" && strings.ToUpper(rt.Method) != m {
			continue
		}
		if strings.HasPrefix(p, rt.PathPrefix) {
			// upstream 基础校验
			u, err := url.Parse(rt.Upstream)
			if err != nil || u.Scheme == "" || u.Host == "" {
				// 返回结果但 upstream 为空/非法会在 handler 里变 502
			}
			return &service.RouteMatchResult{
				RouteID:     rt.RouteID,
				Upstream:    rt.Upstream,
				QuotaWindow: rt.QuotaWindow,
			}, nil
		}
	}
	return nil, nil
}

var _ service.RouteService = (*TableRouteService)(nil)
