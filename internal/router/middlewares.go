package router

import (
	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/config"
	"api-gateway-platform/internal/middleware"
	//"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 说明：这里做“装配顺序”
// - 统一 requestid/recovery/accesslog/error/timeout/bodylimit/headers/cors/metrics 等
// - gateway/admin/worker 三个进程可复用不同装配

//func GatewayMiddlewares(deps *bootstrap.DepsWithConfig) []gin.HandlerFunc {
//	lg := getZap(deps)
//
//	// defaults
//	var (
//		enableAccessLog = true
//		bodyMax         int64
//		timeout         time.Duration
//	)
//
//	if deps != nil && deps.Cfg != nil {
//		enableAccessLog = deps.Cfg.Logging.EnableAccessLog
//		bodyMax = deps.Cfg.Gateway.Limits.BodyMaxBytes
//		timeout = deps.Cfg.Gateway.Limits.Timeout()
//	}
//
//	reqIDHeader := "X-Request-Id"
//	if deps != nil && deps.Cfg != nil && deps.Cfg.Gateway.Headers.RequestID.Header != "" {
//		reqIDHeader = deps.Cfg.Gateway.Headers.RequestID.Header
//	}
//
//	var cors middleware.CORSConfig
//	if deps != nil && deps.Cfg != nil {
//		cors = middleware.CORSConfig{
//			Enabled:      deps.Cfg.Gateway.CORS.Enabled,
//			AllowOrigins: deps.Cfg.Gateway.CORS.AllowOrigins,
//			AllowMethods: deps.Cfg.Gateway.CORS.AllowMethods,
//			AllowHeaders: deps.Cfg.Gateway.CORS.AllowHeaders,
//		}
//	}
//
//	return []gin.HandlerFunc{
//		middleware.RequestID(reqIDHeader),
//		middleware.Recovery(lg),
//		middleware.AccessLog(lg, middleware.AccessLogConfig{Enabled: enableAccessLog}),
//		middleware.ErrorHandler(),
//		middleware.SecurityHeaders(),
//		middleware.BodyLimit(bodyMax),
//		middleware.Timeout(timeout),
//		middleware.CORS(cors),
//	}
//}

func AdminMiddlewares(deps *bootstrap.DepsWithConfig[config.AdminConfig]) []gin.HandlerFunc {
	lg := getZap(deps)
	enableAccessLog := true
	if deps != nil && deps.Cfg != nil {
		enableAccessLog = deps.Cfg.Logging.EnableAccessLog
	}

	reqIDHeader := "X-Request-Id"
	if deps != nil && deps.Cfg != nil && deps.Cfg.Gateway.Headers.RequestID.Header != "" {
		reqIDHeader = deps.Cfg.Gateway.Headers.RequestID.Header
	}

	return []gin.HandlerFunc{
		middleware.RequestID(reqIDHeader),
		middleware.Recovery(lg),
		middleware.AccessLog(lg, middleware.AccessLogConfig{Enabled: enableAccessLog}),
		middleware.ErrorHandler(),
		middleware.SecurityHeaders(),
	}
}

//func WorkerMiddlewares(deps *bootstrap.DepsWithConfig) []gin.HandlerFunc {
//	lg := getZap(deps)
//	reqIDHeader := "X-Request-Id"
//	if deps != nil && deps.Cfg != nil && deps.Cfg.Gateway.Headers.RequestID.Header != "" {
//		reqIDHeader = deps.Cfg.Gateway.Headers.RequestID.Header
//	}
//	return []gin.HandlerFunc{
//		middleware.RequestID(reqIDHeader),
//		middleware.Recovery(lg),
//		middleware.AccessLog(lg, middleware.AccessLogConfig{Enabled: true}),
//		middleware.ErrorHandler(),
//	}
//}

func getZap[T any](deps *bootstrap.DepsWithConfig[T]) *zap.Logger {
	if deps != nil && deps.Deps != nil && deps.Logger != nil {
		return deps.Logger
	}
	return zap.NewNop()
}

