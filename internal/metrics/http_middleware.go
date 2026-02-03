package metrics

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// GinMiddleware：采集 HTTP 请求计数与耗时。
// 注意：path label 很容易高基数爆炸。
// 当前实现：优先 c.FullPath()（路由模板），fallback 到 URL.Path。
func GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		// 过滤内部端点（避免自采集噪声）
		if path == "/metrics" || path == "/healthz" || path == "/readyz" {
			return
		}

		status := strconv.Itoa(c.Writer.Status())
		method := c.Request.Method

		HTTPRequestsTotal.WithLabelValues(method, path, status).Inc()
		HTTPRequestDuration.WithLabelValues(method, path, status).Observe(time.Since(start).Seconds())
	}
}
