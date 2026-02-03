package handler

import (
	"net/http"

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
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		snap, err := h.svc.Publish(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(gin.H{
			"version": snap.Version,
		}))
	}
}
