package service

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"

	"api-gateway-platform/internal/cache"
	"api-gateway-platform/internal/repo"

	"go.uber.org/zap"
)

type APIKeyAuthMeta struct {
	KeyID      int64           `json:"key_id"`
	TenantID   int64           `json:"tenant_id"`
	Name       string          `json:"name"`
	Status     string          `json:"status"`
	KeyPrefix  string          `json:"key_prefix,omitempty"`
	HashAlgo   string          `json:"hash_algo,omitempty"`
	MetaJSON   json.RawMessage `json:"meta_json,omitempty"`
	ScopesJSON json.RawMessage `json:"scopes_json,omitempty"`
	ExpiresAt  any             `json:"expires_at,omitempty"`
	RevokedAt  any             `json:"revoked_at,omitempty"`
	LastUsedAt any             `json:"last_used_at,omitempty"`
	UpdatedAt  any             `json:"updated_at,omitempty"`
}

type AuthService struct {
	keys    repo.KeyRepository
	tenants repo.TenantRepository
	keyc    *cache.APIKeyCache
	lg      *zap.Logger
}

func NewAuthService(
	keys repo.KeyRepository,
	tenants repo.TenantRepository,
	keyCache *cache.APIKeyCache,
	lg *zap.Logger,
) *AuthService {
	return &AuthService{
		keys:    keys,
		tenants: tenants,
		keyc:    keyCache,
		lg:      loggerOrNop(lg),
	}
}

// Authenticate implements middleware.APIKeyAuthService.
func (s *AuthService) Authenticate(ctx context.Context, apiKey string) (any, int64, error) {
	if s == nil || s.keys == nil || s.tenants == nil {
		return nil, 0, newSvcError(http.StatusServiceUnavailable, "auth_unavailable", "auth dependency unavailable", nil)
	}

	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "missing api key", nil)
	}

	keyHash := sha256Hex(apiKey)

	// 1) cache-first
	if s.keyc != nil {
		cm, err := s.keyc.GetByHash(ctx, keyHash)
		if err == nil && cm != nil {
			switch strings.ToLower(strings.TrimSpace(cm.Status)) {
			case string(repo.KeyStatusDisabled):
				return nil, 0, newSvcError(http.StatusForbidden, "forbidden", "api key disabled", nil)
			case string(repo.KeyStatusRevoked):
				return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "api key revoked", nil)
			case string(repo.KeyStatusActive):
				// 继续判断过期 / tenant
			default:
				return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "invalid api key status", nil)
			}

			if cm.RevokedAt != nil {
				return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "api key revoked", nil)
			}
			if cm.ExpiresAt != nil && cm.ExpiresAt.UTC().Before(nowUTC()) {
				return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "api key expired", nil)
			}

			t, err := s.tenants.GetByID(ctx, cm.TenantID)
			if err != nil {
				if errors.Is(err, repo.ErrNotFound) {
					return nil, 0, newSvcError(http.StatusForbidden, "forbidden", "tenant not found", err)
				}
				return nil, 0, newSvcError(http.StatusServiceUnavailable, "auth_unavailable", "tenant lookup failed", err)
			}
			if t == nil || !t.Enabled {
				return nil, 0, newSvcError(http.StatusForbidden, "forbidden", "tenant disabled", nil)
			}

			meta := &APIKeyAuthMeta{
				KeyID:      cm.KeyID,
				TenantID:   cm.TenantID,
				Name:       cm.Name,
				Status:     cm.Status,
				KeyPrefix:  cm.KeyPrefix,
				HashAlgo:   cm.HashAlgo,
				MetaJSON:   cm.MetaJSON,
				ScopesJSON: cm.ScopesJSON,
				ExpiresAt:  cm.ExpiresAt,
				RevokedAt:  cm.RevokedAt,
				LastUsedAt: cm.LastUsedAt,
				UpdatedAt:  cm.UpdatedAt,
			}
			bestEffortTouchLastUsed(s.keys, cm.KeyID, nowUTC(), net.IP(nil), s.lg)
			return meta, cm.TenantID, nil
		}
	}

	// 2) repo fallback
	k, err := s.keys.GetByHash(ctx, keyHash)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "invalid api key", err)
		}
		return nil, 0, newSvcError(http.StatusServiceUnavailable, "auth_unavailable", "auth lookup failed", err)
	}

	switch k.Status {
	case repo.KeyStatusActive:
	case repo.KeyStatusDisabled:
		return nil, 0, newSvcError(http.StatusForbidden, "forbidden", "api key disabled", nil)
	case repo.KeyStatusRevoked:
		return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "api key revoked", nil)
	default:
		return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "invalid api key status", nil)
	}

	if k.RevokedAt != nil {
		return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "api key revoked", nil)
	}
	if k.ExpiresAt != nil && k.ExpiresAt.UTC().Before(nowUTC()) {
		return nil, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "api key expired", nil)
	}

	t, err := s.tenants.GetByID(ctx, k.TenantID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, 0, newSvcError(http.StatusForbidden, "forbidden", "tenant not found", err)
		}
		return nil, 0, newSvcError(http.StatusServiceUnavailable, "auth_unavailable", "tenant lookup failed", err)
	}
	if t == nil || !t.Enabled {
		return nil, 0, newSvcError(http.StatusForbidden, "forbidden", "tenant disabled", nil)
	}

	meta := &APIKeyAuthMeta{
		KeyID:      k.ID,
		TenantID:   k.TenantID,
		Name:       k.Name,
		Status:     string(k.Status),
		KeyPrefix:  k.KeyPrefix,
		HashAlgo:   k.HashAlgo,
		MetaJSON:   k.MetaJSON,
		ScopesJSON: k.ScopesJSON,
		ExpiresAt:  k.ExpiresAt,
		RevokedAt:  k.RevokedAt,
		LastUsedAt: k.LastUsedAt,
		UpdatedAt:  k.UpdatedAt,
	}

	if s.keyc != nil {
		_ = s.keyc.SetByHash(ctx, keyHash, &cache.APIKeyMeta{
			KeyID:      k.ID,
			TenantID:   k.TenantID,
			Status:     string(k.Status),
			Name:       k.Name,
			KeyPrefix:  k.KeyPrefix,
			HashAlgo:   k.HashAlgo,
			MetaJSON:   k.MetaJSON,
			ScopesJSON: k.ScopesJSON,
			ExpiresAt:  k.ExpiresAt,
			RevokedAt:  k.RevokedAt,
			LastUsedAt: k.LastUsedAt,
			UpdatedAt:  k.UpdatedAt,
		})
	}

	bestEffortTouchLastUsed(s.keys, k.ID, nowUTC(), net.IP(nil), s.lg)
	return meta, k.TenantID, nil
}
