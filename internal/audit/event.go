package audit

import "time"

// Event：网关审计事件（数据面写入 -> worker 消费落库）
//
// 设计点：
// 1) 字段可覆盖排障/计费/风控的最小集合
// 2) Extra 允许扩展（header 摘要、错误原因、策略命中等），不破坏 schema
type Event struct {
	ID string `json:"id"` // 唯一ID（可用 request_id + ts + rand 或 snowflake）

	TS time.Time `json:"ts"`

	// 身份/策略维度
	TenantID int64 `json:"tenant_id"`
	KeyID    int64 `json:"key_id"`
	RouteID  int64 `json:"route_id"`

	// 请求维度
	RequestID string `json:"request_id"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Query     string `json:"query,omitempty"`
	ClientIP  string `json:"client_ip,omitempty"`
	UserAgent string `json:"user_agent,omitempty"`

	// 上游/转发维度
	Upstream  string `json:"upstream,omitempty"` // upstream base or host
	Status    int    `json:"status"`
	LatencyMS int64  `json:"latency_ms"`

	// 网关内部判定（便于统计）
	DeniedReason string `json:"denied_reason,omitempty"` // e.g. "unauthorized"/"acl_denied"/"quota_exceeded"/"ratelimited"/"overload"
	Error        string `json:"error,omitempty"`         // 精简错误（避免泄漏）

	// 扩展：JSON 字符串（避免任意 map 带来解码成本/不确定性）
	Extra string `json:"extra,omitempty"`
}

// BuildID：如果上层没传 ID，可用此组合生成（上层更推荐统一生成）
func BuildID(requestID string, ts time.Time, suffix string) string {
	// 不引入额外依赖；真实实现可换 snowflake/ulid
	return requestID + "-" + ts.UTC().Format("20060102T150405.000Z") + "-" + suffix
}
