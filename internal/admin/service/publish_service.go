package service

import (
	"api-gateway-platform/internal/config"
	"context"
	"errors"
	"fmt"
	"time"

	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/repo"

	"go.uber.org/zap"
)

type PublishRequest struct {
	TenantID int64
	Note     string
	Actor    string
}

type PublishResult struct {
	TenantID   int64
	Version    int64
	SnapshotID int64
	BlobHash   string
	CreatedAt  time.Time
	Raw        []byte
}

type PublishService struct {
	policySvc     PolicySnapshotPublisher
	policyVerRepo repo.PolicyVersionRepository
	deps          *bootstrap.DepsWithConfig[config.AdminConfig]
	lg            *zap.Logger
}

func NewPublishService(
	policySvc PolicySnapshotPublisher,
	policyVerRepo repo.PolicyVersionRepository,
	deps *bootstrap.DepsWithConfig[config.AdminConfig],
) *PublishService {
	lg := zap.NewNop()
	if deps != nil && deps.Logger != nil {
		lg = deps.Logger
	}
	return &PublishService{
		policySvc:     policySvc,
		policyVerRepo: policyVerRepo,
		deps:          deps,
		lg:            lg,
	}
}

func (s *PublishService) Publish(ctx context.Context, req PublishRequest) (*PublishResult, error) {
	if s == nil || s.policySvc == nil || s.policyVerRepo == nil || s.deps == nil || s.deps.Redis == nil {
		return nil, errors.New("publish deps not configured")
	}
	if req.TenantID <= 0 {
		return nil, repo.ErrInvalidArgument
	}

	// 1) 生成业务版本号（同 tenant 单调递增）
	pv, err := s.policyVerRepo.NextVersion(ctx, req.TenantID, req.Note, req.Actor)
	if err != nil {
		return nil, err
	}
	if pv.Version <= 0 {
		return nil, fmt.Errorf("invalid policy version returned: %d", pv.Version)
	}

	// 2) 构建并落 MySQL 快照（同时拿到 raw + hash）
	snapID, raw, blobHash, err := s.policySvc.PublishAndGetSnapshot(ctx, req.TenantID, pv.Version)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, errors.New("empty snapshot")
	}

	// 3) 写 Redis + notify
	now := time.Now().UTC()

	snapshotKey := fmt.Sprintf("policy:snapshot:%d:%d", req.TenantID, pv.Version)
	latestKey := fmt.Sprintf("policy:latest:%d", req.TenantID)
	notifyChannel := fmt.Sprintf("policy:publish:%d", req.TenantID)

	pipe := s.deps.Redis.Pipeline()
	pipe.Set(ctx, snapshotKey, raw, 0)
	pipe.Set(ctx, latestKey, fmt.Sprintf("%d", pv.Version), 0)
	pipe.Publish(ctx, notifyChannel, fmt.Sprintf("%d", pv.Version))
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, fmt.Errorf("redis publish pipeline: %w", err)
	}

	s.lg.Info("policy published",
		zap.Int64("tenant_id", req.TenantID),
		zap.Int64("version", pv.Version),
		zap.Int64("snapshot_id", snapID),
		zap.String("blob_hash", blobHash),
	)

	return &PublishResult{
		TenantID:   req.TenantID,
		Version:    pv.Version,
		SnapshotID: snapID,
		BlobHash:   blobHash,
		CreatedAt:  now,
		Raw:        raw,
	}, nil
}

func (s *PublishService) ListVersions(ctx context.Context, tenantID int64, limit, offset int) ([]repo.PolicyVersion, error) {
	if s == nil || s.policyVerRepo == nil {
		return nil, fmt.Errorf("publish service not configured")
	}
	if tenantID <= 0 {
		return nil, repo.ErrInvalidArgument
	}
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	return s.policyVerRepo.List(ctx, tenantID, limit, offset)
}
