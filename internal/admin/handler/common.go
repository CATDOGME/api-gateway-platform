package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"api-gateway-platform/internal/admin/dto"
	"api-gateway-platform/internal/repo"

	"github.com/gin-gonic/gin"
)

func parseID(c *gin.Context, param string) (int64, bool) {
	raw := strings.TrimSpace(c.Param(param))
	if raw == "" {
		dto.WriteErr(c, http.StatusBadRequest, http.StatusBadRequest, "missing "+param)
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		dto.WriteErr(c, http.StatusBadRequest, http.StatusBadRequest, "invalid "+param)
		return 0, false
	}
	return id, true
}

func pageFrom(req dto.PageRequest) (page, pageSize, limit, offset int) {
	p := req.Normalize()
	page, pageSize = p.Page, p.PageSize
	limit = pageSize
	offset = (page - 1) * pageSize
	return
}

// 把 service/repo error 映射到 httpStatus + dto.Err(code,msg)
func writeErr(c *gin.Context, err error) {
	if err == nil {
		dto.WriteErr(c, http.StatusInternalServerError, http.StatusInternalServerError, "internal error")
		return
	}

	switch {
	case errors.Is(err, repo.ErrInvalidArgument):
		dto.WriteErr(c, http.StatusBadRequest, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, repo.ErrNotFound):
		dto.WriteErr(c, http.StatusNotFound, http.StatusNotFound, err.Error())
		return
	case errors.Is(err, repo.ErrConflict):
		dto.WriteErr(c, http.StatusConflict, http.StatusConflict, err.Error())
		return
	}

	// 兼容 TenantService 里直接 errors.New(...) 的情况
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "invalid") || strings.Contains(msg, "empty") {
		dto.WriteErr(c, http.StatusBadRequest, http.StatusBadRequest, err.Error())
		return
	}

	dto.WriteErr(c, http.StatusInternalServerError, http.StatusInternalServerError, err.Error())
}

// 约定：middleware/requestid 把 request_id 写到 c.Set("request_id", rid)
// actor：先从 header 兜底（你后面接 jwt/basic 中间件可改成从 context 取）
func actorFrom(c *gin.Context) string {
	if v := strings.TrimSpace(c.GetHeader("X-Admin-User")); v != "" {
		return v
	}
	return "admin"
}
