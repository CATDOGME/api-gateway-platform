package bootstrap

import (
	"context"
	"database/sql"
	"sync"

	"github.com/redis/go-redis/v9"
)

// ---- Liveness ----

type Liveness struct{}

func NewLiveness() *Liveness { return &Liveness{} }

func (l *Liveness) OK(_ context.Context) (bool, map[string]string) {
	return true, map[string]string{"live": "ok"}
}

// ---- Readiness ----

type ReadyCheck interface {
	Check(ctx context.Context) error
}

type Readiness struct {
	mu     sync.RWMutex
	checks map[string]ReadyCheck
}

func NewReadiness() *Readiness {
	return &Readiness{checks: make(map[string]ReadyCheck)}
}

func (r *Readiness) WithCheck(name string, ck ReadyCheck) *Readiness {
	if name == "" || ck == nil {
		return r
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.checks[name] = ck
	return r
}

// Evaluate：返回 overall ok + 每项依赖状态（ok/err）

func (r *Readiness) Evaluate(ctx context.Context) (bool, map[string]string) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	detail := make(map[string]string, len(r.checks))
	ok := true
	for name, ck := range r.checks {
		if err := ck.Check(ctx); err != nil {
			ok = false
			detail[name] = "err"
		} else {
			detail[name] = "ok"
		}
	}
	if len(r.checks) == 0 {
		detail["deps"] = "none"
	}
	return ok, detail
}

// ---- MySQL / Redis checks ----

type MySQLCheck struct{ db *sql.DB }

func NewMySQLCheck(db *sql.DB) *MySQLCheck { return &MySQLCheck{db: db} }

func (c *MySQLCheck) Check(ctx context.Context) error {
	if c == nil || c.db == nil {
		return nil
	}
	return c.db.PingContext(ctx)
}

type RedisCheck struct{ r *redis.Client }

func NewRedisCheck(r *redis.Client) *RedisCheck { return &RedisCheck{r: r} }

func (c *RedisCheck) Check(ctx context.Context) error {
	if c == nil || c.r == nil {
		return nil
	}
	return c.r.Ping(ctx).Err()
}
