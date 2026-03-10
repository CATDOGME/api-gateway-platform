package handler

import (
	"net/http"
	"strconv"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/admin/service"
	"api-gateway-platform/internal/repo"

	"github.com/gin-gonic/gin"
)

type KeyHandler struct {
	svc *service.KeyService
}

func NewKeyHandler(svc *service.KeyService) *KeyHandler {
	return &KeyHandler{svc: svc}
}

func (h *KeyHandler) Create(c *gin.Context) {
	var req dto.CreateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	k, rawKey, err := h.svc.Create(c.Request.Context(), service.CreateKeyReq{
		TenantID: req.TenantID,
		Name:     req.Name,
		Note:     req.Note,
	})
	if err != nil {
		writeKeyErr(c, err)
		return
	}

	dto.WriteOK(c, dto.KeyIssuedDTO{
		Key:    toKeyDTO(k),
		RawKey: rawKey,
	})
}

func (h *KeyHandler) Update(c *gin.Context) {
	id, ok := mustIDParam(c, "id")
	if !ok {
		return
	}

	var req dto.UpdateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	// 注意：
	// 当前 dto.UpdateKeyRequest 和 service.PatchKeyReq 不一致。
	// 这里只能先按现有 DTO 做最小映射：
	// - Enabled -> Status
	// 其余 DefaultDailyQuota / DefaultQPS / DefaultBurst
	//   当前 service/repo 并不支持，暂时无法落库。
	var status *repo.APIKeyStatus
	if req.Enabled != nil {
		s := repo.KeyStatusDisabled
		if *req.Enabled {
			s = repo.KeyStatusActive
		}
		status = &s
	}

	newVersion, err := h.svc.Patch(c.Request.Context(), service.PatchKeyReq{
		ID:              id,
		ExpectedVersion: req.ExpectedVersion,
		Name:            req.Name,
		Note:            req.Note,
		Status:          status,
	})
	if err != nil {
		writeKeyErr(c, err)
		return
	}

	dto.WriteOK(c, gin.H{
		"updated":     true,
		"new_version": newVersion,
	})
}

func (h *KeyHandler) Delete(c *gin.Context) {
	id, ok := mustIDParam(c, "id")
	if !ok {
		return
	}

	var req dto.DeleteKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	if err := h.svc.Delete(c.Request.Context(), service.DeleteKeyReq{
		ID:              id,
		ExpectedVersion: req.ExpectedVersion,
	}); err != nil {
		writeKeyErr(c, err)
		return
	}

	dto.WriteOK(c, gin.H{"deleted": true})
}

func (h *KeyHandler) Get(c *gin.Context) {
	id, ok := mustIDParam(c, "id")
	if !ok {
		return
	}

	v, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeKeyErr(c, err)
		return
	}

	dto.WriteOK(c, toKeyDTO(v))
}

func (h *KeyHandler) List(c *gin.Context) {
	var req dto.ListKeyRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	p := req.PageRequest.Normalize()
	offset := (p.Page - 1) * p.PageSize

	var status *repo.APIKeyStatus
	if req.Enabled != nil {
		s := repo.KeyStatusDisabled
		if *req.Enabled {
			s = repo.KeyStatusActive
		}
		status = &s
	}

	items, total, err := h.svc.List(c.Request.Context(), service.ListKeyReq{
		TenantID: req.TenantID,
		Keyword:  req.Keyword,
		Status:   status,
		Limit:    p.PageSize,
		Offset:   offset,
	})
	if err != nil {
		writeKeyErr(c, err)
		return
	}

	out := make([]dto.KeyDTO, 0, len(items))
	for i := range items {
		k := items[i]
		out = append(out, toKeyDTO(&k))
	}

	c.JSON(http.StatusOK, dto.OKPage(c, out, p.Page, p.PageSize, total))
}

func mustIDParam(c *gin.Context, key string) (int64, bool) {
	raw := c.Param(key)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		dto.WriteErr(c, http.StatusBadRequest, 400, "invalid id")
		return 0, false
	}
	return id, true
}

func writeKeyErr(c *gin.Context, err error) {
	switch {
	case service.KeyIsBadReq(err):
		dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
	case service.KeyIsNotFound(err):
		dto.WriteErr(c, http.StatusNotFound, 404, err.Error())
	case service.KeyIsConflict(err):
		dto.WriteErr(c, http.StatusConflict, 409, err.Error())
	default:
		dto.WriteErr(c, http.StatusInternalServerError, 500, err.Error())
	}
}

func toKeyDTO(k *repo.APIKey) dto.KeyDTO {
	if k == nil {
		return dto.KeyDTO{}
	}

	enabled := k.Status == repo.KeyStatusActive

	return dto.KeyDTO{
		ID:        k.ID,
		TenantID:  k.TenantID,
		Name:      k.Name,
		Note:      k.Note,
		Prefix:    k.KeyPrefix,
		Enabled:   enabled,
		CreatedAt: k.CreatedAt,
		UpdatedAt: k.UpdatedAt,
		// 当前 repo/service 没有这几个默认配额字段，先返回零值
		DefaultDailyQuota: 0,
		DefaultQPS:        0,
		DefaultBurst:      0,
	}
}
