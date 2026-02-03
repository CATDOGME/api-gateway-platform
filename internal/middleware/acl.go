package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ACLService interface {
	Check(ctx context.Context, tenantID int64, apiKey string, method, path string, routeID int64) error
}

// ACL：访问控制
func ACL(svc ACLService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if svc == nil {
			c.Next()
			return
		}

		tenantID := getInt64(c, CtxKeyTenantID)
		apiKey, _ := c.Get(CtxKeyAPIKey)
		routeID := getInt64(c, CtxKeyRouteID)

		key, _ := apiKey.(string)
		if err := svc.Check(c.Request.Context(), tenantID, key, c.Request.Method, c.Request.URL.Path, routeID); err != nil {
			_ = c.Error(err)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{"code": "forbidden", "message": "acl denied", "rid": GetRequestID(c)},
			})
			return
		}
		c.Next()
	}
}
