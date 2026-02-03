package handler

import (
	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/repo"
	"net/http"
	"strconv"

	"api-gateway-platform/internal/admin/service"

	"github.com/gin-gonic/gin"
)

type TenantHandler struct{ svc *service.TenantService }

func NewTenantHandler(svc *service.TenantService) *TenantHandler { return &TenantHandler{svc: svc} }

func toTenantDTO(t *repo.Tenant) dto.TenantDTO {
	if t == nil {
		return dto.TenantDTO{}
	}
	return dto.TenantDTO{
		ID:          t.ID,
		Name:        t.Name,
		Description: t.Description,
		ExternalKey: t.ExternalKey,
		Enabled:     t.Enabled,
		Version:     t.Version,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func (h *TenantHandler) Create(c *gin.Context) {
	var req dto.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, http.StatusBadRequest, "invalid body")
		return
	}

	out, err := h.svc.Create(c.Request.Context(), service.CreateTenantReq{
		Name:        req.Name,
		Description: req.Description,
		ExternalKey: req.ExternalKey,
		Enabled:     req.Enabled,
	})

	if err != nil {
		writeErr(c, err)
		return
	}

	dto.WriteOK(c, toTenantDTO(out))
}

func (h *TenantHandler) Get(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	out, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	dto.WriteOK(c, toTenantDTO(out))
}

func (h *TenantHandler) List(c *gin.Context) {
	var req dto.ListTenantRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, http.StatusBadRequest, "invalid query")
		return
	}
	page, pageSize, _, _ := pageFrom(req.PageRequest)

	items, total, err := h.svc.List(c.Request.Context(), service.ListTenantReq{
		Page:     page,
		PageSize: pageSize,
		Keyword:  req.Keyword,
		Enabled:  req.Enabled,
	})

	if err != nil {
		writeErr(c, err)
		return
	}

	out := make([]dto.TenantDTO, 0, len(items))
	for i := range items {
		t := items[i]
		out = append(out, toTenantDTO(&t))
	}
	c.JSON(http.StatusOK, dto.OKPage(c, out, page, pageSize, total))
}

func (h *TenantHandler) Update(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, http.StatusBadRequest, "invalid body")
		return
	}
	out, err := h.svc.Update(c.Request.Context(), service.UpdateTenantReq{
		ID:          id,
		ExpectedVer: req.ExpectedVersion,
		Name:        *req.Name,
		Description: *req.Description,
		ExternalKey: *req.ExternalKey,
		Enabled:     req.Enabled,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	dto.WriteOK(c, toTenantDTO(out))
}

func (h *TenantHandler) Delete(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}

	expectedVer, ok := parseInt64Query(c, "expected_version")
	if !ok {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id, expectedVer); err != nil {
		writeErr(c, err)
		return
	}

	dto.WriteOK(c, gin.H{"deleted": true})
}

func parseInt64Query(c *gin.Context, key string) (int64, bool) {
	v := c.Query(key)
	if v == "" {
		dto.WriteErr(c, http.StatusBadRequest, http.StatusBadRequest, "missing "+key)
		return 0, false
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		dto.WriteErr(c, http.StatusBadRequest, http.StatusBadRequest, "invalid "+key)
		return 0, false
	}
	return n, true
}
