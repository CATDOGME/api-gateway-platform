package router

import (
	"api-gateway-platform/internal/config"
	"net/http"

	"api-gateway-platform/internal/admin/handler"
	"api-gateway-platform/internal/admin/service"
	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/middleware"
	"api-gateway-platform/internal/repo"

	gwh "api-gateway-platform/internal/gateway/handler"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewAdminEngine(deps *bootstrap.DepsWithConfig[config.AdminConfig]) *gin.Engine {
	r := gin.New()
	for _, m := range AdminMiddlewares(deps) {
		r.Use(m)
	}

	// ---- probes ----
	r.GET("/healthz", gwh.Healthz())
	rh := gwh.NewReadyHandler(func(c *gin.Context) (bool, map[string]string) {
		if deps == nil || deps.Deps == nil || deps.Ready == nil {
			return true, map[string]string{"deps": "not_configured"}
		}
		return deps.Ready.Evaluate(c.Request.Context())
	})
	r.GET("/readyz", rh.ReadyZ())

	// ---- metrics (allowlist) ----
	metricsPath := "/metrics"
	cfg, _ := deps.Cfg.(*config.AdminConfig)
	if deps != nil && deps.Cfg != nil && cfg.Observability.Metrics.Path != "" {
		metricsPath = cfg.Observability.Metrics.Path
	}
	if deps != nil && deps.Deps != nil && deps.Registry != nil && (deps.Cfg == nil || cfg.Observability.Metrics.Enabled) {
		allow := []string{"127.0.0.1/32"}
		if deps.Cfg != nil && len(cfg.Observability.Metrics.AllowCIDRs) > 0 {
			allow = cfg.Observability.Metrics.AllowCIDRs
		}
		al := middleware.NewAllowList(allow)
		r.GET(metricsPath, al.Middleware(), gin.WrapH(promhttp.HandlerFor(deps.Registry, promhttp.HandlerOpts{})))
	}

	tenantRepo := repo.NewTenantRepo(deps.Gorm)
	keyRepo := repo.NewKeyRepo(deps.Gorm)
	routeRepo := repo.NewRouteRepo(deps.Gorm)
	aclRepo := repo.NewACLRepo(deps.Gorm)
	policyRepo := repo.NewPolicyRepo(deps.Gorm)
	policyVerRepo := repo.NewPolicyVersionRepo(deps.Gorm)
	featureFlagRepo := repo.NewFeatureFlagRepo(deps.Gorm)
	auditRepo := repo.NewAuditRepo(deps.Gorm)
	rbacRepo := repo.NewRBACRepo(deps.Gorm)

	tenantSvc := service.NewTenantService(tenantRepo)
	keySvc := service.NewKeyService(keyRepo, tenantRepo)
	routeSvc := service.NewRouteService(routeRepo)
	policySvc := service.NewPolicyService(policyRepo, aclRepo, tenantRepo, keyRepo, routeRepo)
	featureFlagSvc := service.NewFeatureFlagService(featureFlagRepo)
	auditSvc := service.NewAuditService(auditRepo)
	publishSvc := service.NewPublishService(
		policySvc,
		policyVerRepo,
		deps,
	)
	rbacSvc := service.NewRBACService(rbacRepo)

	tenantH := handler.NewTenantHandler(tenantSvc)
	keyH := handler.NewKeyHandler(keySvc)
	routeH := handler.NewRouteHandler(routeSvc)
	policyH := handler.NewPolicyHandler(policySvc)
	publishH := handler.NewPublishHandler(publishSvc)
	auditH := handler.NewAuditQueryHandler(auditSvc)
	ffH := handler.NewFeatureFlagHandler(featureFlagSvc)
	healthH := handler.NewHealthHandler(deps)
	_ = rbacSvc

	// ---- routes (stable) ----
	v1 := r.Group("/api/v1")

	// health (admin api)
	v1.GET("/health", func(c *gin.Context) { healthH.Health(c) })

	// tenants
	v1.POST("/tenants", func(c *gin.Context) { tenantH.Create(c) })
	v1.GET("/tenants", func(c *gin.Context) { tenantH.List(c) })
	v1.GET("/tenants/:id", func(c *gin.Context) { tenantH.Get(c) })
	v1.PUT("/tenants/:id", func(c *gin.Context) { tenantH.Update(c) })
	v1.DELETE("/tenants/:id", func(c *gin.Context) { tenantH.Delete(c) })

	// keys
	v1.POST("/keys", func(c *gin.Context) { keyH.Create(c) })
	v1.GET("/keys", func(c *gin.Context) { keyH.List(c) })
	v1.GET("/keys/:id", func(c *gin.Context) { keyH.Get(c) })
	v1.PUT("/keys/:id", func(c *gin.Context) { keyH.Update(c) })
	v1.DELETE("/keys/:id", func(c *gin.Context) { keyH.Delete(c) })

	// routes
	v1.POST("/routes", func(c *gin.Context) { routeH.Create(c) })
	v1.GET("/routes", func(c *gin.Context) { routeH.List(c) })
	v1.GET("/routes/:id", func(c *gin.Context) { routeH.Get(c) })
	v1.PUT("/routes/:id", func(c *gin.Context) { routeH.Update(c) })
	v1.DELETE("/routes/:id", func(c *gin.Context) { routeH.Delete(c) })

	// policy / acl
	// 约定：ACL 作为 policy 的一部分管理；后续你也可以拆成 /acl/*
	v1.POST("/policies/acl", func(c *gin.Context) { policyH.UpsertACL(c) })
	v1.GET("/policies/acl", func(c *gin.Context) { policyH.ListACL(c) })

	// feature flags
	v1.POST("/featureflags", func(c *gin.Context) { ffH.Upsert(c) })
	v1.GET("/featureflags", func(c *gin.Context) { ffH.List(c) })

	// publish
	v1.POST("/publish", func(c *gin.Context) { publishH.Publish(c) })
	v1.GET("/publish/versions", func(c *gin.Context) { publishH.ListVersions(c) })

	// audit query
	v1.GET("/audit/events", func(c *gin.Context) { auditH.Query(c) })

	// default 404
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	return r
}
