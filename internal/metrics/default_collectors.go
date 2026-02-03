package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

// RegisterDefaultCollectors：bootstrap/metrics.go 和 registry.go 会依赖它。
// 当前策略：忽略重复注册（先跑通）
// 正式项目建议：改为返回 error，重复注册直接 fail fast。
func RegisterDefaultCollectors(reg prometheus.Registerer) {
	registerIgnoreAlready(reg, collectors.NewGoCollector())
	registerIgnoreAlready(reg, collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
}

func registerIgnoreAlready(reg prometheus.Registerer, c prometheus.Collector) {
	if err := reg.Register(c); err != nil {
		if _, ok := err.(prometheus.AlreadyRegisteredError); ok {
			return
		}
		// 先忽略，保证能跑通；后续可以改成 panic 或返回 error
		return
	}
}
