package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// BodyLimit：限制 body 大小（防止大包拖死网关）
// - maxBytes<=0 表示不限制
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	if maxBytes <= 0 {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
