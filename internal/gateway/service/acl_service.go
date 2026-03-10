package service

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strings"

	"api-gateway-platform/internal/cache"
	"api-gateway-platform/internal/repo"

	"go.uber.org/zap"
)

type ACLService struct {
	acls repo.ACLRepository
	keys repo.KeyRepository
	keyc *cache.APIKeyCache
	aclc *cache.ACLCache
	lg   *zap.Logger
}

func NewACLService(
	acls repo.ACLRepository,
	keys repo.KeyRepository,
	keyCache *cache.APIKeyCache,
	aclCache *cache.ACLCache,
	lg *zap.Logger,
) *ACLService {
	return &ACLService{
		acls: acls,
		keys: keys,
		keyc: keyCache,
		aclc: aclCache,
		lg:   loggerOrNop(lg),
	}
}

// Check implements middleware.ACLService.
// 策略：key 专属规则优先；其次 tenant 默认规则；默认放行。
func (s *ACLService) Check(ctx context.Context, tenantID int64, apiKey string, method, path string, routeID int64) error {
	if s == nil || s.acls == nil {
		return newSvcError(http.StatusServiceUnavailable, "acl_unavailable", "acl dependency unavailable", nil)
	}
	if tenantID <= 0 {
		return newSvcError(http.StatusForbidden, "forbidden", "invalid tenant", nil)
	}

	method = normalizeMethod(method)
	path = normalizePath(path)

	keyID, _, err := resolveKeyFromRaw(ctx, apiKey, s.keys, s.keyc)
	if err != nil {
		return err
	}

	// 1) key 级 ACL
	if keyID > 0 {
		rules, err := s.loadKeyRules(ctx, keyID)
		if err != nil {
			return newSvcError(http.StatusServiceUnavailable, "acl_unavailable", "acl key lookup failed", err)
		}
		if matched, allow, ok := evalACLRules(method, path, rules); ok {
			if !allow {
				s.lg.Info("acl deny by key rule",
					zap.Int64("tenant_id", tenantID),
					zap.Int64("key_id", keyID),
					zap.String("method", method),
					zap.String("path", path),
					zap.String("rule_path", matched.Path),
				)
				return newSvcError(http.StatusForbidden, "forbidden", "acl denied", nil)
			}
			return nil
		}
	}

	// 2) tenant 默认 ACL
	rules, err := s.loadTenantRules(ctx, tenantID)
	if err != nil {
		return newSvcError(http.StatusServiceUnavailable, "acl_unavailable", "acl tenant lookup failed", err)
	}
	if matched, allow, ok := evalACLRules(method, path, rules); ok {
		if !allow {
			s.lg.Info("acl deny by tenant rule",
				zap.Int64("tenant_id", tenantID),
				zap.Int64("key_id", keyID),
				zap.String("method", method),
				zap.String("path", path),
				zap.String("rule_path", matched.Path),
			)
			return newSvcError(http.StatusForbidden, "forbidden", "acl denied", nil)
		}
		return nil
	}

	// 默认放行
	return nil
}

func (s *ACLService) loadTenantRules(ctx context.Context, tenantID int64) ([]cache.ACLDecision, error) {
	if s.aclc != nil {
		snap, err := s.aclc.GetTenant(ctx, tenantID)
		if err == nil && snap != nil && len(snap.Rules) > 0 {
			return snap.Rules, nil
		}
		if err != nil && !errors.Is(err, cache.ErrCacheMiss) && !errors.Is(err, cache.ErrInvalidArgument) {
			return nil, err
		}
	}

	rs, err := s.acls.ListByTenant(ctx, tenantID, 500, 0)
	if err != nil {
		return nil, err
	}

	out := make([]cache.ACLDecision, 0, len(rs))
	var latest int64
	var ver int64
	for _, r := range rs {
		out = append(out, cache.ACLDecision{
			Method: r.Method,
			Path:   r.Path,
			Allow:  r.Allow,
		})
		latest = maxInt64(latest, r.UpdatedAt.UTC().Unix())
		ver = maxInt64(ver, r.Version)
	}

	if s.aclc != nil {
		_ = s.aclc.SetTenant(ctx, tenantID, &cache.ACLSnapshot{
			Version:   ver,
			UpdatedAt: latest,
			Rules:     out,
		})
	}
	return out, nil
}

func (s *ACLService) loadKeyRules(ctx context.Context, keyID int64) ([]cache.ACLDecision, error) {
	if s.aclc != nil {
		snap, err := s.aclc.GetKey(ctx, keyID)
		if err == nil && snap != nil && len(snap.Rules) > 0 {
			return snap.Rules, nil
		}
		if err != nil && !errors.Is(err, cache.ErrCacheMiss) && !errors.Is(err, cache.ErrInvalidArgument) {
			return nil, err
		}
	}

	rs, err := s.acls.ListByKey(ctx, keyID, 500, 0)
	if err != nil {
		return nil, err
	}

	out := make([]cache.ACLDecision, 0, len(rs))
	var latest int64
	var ver int64
	for _, r := range rs {
		out = append(out, cache.ACLDecision{
			Method: r.Method,
			Path:   r.Path,
			Allow:  r.Allow,
		})
		latest = maxInt64(latest, r.UpdatedAt.UTC().Unix())
		ver = maxInt64(ver, r.Version)
	}

	if s.aclc != nil {
		_ = s.aclc.SetKey(ctx, keyID, &cache.ACLSnapshot{
			Version:   ver,
			UpdatedAt: latest,
			Rules:     out,
		})
	}
	return out, nil
}

func evalACLRules(method, path string, rules []cache.ACLDecision) (cache.ACLDecision, bool, bool) {
	if len(rules) == 0 {
		return cache.ACLDecision{}, false, false
	}

	candidates := make([]cache.ACLDecision, 0, len(rules))
	for _, r := range rules {
		rm := normalizeMethod(r.Method)
		rp := normalizePath(r.Path)
		if rm != "" && rm != method {
			continue
		}
		if pathHasPrefix(path, rp) {
			rr := r
			rr.Method = rm
			rr.Path = rp
			candidates = append(candidates, rr)
		}
	}
	if len(candidates) == 0 {
		return cache.ACLDecision{}, false, false
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		li := len(strings.TrimSpace(candidates[i].Path))
		lj := len(strings.TrimSpace(candidates[j].Path))
		if li != lj {
			return li > lj
		}
		if candidates[i].Allow != candidates[j].Allow {
			return !candidates[i].Allow
		}
		return false
	})

	best := candidates[0]
	return best, best.Allow, true
}
