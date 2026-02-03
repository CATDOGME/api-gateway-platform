package metrics

import (
	"database/sql"

	"github.com/prometheus/client_golang/prometheus"
)

// NewRegistry：必须与 bootstrap/metrics.go 对齐：NewRegistry(true) 返回 *prometheus.Registry。
// withDefault=true 时注册 go/process collectors。
// 同时注册本项目 HTTP 指标。
// DB 指标不在这里强绑：避免某些组件没有 DB。
// 如果需要 DB 指标：用 RegisterDBStats(reg, db) 手动注册。
func NewRegistry(withDefault bool) *prometheus.Registry {
	r := prometheus.NewRegistry()

	if withDefault {
		RegisterDefaultCollectors(r)
	}

	RegisterAppMetrics(r)
	return r
}

// RegisterDBStats：按需注册 DBStatsCollector。
// 正式项目建议：加 component label，避免多个 DB 时混淆。
func RegisterDBStats(reg prometheus.Registerer, db *sql.DB) {
	if db == nil {
		return
	}
	registerIgnoreAlready(reg, NewDBStatsCollector(db))
}
