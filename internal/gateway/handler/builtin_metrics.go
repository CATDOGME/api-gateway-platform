package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// MetricsHandler：暴露 Prometheus metrics（使用自定义 registry）。
type MetricsHandler struct {
	h http.Handler
}

func NewMetricsHandler(reg *prometheus.Registry) *MetricsHandler {
	var handler http.Handler
	if reg != nil {
		handler = promhttp.HandlerFor(reg, promhttp.HandlerOpts{})
	} else {
		handler = promhttp.Handler()
	}
	return &MetricsHandler{h: handler}
}

func (m *MetricsHandler) Metrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		m.h.ServeHTTP(c.Writer, c.Request)
	}
}
