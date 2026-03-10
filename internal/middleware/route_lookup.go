package middleware

import (
	"net/http"

	"api-gateway-platform/internal/gateway/service"
	"api-gateway-platform/internal/repo"

	"github.com/gin-gonic/gin"
)

const (
	// CtxKeyRouteMeta：保存 *repo.Route，供 proxy_handler 直接读取，避免重复匹配。
	CtxKeyRouteMeta = "route_meta"
)

// RouteLookup：
// - 依赖前置 APIKeyAuth 已经写入 CtxKeyTenantID
// - 按 tenant + method + path 匹配 route
// - 写入 CtxKeyRouteID / CtxKeyRouteMeta
func RouteLookup(svc service.RouteLookupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if svc == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": gin.H{
					"code":    "route_unavailable",
					"message": "route lookup not configured",
					"rid":     GetRequestID(c),
				},
			})
			return
		}

		tenantID := getInt64(c, CtxKeyTenantID)
		if tenantID <= 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "unauthorized",
					"message": "tenant not resolved",
					"rid":     GetRequestID(c),
				},
			})
			return
		}

		r, err := svc.Match(c.Request.Context(), tenantID, c.Request.Method, c.Request.URL.Path)
		if err != nil {
			_ = c.Error(err)

			status := http.StatusServiceUnavailable
			code := "route_unavailable"
			msg := "route lookup failed"

			type statusCoder interface {
				StatusCode() int
				Code() string
				Message() string
			}
			if se, ok := err.(statusCoder); ok {
				if se.StatusCode() > 0 {
					status = se.StatusCode()
				}
				if se.Code() != "" {
					code = se.Code()
				}
				if se.Message() != "" {
					msg = se.Message()
				}
			}

			c.AbortWithStatusJSON(status, gin.H{
				"error": gin.H{
					"code":    code,
					"message": msg,
					"rid":     GetRequestID(c),
				},
			})
			return
		}
		if r == nil || r.ID <= 0 {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{
				"error": gin.H{
					"code":    "route_not_found",
					"message": "route not found",
					"rid":     GetRequestID(c),
				},
			})
			return
		}

		c.Set(CtxKeyRouteID, r.ID)
		c.Set(CtxKeyRouteMeta, r)
		c.Next()
	}
}

func GetRoute(c *gin.Context) (*repo.Route, bool) {
	if c == nil {
		return nil, false
	}
	v, ok := c.Get(CtxKeyRouteMeta)
	if !ok || v == nil {
		return nil, false
	}
	r, ok := v.(*repo.Route)
	return r, ok && r != nil
}
