package policy

import (
	"context"
	"fmt"
	"time"
)

// Builder：从 MySQL（或其他来源）构建快照
type Builder struct {
	repo Repository
}

// Repository：构建快照需要的数据源抽象（后续由 internal/repo/mysql 实现）
//
// 注意：这里保持最小接口，避免 policy 包依赖具体 repo 包。
type Repository interface {
	ListTenants(ctx context.Context) ([]Tenant, error)
	ListAPIKeys(ctx context.Context) ([]APIKeyMeta, error)
	ListRoutes(ctx context.Context) ([]Route, error)

	// 可选：全局默认 policy
	LoadPolicy(ctx context.Context) (Policy, error)
	// 可选：当前最新 version（若用 db_auto_inc/time_ms，publish 端也可提供）
	LoadLatestVersion(ctx context.Context) (Version, error)
}

func NewBuilder(repo Repository) *Builder { return &Builder{repo: repo} }

// Build：构建新快照（包含编译与校验）
func (b *Builder) Build(ctx context.Context, v Version) (*Snapshot, error) {
	if b == nil || b.repo == nil {
		return nil, fmt.Errorf("nil builder/repo")
	}

	pol, err := b.repo.LoadPolicy(ctx)
	if err != nil {
		// v0：没有 policy 表时也允许：用零值（validator 会兜底）
		pol = Policy{}
	}

	tenants, err := b.repo.ListTenants(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tenants: %w", err)
	}
	keys, err := b.repo.ListAPIKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("list apikeys: %w", err)
	}
	routes, err := b.repo.ListRoutes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list routes: %w", err)
	}

	if v.IsZero() {
		// v0：若没给版本，则从 repo 获取或用 time_ms 兜底
		latest, err := b.repo.LoadLatestVersion(ctx)
		if err == nil && !latest.IsZero() {
			v = latest
		} else {
			v = NowVersionMS()
		}
	}

	s := &Snapshot{
		Version:        v,
		BuiltAt:        time.Now().UTC(),
		Policy:         pol,
		TenantsByID:    map[int64]Tenant{},
		KeysByKey:      map[string]APIKeyMeta{},
		KeysByID:       map[int64]APIKeyMeta{},
		RoutesByTenant: map[int64][]Route{},
	}

	for _, t := range tenants {
		s.TenantsByID[t.ID] = t
	}
	for _, k := range keys {
		s.KeysByKey[k.Key] = k
		s.KeysByID[k.ID] = k
	}
	for _, r := range routes {
		s.RoutesByTenant[r.TenantID] = append(s.RoutesByTenant[r.TenantID], r)
	}

	// 1) 默认值兜底（policy/defaults）
	ApplySnapshotDefaults(s)

	// 2) 编译（regex/prefix）
	if err := CompileSnapshot(s); err != nil {
		return nil, fmt.Errorf("compile snapshot: %w", err)
	}

	// 3) 校验（防误杀）
	if err := ValidateSnapshot(s); err != nil {
		return nil, fmt.Errorf("validate snapshot: %w", err)
	}

	return s, nil
}

// ApplySnapshotDefaults：对快照做默认值兜底（不引入 config 包）
//
// 规则：
// - Snapshot.Policy 若为 0 则给默认值（可按需调整）
// - Key/Route 若 qps/burst/quota 为 0 则继承上层
func ApplySnapshotDefaults(s *Snapshot) {
	if s == nil {
		return
	}
	if s.Policy.DefaultQPS <= 0 {
		s.Policy.DefaultQPS = 100
	}
	if s.Policy.DefaultBurst <= 0 {
		s.Policy.DefaultBurst = 200
	}
	if s.Policy.DefaultDailyQuota <= 0 {
		s.Policy.DefaultDailyQuota = 100000
	}

	// key 兜底
	for k, meta := range s.KeysByKey {
		if meta.QPS <= 0 {
			meta.QPS = s.Policy.DefaultQPS
		}
		if meta.Burst <= 0 {
			meta.Burst = s.Policy.DefaultBurst
		}
		if meta.DailyQuota <= 0 {
			meta.DailyQuota = s.Policy.DefaultDailyQuota
		}
		s.KeysByKey[k] = meta
		s.KeysByID[meta.ID] = meta
	}

	// route 兜底（route -> key -> policy）
	for tid, rs := range s.RoutesByTenant {
		out := rs[:0]
		for _, r := range rs {
			if !r.Enabled {
				// 仍保留也可；v0 直接过滤掉 disabled，减少匹配成本
				continue
			}
			if r.Method == "" {
				r.Method = "*"
			}
			if r.Pattern == "" {
				// 空 pattern 视为无效
				continue
			}
			// route 级为 0 则保持 0（运行时由 key/Policy 兜底）
			out = append(out, r)
		}
		s.RoutesByTenant[tid] = out
	}
}
