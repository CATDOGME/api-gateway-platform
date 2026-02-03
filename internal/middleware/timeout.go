package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Timeout：请求超时（依赖下游尊重 ctx）
// - 不用 goroutine 跑 c.Next（gin.Context 不是并发安全）
// - 做法：给 Request 注入 ctx.WithTimeout；下游 DB/Redis/HTTP 要用 ctx 才会被 cancel
// - 若已超时且还未写响应，则返回 504
func Timeout(d time.Duration) gin.HandlerFunc {
	if d <= 0 {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), d)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)
		c.Next()

		if ctx.Err() == context.DeadlineExceeded && !c.Writer.Written() {
			c.AbortWithStatusJSON(http.StatusGatewayTimeout, gin.H{
				"error": gin.H{
					"code":    "timeout",
					"message": "request timeout",
					"rid":     GetRequestID(c),
				},
			})
		}
	}
}
