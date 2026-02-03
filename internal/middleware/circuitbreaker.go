package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// CircuitBreaker：简易熔断（可选）
// v0：按“路由/上游维度”你可以后续在 proxy 层做得更精细；这里仅提供一个不破坏链路的占位实现。
type CircuitBreaker struct {
	mu sync.Mutex

	// key -> state
	state map[string]*cbState

	// 开启阈值/半开探测等参数
	FailThreshold int
	OpenFor       time.Duration
}

type cbState struct {
	failCount int
	openUntil time.Time
}

func NewCircuitBreaker(failThreshold int, openFor time.Duration) *CircuitBreaker {
	if failThreshold <= 0 {
		failThreshold = 20
	}
	if openFor <= 0 {
		openFor = 3 * time.Second
	}
	return &CircuitBreaker{
		state:         make(map[string]*cbState),
		FailThreshold: failThreshold,
		OpenFor:       openFor,
	}
}

// Middleware：
// - key 由上层决定（例如 routeID 或 upstream host），这里用固定 key=global 作为最小实现
// - 若 open：直接 503
func (b *CircuitBreaker) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if b == nil {
			c.Next()
			return
		}

		key := "global"

		if b.isOpen(key) {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": gin.H{"code": "circuit_open", "message": "temporarily unavailable", "rid": GetRequestID(c)},
			})
			return
		}

		c.Next()

		// 根据响应码统计失败（5xx）
		if c.Writer.Status() >= 500 {
			b.onFail(key)
		} else {
			b.onSuccess(key)
		}
	}
}

func (b *CircuitBreaker) isOpen(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	st := b.state[key]
	if st == nil {
		return false
	}
	if st.openUntil.IsZero() {
		return false
	}
	if time.Now().Before(st.openUntil) {
		return true
	}
	// 过期：恢复
	st.openUntil = time.Time{}
	st.failCount = 0
	return false
}

func (b *CircuitBreaker) onFail(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	st := b.state[key]
	if st == nil {
		st = &cbState{}
		b.state[key] = st
	}
	st.failCount++
	if st.failCount >= b.FailThreshold {
		st.openUntil = time.Now().Add(b.OpenFor)
	}
}

func (b *CircuitBreaker) onSuccess(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	st := b.state[key]
	if st == nil {
		return
	}
	st.failCount = 0
	st.openUntil = time.Time{}
}
