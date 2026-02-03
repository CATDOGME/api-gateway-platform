package logging

// 统一字段名（日志/指标/审计尽量一致）
const (
	FieldRID      = "rid"
	FieldTenantID = "tenant_id"
	FieldAPIKey   = "api_key"
	FieldRouteID  = "route_id"
	FieldUpstream = "upstream"

	FieldMethod   = "method"
	FieldPath     = "path"
	FieldStatus   = "status"
	FieldLatency  = "latency_ms"
	FieldBytes    = "bytes"
	FieldClientIP = "client_ip"
	FieldUA       = "ua"

	FieldError = "error"
)
