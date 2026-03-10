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
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, err.Error()))
			return
		}

		enabled := req.Enabled
		value := req.Value
		in := service.UpsertFeatureFlagReq{
			TenantID:  req.TenantID,
			Key:       req.Key,
			Enabled:   &enabled,
			RulesJSON: &value,
		}

		if _, err := h.svc.Upsert(c.Request.Context(), in); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(c, gin.H{"ok": true}))
	}
}

func (h *FeatureFlagHandler) List() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ListFeatureFlagRequest
		_ = c.ShouldBindQuery(&req)

		p := req.PageRequest.Normalize()
		in := service.ListFeatureFlagReq{
			TenantID: req.TenantID,
			Keyword:  req.Keyword,
			Enabled:  req.Enabled,
			Limit:    p.PageSize,
			Offset:   (p.Page - 1) * p.PageSize,
		}

		items, total, err := h.svc.List(c.Request.Context(), in)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, err.Error()))
			return
		}

		c.JSON(http.StatusOK, dto.OKPage(c, items, p.Page, p.PageSize, total))
	}
}
