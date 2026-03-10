package handler

import (
	"time"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/config"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	deps *bootstrap.DepsWithConfig[config.AdminConfig]
}

func NewHealthHandler(deps *bootstrap.DepsWithConfig[config.AdminConfig]) *HealthHandler {
	return &HealthHandler{deps: deps}
}

// Health 管理面 API 的健康状态
// 与 /healthz 区分：/healthz 是探针，这里是 admin api
// GET /api/v1/health
func (h *HealthHandler) Health(c *gin.Context) {
	now := time.Now().UTC()

	resp := dto.HealthResponse{
		Time:   now.Format(time.RFC3339Nano),
		Status: "ok",
		Details: map[string]string{
			"ready": "ok",
		},
	}

	if h == nil || h.deps == nil || h.deps.Ready == nil {
		resp.Details["ready"] = "not_configured"
		dto.WriteOK(c, resp)
		return
	}

	ok, details := h.deps.Ready.Evaluate(c.Request.Context())
	if !ok {
		resp.Status = "degraded"
	}
	if details != nil {
		resp.Details = details
	}

	dto.WriteOK(c, resp)
}
