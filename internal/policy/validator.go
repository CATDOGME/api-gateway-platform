package policy

import (
	"fmt"
	"strings"
)

// ValidateSnapshot：快照校验（防误杀/防冲突/防空配置）
//
// v0 校验点：
// 1) default qps/burst/quota > 0
// 2) tenant/key/route 基本合法性（enabled、id、pattern 等）
// 3) 路由冲突（同 tenant 同 method 下 exact 重复、regex 无效等）
// 4) upstream 非空
func ValidateSnapshot(s *Snapshot) error {
	if s == nil {
		return fmt.Errorf("nil snapshot")
	}
	if s.Policy.DefaultQPS <= 0 || s.Policy.DefaultBurst <= 0 || s.Policy.DefaultDailyQuota <= 0 {
		return fmt.Errorf("invalid default policy: qps/burst/quota must be > 0")
	}

	// key 校验
	for _, k := range s.KeysByKey {
		if k.ID <= 0 || k.TenantID <= 0 || strings.TrimSpace(k.Key) == "" {
			return fmt.Errorf("invalid apikey meta: id/tenant/key")
		}
		// 允许 qps/burst/quota 由 defaults 填充
		if k.QPS <= 0 || k.Burst <= 0 || k.DailyQuota <= 0 {
			return fmt.Errorf("invalid apikey limits for key_id=%d", k.ID)
		}
	}

	// route 校验：pattern/upstreams
	seenExact := make(map[string]struct{}, 1024) // tenant|method|pattern(exact)
	for tid, rs := range s.RoutesByTenant {
		if tid <= 0 {
			return fmt.Errorf("invalid tenant id in routes")
		}
		for _, r := range rs {
			if r.ID <= 0 {
				return fmt.Errorf("invalid route id")
			}
			if r.TenantID != tid {
				return fmt.Errorf("route tenant mismatch route_id=%d", r.ID)
			}
			if strings.TrimSpace(r.Pattern) == "" {
				return fmt.Errorf("empty route pattern route_id=%d", r.ID)
			}
			if len(r.Upstreams) == 0 {
				return fmt.Errorf("empty upstreams route_id=%d", r.ID)
			}
			for _, up := range r.Upstreams {
				if strings.TrimSpace(up) == "" {
					return fmt.Errorf("empty upstream item route_id=%d", r.ID)
				}
			}

			// exact 冲突检查（prefix/regex 不在这里静态判断）
			if isExactPattern(r.Pattern) {
				key := fmt.Sprintf("%d|%s|%s", r.TenantID, strings.ToUpper(r.Method), r.Pattern)
				if _, ok := seenExact[key]; ok {
					return fmt.Errorf("duplicate exact route: %s", key)
				}
				seenExact[key] = struct{}{}
			}
		}
	}

	// 编译后 matcher 必须存在
	if s.compiled == nil || s.compiled.matchers == nil {
		return fmt.Errorf("snapshot not compiled")
	}
	return nil
}

func isExactPattern(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" {
		return false
	}
	if strings.HasPrefix(p, "~") {
		return false
	}
	if strings.HasSuffix(p, "/*") {
		return false
	}
	return true
}
