package handler

import (
	"net/http"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/admin/service"
	"github.com/gin-gonic/gin"
)

type AuditQueryHandler struct {
	svc *service.AuditService
}

func NewAuditQueryHandler(svc *service.AuditService) *AuditQueryHandler {
	return &AuditQueryHandler{svc: svc}
}

func (h *AuditQueryHandler) Query() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.AuditQueryRequest
		_ = c.ShouldBindQuery(&req)

		items, total, err := h.svc.Query(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		p := req.PageRequest.Normalize()
		c.JSON(http.StatusOK, dto.OK(dto.PageResult[service.AuditRecord]{
			Items:    items,
			Page:     p.Page,
			PageSize: p.PageSize,
			Total:    total,
		}))
	}
}
