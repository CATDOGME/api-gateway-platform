package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	CtxKeyRequestID = "request_id"
	CtxKeyTenantID  = "tenant_id"
	CtxKeyAPIKey    = "api_key"
	CtxKeyRouteID   = "route_id"
	CtxKeyFlags     = "feature_flags"
	CtxKeyAdminUser = "admin_user"
)

// RequestID：
// - 从 header 读取 request-id
// - 为空则生成
// - 写回响应头
// - 放入 gin.Context，供 accesslog / error / audit 使用
func RequestID(header string) gin.HandlerFunc {
	if header == "" {
		header = "X-Request-Id"
	}
	return func(c *gin.Context) {
		rid := strings.TrimSpace(c.GetHeader(header))
		if rid == "" {
			rid = newRID()
		}
		c.Set(CtxKeyRequestID, rid)
		c.Writer.Header().Set(header, rid)
		c.Next()
	}
}

func GetRequestID(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v, ok := c.Get(CtxKeyRequestID); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func newRID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
