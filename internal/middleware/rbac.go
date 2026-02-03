package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RBAC：管理面 RBAC（可选）
// - 依赖 AdminJWTAuth 把 AdminClaims 放到 CtxKeyAdminUser
// - roles 为空则放行
func RBAC(roles ...string) gin.HandlerFunc {
	need := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		if r != "" {
			need[r] = struct{}{}
		}
	}

	return func(c *gin.Context) {
		if len(need) == 0 {
			c.Next()
			return
		}

		v, ok := c.Get(CtxKeyAdminUser)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{"code": "forbidden", "message": "rbac denied", "rid": GetRequestID(c)},
			})
			return
		}

		claims, ok := v.(*AdminClaims)
		if !ok || claims == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{"code": "forbidden", "message": "rbac denied", "rid": GetRequestID(c)},
			})
			return
		}

		for _, r := range claims.Roles {
			if _, ok := need[r]; ok {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": gin.H{"code": "forbidden", "message": "rbac denied", "rid": GetRequestID(c)},
		})
	}
}
