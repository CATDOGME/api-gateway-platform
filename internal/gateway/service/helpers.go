package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"api-gateway-platform/internal/cache"
	"api-gateway-platform/internal/repo"

	"go.uber.org/zap"
)

func loggerOrNop(lg *zap.Logger) *zap.Logger {
	if lg != nil {
		return lg
	}
	return zap.NewNop()
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func nowUTC() time.Time {
	return time.Now().UTC()
}

func normalizeMethod(m string) string {
	return strings.ToUpper(strings.TrimSpace(m))
}

func normalizePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		return "/" + p
	}
	return p
}

func pathHasPrefix(reqPath, routePrefix string) bool {
	reqPath = normalizePath(reqPath)
	routePrefix = normalizePath(routePrefix)

	if routePrefix == "/" {
		return true
	}
	if reqPath == routePrefix {
		return true
	}
	if strings.HasPrefix(reqPath, routePrefix) {
		if strings.HasSuffix(routePrefix, "/") {
			return true
		}
		if len(reqPath) > len(routePrefix) && reqPath[len(routePrefix)] == '/' {
			return true
		}
	}
	return false
}

func chooseLongestPrefix(path string, routes []repo.Route) *repo.Route {
	var best *repo.Route
	bestLen := -1
	for i := range routes {
		r := routes[i]
		if !r.Enabled {
			continue
		}
		if pathHasPrefix(path, r.PathPrefix) {
			if l := len(strings.TrimSpace(r.PathPrefix)); l > bestLen {
				rr := r
				best = &rr
				bestLen = l
			}
		}
	}
	return best
}

func resolveKeyFromRaw(
	ctx context.Context,
	rawAPIKey string,
	keyRepo repo.KeyRepository,
	keyCache *cache.APIKeyCache,
) (keyID int64, tenantID int64, err error) {
	rawAPIKey = strings.TrimSpace(rawAPIKey)
	if rawAPIKey == "" {
		return 0, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "missing api key", nil)
	}
	if keyRepo == nil {
		return 0, 0, newSvcError(http.StatusServiceUnavailable, "auth_unavailable", "key repository unavailable", nil)
	}

	keyHash := sha256Hex(rawAPIKey)

	if keyCache != nil {
		meta, err := keyCache.GetByHash(ctx, keyHash)
		if err == nil && meta != nil && meta.KeyID > 0 {
			return meta.KeyID, meta.TenantID, nil
		}
	}

	k, err := keyRepo.GetByHash(ctx, keyHash)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return 0, 0, newSvcError(http.StatusUnauthorized, "unauthorized", "invalid api key", err)
		}
		return 0, 0, newSvcError(http.StatusServiceUnavailable, "auth_unavailable", "key lookup failed", err)
	}
	return k.ID, k.TenantID, nil
}

func bestEffortTouchLastUsed(
	keyRepo repo.KeyRepository,
	keyID int64,
	at time.Time,
	ip net.IP,
	lg *zap.Logger,
) {
	if keyRepo == nil || keyID <= 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := keyRepo.TouchLastUsed(ctx, keyID, at.UTC(), ip); err != nil && lg != nil {
			lg.Warn("touch api key last_used failed", zap.Int64("key_id", keyID), zap.Error(err))
		}
	}()
}

func bucketPercent(seed string) int {
	// 简单稳定 hash，够灰度分桶
	var h uint32 = 2166136261
	for i := 0; i < len(seed); i++ {
		h ^= uint32(seed[i])
		h *= 16777619
	}
	return int(h % 100)
}

func canonicalHeaders(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[http.CanonicalHeaderKey(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	return out
}

func toString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		return ""
	}
}

func toInt(v any) (int, bool) {
	switch x := v.(type) {
	case float64:
		return int(x), true
	case int:
		return x, true
	case int64:
		return int(x), true
	default:
		return 0, false
	}
}

func maxInt64(a, b int64) int64 {
	if a >= b {
		return a
	}
	return b
}
