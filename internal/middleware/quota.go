package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type QuotaService interface {
	Consume(ctx context.Context, tenantID int64, apiKey string, routeID int64) (allowed bool, remaining int64, resetAfter time.Duration, err error)
}

// Quota：配额（通常在 ratelimit 之后执行）
func Quota(svc QuotaService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if svc == nil {
			c.Next()
			return
		}

		tenantID := getInt64(c, CtxKeyTenantID)
		routeID := getInt64(c, CtxKeyRouteID)
		apiKey := getString(c, CtxKeyAPIKey)

		allowed, remaining, resetAfter, err := svc.Consume(c.Request.Context(), tenantID, apiKey, routeID)
		if err != nil {
			_ = c.Error(err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": gin.H{"code": "quota_unavailable", "message": "quota dependency error", "rid": GetRequestID(c)},
			})
			return
		}
		if !allowed {
			if remaining >= 0 {
				c.Writer.Header().Set("X-Quota-Remaining", itoa64(remaining))
			}
			if resetAfter > 0 {
				c.Writer.Header().Set("Retry-After", itoa64(int64(resetAfter.Seconds())))
			}
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{"code": "quota_exceeded", "message": "quota exceeded", "rid": GetRequestID(c)},
			})
			return
		}

		if remaining >= 0 {
			c.Writer.Header().Set("X-Quota-Remaining", itoa64(remaining))
		}
		c.Next()
	}
}
