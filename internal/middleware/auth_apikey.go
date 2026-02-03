package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// APIKeyAuthService：网关 APIKey 鉴权服务（由 internal/gateway/service 实现）
type APIKeyAuthService interface {
	Authenticate(ctx context.Context, apiKey string) (meta any, tenantID int64, err error)
}

// APIKeyAuth：
// - 从 header 取 key
// - 调 service 校验并拿到 meta/tenant
// - 写入 context：CtxKeyAPIKey / CtxKeyTenantID / "apikey_meta"
func APIKeyAuth(header string, svc APIKeyAuthService) gin.HandlerFunc {
	if header == "" {
		header = "X-Api-Key"
	}
	return func(c *gin.Context) {
		if svc == nil {
			// 未配置鉴权：默认拒绝更安全（你也可改成放行）
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "unauthorized", "message": "auth not configured", "rid": GetRequestID(c)},
			})
			return
		}

		key := strings.TrimSpace(c.GetHeader(header))
		if key == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "unauthorized", "message": "missing api key", "rid": GetRequestID(c)},
			})
			return
		}

		meta, tenantID, err := svc.Authenticate(c.Request.Context(), key)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		c.Set(CtxKeyAPIKey, key)
		if tenantID > 0 {
			c.Set(CtxKeyTenantID, tenantID)
		}
		c.Set("apikey_meta", meta)
		c.Next()
	}
}
