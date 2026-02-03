package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorHandler：统一错误输出（从 c.Errors 收敛到 JSON）
// 约定：业务侧可以 c.Error(err)；这里负责最终落响应。
// - 已写响应则不覆盖
// - 默认 500
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 已经写过响应就不处理
		if c.Writer.Written() {
			return
		}
		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		status, code, msg := classify(err)

		c.AbortWithStatusJSON(status, gin.H{
			"error": gin.H{
				"code":    code,
				"message": msg,
				"rid":     GetRequestID(c),
			},
		})
	}
}

// classify：尽量不依赖 apperr 包，通过 “鸭子类型” 识别 status/code/message
func classify(err error) (status int, code string, msg string) {
	status = http.StatusInternalServerError
	code = "internal_error"
	msg = "internal server error"

	if err == nil {
		return
	}

	// 可选：识别带方法的错误类型
	type statusCoder interface{ StatusCode() int }
	type codeCoder interface{ Code() string }
	type msgCoder interface{ Message() string }

	if e, ok := err.(statusCoder); ok && e.StatusCode() > 0 {
		status = e.StatusCode()
	}
	if e, ok := err.(codeCoder); ok && e.Code() != "" {
		code = e.Code()
	}
	if e, ok := err.(msgCoder); ok && e.Message() != "" {
		msg = e.Message()
	}
	return
}
