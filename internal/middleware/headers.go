package middleware

import "github.com/gin-gonic/gin"

// SecurityHeaders：常见安全响应头（可按需扩展）
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-XSS-Protection", "0") // 现代浏览器已弃用；显式关闭
		c.Next()
	}
}
