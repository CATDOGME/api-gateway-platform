package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AdminClaims struct {
	Subject string
	Roles   []string
}

type AdminJWTVerifier interface {
	Verify(ctx context.Context, token string) (*AdminClaims, error)
}

// AdminJWTAuth：管理面 JWT（可选）
// - header: Authorization: Bearer <token>
// - 验证成功：写入 CtxKeyAdminUser
func AdminJWTAuth(verifier AdminJWTVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		if verifier == nil {
			c.Next()
			return
		}

		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "unauthorized", "message": "missing authorization", "rid": GetRequestID(c)},
			})
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "unauthorized", "message": "invalid authorization", "rid": GetRequestID(c)},
			})
			return
		}

		claims, err := verifier.Verify(c.Request.Context(), strings.TrimSpace(parts[1]))
		if err != nil || claims == nil || claims.Subject == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "unauthorized", "message": "invalid token", "rid": GetRequestID(c)},
			})
			return
		}

		c.Set(CtxKeyAdminUser, claims)
		c.Next()
	}
}
