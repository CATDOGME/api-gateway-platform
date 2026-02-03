package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Route struct {
	ID        int64
	TenantID  int64
	Method    string
	Path      string
	Upstream  string
	Enabled   bool
	MetaJSON  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RouteListQuery struct {
	TenantID int64
	Enabled  *bool
	Method   *string // 可选：筛 method
	PathLike string  // 可选：按 path LIKE（例如 "/api/%"）
	Limit    int
	Offset   int
}

type RouteRepository interface {
	Create(ctx context.Context, r *Route) (int64, error)
	Upsert(ctx context.Context, r *Route) (int64, error) // (tenant_id,method,path) 冲突则更新
	Get(ctx context.Context, id int64) (*Route, error)
	GetByUnique(ctx context.Context, tenantID int64, method, path string) (*Route, error)
	List(ctx context.Context, q RouteListQuery) ([]Route, int64, error)
	UpdateByID(ctx context.Context, id int64, patch RoutePatch) error
	Delete(ctx context.Context, id int64) error
}

type RoutePatch struct {
	Upstream *string
	Enabled  *bool
	MetaJSON *string
}

type routeModel struct {
	ID       int64   `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID int64   `gorm:"column:tenant_id;not null;index"`
	Method   string  `gorm:"column:method;type:varchar(16);not null"`
	Path     string  `gorm:"column:path;type:varchar(512);not null"`
	Upstream string  `gorm:"column:upstream;type:varchar(1024);not null"`
	Enabled  bool    `gorm:"column:enabled;not null;default:true"`
	MetaJSON *string `gorm:"column:meta_json;type:longtext"`

	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}

func (routeModel) TableName() string { return "routes" }

type GormRouteRepo struct{ db *gorm.DB }

func NewRouteRepo(db *gorm.DB) *GormRouteRepo { return &GormRouteRepo{db: db} }

func normalizeRouteInput(tenantID int64, method, path, upstream string) (string, string, string, error) {
	if tenantID <= 0 {
		return "", "", "", ErrInvalidArgument
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	path = strings.TrimSpace(path)
	upstream = strings.TrimSpace(upstream)

	if method == "" || len(method) > 16 {
		return "", "", "", ErrInvalidArgument
	}
	if path == "" || len(path) > 512 {
		return "", "", "", ErrInvalidArgument
	}
	if !strings.HasPrefix(path, "/") {
		// 你也可以选择强制加 "/"，但这里更严格：不符合就拒绝
		return "", "", "", ErrInvalidArgument
	}
	if upstream == "" || len(upstream) > 1024 {
		return "", "", "", ErrInvalidArgument
	}
	return method, path, upstream, nil
}

func normalizeJSONStr(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	var tmp any
	if err := json.Unmarshal([]byte(s), &tmp); err != nil {
		return "", err
	}
	return s, nil
}

func (r *GormRouteRepo) Create(ctx context.Context, rr *Route) (int64, error) {
	if r == nil || r.db == nil || rr == nil {
		return 0, ErrInvalidArgument
	}

	method, path, upstream, err := normalizeRouteInput(rr.TenantID, rr.Method, rr.Path, rr.Upstream)
	if err != nil {
		return 0, err
	}
	rr.Method, rr.Path, rr.Upstream = method, path, upstream

	meta, err := normalizeJSONStr(rr.MetaJSON)
	if err != nil {
		return 0, fmt.Errorf("invalid meta_json: %w", err)
	}

	now := time.Now().UTC()
	var metaPtr *string
	if meta != "" {
		metaPtr = &meta
	}

	m := routeModel{
		TenantID:  rr.TenantID,
		Method:    rr.Method,
		Path:      rr.Path,
		Upstream:  rr.Upstream,
		Enabled:   rr.Enabled,
		MetaJSON:  metaPtr,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		if IsDuplicateKeyError(err) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("insert route: %w", err)
	}

	rr.ID = m.ID
	rr.CreatedAt = m.CreatedAt
	rr.UpdatedAt = m.UpdatedAt
	return m.ID, nil
}

// Upsert：依赖 UNIQUE(tenant_id, method, path)
// 冲突则更新 upstream/enabled/meta_json/updated_at（last-write-wins 语义）
func (r *GormRouteRepo) Upsert(ctx context.Context, rr *Route) (int64, error) {
	if r == nil || r.db == nil || rr == nil {
		return 0, ErrInvalidArgument
	}

	method, path, upstream, err := normalizeRouteInput(rr.TenantID, rr.Method, rr.Path, rr.Upstream)
	if err != nil {
		return 0, err
	}
	meta, err := normalizeJSONStr(rr.MetaJSON)
	if err != nil {
		return 0, fmt.Errorf("invalid meta_json: %w", err)
	}

	now := time.Now().UTC()
	var metaPtr *string
	if meta != "" {
		metaPtr = &meta
	}

	m := routeModel{
		TenantID:  rr.TenantID,
		Method:    method,
		Path:      path,
		Upstream:  upstream,
		Enabled:   rr.Enabled,
		MetaJSON:  metaPtr,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err = r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "tenant_id"},
				{Name: "method"},
				{Name: "path"},
			},
			DoUpdates: clause.Assignments(map[string]any{
				"upstream":   m.Upstream,
				"enabled":    m.Enabled,
				"meta_json":  m.MetaJSON,
				"updated_at": now,
			}),
		}).
		Create(&m).Error

	if err != nil {
		if IsDuplicateKeyError(err) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("upsert route: %w", err)
	}

	// 冲突更新时 m.ID 可能为 0，补查取 id（和你 ACL 的做法一致）
	if m.ID == 0 {
		var exist routeModel
		q := r.db.WithContext(ctx).
			Where("tenant_id=? AND method=? AND path=?", rr.TenantID, method, path).
			Limit(1).
			First(&exist)
		if q.Error == nil {
			m.ID = exist.ID
		}
	}

	rr.ID = m.ID
	rr.Method, rr.Path, rr.Upstream = method, path, upstream
	rr.UpdatedAt = now
	return m.ID, nil
}

func (r *GormRouteRepo) Get(ctx context.Context, id int64) (*Route, error) {
	if r == nil || r.db == nil || id <= 0 {
		return nil, ErrInvalidArgument
	}
	var m routeModel
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get route: %w", err)
	}
	return mapRoute(&m), nil
}

func (r *GormRouteRepo) GetByUnique(ctx context.Context, tenantID int64, method, path string) (*Route, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	path = strings.TrimSpace(path)
	if method == "" || path == "" {
		return nil, ErrInvalidArgument
	}

	var m routeModel
	err := r.db.WithContext(ctx).
		Where("tenant_id=? AND method=? AND path=?", tenantID, method, path).
		Limit(1).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get route by unique: %w", err)
	}
	return mapRoute(&m), nil
}

func (r *GormRouteRepo) List(ctx context.Context, q RouteListQuery) ([]Route, int64, error) {
	if r == nil || r.db == nil || q.TenantID <= 0 {
		return nil, 0, ErrInvalidArgument
	}
	if q.Limit <= 0 {
		q.Limit = 50
	}
	if q.Limit > 500 {
		q.Limit = 500
	}
	if q.Offset < 0 {
		q.Offset = 0
	}

	dbq := r.db.WithContext(ctx).Model(&routeModel{}).
		Where("tenant_id = ?", q.TenantID)

	if q.Enabled != nil {
		dbq = dbq.Where("enabled = ?", *q.Enabled)
	}
	if q.Method != nil {
		m := strings.ToUpper(strings.TrimSpace(*q.Method))
		if m != "" {
			dbq = dbq.Where("method = ?", m)
		}
	}
	if like := strings.TrimSpace(q.PathLike); like != "" {
		dbq = dbq.Where("path LIKE ?", like)
	}

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count routes: %w", err)
	}

	var ms []routeModel
	if err := dbq.Order("id DESC").Limit(q.Limit).Offset(q.Offset).Find(&ms).Error; err != nil {
		return nil, 0, fmt.Errorf("list routes: %w", err)
	}

	out := make([]Route, 0, len(ms))
	for i := range ms {
		out = append(out, *mapRoute(&ms[i]))
	}
	return out, total, nil
}

// UpdateByID：不做乐观锁（因为你表没有 version），属于 last-write-wins。
// 如果你想管理后台可预测并发写，需要表加 version（你已明确“不改表”，所以这里只能这样）。
func (r *GormRouteRepo) UpdateByID(ctx context.Context, id int64, patch RoutePatch) error {
	if r == nil || r.db == nil || id <= 0 {
		return ErrInvalidArgument
	}
	updates := map[string]any{}

	if patch.Upstream != nil {
		u := strings.TrimSpace(*patch.Upstream)
		if u == "" || len(u) > 1024 {
			return ErrInvalidArgument
		}
		updates["upstream"] = u
	}
	if patch.Enabled != nil {
		updates["enabled"] = *patch.Enabled
	}
	if patch.MetaJSON != nil {
		meta, err := normalizeJSONStr(*patch.MetaJSON)
		if err != nil {
			return fmt.Errorf("invalid meta_json: %w", err)
		}
		if meta == "" {
			updates["meta_json"] = nil
		} else {
			updates["meta_json"] = meta
		}
	}

	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().UTC()

	res := r.db.WithContext(ctx).Model(&routeModel{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		if IsDuplicateKeyError(res.Error) {
			return ErrConflict
		}
		return fmt.Errorf("update route: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormRouteRepo) Delete(ctx context.Context, id int64) error {
	if r == nil || r.db == nil || id <= 0 {
		return ErrInvalidArgument
	}
	res := r.db.WithContext(ctx).Delete(&routeModel{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete route: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func mapRoute(m *routeModel) *Route {
	out := &Route{
		ID:        m.ID,
		TenantID:  m.TenantID,
		Method:    m.Method,
		Path:      m.Path,
		Upstream:  m.Upstream,
		Enabled:   m.Enabled,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}

	if m.MetaJSON != nil {
		out.MetaJSON = *m.MetaJSON
	}
	return out
}

var _ RouteRepository = (*GormRouteRepo)(nil)
