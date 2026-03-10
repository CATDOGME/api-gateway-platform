package service

import (
	"context"

	"api-gateway-platform/internal/repo"
)

type RouteLookupService interface {
	Match(ctx context.Context, tenantID int64, method, path string) (*repo.Route, error)
	GetByID(ctx context.Context, routeID int64) (*repo.Route, error)
}

type AuditRecorder interface {
	Record(ctx context.Context, event repo.AuditEvent) error
	RecordBatch(ctx context.Context, events []repo.AuditEvent) error
}
