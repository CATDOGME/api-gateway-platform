package service

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"api-gateway-platform/internal/repo"
)

// AuditService：admin 控制面 - 审计查询（写入通常由 gateway/worker 调用）
type AuditService struct {
	repo repo.AuditRepository
}

func NewAuditService(r repo.AuditRepository) *AuditService {
	return &AuditService{repo: r}
}

// ---------- Requests ----------

// 写入（批量）
type AppendAuditReq struct {
	Events []repo.AuditEvent
}

// 查询
type QueryAuditReq struct {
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

// ---------- Methods ----------

// Append：批量写入审计事件（通常由 worker 聚合后写入）
func (s *AuditService) Append(ctx context.Context, req AppendAuditReq) error {
	if s == nil || s.repo == nil {
		return repo.ErrInvalidArgument
	}
	if len(req.Events) == 0 {
		return nil
	}

	// service 层做轻量清洗：method 大写、path trim、ip 规范化等
	now := time.Now().UTC()
	evs := make([]repo.AuditEvent, 0, len(req.Events))

	for _, e := range req.Events {
		if e.TenantID <= 0 {
			return repo.ErrInvalidArgument
		}

		e.Method = strings.ToUpper(strings.TrimSpace(e.Method))
		e.Path = strings.TrimSpace(e.Path)

		if e.Method == "" || e.Path == "" {
			return repo.ErrInvalidArgument
		}

		// CreatedAt：空则填当前
		if e.CreatedAt.IsZero() {
			e.CreatedAt = now
		} else {
			e.CreatedAt = e.CreatedAt.UTC()
		}

		// IP：可选，尽量规范化（非法则置空）
		if strings.TrimSpace(e.IP) != "" {
			ip := net.ParseIP(strings.TrimSpace(e.IP))
			if ip == nil {
				e.IP = ""
			} else {
				e.IP = ip.String()
			}
		}

		// 其它 string：trim
		e.RequestID = strings.TrimSpace(e.RequestID)
		e.UserAgent = strings.TrimSpace(e.UserAgent)
		e.ExtraJSON = strings.TrimSpace(e.ExtraJSON)

		evs = append(evs, e)
	}

	return s.repo.InsertBatch(ctx, evs)
}

func (s *AuditService) Query(ctx context.Context, req QueryAuditReq) ([]repo.AuditEvent, int64, error) {
	if s == nil || s.repo == nil {
		return nil, 0, repo.ErrInvalidArgument
	}

	q := repo.AuditQuery{
		Limit:  req.Limit,
		Offset: req.Offset,

		TenantID:  req.TenantID,
		KeyID:     req.KeyID,
		RouteID:   req.RouteID,
		Method:    strings.ToUpper(strings.TrimSpace(req.Method)),
		PathLike:  strings.TrimSpace(req.PathLike),
		RequestID: strings.TrimSpace(req.RequestID),
		From:      req.From,
		To:        req.To,
	}

	// 简单防呆：From/To 反了就当非法
	if q.From != nil && q.To != nil {
		if q.From.After(*q.To) {
			return nil, 0, repo.ErrInvalidArgument
		}
	}

	return s.repo.Query(ctx, q)
}

// ---------- Helpers (for handler mapping) ----------

func AuditIsBadReq(err error) bool   { return errors.Is(err, repo.ErrInvalidArgument) }
func AuditIsNotFound(err error) bool { return errors.Is(err, repo.ErrNotFound) }
