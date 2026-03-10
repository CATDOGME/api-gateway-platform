package middleware

import (
	"net/http"
	"strings"

	"api-gateway-platform/internal/admin/service"

	"github.com/gin-gonic/gin"
)

func AdminAuth(authSvc *service.AdminAuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if authSvc == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "admin auth middleware not configured",
			})
			return
		}

		authz := strings.TrimSpace(c.GetHeader("Authorization"))
		if authz == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "missing authorization header",
			})
			return
		}

		const prefix = "Bearer "
		if !strings.HasPrefix(authz, prefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "invalid authorization header",
			})
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(authz, prefix))
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "empty bearer token",
			})
			return
		}

		claims, err := authSvc.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  err.Error(),
			})
			return
		}

		c.Set("admin_user_id", claims.UserID)
		c.Set("admin_username", claims.Username)
		c.Next()
	}
}
