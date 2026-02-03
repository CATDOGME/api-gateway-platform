package handler

import (
	"net/http"
	"strconv"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/admin/service"
	"github.com/gin-gonic/gin"
)

type PolicyHandler struct {
	svc *service.PolicyService
}

func NewPolicyHandler(svc *service.PolicyService) *PolicyHandler {
	return &PolicyHandler{svc: svc}
}

// UpsertACL: PUT /policies/acl
func (h *PolicyHandler) UpsertACL() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.UpsertACLRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		if err := h.svc.UpsertACL(c.Request.Context(), req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(gin.H{"ok": true}))
	}
}

// GetACL: GET /policies/acl?tenant_id=1&key_id=2
func (h *PolicyHandler) GetACL() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		keyID, _ := strconv.ParseInt(c.Query("key_id"), 10, 64)
		v, err := h.svc.GetACL(c.Request.Context(), tenantID, keyID)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(v))
	}
}
