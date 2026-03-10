package service

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"api-gateway-platform/internal/repo"

	"go.uber.org/zap"
)

type FeatureFlagService struct {
	repo repo.FeatureFlagRepository
	lg   *zap.Logger
}

func NewFeatureFlagService(r repo.FeatureFlagRepository, lg *zap.Logger) *FeatureFlagService {
	return &FeatureFlagService{
		repo: r,
		lg:   loggerOrNop(lg),
	}
}

// Evaluate implements middleware.FeatureFlagService.
func (s *FeatureFlagService) Evaluate(ctx context.Context, tenantID int64, apiKey string, headers map[string]string) (map[string]bool, error) {
	if s == nil || s.repo == nil {
		return nil, newSvcError(http.StatusServiceUnavailable, "featureflag_unavailable", "feature flag dependency unavailable", nil)
	}
	if tenantID <= 0 {
		return map[string]bool{}, nil
	}

	enabled := true
	flags, _, err := s.repo.List(ctx, repo.FeatureFlagListQuery{
		TenantID: tenantID,
		Enabled:  &enabled,
		Limit:    200,
		Offset:   0,
	})
	if err != nil {
		return nil, newSvcError(http.StatusServiceUnavailable, "featureflag_unavailable", "feature flag list failed", err)
	}

	h := canonicalHeaders(headers)
	out := make(map[string]bool, len(flags))
	for _, ff := range flags {
		if !ff.Enabled {
			continue
		}
		ok := true
		if len(strings.TrimSpace(string(ff.RulesJSON))) > 0 {
			ok = evalFeatureFlagRules(json.RawMessage(ff.RulesJSON), apiKey, h)
		}
		out[ff.Key] = ok
	}
	return out, nil
}

func evalFeatureFlagRules(raw json.RawMessage, apiKey string, headers map[string]string) bool {
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return false
	}

	if v, ok := obj["header_equals"]; ok {
		if !matchHeaderEquals(v, headers) {
			return false
		}
	}
	if v, ok := obj["header_exists"]; ok {
		if !matchHeaderExists(v, headers) {
			return false
		}
	}
	if v, ok := obj["api_key_prefixes"]; ok {
		if !matchAPIKeyPrefixes(v, apiKey) {
			return false
		}
	}
	if v, ok := obj["percent"]; ok {
		if !matchPercent(v, apiKey) {
			return false
		}
	}
	return true
}

func matchHeaderEquals(v any, headers map[string]string) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	for k, vv := range m {
		want := strings.TrimSpace(toString(vv))
		got := headers[http.CanonicalHeaderKey(strings.TrimSpace(k))]
		if got != want {
			return false
		}
	}
	return true
}

func matchHeaderExists(v any, headers map[string]string) bool {
	arr, ok := v.([]any)
	if !ok {
		return false
	}
	for _, item := range arr {
		k := http.CanonicalHeaderKey(strings.TrimSpace(toString(item)))
		if _, ok := headers[k]; !ok {
			return false
		}
	}
	return true
}

func matchAPIKeyPrefixes(v any, apiKey string) bool {
	arr, ok := v.([]any)
	if !ok {
		return false
	}
	for _, item := range arr {
		pfx := strings.TrimSpace(toString(item))
		if pfx != "" && strings.HasPrefix(apiKey, pfx) {
			return true
		}
	}
	return false
}

func matchPercent(v any, seed string) bool {
	p, ok := toInt(v)
	if !ok {
		return false
	}
	if p <= 0 {
		return false
	}
	if p >= 100 {
		return true
	}
	return bucketPercent(seed) < p
}
