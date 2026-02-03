package policy

import "time"

// ---------- 基础实体：Tenant / APIKey / Route / ACL / FeatureFlag ----------

// Tenant：租户
type Tenant struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// APIKeyMeta：API Key 元数据（鉴权/配额/限流/灰度等都从这里读默认值）
type APIKeyMeta struct {
	ID       int64  `json:"id"`
	TenantID int64  `json:"tenant_id"`
	Key      string `json:"key"`

	Enabled bool `json:"enabled"`

	// 默认限流（key 级）
	QPS   int `json:"qps"`
	Burst int `json:"burst"`

	// 默认配额（key 级）
	DailyQuota int64 `json:"daily_quota"`

	// ACL：可选（也可以走单独 ACL 表）
	ACL ACLPolicy `json:"acl"`

	// 特性/灰度：可选（也可以走单独 featureflag 表）
	Flags map[string]FeatureFlag `json:"flags,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ACLPolicy：访问控制（允许/拒绝的最小表达）
// 说明：这里不实现完整 RBAC/OPA；只做 “路径/方法” 的 allow/deny。
type ACLPolicy struct {
	Enabled bool      `json:"enabled"`
	Rules   []ACLRule `json:"rules,omitempty"`
}

// ACLRule：规则
// Pattern 支持：
// - exact：/v1/items
// - prefix：/v1/items/*
// - regex：~^/v1/items/[0-9]+$  （以 ~ 开头）
type ACLRule struct {
	Effect  string   `json:"effect"`  // allow/deny
	Methods []string `json:"methods"` // ["GET","POST"] 或 ["*"]
	Pattern string   `json:"pattern"` // exact/prefix/regex
}

// FeatureFlag：灰度/开关（按 key/tenant/hash/header 决策）
// v0：只放在快照里；具体执行策略在 canary.go。
type FeatureFlag struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`

	// Mode：hash_by_key / header / tenant
	Mode string `json:"mode"`

	// Percent：0-100（hash 分桶）
	Percent int `json:"percent"`

	// HeaderKey：mode=header 时使用（例如 X-Canary）
	HeaderKey string `json:"header_key,omitempty"`

	// HeaderValue：mode=header 时使用（匹配该值即启用）
	HeaderValue string `json:"header_value,omitempty"`
}

// Route：路由规则（tenant 维度）
// Pattern 支持：
// - exact：/api/v1/items
// - prefix：/api/v1/items/*
// - regex：~^/api/v1/items/[0-9]+$
// Method 支持：GET/POST/... 或 *
type Route struct {
	ID       int64 `json:"id"`
	TenantID int64 `json:"tenant_id"`

	Name    string `json:"name"`
	Method  string `json:"method"`  // "GET" or "*" etc.
	Pattern string `json:"pattern"` // exact/prefix/regex

	Enabled bool `json:"enabled"`

	// Upstreams：上游目标列表（v0：简单字符串；后续可扩展权重/健康探测等）
	Upstreams []string `json:"upstreams"`

	// Route 级覆盖（可选）：若为 0/空 则使用 key 或全局默认
	QPS        int   `json:"qps"`
	Burst      int   `json:"burst"`
	DailyQuota int64 `json:"daily_quota"`

	// 可选：route 级 ACL/flag（按需扩展）
	Flags map[string]FeatureFlag `json:"flags,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Policy：全局默认策略（tenant/key/route 未配置时兜底）
type Policy struct {
	DefaultQPS        int   `json:"default_qps"`
	DefaultBurst      int   `json:"default_burst"`
	DefaultDailyQuota int64 `json:"default_daily_quota"`
}
