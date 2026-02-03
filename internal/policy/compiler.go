package policy

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// CompileSnapshot：将 RoutesByTenant 编译为只读 matcher（regex/prefix 表）
//
// 匹配优先级（同 tenant）：
// 1) exact
// 2) prefix（更长优先）
// 3) regex
func CompileSnapshot(s *Snapshot) error {
	if s == nil {
		return fmt.Errorf("nil snapshot")
	}
	idx := &CompiledIndex{matchers: map[int64]*RouteMatcher{}}

	for tid, rs := range s.RoutesByTenant {
		m, err := compileTenantRoutes(tid, rs)
		if err != nil {
			return err
		}
		idx.matchers[tid] = m
	}

	s.compiled = idx
	return nil
}

// MatchRoute：运行时路由匹配入口（只读）
// headers 参数为灰度/特性开关预留（v0 matcher 不使用 headers）
func (s *Snapshot) MatchRoute(tenantID int64, method, path string, headers map[string]string) (*Route, bool) {
	_ = headers
	if s == nil || s.compiled == nil {
		return nil, false
	}
	m := s.compiled.matchers[tenantID]
	if m == nil {
		return nil, false
	}
	return m.Match(method, path)
}

// compiledRoute：编译后的路由规则
type compiledRoute struct {
	route Route

	method string // upper or "*"

	kind routeKind

	exact  string
	prefix string
	re     *regexp.Regexp
}

type routeKind int

const (
	kindExact routeKind = iota
	kindPrefix
	kindRegex
)

func compileTenantRoutes(tid int64, rs []Route) (*RouteMatcher, error) {
	crs := make([]compiledRoute, 0, len(rs))
	for _, r := range rs {
		if !r.Enabled {
			continue
		}
		method := strings.ToUpper(strings.TrimSpace(r.Method))
		if method == "" {
			method = "*"
		}
		pat := strings.TrimSpace(r.Pattern)
		if pat == "" {
			continue
		}

		switch {
		case strings.HasPrefix(pat, "~"):
			re, err := regexp.Compile(strings.TrimPrefix(pat, "~"))
			if err != nil {
				return nil, fmt.Errorf("compile regex route_id=%d: %w", r.ID, err)
			}
			crs = append(crs, compiledRoute{
				route:  r,
				method: method,
				kind:   kindRegex,
				re:     re,
			})
		case strings.HasSuffix(pat, "/*"):
			prefix := strings.TrimSuffix(pat, "/*")
			if prefix == "" {
				prefix = "/"
			}
			crs = append(crs, compiledRoute{
				route:  r,
				method: method,
				kind:   kindPrefix,
				prefix: prefix,
			})
		default:
			crs = append(crs, compiledRoute{
				route:  r,
				method: method,
				kind:   kindExact,
				exact:  pat,
			})
		}
	}

	// 排序：exact 先，prefix 次（长优先），regex 最后
	sort.SliceStable(crs, func(i, j int) bool {
		a, b := crs[i], crs[j]
		if a.kind != b.kind {
			return a.kind < b.kind
		}
		// prefix 更长优先
		if a.kind == kindPrefix {
			return len(a.prefix) > len(b.prefix)
		}
		return false
	})

	return &RouteMatcher{
		tenantID: tid,
		rules:    crs,
	}, nil
}

// Match：按优先级匹配（method + path）
func (m *RouteMatcher) Match(method, path string) (*Route, bool) {
	if m == nil {
		return nil, false
	}
	method = strings.ToUpper(method)
	if path == "" {
		path = "/"
	}

	for _, r := range m.rules {
		if r.method != "*" && r.method != method {
			continue
		}
		switch r.kind {
		case kindExact:
			if path == r.exact {
				rr := r.route
				return &rr, true
			}
		case kindPrefix:
			if strings.HasPrefix(path, r.prefix) {
				rr := r.route
				return &rr, true
			}
		case kindRegex:
			if r.re != nil && r.re.MatchString(path) {
				rr := r.route
				return &rr, true
			}
		}
	}
	return nil, false
}
