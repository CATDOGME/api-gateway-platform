package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type RateLimitService interface {
	Allow(ctx context.Context, tenantID int64, apiKey string, routeID int64) (allowed bool, remaining int64, retryAfter time.Duration, err error)
}

// RateLimit：限流
func RateLimit(svc RateLimitService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if svc == nil {
			c.Next()
			return
		}

		tenantID := getInt64(c, CtxKeyTenantID)
		routeID := getInt64(c, CtxKeyRouteID)
		apiKey := getString(c, CtxKeyAPIKey)

		allowed, remaining, retryAfter, err := svc.Allow(c.Request.Context(), tenantID, apiKey, routeID)
		if err != nil {
			_ = c.Error(err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": gin.H{"code": "ratelimit_unavailable", "message": "ratelimit dependency error", "rid": GetRequestID(c)},
			})
			return
		}
		if !allowed {
			if remaining >= 0 {
				c.Writer.Header().Set("X-RateLimit-Remaining", itoa64(remaining))
			}
			if retryAfter > 0 {
				c.Writer.Header().Set("Retry-After", itoa64(int64(retryAfter.Seconds())))
			}
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{"code": "rate_limited", "message": "too many requests", "rid": GetRequestID(c)},
			})
			return
		}

		if remaining >= 0 {
			c.Writer.Header().Set("X-RateLimit-Remaining", itoa64(remaining))
		}
		c.Next()
	}
}

// ---- helpers (放到任意 middleware/*.go 末尾即可) ----

func getInt64(c *gin.Context, key string) int64 {
	if c == nil {
		return 0
	}
	v, ok := c.Get(key)
	if !ok {
		return 0
	}
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case uint64:
		return int64(x)
	default:
		return 0
	}
}

func getString(c *gin.Context, key string) string {
	if c == nil {
		return ""
	}
	v, ok := c.Get(key)
	if !ok {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func itoa64(n int64) string {
	// 避免引入 strconv 到多个文件；你也可以改成 strconv.FormatInt
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [32]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
