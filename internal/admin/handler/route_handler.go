package handler

import (
	"net/http"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/admin/service"
	"github.com/gin-gonic/gin"
)

type RouteHandler struct {
	svc *service.RouteService
}

func NewRouteHandler(svc *service.RouteService) *RouteHandler {
	return &RouteHandler{svc: svc}
}

func (h *RouteHandler) Create() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.CreateRouteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		id, err := h.svc.Create(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(gin.H{"id": id}))
	}
}

func (h *RouteHandler) Update() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := mustIDParam(c, "id")
		if id <= 0 {
			return
		}
		var req dto.UpdateRouteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		if err := h.svc.Update(c.Request.Context(), id, req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(gin.H{"updated": true}))
	}
}

func (h *RouteHandler) Delete() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := mustIDParam(c, "id")
		if id <= 0 {
			return
		}
		if err := h.svc.Delete(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(gin.H{"deleted": true}))
	}
}

func (h *RouteHandler) Get() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := mustIDParam(c, "id")
		if id <= 0 {
			return
		}
		v, err := h.svc.Get(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, dto.Err(404, err.Error()))
			return
		}
		c.JSON(http.StatusOK, dto.OK(v))
	}
}

func (h *RouteHandler) List() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ListRouteRequest
		_ = c.ShouldBindQuery(&req)
		items, total, err := h.svc.List(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		p := req.PageRequest.Normalize()
		c.JSON(http.StatusOK, dto.OK(dto.PageResult[service.Route]{
			Items:    items,
			Page:     p.Page,
			PageSize: p.PageSize,
			Total:    total,
		}))
	}
}
