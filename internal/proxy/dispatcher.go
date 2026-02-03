package proxy

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DispatchRequest：dispatcher 输入（从 gateway/service route lookup 得到）
type DispatchRequest struct {
	RouteID   int64
	Upstreams []string

	Method string
	Path   string
	Query  string

	// 用于 hash/lb：可传 apiKey / tenant / requestID
	HashKey string

	// 超时
	UpstreamTimeout time.Duration

	// LB 模式
	LBMode LoadBalanceMode
}

// DispatchResult：dispatcher 输出
type DispatchResult struct {
	RouteID int64
	Target  *url.URL
	Proxy   *ReverseProxy
	Timeout time.Duration
}

// Dispatcher：route_id -> upstream -> reverse proxy
type Dispatcher struct {
	transport *http.Transport
	// 可选：健康探测/熔断器等后续扩展
}

type DispatcherConfig struct {
	Transport *http.Transport
}

func NewDispatcher(cfg DispatcherConfig) *Dispatcher {
	return &Dispatcher{
		transport: cfg.Transport,
	}
}

// Dispatch：选择 upstream 并返回可执行的 ReverseProxy
func (d *Dispatcher) Dispatch(req DispatchRequest) (*DispatchResult, error) {
	if len(req.Upstreams) == 0 {
		return nil, errors.New("no upstreams")
	}

	ups, err := parseUpstreams(req.Upstreams)
	if err != nil {
		return nil, err
	}

	picker := BuildPicker(req.LBMode, ups)
	target, err := picker.Pick(req.HashKey)
	if err != nil {
		return nil, err
	}

	rp, err := NewReverseProxy(target, ReverseProxyConfig{
		Transport: d.transport,
	})
	if err != nil {
		return nil, err
	}

	timeout := req.UpstreamTimeout
	return &DispatchResult{
		RouteID: req.RouteID,
		Target:  target,
		Proxy:   rp,
		Timeout: timeout,
	}, nil
}

func parseUpstreams(in []string) ([]*url.URL, error) {
	out := make([]*url.URL, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		// 允许写 host:port（默认 http）
		if !strings.Contains(s, "://") {
			s = "http://" + s
		}
		u, err := url.Parse(s)
		if err != nil {
			return nil, fmt.Errorf("parse upstream %q: %w", s, err)
		}
		if u.Host == "" {
			return nil, fmt.Errorf("invalid upstream %q", s)
		}
		out = append(out, u)
	}
	if len(out) == 0 {
		return nil, errors.New("no valid upstreams")
	}
	return out, nil
}
