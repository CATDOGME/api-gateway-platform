package dto

import "time"

// 统一分页请求（query/body 均可复用）
type PageRequest struct {
	Page     int `json:"page" form:"page"`
	PageSize int `json:"page_size" form:"page_size"`
}

func (p PageRequest) Normalize() PageRequest {
	out := p
	if out.Page <= 0 {
		out.Page = 1
	}
	if out.PageSize <= 0 {
		out.PageSize = 20
	}
	if out.PageSize > 200 {
		out.PageSize = 200
	}
	return out
}

// ---------- Auth ----------

type AdminLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ---------- Tenant ----------

type CreateTenantRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ExternalKey string `json:"external_key"`
	Enabled     *bool  `json:"enabled"`
}

type UpdateTenantRequest struct {
	ExpectedVersion int64   `json:"expected_version"`
	Name            *string `json:"name"`
	Description     *string `json:"description"`
	ExternalKey     *string `json:"external_key"`
	Enabled         *bool   `json:"enabled"`
}

type ListTenantRequest struct {
	PageRequest
	Keyword string `json:"keyword" form:"keyword"`
	Enabled *bool  `json:"enabled" form:"enabled"`
}

// ---------- API Key ----------

type DeleteKeyRequest struct {
	ExpectedVersion int64 `json:"expected_version"`
}

type CreateKeyRequest struct {
	TenantID int64  `json:"tenant_id"`
	Name     string `json:"name"`
	Note     string `json:"note"`

	DefaultDailyQuota *int64 `json:"default_daily_quota"`
	DefaultQPS        *int   `json:"default_qps"`
	DefaultBurst      *int   `json:"default_burst"`
}

type UpdateKeyRequest struct {
	ExpectedVersion   int64   `json:"expected_version"`
	Name              *string `json:"name"`
	Note              *string `json:"note"`
	Enabled           *bool   `json:"enabled"`
	DefaultDailyQuota *int64  `json:"default_daily_quota"`
	DefaultQPS        *int    `json:"default_qps"`
	DefaultBurst      *int    `json:"default_burst"`
}

type ListKeyRequest struct {
	PageRequest
	TenantID int64  `json:"tenant_id" form:"tenant_id"`
	Keyword  string `json:"keyword" form:"keyword"`
	Enabled  *bool  `json:"enabled" form:"enabled"`
}

// ---------- Route ----------

type CreateRouteRequest struct {
	TenantID int64  `json:"tenant_id"`
	Name     string `json:"name"`

	Method string `json:"method"` // GET/POST/...
	// 当前阶段：前缀匹配
	PathPrefix string `json:"path_prefix"`

	UpstreamURL string `json:"upstream_url"`

	QuotaWindow *string `json:"quota_window"` // daily/hourly
	DailyQuota  *int64  `json:"daily_quota"`
	QPS         *int    `json:"qps"`
	Burst       *int    `json:"burst"`

	Enabled bool `json:"enabled"`
}

type UpdateRouteRequest struct {
	Name        *string `json:"name"`
	Method      *string `json:"method"`
	PathPrefix  *string `json:"path_prefix"`
	UpstreamURL *string `json:"upstream_url"`

	QuotaWindow *string `json:"quota_window"`
	DailyQuota  *int64  `json:"daily_quota"`
	QPS         *int    `json:"qps"`
	Burst       *int    `json:"burst"`

	Enabled *bool `json:"enabled"`
}

type ListRouteRequest struct {
	PageRequest
	TenantID       int64   `json:"tenant_id" form:"tenant_id"`
	Keyword        string  `json:"keyword" form:"keyword"`
	Enabled        *bool   `json:"enabled" form:"enabled"`
	Method         *string `json:"method" form:"method"`
	PathPrefixLike string  `json:"path_prefix_like" form:"path_prefix_like"`
}

// ---------- Policy / ACL ----------

type UpsertACLRequest struct {
	TenantID int64 `json:"tenant_id"`
	KeyID    int64 `json:"key_id"`

	// method + path + allow
	Rules []ACLRule `json:"rules"`
}

type ACLRule struct {
	Method string `json:"method"` // "" 表示任意
	// 统一命名为 Path（对齐 repo.ACLRule.Path / DB 字段）
	Path  string `json:"path"`
	Allow bool   `json:"allow"`
}

// ---------- Publish ----------

type PublishRequest struct {
	TenantID int64  `json:"tenant_id" binding:"required"`
	Note     string `json:"note"`
	Actor    string `json:"actor"`
}

// ---------- FeatureFlag ----------

type UpsertFeatureFlagRequest struct {
	TenantID int64  `json:"tenant_id"`
	Key      string `json:"key"`
	Value    string `json:"value"`
	Enabled  bool   `json:"enabled"`
}

type ListFeatureFlagRequest struct {
	PageRequest
	TenantID int64  `json:"tenant_id" form:"tenant_id"`
	Keyword  string `json:"keyword" form:"keyword"`
	Enabled  *bool  `json:"enabled" form:"enabled"`
}

// ---------- Audit Query ----------

type AuditQueryRequest struct {
	PageRequest
	TenantID *int64 `json:"tenant_id" form:"tenant_id"`
	KeyID    *int64 `json:"key_id" form:"key_id"`
	RouteID  *int64 `json:"route_id" form:"route_id"`

	Method    string `json:"method" form:"method"`
	PathLike  string `json:"path_like" form:"path_like"`
	RequestID string `json:"request_id" form:"request_id"`

	From *time.Time `json:"from" form:"from"`
	To   *time.Time `json:"to" form:"to"`
}
