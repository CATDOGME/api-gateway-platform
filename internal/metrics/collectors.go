package metrics

import (
	"database/sql"

	"github.com/prometheus/client_golang/prometheus"
)

// DBStatsCollector：采集 database/sql 连接池 stats。
// 后续正式化建议：
// - 指标加 label（component="admin"/"gateway"）
// - 指标命名规范化（namespace/subsystem）
// - 统一由 registry.go 控制是否注册
type DBStatsCollector struct {
	db *sql.DB

	open              *prometheus.Desc
	inUse             *prometheus.Desc
	idle              *prometheus.Desc
	waitCount         *prometheus.Desc
	waitDuration      *prometheus.Desc
	maxOpen           *prometheus.Desc
	maxIdleClosed     *prometheus.Desc
	maxIdleTimeClosed *prometheus.Desc
	maxLifetimeClosed *prometheus.Desc
}

// NewDBStatsCollector：你之前缺的就是它。
// registry.go / 其他地方可以选择性注册它。
func NewDBStatsCollector(db *sql.DB) prometheus.Collector {
	return &DBStatsCollector{
		db: db,
		open: prometheus.NewDesc(
			"db_open_connections",
			"Number of open connections to the database.",
			nil, nil,
		),
		inUse: prometheus.NewDesc(
			"db_in_use_connections",
			"Number of connections currently in use.",
			nil, nil,
		),
		idle: prometheus.NewDesc(
			"db_idle_connections",
			"Number of idle connections.",
			nil, nil,
		),
		waitCount: prometheus.NewDesc(
			"db_wait_count_total",
			"Total number of connections waited for.",
			nil, nil,
		),
		waitDuration: prometheus.NewDesc(
			"db_wait_duration_seconds_total",
			"Total time blocked waiting for a new connection.",
			nil, nil,
		),
		maxOpen: prometheus.NewDesc(
			"db_max_open_connections",
			"Maximum number of open connections to the database.",
			nil, nil,
		),
		maxIdleClosed: prometheus.NewDesc(
			"db_max_idle_closed_total",
			"Total number of connections closed due to SetMaxIdleConns.",
			nil, nil,
		),
		maxIdleTimeClosed: prometheus.NewDesc(
			"db_max_idle_time_closed_total",
			"Total number of connections closed due to SetConnMaxIdleTime.",
			nil, nil,
		),
		maxLifetimeClosed: prometheus.NewDesc(
			"db_max_lifetime_closed_total",
			"Total number of connections closed due to SetConnMaxLifetime.",
			nil, nil,
		),
	}
}

func (c *DBStatsCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.open
	ch <- c.inUse
	ch <- c.idle
	ch <- c.waitCount
	ch <- c.waitDuration
	ch <- c.maxOpen
	ch <- c.maxIdleClosed
	ch <- c.maxIdleTimeClosed
	ch <- c.maxLifetimeClosed
}

func (c *DBStatsCollector) Collect(ch chan<- prometheus.Metric) {
	s := c.db.Stats()

	ch <- prometheus.MustNewConstMetric(c.open, prometheus.GaugeValue, float64(s.OpenConnections))
	ch <- prometheus.MustNewConstMetric(c.inUse, prometheus.GaugeValue, float64(s.InUse))
	ch <- prometheus.MustNewConstMetric(c.idle, prometheus.GaugeValue, float64(s.Idle))
	ch <- prometheus.MustNewConstMetric(c.waitCount, prometheus.CounterValue, float64(s.WaitCount))
	ch <- prometheus.MustNewConstMetric(c.waitDuration, prometheus.CounterValue, s.WaitDuration.Seconds())
	ch <- prometheus.MustNewConstMetric(c.maxOpen, prometheus.GaugeValue, float64(s.MaxOpenConnections))
	ch <- prometheus.MustNewConstMetric(c.maxIdleClosed, prometheus.CounterValue, float64(s.MaxIdleClosed))
	ch <- prometheus.MustNewConstMetric(c.maxIdleTimeClosed, prometheus.CounterValue, float64(s.MaxIdleTimeClosed))
	ch <- prometheus.MustNewConstMetric(c.maxLifetimeClosed, prometheus.CounterValue, float64(s.MaxLifetimeClosed))
}
