package middleware

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AllowList：CIDR allowlist（用于 /metrics /pprof 等敏感端点）
type AllowList struct {
	nets []*net.IPNet
}

func NewAllowList(cidrs []string) *AllowList {
	var nets []*net.IPNet
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil || n == nil {
			continue
		}
		nets = append(nets, n)
	}
	return &AllowList{nets: nets}
}

// Middleware：不在 allowlist 内则 403
func (a *AllowList) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if a == nil || len(a.nets) == 0 {
			// 未配置 allowlist：默认拒绝更安全
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{"code": "forbidden", "message": "allowlist not configured", "rid": GetRequestID(c)},
			})
			return
		}

		ip := net.ParseIP(c.ClientIP())
		if ip == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{"code": "forbidden", "message": "invalid client ip", "rid": GetRequestID(c)},
			})
			return
		}

		for _, n := range a.nets {
			if n.Contains(ip) {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": gin.H{"code": "forbidden", "message": "not in allowlist", "rid": GetRequestID(c)},
		})
	}
}
