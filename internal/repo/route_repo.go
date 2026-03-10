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
	ID          int64
	TenantID    int64
	Name        string
	Method      string
	PathPrefix  string
	UpstreamURL string

	QuotaWindow *string
	DailyQuota  *int64
	QPS         *int
	Burst       *int

	Enabled   bool
	MetaJSON  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RouteListQuery struct {
	TenantID       int64
	Enabled        *bool
	Method         *string // 可选：筛 method
	PathPrefixLike string  // 可选：按 path_prefix LIKE（例如 "/api/%"）
	Limit          int
	Offset         int
}

type RouteRepository interface {
	Create(ctx context.Context, r *Route) (int64, error)
	Upsert(ctx context.Context, r *Route) (int64, error) // (tenant_id,method,path_prefix) 冲突则更新
	Get(ctx context.Context, id int64) (*Route, error)
	GetByUnique(ctx context.Context, tenantID int64, method, pathPrefix string) (*Route, error)
	List(ctx context.Context, q RouteListQuery) ([]Route, int64, error)
	UpdateByID(ctx context.Context, id int64, patch RoutePatch) error
	Delete(ctx context.Context, id int64) error
}

type RoutePatch struct {
	Name        *string
	UpstreamURL *string

	QuotaWindow *string
	DailyQuota  *int64
	QPS         *int
	Burst       *int

	Enabled  *bool
	MetaJSON *string
}

type routeModel struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID    int64  `gorm:"column:tenant_id;not null;index"`
	Name        string `gorm:"column:name;type:varchar(128);not null"`
	Method      string `gorm:"column:method;type:varchar(16);not null"`
	PathPrefix  string `gorm:"column:path_prefix;type:varchar(512);not null"`
	UpstreamURL string `gorm:"column:upstream_url;type:varchar(1024);not null"`

	QuotaWindow *string `gorm:"column:quota_window;type:varchar(16)"`
	DailyQuota  *int64  `gorm:"column:daily_quota"`
	QPS         *int    `gorm:"column:qps"`
	Burst       *int    `gorm:"column:burst"`

	Enabled  bool    `gorm:"column:enabled;not null;default:true"`
	MetaJSON *string `gorm:"column:meta_json;type:longtext"`

	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}

func (routeModel) TableName() string { return "routes" }

type GormRouteRepo struct{ db *gorm.DB }

func NewRouteRepo(db *gorm.DB) *GormRouteRepo { return &GormRouteRepo{db: db} }

func normalizeRouteInput(
	tenantID int64,
	name, method, pathPrefix, upstreamURL string,
	quotaWindow *string,
	dailyQuota *int64,
	qps *int,
	burst *int,
) (string, string, string, string, *string, *int64, *int, *int, error) {
	if tenantID <= 0 {
		return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
	}

	name = strings.TrimSpace(name)
	method = strings.ToUpper(strings.TrimSpace(method))
	pathPrefix = strings.TrimSpace(pathPrefix)
	upstreamURL = strings.TrimSpace(upstreamURL)

	if name == "" || len(name) > 128 {
		return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
	}
	if method == "" || len(method) > 16 {
		return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
	}
	if pathPrefix == "" || len(pathPrefix) > 512 {
		return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
	}
	if !strings.HasPrefix(pathPrefix, "/") {
		return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
	}
	if upstreamURL == "" || len(upstreamURL) > 1024 {
		return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
	}

	var qw *string
	if quotaWindow != nil {
		v := strings.ToLower(strings.TrimSpace(*quotaWindow))
		if v == "" {
			qw = nil
		} else {
			if v != "daily" && v != "hourly" {
				return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
			}
			qw = &v
		}
	}

	if dailyQuota != nil && *dailyQuota < 0 {
		return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
	}
	if qps != nil && *qps < 0 {
		return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
	}
	if burst != nil && *burst < 0 {
		return "", "", "", "", nil, nil, nil, nil, ErrInvalidArgument
	}

	return name, method, pathPrefix, upstreamURL, qw, dailyQuota, qps, burst, nil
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

	name, method, pathPrefix, upstreamURL, quotaWindow, dailyQuota, qps, burst, err :=
		normalizeRouteInput(
			rr.TenantID,
			rr.Name,
			rr.Method,
			rr.PathPrefix,
			rr.UpstreamURL,
			rr.QuotaWindow,
			rr.DailyQuota,
			rr.QPS,
			rr.Burst,
		)
	if err != nil {
		return 0, err
	}

	rr.Name = name
	rr.Method = method
	rr.PathPrefix = pathPrefix
	rr.UpstreamURL = upstreamURL
	rr.QuotaWindow = quotaWindow
	rr.DailyQuota = dailyQuota
	rr.QPS = qps
	rr.Burst = burst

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
		TenantID:    rr.TenantID,
		Name:        rr.Name,
		Method:      rr.Method,
		PathPrefix:  rr.PathPrefix,
		UpstreamURL: rr.UpstreamURL,
		QuotaWindow: rr.QuotaWindow,
		DailyQuota:  rr.DailyQuota,
		QPS:         rr.QPS,
		Burst:       rr.Burst,
		Enabled:     rr.Enabled,
		MetaJSON:    metaPtr,
		CreatedAt:   now,
		UpdatedAt:   now,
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

// Upsert：依赖 UNIQUE(tenant_id, method, path_prefix)
// 冲突则更新 name/upstream_url/quota_window/daily_quota/qps/burst/enabled/meta_json/updated_at
func (r *GormRouteRepo) Upsert(ctx context.Context, rr *Route) (int64, error) {
	if r == nil || r.db == nil || rr == nil {
		return 0, ErrInvalidArgument
	}

	name, method, pathPrefix, upstreamURL, quotaWindow, dailyQuota, qps, burst, err :=
		normalizeRouteInput(
			rr.TenantID,
			rr.Name,
			rr.Method,
			rr.PathPrefix,
			rr.UpstreamURL,
			rr.QuotaWindow,
			rr.DailyQuota,
			rr.QPS,
			rr.Burst,
		)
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
		TenantID:    rr.TenantID,
		Name:        name,
		Method:      method,
		PathPrefix:  pathPrefix,
		UpstreamURL: upstreamURL,
		QuotaWindow: quotaWindow,
		DailyQuota:  dailyQuota,
		QPS:         qps,
		Burst:       burst,
		Enabled:     rr.Enabled,
		MetaJSON:    metaPtr,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err = r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "tenant_id"},
				{Name: "method"},
				{Name: "path_prefix"},
			},
			DoUpdates: clause.Assignments(map[string]any{
				"name":         m.Name,
				"upstream_url": m.UpstreamURL,
				"quota_window": m.QuotaWindow,
				"daily_quota":  m.DailyQuota,
				"qps":          m.QPS,
				"burst":        m.Burst,
				"enabled":      m.Enabled,
				"meta_json":    m.MetaJSON,
				"updated_at":   now,
			}),
		}).
		Create(&m).Error
	if err != nil {
		if IsDuplicateKeyError(err) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("upsert route: %w", err)
	}

	if m.ID == 0 {
		var exist routeModel
		q := r.db.WithContext(ctx).
			Where("tenant_id=? AND method=? AND path_prefix=?", rr.TenantID, method, pathPrefix).
			Limit(1).
			First(&exist)
		if q.Error == nil {
			m.ID = exist.ID
		}
	}

	rr.ID = m.ID
	rr.Name = name
	rr.Method = method
	rr.PathPrefix = pathPrefix
	rr.UpstreamURL = upstreamURL
	rr.QuotaWindow = quotaWindow
	rr.DailyQuota = dailyQuota
	rr.QPS = qps
	rr.Burst = burst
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

func (r *GormRouteRepo) GetByUnique(ctx context.Context, tenantID int64, method, pathPrefix string) (*Route, error) {
	if r == nil || r.db == nil || tenantID <= 0 {
		return nil, ErrInvalidArgument
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	pathPrefix = strings.TrimSpace(pathPrefix)
	if method == "" || pathPrefix == "" {
		return nil, ErrInvalidArgument
	}

	var m routeModel
	err := r.db.WithContext(ctx).
		Where("tenant_id=? AND method=? AND path_prefix=?", tenantID, method, pathPrefix).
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
	if like := strings.TrimSpace(q.PathPrefixLike); like != "" {
		dbq = dbq.Where("path_prefix LIKE ?", like)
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

func (r *GormRouteRepo) UpdateByID(ctx context.Context, id int64, patch RoutePatch) error {
	if r == nil || r.db == nil || id <= 0 {
		return ErrInvalidArgument
	}

	updates := map[string]any{}

	if patch.Name != nil {
		v := strings.TrimSpace(*patch.Name)
		if v == "" || len(v) > 128 {
			return ErrInvalidArgument
		}
		updates["name"] = v
	}
	if patch.UpstreamURL != nil {
		v := strings.TrimSpace(*patch.UpstreamURL)
		if v == "" || len(v) > 1024 {
			return ErrInvalidArgument
		}
		updates["upstream_url"] = v
	}
	if patch.QuotaWindow != nil {
		v := strings.ToLower(strings.TrimSpace(*patch.QuotaWindow))
		if v == "" {
			updates["quota_window"] = nil
		} else {
			if v != "daily" && v != "hourly" {
				return ErrInvalidArgument
			}
			updates["quota_window"] = v
		}
	}
	if patch.DailyQuota != nil {
		if *patch.DailyQuota < 0 {
			return ErrInvalidArgument
		}
		updates["daily_quota"] = *patch.DailyQuota
	}
	if patch.QPS != nil {
		if *patch.QPS < 0 {
			return ErrInvalidArgument
		}
		updates["qps"] = *patch.QPS
	}
	if patch.Burst != nil {
		if *patch.Burst < 0 {
			return ErrInvalidArgument
		}
		updates["burst"] = *patch.Burst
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
		ID:          m.ID,
		TenantID:    m.TenantID,
		Name:        m.Name,
		Method:      m.Method,
		PathPrefix:  m.PathPrefix,
		UpstreamURL: m.UpstreamURL,
		QuotaWindow: m.QuotaWindow,
		DailyQuota:  m.DailyQuota,
		QPS:         m.QPS,
		Burst:       m.Burst,
		Enabled:     m.Enabled,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}

	if m.MetaJSON != nil {
		out.MetaJSON = *m.MetaJSON
	}
	return out
}

var _ RouteRepository = (*GormRouteRepo)(nil)
