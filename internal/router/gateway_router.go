package router

import (
	"os"
	"strconv"

	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/gateway/guards"
	gwh "api-gateway-platform/internal/gateway/handler"
	"api-gateway-platform/internal/gateway/impl"
	"api-gateway-platform/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewGatewayEngine：网关数据面 Gin Engine
func NewGatewayEngine(deps *bootstrap.DepsWithConfig) *gin.Engine {
	r := gin.New()

	// 统一中间件装配
	for _, m := range GatewayMiddlewares(deps) {
		r.Use(m)
	}

	// 过载保护（in-flight）
	overEnabled := envBool("GATEWAY_OVERLOAD_ENABLED", false)
	maxInFlight := envInt("GATEWAY_MAX_INFLIGHT", 0)
	if deps != nil && deps.Cfg != nil {
		overEnabled = deps.Cfg.Gateway.Limits.Overload.Enabled
		maxInFlight = deps.Cfg.Gateway.Limits.Overload.MaxInFlight
	}
	r.Use(guards.NewOverloadGuard(overEnabled, maxInFlight).Middleware())

	registerGatewayRoutes(r, deps)
	return r
}

func registerGatewayRoutes(r *gin.Engine, deps *bootstrap.DepsWithConfig) {
	// builtin: healthz/readyz
	r.GET("/healthz", gwh.Healthz())

	rh := gwh.NewReadyHandler(func(c *gin.Context) (bool, map[string]string) {
		if deps == nil || deps.Deps == nil || deps.Ready == nil {
			return true, map[string]string{"deps": "not_configured"}
		}
		return deps.Ready.Evaluate(c.Request.Context())
	})
	r.GET("/readyz", rh.ReadyZ())

	// metrics：建议 allowlist（这里放到 router 层挂载，避免影响业务链路）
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

	// ---- proxy (real) ----
	reqIDHeader := "X-Request-Id"
	apiKeyHeader := "X-Api-Key"
	if deps != nil && deps.Cfg != nil {
		if h := deps.Cfg.Gateway.Headers.RequestID.Header; h != "" {
			reqIDHeader = h
		}
		if h := deps.Cfg.Gateway.Headers.APIKey.Header; h != "" {
			apiKeyHeader = h
		}
	}

	mode := guards.FailClose
	if deps != nil && deps.Cfg != nil && deps.Cfg.Gateway.Limits.DependencyFailureMode != "" {
		mode = guards.ParseDependencyMode(deps.Cfg.Gateway.Limits.DependencyFailureMode)
	} else if v := os.Getenv("GATEWAY_DEP_MODE"); v != "" {
		mode = guards.ParseDependencyMode(v)
	}

	// v0：依赖用 stub/占位（后续你在 internal/gateway/service 接入 mysql/redis 即可）
	auth := impl.NewAuthStub()
	matcher := impl.NewTableMatcherFromConfig(nil)
	if deps != nil {
		matcher = impl.NewTableMatcherFromConfig(deps.Cfg) // YAML dev_routes
	}
	audit := impl.NewNoopAudit()
	transport := impl.NewGatewayTransport()

	ph := gwh.NewProxyHandler(
		mode,
		reqIDHeader,
		apiKeyHeader,
		auth,
		nil, // acl svc
		nil, // ratelimit svc
		nil, // quota svc
		audit,
		matcher,
		transport,
	)

	// 避免 /*proxyPath 与 /healthz 冲突：放到 /proxy 前缀下
	proxyHF := ph.Handle()
	proxyGroup := r.Group("/proxy")
	proxyGroup.Any("/*proxyPath", func(c *gin.Context) {
		// strip /proxy
		c.Request.URL.Path = c.Param("proxyPath")
		proxyHF(c)
	})
}

func envBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	switch v {
	case "1", "true", "TRUE", "True", "yes", "YES", "on", "ON":
		return true
	case "0", "false", "FALSE", "False", "no", "NO", "off", "OFF":
		return false
	default:
		return def
	}
}

func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
