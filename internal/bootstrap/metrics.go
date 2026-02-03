package bootstrap

import (
	"api-gateway-platform/internal/config"
	imetrics "api-gateway-platform/internal/metrics"

	"github.com/prometheus/client_golang/prometheus"
)

// NewMetricsRegistry：prometheus registry 初始化与 collectors

func NewMetricsRegistry(obs config.ObservabilityConfig) *prometheus.Registry {
	// 默认带 go/process collectors
	reg := imetrics.NewRegistry(true)

	// 这里不根据 obs.Metrics.Enabled 关闭 registry：
	//  - registry 即使不用 /metrics 暴露，内部也可用于统计
	//  - 路由层决定是否挂载 /metrics
	_ = obs
	return reg
}
