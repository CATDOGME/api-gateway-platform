package audit

import "time"

// RetentionPolicy：归档/分表策略（用于 worker 落库侧）
type RetentionPolicy struct {
	// TableStrategy：single/daily（与 config 对齐）
	TableStrategy string
	// 保留天数（可选）
	RetentionDays int
}

const (
	TableSingle = "single"
	TableDaily  = "daily"
)

// TableName：根据时间选择表名（v0：默认 audit_events / audit_events_YYYYMMDD）
func TableName(base string, ts time.Time, strategy string) string {
	if base == "" {
		base = "audit_events"
	}
	switch strategy {
	case TableDaily:
		return base + "_" + ts.UTC().Format("20060102")
	default:
		return base
	}
}
