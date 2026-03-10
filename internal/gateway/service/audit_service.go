package service

import (
	"context"
	"net/http"

	"api-gateway-platform/internal/repo"

	"go.uber.org/zap"
)

type AuditService struct {
	repo repo.AuditRepository
	lg   *zap.Logger
}

func NewAuditService(r repo.AuditRepository, lg *zap.Logger) *AuditService {
	return &AuditService{
		repo: r,
		lg:   loggerOrNop(lg),
	}
}

func (s *AuditService) Record(ctx context.Context, event repo.AuditEvent) error {
	if s == nil || s.repo == nil {
		return newSvcError(http.StatusServiceUnavailable, "audit_unavailable", "audit dependency unavailable", nil)
	}
	return s.repo.InsertBatch(ctx, []repo.AuditEvent{event})
}

func (s *AuditService) RecordBatch(ctx context.Context, events []repo.AuditEvent) error {
	if s == nil || s.repo == nil {
		return newSvcError(http.StatusServiceUnavailable, "audit_unavailable", "audit dependency unavailable", nil)
	}
	return s.repo.InsertBatch(ctx, events)
}
