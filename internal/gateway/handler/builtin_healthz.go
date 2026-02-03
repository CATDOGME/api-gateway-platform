package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Healthz：进程活性探针，通常恒为 ok。
func Healthz() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}
