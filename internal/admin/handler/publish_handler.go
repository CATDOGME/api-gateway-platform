package handler

import (
	"net/http"
	"strconv"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/admin/service"
	"github.com/gin-gonic/gin"
)

type PublishHandler struct {
	svc *service.PublishService
}

func NewPublishHandler(svc *service.PublishService) *PublishHandler {
	return &PublishHandler{svc: svc}
}

func (h *PublishHandler) Publish() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.PublishRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, err.Error()))
			return
		}

		in := service.PublishRequest{
			TenantID: req.TenantID,
			Note:     req.Note,
			Actor:    req.Actor,
		}

		snap, err := h.svc.Publish(c.Request.Context(), in)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, err.Error()))
			return
		}

		c.JSON(http.StatusOK, dto.OK(c, gin.H{
			"tenant_id":   snap.TenantID,
			"version":     snap.Version,
			"snapshot_id": snap.SnapshotID,
			"blob_hash":   snap.BlobHash,
			"created_at":  snap.CreatedAt,
		}))
	}
}

func (h *PublishHandler) ListVersions() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, err := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		if err != nil || tenantID <= 0 {
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, "invalid tenant_id"))
			return
		}

		limit := 20
		offset := 0

		if v := c.Query("limit"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 {
				c.JSON(http.StatusBadRequest, dto.Err(c, 400, "invalid limit"))
				return
			}
			limit = n
		}

		if v := c.Query("offset"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				c.JSON(http.StatusBadRequest, dto.Err(c, 400, "invalid offset"))
				return
			}
			offset = n
		}

		list, err := h.svc.ListVersions(c.Request.Context(), tenantID, limit, offset)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, err.Error()))
			return
		}

		c.JSON(http.StatusOK, dto.OK(c, gin.H{
			"list": list,
		}))
	}
}
