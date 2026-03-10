package router

import (
	"net/http"
	"os"
	"strconv"
	"time"

	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/cache"
	"api-gateway-platform/internal/config"
	"api-gateway-platform/internal/gateway/guards"
	gwh "api-gateway-platform/internal/gateway/handler"
	"api-gateway-platform/internal/gateway/impl"
	gwsvc "api-gateway-platform/internal/gateway/service"
	"api-gateway-platform/internal/middleware"
	"api-gateway-platform/internal/repo"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewGatewayEngine：网关数据面 Gin Engine
func NewGatewayEngine(deps *bootstrap.DepsWithConfig[config.GatewayConfig]) *gin.Engine {
	r := gin.New()

	// 保持你现有 middlewares.go 不动
	for _, m := range GatewayMiddlewares(deps) {
		r.Use(m)
	}

	// 过载保护（全局）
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

func registerGatewayRoutes(r *gin.Engine, deps *bootstrap.DepsWithConfig[config.GatewayConfig]) {
	// ---- builtin: healthz / readyz ----
	r.GET("/healthz", gwh.Healthz())

	rh := gwh.NewReadyHandler(func(c *gin.Context) (bool, map[string]string) {
		if deps == nil || deps.Deps == nil || deps.Ready == nil {
			return true, map[string]string{"deps": "not_configured"}
		}
		return deps.Ready.Evaluate(c.Request.Context())
	})
	r.GET("/readyz", rh.ReadyZ())

	// ---- metrics（allowlist）----
	metricsPath := "/metrics"
	if deps != nil && deps.Cfg != nil && deps.Cfg.Observability.Metrics.Path != "" {
		metricsPath = deps.Cfg.Observability.Metrics.Path
	}
	if deps != nil && deps.Deps != nil && deps.Registry != nil &&
		(deps.Cfg == nil || deps.Cfg.Observability.Metrics.Enabled) {
		allow := []string{"127.0.0.1/32"}
		if deps.Cfg != nil && len(deps.Cfg.Observability.Metrics.AllowCIDRs) > 0 {
			allow = deps.Cfg.Observability.Metrics.AllowCIDRs
		}
		al := middleware.NewAllowList(allow)
		r.GET(metricsPath, al.Middleware(), gin.WrapH(promhttp.HandlerFor(deps.Registry, promhttp.HandlerOpts{})))
	}

	// ---- 依赖检查 ----
	if deps == nil || deps.Deps == nil || deps.Gorm == nil || deps.Redis == nil {
		r.NoRoute(func(c *gin.Context) {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": gin.H{
					"code":    "gateway_not_ready",
					"message": "gateway dependencies not configured",
					"rid":     middleware.GetRequestID(c),
				},
			})
		})
		return
	}

	// ------------------------------------------------------------
	// headers / dependency mode
	// ------------------------------------------------------------
	apiKeyHeader := "X-Api-Key"
	if deps.Cfg != nil {
		if h := deps.Cfg.Gateway.Headers.RequestID.Header; h != "" {

		}
		if h := deps.Cfg.Gateway.Headers.APIKey.Header; h != "" {
			apiKeyHeader = h
		}
	}

	mode := guards.FailClose
	if deps.Cfg != nil && deps.Cfg.Gateway.Limits.DependencyFailureMode != "" {
		mode = guards.ParseDependencyMode(deps.Cfg.Gateway.Limits.DependencyFailureMode)
	} else if v := os.Getenv("GATEWAY_DEP_MODE"); v != "" {
		mode = guards.ParseDependencyMode(v)
	}
	_ = mode // 预留给后续 dependency mode 更精细控制

	// ------------------------------------------------------------
	// repo（参考 admin_router 的装配风格）
	// ------------------------------------------------------------
	tenantRepo := repo.NewTenantRepo(deps.Gorm)
	keyRepo := repo.NewKeyRepo(deps.Gorm)
	routeRepo := repo.NewRouteRepo(deps.Gorm)
	aclRepo := repo.NewACLRepo(deps.Gorm)
	featureFlagRepo := repo.NewFeatureFlagRepo(deps.Gorm)
	auditRepo := repo.NewAuditRepo(deps.Gorm)

	// ------------------------------------------------------------
	// cache / redis
	// ------------------------------------------------------------
	keys := cache.DefaultKeys()

	// 可按需要从配置映射 key prefix；当前先给一套稳定默认值
	if deps.Cfg != nil {
		// 这里如果你后面在 GatewayConfig 里加了 RedisKeyPrefix，可以直接接进来：
		// keys.Prefix = strings.TrimSpace(deps.Cfg.Gateway.Cache.Prefix)
	}

	apiKeyCacheTTL := 60 * time.Second
	aclCacheTTL := 60 * time.Second
	rateStateTTL := 60 * time.Second
	quotaStateTTL := 24 * time.Hour

	// 如果你后面配置里有专门 cache/ratelimit/quota TTL 字段，可以直接覆盖这里
	apikeyCache := cache.NewAPIKeyCache(deps.Redis, keys, apiKeyCacheTTL)
	aclCache := cache.NewACLCache(deps.Redis, keys, aclCacheTTL)
	rateLimiter := cache.NewTokenBucketLimiter(deps.Redis, keys, rateStateTTL)
	quotaWindow := cache.NewQuotaWindow(deps.Redis, keys, quotaStateTTL)

	// ------------------------------------------------------------
	// service
	// ------------------------------------------------------------
	authSvc := gwsvc.NewAuthService(keyRepo, tenantRepo, apikeyCache, deps.Logger)
	routeSvc := gwsvc.NewRouteService(routeRepo, deps.Logger)
	aclSvc := gwsvc.NewACLService(aclRepo, keyRepo, apikeyCache, aclCache, deps.Logger)
	rateSvc := gwsvc.NewRateLimitService(routeSvc, keyRepo, apikeyCache, rateLimiter, deps.Logger)
	quotaSvc := gwsvc.NewQuotaService(routeSvc, keyRepo, apikeyCache, quotaWindow, deps.Logger)
	flagSvc := gwsvc.NewFeatureFlagService(featureFlagRepo, deps.Logger)
	auditSvc := gwsvc.NewAuditService(auditRepo, deps.Logger)

	// ------------------------------------------------------------
	// impl / transport
	// ------------------------------------------------------------
	transport := impl.NewGatewayTransport()

	// ------------------------------------------------------------
	// handler
	// ------------------------------------------------------------
	proxyH := gwh.NewProxyHandler(
		routeSvc,
		auditSvc,
		transport,
		deps.Logger,
	).Handle()

	// ------------------------------------------------------------
	// proxy route group
	// 保持 middlewares.go 不动，这里只给 /proxy 叠加业务治理链
	// ------------------------------------------------------------
	proxyGroup := r.Group("/proxy")

	proxyGroup.Use(
		middleware.APIKeyAuth(apiKeyHeader, authSvc),
		middleware.RouteLookup(routeSvc),
		middleware.ACL(aclSvc),
		middleware.RateLimit(rateSvc),
		middleware.Quota(quotaSvc),
		middleware.FeatureFlag(flagSvc),
	)

	proxyGroup.Any("/*proxyPath", func(c *gin.Context) {
		p := c.Param("proxyPath")
		if p == "" {
			p = "/"
		}
		c.Request.URL.Path = p
		proxyH(c)
	})

	// ---- default 404 ----
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": gin.H{
				"code":    "not_found",
				"message": "route not found",
				"rid":     middleware.GetRequestID(c),
			},
		})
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
