package router

import (
	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewWorkerEngine：audit-worker 可选的 HTTP（通常只暴露 /metrics /healthz）
func NewWorkerEngine(deps *bootstrap.DepsWithConfig) *gin.Engine {
	r := gin.New()
	for _, m := range WorkerMiddlewares(deps) {
		r.Use(m)
	}

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	metricsPath := "/metrics"
	if deps != nil && deps.Cfg != nil && deps.Cfg.Observability.Metrics.Path != "" {
		metricsPath = deps.Cfg.Observability.Metrics.Path
	}
	if deps != nil && deps.Deps != nil && deps.Registry != nil && (deps.Cfg == nil || deps.Cfg.Observability.Metrics.Enabled) {
		allow := []string{"127.0.0.1/32"}
		if deps != nil && deps.Cfg != nil && len(deps.Cfg.Observability.Metrics.AllowCIDRs) > 0 {
			allow = deps.Cfg.Observability.Metrics.AllowCIDRs
		}
		al := middleware.NewAllowList(allow)
		r.GET(metricsPath, al.Middleware(), gin.WrapH(promhttp.HandlerFor(deps.Registry, promhttp.HandlerOpts{})))
	}

	return r
}
