package handler

import (
	"net/http"
	"strconv"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/admin/service"
	"api-gateway-platform/internal/repo"

	"github.com/gin-gonic/gin"
)

type RouteHandler struct {
	svc *service.RouteService
}

func NewRouteHandler(svc *service.RouteService) *RouteHandler {
	return &RouteHandler{svc: svc}
}

func (h *RouteHandler) Create(c *gin.Context) {
	var req dto.CreateRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	enabled := &req.Enabled

	r, err := h.svc.Create(c.Request.Context(), service.CreateRouteReq{
		TenantID:    req.TenantID,
		Name:        req.Name,
		Method:      req.Method,
		PathPrefix:  req.PathPrefix,
		UpstreamURL: req.UpstreamURL,
		QuotaWindow: req.QuotaWindow,
		DailyQuota:  req.DailyQuota,
		QPS:         req.QPS,
		Burst:       req.Burst,
		Enabled:     enabled,
		MetaJSON:    "",
	})
	if err != nil {
		writeRouteErr(c, err)
		return
	}

	dto.WriteOK(c, toRouteDTO(r))
}

func (h *RouteHandler) Update(c *gin.Context) {
	id, ok := mustRouteIDParam(c, "id")
	if !ok {
		return
	}

	var req dto.UpdateRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	if err := h.svc.Patch(c.Request.Context(), service.PatchRouteReq{
		ID:          id,
		Name:        req.Name,
		UpstreamURL: req.UpstreamURL,
		QuotaWindow: req.QuotaWindow,
		DailyQuota:  req.DailyQuota,
		QPS:         req.QPS,
		Burst:       req.Burst,
		Enabled:     req.Enabled,
		MetaJSON:    nil,
	}); err != nil {
		writeRouteErr(c, err)
		return
	}

	dto.WriteOK(c, gin.H{"updated": true})
}

func (h *RouteHandler) Delete(c *gin.Context) {
	id, ok := mustRouteIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeRouteErr(c, err)
		return
	}

	dto.WriteOK(c, gin.H{"deleted": true})
}

func (h *RouteHandler) Get(c *gin.Context) {
	id, ok := mustRouteIDParam(c, "id")
	if !ok {
		return
	}

	v, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeRouteErr(c, err)
		return
	}

	dto.WriteOK(c, toRouteDTO(v))
}

func (h *RouteHandler) List(c *gin.Context) {
	var req dto.ListRouteRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	p := req.PageRequest.Normalize()
	offset := (p.Page - 1) * p.PageSize

	items, total, err := h.svc.List(c.Request.Context(), service.ListRouteReq{
		TenantID:       req.TenantID,
		Enabled:        req.Enabled,
		Method:         req.Method,
		PathPrefixLike: req.PathPrefixLike,
		Limit:          p.PageSize,
		Offset:         offset,
	})
	if err != nil {
		writeRouteErr(c, err)
		return
	}

	out := make([]dto.RouteDTO, 0, len(items))
	for i := range items {
		r := items[i]
		out = append(out, toRouteDTO(&r))
	}

	c.JSON(http.StatusOK, dto.OKPage(c, out, p.Page, p.PageSize, total))
}

func mustRouteIDParam(c *gin.Context, key string) (int64, bool) {
	raw := c.Param(key)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		dto.WriteErr(c, http.StatusBadRequest, 400, "invalid id")
		return 0, false
	}
	return id, true
}

func writeRouteErr(c *gin.Context, err error) {
	switch {
	case service.RouteIsBadReq(err):
		dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
	case service.RouteIsNotFound(err):
		dto.WriteErr(c, http.StatusNotFound, 404, err.Error())
	case service.RouteIsConflict(err):
		dto.WriteErr(c, http.StatusConflict, 409, err.Error())
	default:
		dto.WriteErr(c, http.StatusInternalServerError, 500, err.Error())
	}
}

func toRouteDTO(r *repo.Route) dto.RouteDTO {
	if r == nil {
		return dto.RouteDTO{}
	}

	var quotaWindow string
	if r.QuotaWindow != nil {
		quotaWindow = *r.QuotaWindow
	}

	var dailyQuota int64
	if r.DailyQuota != nil {
		dailyQuota = *r.DailyQuota
	}

	var qps int
	if r.QPS != nil {
		qps = *r.QPS
	}

	var burst int
	if r.Burst != nil {
		burst = *r.Burst
	}

	return dto.RouteDTO{
		ID:          r.ID,
		TenantID:    r.TenantID,
		Name:        r.Name,
		Method:      r.Method,
		PathPrefix:  r.PathPrefix,
		UpstreamURL: r.UpstreamURL,

		QuotaWindow: quotaWindow,
		DailyQuota:  dailyQuota,
		QPS:         qps,
		Burst:       burst,

		Enabled:   r.Enabled,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}
