package middleware

import (
	"github.com/gin-gonic/gin"
)

// Retry：重试（可选）
// 说明：在 Gin middleware 层无法真正“重放请求到上游”，
// 真正的重试应在 proxy/transport 层实现。
// 这里作为占位：把 retry 参数写入 context，供 proxy handler 读取。
const (
	CtxKeyRetryEnabled     = "retry_enabled"
	CtxKeyRetryMaxAttempts = "retry_max_attempts"
	CtxKeyRetryBackoffMS   = "retry_backoff_ms"
)

type RetryConfig struct {
	Enabled     bool
	MaxAttempts int
	BackoffMS   int
}

func Retry(cfg RetryConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(CtxKeyRetryEnabled, cfg.Enabled)
		c.Set(CtxKeyRetryMaxAttempts, cfg.MaxAttempts)
		c.Set(CtxKeyRetryBackoffMS, cfg.BackoffMS)
		c.Next()
	}
}
