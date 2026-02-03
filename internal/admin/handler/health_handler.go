package handler

import (
	"net/http"
	"time"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/bootstrap"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	deps *bootstrap.DepsWithConfig
}

func NewHealthHandler(deps *bootstrap.DepsWithConfig) *HealthHandler {
	return &HealthHandler{deps: deps}
}

// Health：管理面 API 的健康状态（与 /healthz 区分：/healthz 是探针，这里是 admin api）
// GET /api/v1/health
func (h *HealthHandler) Health(c *gin.Context) {
	now := time.Now().UTC()

	// 没配 readiness 就给最小可用输出
	if h == nil || h.deps == nil || h.deps.Ready == nil {
		dto.WriteOK(c, dto.HealthResponse{
			Time:   now.Format(time.RFC3339Nano),
			Status: "ok",
			Details: map[string]string{
				"ready": "not_configured",
			},
		})
		return
	}

	ok, details := h.deps.Ready.Evaluate(c.Request.Context())
	status := "ok"
	if !ok {
		// 这里用 200 + degraded，方便前端/调用方读详情；探针请用 /readyz
		status = "degraded"
	}

	c.JSON(http.StatusOK, dto.HealthResponse{
		Time:    now.Format(time.RFC3339Nano),
		Status:  status,
		Details: details,
	})
}
