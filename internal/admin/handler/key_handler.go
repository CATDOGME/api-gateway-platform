package handler

import (
	"net/http"
	"strconv"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/admin/service"
	"github.com/gin-gonic/gin"
)

type KeyHandler struct {
	svc *service.KeyService
}

func NewKeyHandler(svc *service.KeyService) *KeyHandler {
	return &KeyHandler{svc: svc}
}

func (h *KeyHandler) Create() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.CreateKeyRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		id, rawKey, err := h.svc.Create(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		// rawKey 只返回一次
		c.JSON(http.StatusOK, dto.OK(gin.H{"id": id, "raw_key": rawKey}))
	}
}

func (h *KeyHandler) Update() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := mustIDParam(c, "id")
		if id <= 0 {
			return
		}
		var req dto.UpdateKeyRequest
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

func (h *KeyHandler) Delete() gin.HandlerFunc {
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

func (h *KeyHandler) Get() gin.HandlerFunc {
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

func (h *KeyHandler) List() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ListKeyRequest
		_ = c.ShouldBindQuery(&req)
		items, total, err := h.svc.List(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
			return
		}
		p := req.PageRequest.Normalize()
		c.JSON(http.StatusOK, dto.OK(dto.PageResult[service.APIKey]{
			Items:    items,
			Page:     p.Page,
			PageSize: p.PageSize,
			Total:    total,
		}))
	}
}

func mustIntParam(c *gin.Context, key string) int64 {
	raw := c.Param(key)
	id, _ := strconv.ParseInt(raw, 10, 64)
	return id
}
