package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
)

type FeatureFlagService interface {
	Evaluate(ctx context.Context, tenantID int64, apiKey string, headers map[string]string) (map[string]bool, error)
}

// FeatureFlag：灰度/开关
// - 结果写入 CtxKeyFlags（map[string]bool）
func FeatureFlag(svc FeatureFlagService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if svc == nil {
			c.Next()
			return
		}

		tenantID := getInt64(c, CtxKeyTenantID)
		apiKey := getString(c, CtxKeyAPIKey)

		// 把请求头抽成 map（只抽你关心的也行；这里全量）
		h := make(map[string]string, len(c.Request.Header))
		for k := range c.Request.Header {
			h[k] = c.GetHeader(k)
		}

		flags, err := svc.Evaluate(c.Request.Context(), tenantID, apiKey, h)
		if err == nil && flags != nil {
			c.Set(CtxKeyFlags, flags)
		}
		c.Next()
	}
}
