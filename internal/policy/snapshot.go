package policy

import (
	"sync/atomic"
	"time"
)

// Snapshot：不可变快照（构建完成后只读）
//
// Gateway 侧：持有一个 atomic 指针/Value，收到版本变更后加载新快照并 Swap。
// 这样路由匹配/鉴权/限流读取是无锁的（只读路径）。
type Snapshot struct {
	Version Version   `json:"version"`
	BuiltAt time.Time `json:"built_at"`

	Policy Policy `json:"policy"`

	// 索引：按 ID/Key 快速定位
	TenantsByID map[int64]Tenant      `json:"tenants_by_id"`
	KeysByKey   map[string]APIKeyMeta `json:"keys_by_key"`
	KeysByID    map[int64]APIKeyMeta  `json:"keys_by_id"`

	// 路由：tenant -> compiled matcher
	RoutesByTenant map[int64][]Route `json:"routes_by_tenant"`

	// 编译后的匹配器（只读）
	compiled *CompiledIndex `json:"-"`
}

// CompiledIndex：预编译索引（regex/prefix 表等）
// 说明：不参与 JSON 序列化，避免把 regexp state 序列化。
type CompiledIndex struct {
	matchers map[int64]*RouteMatcher
}

// RouteMatcher：路由匹配器（编译产物）
// 在 compiler.go 构建。
type RouteMatcher struct {
	tenantID int64
	rules    []compiledRoute
}

// SnapshotRef：atomic 持有当前快照（无锁读）
//
// 用法：
//
//	ref := policy.NewSnapshotRef()
//	ref.Store(snap)
//	s := ref.Load()
type SnapshotRef struct {
	v atomic.Value // stores *Snapshot
}

func NewSnapshotRef() *SnapshotRef {
	r := &SnapshotRef{}
	r.v.Store((*Snapshot)(nil))
	return r
}

func (r *SnapshotRef) Load() *Snapshot {
	x := r.v.Load()
	if x == nil {
		return nil
	}
	s, _ := x.(*Snapshot)
	return s
}

func (r *SnapshotRef) Store(s *Snapshot) {
	r.v.Store(s)
}
