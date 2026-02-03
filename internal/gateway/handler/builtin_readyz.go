package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ReadyHandler：依赖就绪探针。
// check：返回 (ready, details)
type ReadyHandler struct {
	check func(c *gin.Context) (bool, map[string]string)
}

func NewReadyHandler(check func(c *gin.Context) (bool, map[string]string)) *ReadyHandler {
	return &ReadyHandler{check: check}
}

func (h *ReadyHandler) ReadyZ() gin.HandlerFunc {
	return func(c *gin.Context) {
		if h == nil || h.check == nil {
			c.JSON(http.StatusOK, gin.H{"ready": true, "details": gin.H{"check": "not_configured"}})
			return
		}

		ok, details := h.check(c)
		if ok {
			c.JSON(http.StatusOK, gin.H{"ready": true, "details": details})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"ready": false, "details": details})
	}
}
