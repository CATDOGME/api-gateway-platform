package metrics

import "github.com/prometheus/client_golang/prometheus"

// 项目自定义指标：先放 HTTP。
// 后续正式化建议：
// - 指标命名加 namespace/subsystem（如 apigw_http_requests_total）
// - label 控制基数：path 只用路由模板，避免爆炸
var (
	HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests processed.",
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)
)

func RegisterAppMetrics(reg prometheus.Registerer) {
	registerIgnoreAlready(reg, HTTPRequestsTotal)
	registerIgnoreAlready(reg, HTTPRequestDuration)
}
