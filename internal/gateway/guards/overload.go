package guards

import (
	"net/http"
	"sync/atomic"

	"github.com/gin-gonic/gin"
)

// OverloadGuard：in-flight 过载保护（可选）。
// - enabled=false：不生效
// - maxInFlight<=0：不限制
type OverloadGuard struct {
	enabled     bool
	maxInFlight int64
	inFlight    int64
}

func NewOverloadGuard(enabled bool, maxInFlight int) *OverloadGuard {
	return &OverloadGuard{
		enabled:     enabled,
		maxInFlight: int64(maxInFlight),
	}
}

func (g *OverloadGuard) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !g.enabled || g.maxInFlight <= 0 {
			c.Next()
			return
		}

		n := atomic.AddInt64(&g.inFlight, 1)
		defer atomic.AddInt64(&g.inFlight, -1)

		if n > g.maxInFlight {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "overloaded",
			})
			return
		}

		c.Next()
	}
}
