package dto

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// 通用响应封装（管理面 API）
type APIResponse[T any] struct {
	Code      int    `json:"code"`                 // 0=ok；非0=业务错误码（平台自定义）
	Message   string `json:"message,omitempty"`    // 人类可读信息
	RequestID string `json:"request_id,omitempty"` // 透传 X-Request-Id（由 middleware 注入）
	Data      T      `json:"data,omitempty"`
}

type PageMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

type PageResponse[T any] struct {
	Meta  PageMeta `json:"meta"`
	Items []T      `json:"items"`
}

// 约定：middleware 将 request_id 写入 gin.Context（key: "request_id"）。
// 兜底从 header 读取。
func requestIDFrom(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v := c.GetString("request_id"); v != "" {
		return v
	}
	if v := c.GetHeader("X-Request-Id"); v != "" {
		return v
	}
	return c.GetHeader("X-Request-ID")
}

// OK：成功响应（code=0）
func OK[T any](c *gin.Context, data T) APIResponse[T] {
	return APIResponse[T]{
		Code:      0,
		RequestID: requestIDFrom(c),
		Data:      data,
	}
}

// OKMsg：成功响应 + message（可选）
func OKMsg[T any](c *gin.Context, msg string, data T) APIResponse[T] {
	return APIResponse[T]{
		Code:      0,
		Message:   msg,
		RequestID: requestIDFrom(c),
		Data:      data,
	}
}

// Err：错误响应（http status 可由 handler 自己决定）
func Err(c *gin.Context, code int, msg string) APIResponse[any] {
	return APIResponse[any]{
		Code:      code,
		Message:   msg,
		RequestID: requestIDFrom(c),
	}
}

// OKPage：分页响应
func OKPage[T any](c *gin.Context, items []T, page, pageSize int, total int64) APIResponse[PageResponse[T]] {
	return OK(c, PageResponse[T]{
		Meta:  PageMeta{Page: page, PageSize: pageSize, Total: total},
		Items: items,
	})
}

// WriteOK：统一写 HTTP 200 + OK
func WriteOK[T any](c *gin.Context, data T) {
	c.JSON(http.StatusOK, OK(c, data))
}

// WriteErr：统一写错误
func WriteErr(c *gin.Context, httpStatus int, code int, msg string) {
	if httpStatus <= 0 {
		httpStatus = http.StatusBadRequest
	}
	c.JSON(httpStatus, Err(c, code, msg))
}

// ---------- Tenant ----------

type TenantDTO struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	ExternalKey string    `json:"external_key"`
	Enabled     bool      `json:"enabled"`
	Version     int64     `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ---------- API Key ----------

type KeyDTO struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Name      string    `json:"name"`
	Note      string    `json:"note"`
	Prefix    string    `json:"prefix"` // 展示用：比如前6位
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DefaultDailyQuota int64 `json:"default_daily_quota"`
	DefaultQPS        int   `json:"default_qps"`
	DefaultBurst      int   `json:"default_burst"`
}

// 创建/轮换时：一次性返回明文 key（不要在 Get/List 返回）
type KeyIssuedDTO struct {
	Key    KeyDTO `json:"key"`
	RawKey string `json:"raw_key"`
}

// ---------- Route ----------

type RouteDTO struct {
	ID          int64  `json:"id"`
	TenantID    int64  `json:"tenant_id"`
	Name        string `json:"name"`
	Method      string `json:"method"`
	PathPrefix  string `json:"path_prefix"`
	UpstreamURL string `json:"upstream_url"`

	QuotaWindow string `json:"quota_window"`
	DailyQuota  int64  `json:"daily_quota"`
	QPS         int    `json:"qps"`
	Burst       int    `json:"burst"`

	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ---------- ACL ----------

type ACLRuleDTO struct {
	ID       int64  `json:"id"`
	TenantID int64  `json:"tenant_id"`
	KeyID    int64  `json:"key_id"`
	Method   string `json:"method"`
	Path     string `json:"path"`
	Allow    bool   `json:"allow"`
}

// ---------- Publish ----------

type PublishResultDTO struct {
	Version   string    `json:"version"`   // policy version
	Note      string    `json:"note"`      // publish note
	Published bool      `json:"published"` // 是否成功发布
	At        time.Time `json:"at"`
}

// ---------- FeatureFlag ----------

type FeatureFlagDTO struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ---------- Audit ----------

type AuditEventDTO struct {
	ID        int64  `json:"id"`
	TenantID  int64  `json:"tenant_id"`
	KeyID     int64  `json:"key_id"`
	RouteID   int64  `json:"route_id"`
	RequestID string `json:"request_id"`

	Method string `json:"method"`
	Path   string `json:"path"`
	Status int    `json:"status"`

	Upstream  string `json:"upstream"`
	LatencyMs int64  `json:"latency_ms"`

	At time.Time `json:"at"`
}

type HealthResponse struct {
	Time    string            `json:"time"`
	Status  string            `json:"status"`
	Details map[string]string `json:"details,omitempty"`
}
