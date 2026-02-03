package resp

import (
	"net/http"

	"api-gateway-platform/internal/pkg/apperr"
	"github.com/gin-gonic/gin"
)

// OK: {"data":...}
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// NoContent: 204
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Fail: {"error":{code,message,detail}}
func Fail(c *gin.Context, err error) {
	if err == nil {
		c.Status(http.StatusNoContent)
		return
	}

	ae, ok := apperr.As(err)
	if !ok {
		ae = apperr.Wrap(err, http.StatusInternalServerError, 10000, "internal_error", nil)
	}

	c.JSON(ae.HTTPStatus, gin.H{
		"error": gin.H{
			"code":    ae.Code,
			"message": ae.Message,
			"detail":  ae.Detail,
		},
	})
}
