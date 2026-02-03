package handler

import (
	"net/http"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/admin/service"
	"github.com/gin-gonic/gin"
)

type FeatureFlagHandler struct {
	svc *service.FeatureFlagService
}

func NewFeatureFlagHandler(svc *service.FeatureFlagService) *FeatureFlagHandler {
	return &FeatureFlagHandler{svc: svc}
}

func (h *FeatureFlagHandler) Upsert() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.UpsertFeatureFlagRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		if err := h.svc.Upsert(c.Request.Context(), req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(gin.H{"ok": true}))
	}
}

func (h *FeatureFlagHandler) List() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ListFeatureFlagRequest
		_ = c.ShouldBindQuery(&req)
		items, total, err := h.svc.List(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		p := req.PageRequest.Normalize()
		c.JSON(http.StatusOK, dto.OK(dto.PageResult[service.FeatureFlag]{
			Items:    items,
			Page:     p.Page,
			PageSize: p.PageSize,
			Total:    total,
		}))
	}
}
