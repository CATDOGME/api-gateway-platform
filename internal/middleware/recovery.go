package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Recovery：生产风格的 panic 恢复。
// - 记录堆栈
// - 返回 500 JSON（避免 gin 默认的纯文本）
//
// 注意：若你已经有统一 error handler（error.go），这里仍建议保留 recovery，防止 panic 直接打崩进程。

func Recovery(lg *zap.Logger) gin.HandlerFunc {
	if lg == nil {
		lg = zap.NewNop()
	}
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		lg.Error("panic recovered",
			zap.Any("panic", recovered),
			zap.ByteString("stack", debug.Stack()),
			zap.String("rid", GetRequestID(c)),
		)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "internal_error",
				"message": "internal server error",
				"rid":     GetRequestID(c),
			},
		})
	})
}
