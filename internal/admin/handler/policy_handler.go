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

// PUT /policies/acl
func (h *PolicyHandler) UpsertACL() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.UpsertACLRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, err.Error()))
			return
		}

		in := service.UpsertACLInput{
			TenantID: req.TenantID,
			KeyID:    req.KeyID,
			Rules:    make([]service.ACLRuleInput, 0, len(req.Rules)),
		}
		for _, r := range req.Rules {
			in.Rules = append(in.Rules, service.ACLRuleInput{
				Method: r.Method,
				Path:   r.Path,
				Allow:  r.Allow,
			})
		}

		if err := h.svc.UpsertACL(c.Request.Context(), in); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(c, gin.H{"ok": true}))
	}
}

// GET /policies/acl?tenant_id=1&key_id=2&page=1&page_size=20
func (h *PolicyHandler) GetACL() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		keyID, _ := strconv.ParseInt(c.Query("key_id"), 10, 64)

		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
		p := dto.PageRequest{Page: page, PageSize: pageSize}.Normalize()
		offset := (p.Page - 1) * p.PageSize

		items, err := h.svc.ListACL(c.Request.Context(), tenantID, keyID, p.PageSize, offset)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(c, 400, err.Error()))
			return
		}

		out := make([]dto.ACLRuleDTO, 0, len(items))
		for _, r := range items {
			out = append(out, dto.ACLRuleDTO{
				ID:       r.ID,
				TenantID: r.TenantID,
				KeyID:    r.KeyID,
				Method:   r.Method,
				Path:     r.Path,
				Allow:    r.Allow,
			})
		}

		c.JSON(http.StatusOK, dto.OK(c, out))
	}
}
