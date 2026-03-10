package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"api-gateway-platform/internal/gateway/service"
	"api-gateway-platform/internal/middleware"
	"api-gateway-platform/internal/repo"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProxyHandler struct {
	routeSvc  service.RouteLookupService
	auditSvc  service.AuditRecorder
	transport http.RoundTripper
	logger    *zap.Logger
}

func NewProxyHandler(
	routeSvc service.RouteLookupService,
	auditSvc service.AuditRecorder,
	transport http.RoundTripper,
	logger *zap.Logger,
) *ProxyHandler {
	if transport == nil {
		transport = http.DefaultTransport
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ProxyHandler{
		routeSvc:  routeSvc,
		auditSvc:  auditSvc,
		transport: transport,
		logger:    logger,
	}
}

func (h *ProxyHandler) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		route, err := h.resolveRoute(c)
		if err != nil {
			_ = c.Error(err)
			h.writeProxyError(c, http.StatusNotFound, "route_not_found", "route not found")
			h.recordAudit(c, nil, http.StatusNotFound, time.Since(start), err)
			return
		}

		target, err := url.Parse(strings.TrimSpace(route.UpstreamURL))
		if err != nil || target.Scheme == "" || target.Host == "" {
			h.writeProxyError(c, http.StatusBadGateway, "bad_upstream", "invalid upstream configuration")
			h.recordAudit(c, route, http.StatusBadGateway, time.Since(start), err)
			return
		}

		// 为了记录响应码/字节数，这里包一层 writer。
		sw := &statusCaptureWriter{ResponseWriter: c.Writer, status: http.StatusOK}
		c.Writer = sw

		rp := &httputil.ReverseProxy{
			Director: func(req *http.Request) {
				rewriteRequest(req, c.Request, target, route)
			},
			Transport: h.transport,
			ModifyResponse: func(resp *http.Response) error {
				// 给上游响应补充一些安全头不影响；你全局 middleware 里也会加。
				return nil
			},
			ErrorHandler: func(rw http.ResponseWriter, req *http.Request, proxyErr error) {
				h.logger.Warn("proxy upstream error",
					zap.String("rid", middleware.GetRequestID(c)),
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.String("upstream", route.UpstreamURL),
					zap.Error(proxyErr),
				)
				if !sw.Written() {
					writeJSONError(rw, http.StatusBadGateway, "bad_gateway", "upstream request failed", middleware.GetRequestID(c))
				}
			},
			BufferPool: newByteBufferPool(),
		}

		rp.ServeHTTP(sw, c.Request)

		status := sw.Status()
		h.recordAudit(c, route, status, time.Since(start), nil)
	}
}

func (h *ProxyHandler) resolveRoute(c *gin.Context) (*repo.Route, error) {
	if c == nil {
		return nil, errors.New("nil gin context")
	}

	if r, ok := middleware.GetRoute(c); ok && r != nil {
		return r, nil
	}

	if h.routeSvc == nil {
		return nil, errors.New("route service unavailable")
	}

	tenantID := getInt64(c, middleware.CtxKeyTenantID)
	if tenantID <= 0 {
		return nil, errors.New("tenant not resolved")
	}

	return h.routeSvc.Match(c.Request.Context(), tenantID, c.Request.Method, c.Request.URL.Path)
}

func (h *ProxyHandler) writeProxyError(c *gin.Context, status int, code, msg string) {
	if c == nil {
		return
	}
	c.AbortWithStatusJSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": msg,
			"rid":     middleware.GetRequestID(c),
		},
	})
}

func (h *ProxyHandler) recordAudit(c *gin.Context, route *repo.Route, status int, latency time.Duration, cause error) {
	if h == nil || h.auditSvc == nil || c == nil {
		return
	}

	tenantID := getInt64(c, middleware.CtxKeyTenantID)
	keyID := extractKeyID(c)
	routeID := int64(0)
	if route != nil {
		routeID = route.ID
	} else {
		routeID = getInt64(c, middleware.CtxKeyRouteID)
	}

	extra := map[string]any{
		"host":       c.Request.Host,
		"query":      c.Request.URL.RawQuery,
		"flags":      getAny(c, middleware.CtxKeyFlags),
		"upstream":   "",
		"route_name": "",
	}
	if route != nil {
		extra["upstream"] = route.UpstreamURL
		extra["route_name"] = route.Name
	}
	if cause != nil {
		extra["error"] = cause.Error()
	}

	extraJSON := marshalJSONCompact(extra)

	ev := repo.AuditEvent{
		TenantID:  tenantID,
		KeyID:     keyID,
		RouteID:   routeID,
		Method:    c.Request.Method,
		Path:      c.Request.URL.Path,
		Status:    status,
		LatencyMS: latency.Milliseconds(),
		RequestID: middleware.GetRequestID(c),
		IP:        clientIP(c),
		UserAgent: c.Request.UserAgent(),
		CreatedAt: time.Now().UTC(),
		ExtraJSON: extraJSON,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.auditSvc.Record(ctx, ev); err != nil {
		h.logger.Warn("audit record failed",
			zap.String("rid", middleware.GetRequestID(c)),
			zap.Error(err),
		)
	}
}

func rewriteRequest(out *http.Request, in *http.Request, target *url.URL, route *repo.Route) {
	out.URL.Scheme = target.Scheme
	out.URL.Host = target.Host
	out.Host = target.Host

	basePath := strings.TrimRight(target.Path, "/")
	reqPath := in.URL.Path
	if reqPath == "" {
		reqPath = "/"
	}

	// 直接把原请求 path 拼到 target path 后。
	// 你的 route 已经是 path_prefix 匹配，所以这里保持透明转发。
	switch {
	case basePath == "":
		out.URL.Path = reqPath
	case reqPath == "/":
		out.URL.Path = basePath
	default:
		out.URL.Path = basePath + reqPath
	}

	// 透传 query
	out.URL.RawQuery = in.URL.RawQuery

	// 常见代理头
	appendForwardedHeaders(out, in)

	// 可选附加
	if route != nil && route.ID > 0 {
		out.Header.Set("X-Gateway-Route-Id", itoa64(route.ID))
	}
}

func appendForwardedHeaders(out *http.Request, in *http.Request) {
	if out.Header == nil {
		out.Header = make(http.Header)
	}
	if ip, _, err := net.SplitHostPort(strings.TrimSpace(in.RemoteAddr)); err == nil && ip != "" {
		prior := out.Header.Get("X-Forwarded-For")
		if prior == "" {
			out.Header.Set("X-Forwarded-For", ip)
		} else {
			out.Header.Set("X-Forwarded-For", prior+", "+ip)
		}
	}
	if in.TLS != nil {
		out.Header.Set("X-Forwarded-Proto", "https")
	} else {
		out.Header.Set("X-Forwarded-Proto", "http")
	}
	if host := strings.TrimSpace(in.Host); host != "" {
		out.Header.Set("X-Forwarded-Host", host)
	}
}

func writeJSONError(w http.ResponseWriter, status int, code, msg, rid string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"code":    code,
			"message": msg,
			"rid":     rid,
		},
	})
}

type statusCaptureWriter struct {
	gin.ResponseWriter
	status int
	bytes  int
}

func (w *statusCaptureWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusCaptureWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

func (w *statusCaptureWriter) Status() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

type byteBufferPool struct {
	pool chan *bytes.Buffer
}

func newByteBufferPool() *byteBufferPool {
	return &byteBufferPool{
		pool: make(chan *bytes.Buffer, 128),
	}
}

func (p *byteBufferPool) Get() []byte {
	select {
	case b := <-p.pool:
		return b.Bytes()[:0]
	default:
		buf := bytes.NewBuffer(make([]byte, 0, 32*1024))
		return buf.Bytes()[:0]
	}
}

func (p *byteBufferPool) Put(b []byte) {
	if cap(b) == 0 || cap(b) > 256*1024 {
		return
	}
	buf := bytes.NewBuffer(b[:0])
	select {
	case p.pool <- buf:
	default:
	}
}

func clientIP(c *gin.Context) string {
	if c == nil {
		return ""
	}
	return strings.TrimSpace(c.ClientIP())
}

func extractKeyID(c *gin.Context) int64 {
	if c == nil {
		return 0
	}
	if v, ok := c.Get("apikey_meta"); ok && v != nil {
		switch m := v.(type) {
		case interface{ GetKeyID() int64 }:
			return m.GetKeyID()
		default:
			// 兼容 service.APIKeyAuthMeta
			b, err := json.Marshal(m)
			if err == nil {
				var tmp struct {
					KeyID int64 `json:"key_id"`
				}
				if json.Unmarshal(b, &tmp) == nil {
					return tmp.KeyID
				}
			}
		}
	}
	return 0
}

func getInt64(c *gin.Context, key string) int64 {
	if c == nil {
		return 0
	}
	v, ok := c.Get(key)
	if !ok {
		return 0
	}
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case uint64:
		return int64(x)
	default:
		return 0
	}
}

func getAny(c *gin.Context, key string) any {
	if c == nil {
		return nil
	}
	v, _ := c.Get(key)
	return v
}

func marshalJSONCompact(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [32]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
