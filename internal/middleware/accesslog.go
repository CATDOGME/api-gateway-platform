package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AccessLogConfig：访问日志配置（可扩展脱敏等）
type AccessLogConfig struct {
	Enabled bool
}

// AccessLog：结构化访问日志
// - method/path/status/latency/bytes/client_ip/user_agent/rid
func AccessLog(lg *zap.Logger, cfg AccessLogConfig) gin.HandlerFunc {
	if !cfg.Enabled {
		return func(c *gin.Context) { c.Next() }
	}
	if lg == nil {
		lg = zap.NewNop()
	}

	return func(c *gin.Context) {
		start := time.Now()

		// 用 gin.ResponseWriter 包装，避免 “缺少 Hijack/Flush/CloseNotify” 的问题
		sw := &statusCaptureWriter{ResponseWriter: c.Writer}
		c.Writer = sw

		c.Next()
 
		lat := time.Since(start)
		status := sw.Status()
		size := sw.Size()

		lg.Info("access",
			zap.String("rid", GetRequestID(c)),
			zap.String("method", c.Request.Method),
			zap.String("path", c.FullPath()),
			zap.String("raw_path", c.Request.URL.Path),
			zap.Int("status", status),
			zap.Duration("latency", lat),
			zap.Int("bytes", size),
			zap.String("client_ip", c.ClientIP()),
			zap.String("ua", c.Request.UserAgent()),
		)
	}
}

// statusCaptureWriter：包装 gin.ResponseWriter，保留其完整接口实现
type statusCaptureWriter struct {
	gin.ResponseWriter
}

func (w *statusCaptureWriter) WriteHeader(code int) {
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusCaptureWriter) Write(b []byte) (int, error) {
	return w.ResponseWriter.Write(b)
}
