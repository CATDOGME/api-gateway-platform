package proxy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

// ReverseProxy：对 net/http ReverseProxy 的封装（统一超时/头/错误处理）
type ReverseProxy struct {
	rp *httputil.ReverseProxy
}

// ReverseProxyConfig：构造参数
type ReverseProxyConfig struct {
	Transport *http.Transport

	UpstreamTimeout time.Duration

	// 是否透传上游 error body（生产谨慎）
	PassThroughUpstreamErrorBody bool

	// 追加/覆盖到上游的 headers（可选）
	ExtraHeaders map[string]string
}

func NewReverseProxy(target *url.URL, cfg ReverseProxyConfig) (*ReverseProxy, error) {
	if target == nil {
		return nil, errors.New("nil target")
	}
	if target.Scheme == "" {
		target.Scheme = "http"
	}

	director := func(req *http.Request) {
		// 注意：req.URL.Path 已由上层（gin handler）设置为真实路径
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host

		// 处理 base path：target.Path 作为上游前缀
		if target.Path != "" && target.Path != "/" {
			req.URL.Path = singleJoiningSlash(target.Path, req.URL.Path)
		}

		// Host 头：默认改为上游 host（也可保留原 host，按你需求）
		req.Host = target.Host

		// 追加 extra headers
		for k, v := range cfg.ExtraHeaders {
			if k == "" {
				continue
			}
			req.Header.Set(k, v)
		}

		// X-Forwarded-For 由 ReverseProxy 默认处理（也可在此增强）
	}

	rp := &httputil.ReverseProxy{
		Director:  director,
		Transport: cfg.Transport,
		// ErrorHandler：统一把 upstream 错误转为 502/504（由上层决定 status）
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			// 超时：一般映射 504；其他映射 502
			code := http.StatusBadGateway
			if errors.Is(err, context.DeadlineExceeded) {
				code = http.StatusGatewayTimeout
			}
			http.Error(w, http.StatusText(code), code)
		},
	}

	return &ReverseProxy{rp: rp}, nil
}

// ServeHTTP：执行转发（带上游超时 ctx）
func (p *ReverseProxy) ServeHTTP(w http.ResponseWriter, r *http.Request, upstreamTimeout time.Duration) {
	if p == nil || p.rp == nil {
		http.Error(w, "proxy not configured", http.StatusBadGateway)
		return
	}
	if upstreamTimeout > 0 {
		ctx, cancel := context.WithTimeout(r.Context(), upstreamTimeout)
		defer cancel()
		r = r.WithContext(ctx)
	}
	p.rp.ServeHTTP(w, r)
}

func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	default:
		return a + b
	}
}
