package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// 记录每一次 API 请求的踪迹，用于安全审计、问题排查和数据分析。

type AuditEvent struct {
	ID        int64
	TenantID  int64
	KeyID     int64
	RouteID   int64
	Method    string
	Path      string
	Status    int
	LatencyMS int64
	RequestID string
	IP        string
	UserAgent string
	CreatedAt time.Time
	ExtraJSON string
}

type AuditQuery struct {
	Limit  int
	Offset int

	TenantID  *int64
	KeyID     *int64
	RouteID   *int64
	Method    string
	PathLike  string
	RequestID string
	From      *time.Time
	To        *time.Time
}

type AuditRepository interface {
	InsertBatch(ctx context.Context, events []AuditEvent) error
	Query(ctx context.Context, q AuditQuery) ([]AuditEvent, int64, error)
}

// 注意：这里不要加 index tag，避免 AutoMigrate 生成一堆索引（审计表写入很高频）
type auditEventModel struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID  int64     `gorm:"column:tenant_id;not null"`
	KeyID     int64     `gorm:"column:key_id;not null"`
	RouteID   int64     `gorm:"column:route_id;not null"`
	Method    string    `gorm:"column:method;type:varchar(16);not null"`
	Path      string    `gorm:"column:path;type:varchar(1024);not null"`
	Status    int       `gorm:"column:status;not null"`
	LatencyMS int64     `gorm:"column:latency_ms;not null"`
	RequestID *string   `gorm:"column:request_id;type:varchar(128)"`
	IP        *string   `gorm:"column:ip;type:varchar(64)"`
	UserAgent *string   `gorm:"column:user_agent;type:varchar(512)"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	ExtraJSON *string   `gorm:"column:extra_json;type:longtext"`
}

func (auditEventModel) TableName() string { return "audit_events" }

type GormAuditRepo struct{ db *gorm.DB }

func NewAuditRepo(db *gorm.DB) *GormAuditRepo { return &GormAuditRepo{db: db} }

func (r *GormAuditRepo) InsertBatch(ctx context.Context, events []AuditEvent) error {
	if r == nil || r.db == nil {
		return ErrInvalidArgument
	}
	if len(events) == 0 {
		return nil
	}

	ms := make([]auditEventModel, 0, len(events))
	now := time.Now().UTC()

	for i := range events {
		e := events[i]
		if e.TenantID <= 0 {
			return ErrInvalidArgument
		}

		method := strings.TrimSpace(e.Method)
		path := strings.TrimSpace(e.Path)
		if method == "" || path == "" {
			return ErrInvalidArgument
		}

		created := e.CreatedAt
		if created.IsZero() {
			created = now
		}

		// extra_json：轻量校验（非空才校验），避免写入坏 JSON
		var extraPtr *string
		if s := strings.TrimSpace(e.ExtraJSON); s != "" {
			if !json.Valid([]byte(s)) {
				return ErrInvalidArgument
			}
			ss := s
			extraPtr = &ss
		}

		ms = append(ms, auditEventModel{
			TenantID:  e.TenantID,
			KeyID:     e.KeyID,
			RouteID:   e.RouteID,
			Method:    method,
			Path:      path,
			Status:    e.Status,
			LatencyMS: e.LatencyMS,
			RequestID: strPtr(e.RequestID),
			IP:        strPtr(e.IP),
			UserAgent: strPtr(e.UserAgent),
			CreatedAt: created,
			ExtraJSON: extraPtr,
		})
	}

	const batchSize = 500 // 审计写入通常很频繁，500 一般比 200 更省 round-trip（按你 DB 压测可调）
	if err := r.db.WithContext(ctx).CreateInBatches(ms, batchSize).Error; err != nil {
		return fmt.Errorf("insert audit_events batch: %w", err)
	}
	return nil
}

func (r *GormAuditRepo) Query(ctx context.Context, q AuditQuery) ([]AuditEvent, int64, error) {
	if r == nil || r.db == nil {
		return nil, 0, ErrInvalidArgument
	}
	if q.Limit <= 0 {
		q.Limit = 100
	}
	if q.Limit > 500 {
		q.Limit = 500
	}
	if q.Offset < 0 {
		q.Offset = 0
	}

	dbq := r.db.WithContext(ctx).Model(&auditEventModel{})

	if q.TenantID != nil {
		dbq = dbq.Where("tenant_id = ?", *q.TenantID)
	}
	if q.KeyID != nil {
		dbq = dbq.Where("key_id = ?", *q.KeyID)
	}
	if q.RouteID != nil {
		dbq = dbq.Where("route_id = ?", *q.RouteID)
	}
	if m := strings.TrimSpace(q.Method); m != "" {
		dbq = dbq.Where("method = ?", m)
	}
	if p := strings.TrimSpace(q.PathLike); p != "" {
		dbq = dbq.Where("path LIKE ?", "%"+p+"%")
	}
	if rid := strings.TrimSpace(q.RequestID); rid != "" {
		dbq = dbq.Where("request_id = ?", rid)
	}
	if q.From != nil {
		dbq = dbq.Where("created_at >= ?", q.From.UTC())
	}
	if q.To != nil {
		dbq = dbq.Where("created_at < ?", q.To.UTC())
	}

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count audit_events: %w", err)
	}

	var ms []auditEventModel
	if err := dbq.
		Order("created_at DESC, id DESC"). // 更匹配你建的 (xxx, created_at) 索引
		Limit(q.Limit).
		Offset(q.Offset).
		Find(&ms).Error; err != nil {
		return nil, 0, fmt.Errorf("query audit_events: %w", err)
	}

	out := make([]AuditEvent, 0, len(ms))
	for _, m := range ms {
		e := AuditEvent{
			ID:        m.ID,
			TenantID:  m.TenantID,
			KeyID:     m.KeyID,
			RouteID:   m.RouteID,
			Method:    m.Method,
			Path:      m.Path,
			Status:    m.Status,
			LatencyMS: m.LatencyMS,
			CreatedAt: m.CreatedAt,
		}
		if m.RequestID != nil {
			e.RequestID = *m.RequestID
		}
		if m.IP != nil {
			e.IP = *m.IP
		}
		if m.UserAgent != nil {
			e.UserAgent = *m.UserAgent
		}
		if m.ExtraJSON != nil {
			e.ExtraJSON = *m.ExtraJSON
		}
		out = append(out, e)
	}

	return out, total, nil
}

func strPtr(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	ss := s
	return &ss
}

var _ AuditRepository = (*GormAuditRepo)(nil)

// 兼容部分文件里 errors 未使用的场景（避免 lint 报错）
var _ = errors.Is
