package logging

import "time"

// AccessLogEntry：结构化访问日志（不绑定 Gin，保持通用）
type AccessLogEntry struct {
	Time     time.Time `json:"time"`
	Method   string    `json:"method"`
	Path     string    `json:"path"`
	Status   int       `json:"status"`
	Latency  int64     `json:"latency_ms"`
	Bytes    int       `json:"bytes"`
	ClientIP string    `json:"client_ip,omitempty"`
	UA       string    `json:"ua,omitempty"`

	RID      string `json:"rid,omitempty"`
	TenantID int64  `json:"tenant_id,omitempty"`
	APIKey   string `json:"api_key,omitempty"`

	RouteID  int64  `json:"route_id,omitempty"`
	Upstream string `json:"upstream,omitempty"`
}
