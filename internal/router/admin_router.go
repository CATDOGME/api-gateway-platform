package router

import (
	"api-gateway-platform/internal/config"
	"net/http"
	"time"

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

	if deps != nil && deps.Cfg != nil && deps.Cfg.Observability.Metrics.Path != "" {
		metricsPath = deps.Cfg.Observability.Metrics.Path
	}
	if deps != nil && deps.Deps != nil && deps.Registry != nil && (deps.Cfg == nil || deps.Cfg.Observability.Metrics.Enabled) {
		allow := []string{"127.0.0.1/32"}
		if deps.Cfg != nil && len(deps.Cfg.Observability.Metrics.AllowCIDRs) > 0 {
			allow = deps.Cfg.Observability.Metrics.AllowCIDRs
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
	adminUserRepo := repo.NewAdminUserRepo(deps.Gorm)

	tenantSvc := service.NewTenantService(tenantRepo)
	keySvc := service.NewKeyService(keyRepo, tenantRepo)
	routeSvc := service.NewRouteService(routeRepo)
	policySvc := service.NewPolicyService(policyRepo, aclRepo, tenantRepo, keyRepo, routeRepo, featureFlagRepo)
	featureFlagSvc := service.NewFeatureFlagService(featureFlagRepo)
	auditSvc := service.NewAuditService(auditRepo)
	publishSvc := service.NewPublishService(
		policySvc,
		policyVerRepo,
		deps,
	)
	rbacSvc := service.NewRBACService(rbacRepo)
	issuer := deps.Cfg.Admin.Auth.JWT.Issuer
	if issuer == "" {
		issuer = "gateway-admin"
	}

	ttl := deps.Cfg.Admin.Auth.JWT.TokenTTL()
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}

	adminAuthSvc := service.NewAdminAuthService(
		adminUserRepo,
		deps.Cfg.Admin.Auth.JWT.HMACSecret,
		issuer,
		ttl,
	)

	tenantH := handler.NewTenantHandler(tenantSvc)
	keyH := handler.NewKeyHandler(keySvc)
	routeH := handler.NewRouteHandler(routeSvc)
	policyH := handler.NewPolicyHandler(policySvc)
	publishH := handler.NewPublishHandler(publishSvc)
	auditH := handler.NewAuditQueryHandler(auditSvc)
	ffH := handler.NewFeatureFlagHandler(featureFlagSvc)
	healthH := handler.NewHealthHandler(deps)
	adminAuthH := handler.NewAdminAuthHandler(adminAuthSvc)
	adminAuthM := middleware.AdminAuth(adminAuthSvc)
	_ = rbacSvc

	// ---- routes (stable) ----
	v1 := r.Group("/api/v1")

	// 公开接口
	v1.GET("/health", healthH.Health)
	v1.POST("/admin/login", adminAuthH.Login())
	v1.GET("/admin/me", adminAuthM, adminAuthH.Me())

	// 受保护接口
	secured := v1.Group("/")
	secured.Use(adminAuthM)

	// tenants
	v1.POST("/tenants", tenantH.Create)
	v1.GET("/tenants", tenantH.List)
	v1.GET("/tenants/:id", tenantH.Get)
	v1.PUT("/tenants/:id", tenantH.Update)
	v1.DELETE("/tenants/:id", tenantH.Delete)

	// keys
	v1.POST("/keys", keyH.Create)
	v1.GET("/keys", keyH.List)
	v1.GET("/keys/:id", keyH.Get)
	v1.PUT("/keys/:id", keyH.Update)
	v1.DELETE("/keys/:id", keyH.Delete)

	// routes
	v1.POST("/routes", routeH.Create)
	v1.GET("/routes", routeH.List)
	v1.GET("/routes/:id", routeH.Get)
	v1.PUT("/routes/:id", routeH.Update)
	v1.DELETE("/routes/:id", routeH.Delete)

	// policy / acl
	// 约定：ACL 作为 policy 的一部分管理；后续你也可以拆成 /acl/*
	v1.POST("/policies/acl", policyH.UpsertACL())
	v1.GET("/policies/acl", policyH.GetACL())

	// feature flags
	v1.POST("/featureflags", ffH.Upsert())
	v1.GET("/featureflags", ffH.List())

	// publish
	v1.POST("/publish", publishH.Publish())
	v1.GET("/publish/versions", publishH.ListVersions())

	// audit query
	v1.GET("/audit/events", auditH.Query())

	// default 404
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	return r
}
