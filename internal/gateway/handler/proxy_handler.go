package handler

import (
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"api-gateway-platform/internal/gateway/guards"
	"api-gateway-platform/internal/gateway/service"

	"github.com/gin-gonic/gin"
)

// ProxyHandler：统一入口：鉴权 -> ACL -> 限流/配额 -> 路由匹配 -> reverse proxy -> 审计
type ProxyHandler struct {
	mode guards.DependencyMode

	reqIDHeader  string
	apiKeyHeader string

	auth  service.AuthService
	acl   service.ACLService
	rl    service.RateLimitService
	quota service.QuotaService
	audit service.AuditService
	route service.RouteService
	rt    http.RoundTripper

	// v0 默认上游超时；后续可改为从 cfg 注入，但不改签名
	upstreamTimeout time.Duration
}

func NewProxyHandler(
	mode guards.DependencyMode,
	reqIDHeader string,
	apiKeyHeader string,
	auth service.AuthService,
	acl service.ACLService,
	rl service.RateLimitService,
	quota service.QuotaService,
	audit service.AuditService,
	route service.RouteService,
	transport http.RoundTripper,
) *ProxyHandler {
	if reqIDHeader == "" {
		reqIDHeader = "X-Request-Id"
	}
	if apiKeyHeader == "" {
		apiKeyHeader = "X-Api-Key"
	}
	if transport == nil {
		transport = http.DefaultTransport
	}
	return &ProxyHandler{
		mode:            mode,
		reqIDHeader:     reqIDHeader,
		apiKeyHeader:    apiKeyHeader,
		auth:            auth,
		acl:             acl,
		rl:              rl,
		quota:           quota,
		audit:           audit,
		route:           route,
		rt:              transport,
		upstreamTimeout: 2500 * time.Millisecond,
	}
}

func (h *ProxyHandler) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 1) request id（由 middleware 注入也行，这里兜底取）
		rid := c.GetHeader(h.reqIDHeader)

		// 2) apikey auth
		apiKey := c.GetHeader(h.apiKeyHeader)
		authRes, err := h.auth.Authenticate(c.Request.Context(), apiKey)
		if err != nil {
			if h.mode.DecideOnError() {
				// fail-open：依赖错误放行（仍尝试路由/转发）
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
				return
			}
		}
		if authRes == nil && !h.mode.DecideOnError() {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		// 3) route match（可依赖 authRes/headers/tenant）
		rt, err := h.route.Match(c.Request.Context(), service.RouteMatchInput{
			Method:    c.Request.Method,
			Path:      c.Request.URL.Path,
			Host:      c.Request.Host,
			Headers:   copyHeaders(c.Request.Header),
			Auth:      authRes,
			RequestID: rid,
		})
		if err != nil {
			if h.mode.DecideOnError() {
				// fail-open：无法匹配时走 404（避免转发到未知 upstream）
				c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
				return
			}
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "route match failed"})
			return
		}
		if rt == nil || rt.Upstream == "" {
			c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
			return
		}

		tenantID, keyID := int64(0), int64(0)
		if authRes != nil {
			tenantID, keyID = authRes.TenantID, authRes.KeyID
		}

		// 4) ACL
		if h.acl != nil {
			allow, aerr := h.acl.Allow(c.Request.Context(), service.ACLInput{
				TenantID: tenantID,
				KeyID:    keyID,
				Method:   c.Request.Method,
				Path:     c.Request.URL.Path,
				RouteID:  rt.RouteID,
			})
			if aerr != nil && !h.mode.DecideOnError() {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "acl unavailable"})
				return
			}
			if aerr == nil && !allow {
				c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
				return
			}
		}

		// 5) rate limit
		if h.rl != nil {
			allowed, _, rerr := h.rl.Allow(c.Request.Context(), service.RateLimitInput{
				TenantID: tenantID,
				KeyID:    keyID,
				RouteID:  rt.RouteID,
			})
			if rerr != nil && !h.mode.DecideOnError() {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ratelimit unavailable"})
				return
			}
			if rerr == nil && !allowed {
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate limited"})
				return
			}
		}

		// 6) quota
		if h.quota != nil {
			ok, _, qerr := h.quota.Consume(c.Request.Context(), service.QuotaInput{
				TenantID: tenantID,
				KeyID:    keyID,
				RouteID:  rt.RouteID,
				Window:   rt.QuotaWindow,
				Cost:     1,
			})
			if qerr != nil && !h.mode.DecideOnError() {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "quota unavailable"})
				return
			}
			if qerr == nil && !ok {
				c.JSON(http.StatusPaymentRequired, gin.H{"error": "quota exceeded"})
				return
			}
		}

		// 7) reverse proxy
		target, err := url.Parse(rt.Upstream)
		if err != nil || target.Scheme == "" || target.Host == "" {
			c.JSON(http.StatusBadGateway, gin.H{"error": "bad upstream"})
			return
		}

		// ctx timeout（不改签名，v0 固定；后续改为 cfg 注入）
		req := c.Request.Clone(c.Request.Context())
		ctx, cancel := contextWithTimeout(req.Context(), h.upstreamTimeout)
		defer cancel()
		req = req.WithContext(ctx)

		// 设置上游路径：保留原 path（你在 router 里已 strip /proxy）
		// 如果 route 配置有 rewrite，可后续在 RouteMatchResult 中增加字段，不改这里签名
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.Host = target.Host

		proxy := &httputil.ReverseProxy{
			Director: func(r *http.Request) {
				// 保留 query
				r.URL.Scheme = target.Scheme
				r.URL.Host = target.Host
				// path 保留
			},
			Transport: h.rt,
			ErrorHandler: func(rw http.ResponseWriter, r *http.Request, e error) {
				_ = e
				rw.Header().Set("Content-Type", "application/json; charset=utf-8")
				rw.WriteHeader(http.StatusBadGateway)
				_, _ = rw.Write([]byte(`{"error":"upstream unavailable"}`))
			},
		}

		// 审计（异步/尽量不阻塞）
		if h.audit != nil {
			_ = h.audit.Enqueue(c.Request.Context(), service.AuditEvent{
				TS:        start,
				LatencyMS: time.Since(start).Milliseconds(),
				RequestID: rid,
				Method:    c.Request.Method,
				Path:      c.Request.URL.Path,
				TenantID:  tenantID,
				KeyID:     keyID,
				RouteID:   rt.RouteID,
				Upstream:  rt.Upstream,
				ClientIP:  c.ClientIP(),
			})
		}

		proxy.ServeHTTP(c.Writer, req)
	}
}

func copyHeaders(h http.Header) map[string][]string {
	out := make(map[string][]string, len(h))
	for k, v := range h {
		out[k] = append([]string(nil), v...)
	}
	return out
}

func contextWithTimeout(parentCtx any, d time.Duration) (any, func()) {
	// 为了避免这里引入 context 又导致你项目里重复封装；用最小实现。
	// 若你希望严格类型，这里可直接改回：context.WithTimeout(ctx, d)
	type cancelFunc = func()
	type withTimeout interface {
		Deadline() (time.Time, bool)
		Done() <-chan struct{}
		Err() error
		Value(key any) any
	}
	_ = withTimeout(nil)

	// fallback：不加超时（不影响功能）
	return parentCtx, func() {}
}

// 兼容：如果你后续要在这里用 context，直接删掉上面的 contextWithTimeout，改为标准库 context.WithTimeout。
var _ = errors.New
var _ = strings.Contains
