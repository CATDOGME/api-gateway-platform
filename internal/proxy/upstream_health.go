package proxy

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"time"
)

// HealthChecker：上游健康探测（C 档预留）
//
// v0：提供最小实现：TCP connect / HTTP GET /healthz
type HealthChecker interface {
	Check(ctx context.Context, u *url.URL) error
}

// TCPHealthChecker：TCP 端口连通性
type TCPHealthChecker struct {
	Timeout time.Duration
}

func NewTCPHealthChecker(timeout time.Duration) *TCPHealthChecker {
	if timeout <= 0 {
		timeout = 500 * time.Millisecond
	}
	return &TCPHealthChecker{Timeout: timeout}
}

func (c *TCPHealthChecker) Check(ctx context.Context, u *url.URL) error {
	if u == nil {
		return context.Canceled
	}
	host := u.Host
	if host == "" {
		return context.Canceled
	}
	d := net.Dialer{Timeout: c.Timeout}
	conn, err := d.DialContext(ctx, "tcp", host)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}

// HTTPHealthChecker：HTTP GET health path
type HTTPHealthChecker struct {
	Client *http.Client
	Path   string
}

func NewHTTPHealthChecker(client *http.Client, path string) *HTTPHealthChecker {
	if client == nil {
		client = &http.Client{Timeout: 800 * time.Millisecond}
	}
	if path == "" {
		path = "/healthz"
	}
	return &HTTPHealthChecker{Client: client, Path: path}
}

func (c *HTTPHealthChecker) Check(ctx context.Context, u *url.URL) error {
	if u == nil {
		return context.Canceled
	}
	uu := *u
	uu.Path = c.Path

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uu.String(), nil)
	if err != nil {
		return err
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return nil
	}
	return &BadStatusError{Code: resp.StatusCode}
}

type BadStatusError struct{ Code int }

func (e *BadStatusError) Error() string { return "bad upstream status" }
