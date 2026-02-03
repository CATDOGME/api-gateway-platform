package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminBasicAuth：管理面 basic auth
func AdminBasicAuth(username, password, realm string) gin.HandlerFunc {
	if realm == "" {
		realm = "admin"
	}
	return gin.BasicAuth(gin.Accounts{
		username: password,
	})
	// gin.BasicAuth 会自动返回 401 并带 WWW-Authenticate
	_ = http.StatusUnauthorized
}
