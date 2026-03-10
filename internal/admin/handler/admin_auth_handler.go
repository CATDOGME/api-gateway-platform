package handler

import (
	"net/http"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/admin/service"

	"github.com/gin-gonic/gin"
)

type AdminAuthHandler struct {
	svc *service.AdminAuthService
}

func NewAdminAuthHandler(svc *service.AdminAuthService) *AdminAuthHandler {
	return &AdminAuthHandler{svc: svc}
}

func (h *AdminAuthHandler) Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.AdminLoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			dto.WriteErr(c, http.StatusBadRequest, 400, err.Error())
			return
		}

		out, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
		if err != nil {
			dto.WriteErr(c, http.StatusUnauthorized, 401, err.Error())
			return
		}

		dto.WriteOK(c, gin.H{
			"token": out.Token,
			"user": gin.H{
				"id":         out.User.ID,
				"username":   out.User.Username,
				"status":     out.User.Status,
				"created_at": out.User.CreatedAt,
				"updated_at": out.User.UpdatedAt,
			},
		})
	}
}

func (h *AdminAuthHandler) Me() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, ok := c.Get("admin_user_id")
		if !ok {
			dto.WriteErr(c, http.StatusUnauthorized, 401, "unauthorized")
			return
		}

		userID, ok := v.(int64)
		if !ok || userID <= 0 {
			dto.WriteErr(c, http.StatusUnauthorized, 401, "invalid auth context")
			return
		}

		u, err := h.svc.GetCurrentUser(c.Request.Context(), userID)
		if err != nil {
			dto.WriteErr(c, http.StatusUnauthorized, 401, err.Error())
			return
		}

		dto.WriteOK(c, gin.H{
			"id":         u.ID,
			"username":   u.Username,
			"status":     u.Status,
			"created_at": u.CreatedAt,
			"updated_at": u.UpdatedAt,
		})
	}
}
