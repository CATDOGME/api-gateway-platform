package service

import (
	"context"
	"hash/fnv"
)

type FeatureFlagsService interface {
	IsCanary(ctx context.Context, in CanaryInput) (bool, error)
}

type CanaryInput struct {
	TenantID int64
	KeyID    int64
	// 强制灰度：例如 header X-Canary: 1
	ForceTag string
	// 默认策略：hash_by_key / header / tenant
	Mode string
	// 分桶比例（0~1），v0 先固定 0
	Ratio float64
}

type DefaultFeatureFlagsService struct {
	defaultMode string
}

func NewFeatureFlagsService(defaultMode string) *DefaultFeatureFlagsService {
	if defaultMode == "" {
		defaultMode = "hash_by_key"
	}
	return &DefaultFeatureFlagsService{defaultMode: defaultMode}
}

func (s *DefaultFeatureFlagsService) IsCanary(ctx context.Context, in CanaryInput) (bool, error) {
	_ = ctx

	// header 强制
	if in.ForceTag == "1" || in.ForceTag == "true" || in.ForceTag == "on" {
		return true, nil
	}

	mode := in.Mode
	if mode == "" {
		mode = s.defaultMode
	}
	ratio := in.Ratio
	if ratio <= 0 {
		return false, nil
	}
	if ratio >= 1 {
		return true, nil
	}

	switch mode {
	case "hash_by_key":
		return hashBucket64(uint64(in.KeyID)) < ratio, nil
	case "tenant":
		return hashBucket64(uint64(in.TenantID)) < ratio, nil
	default:
		return false, nil
	}
}

func hashBucket64(x uint64) float64 {
	h := fnv.New64a()
	var b [8]byte
	b[0] = byte(x)
	b[1] = byte(x >> 8)
	b[2] = byte(x >> 16)
	b[3] = byte(x >> 24)
	b[4] = byte(x >> 32)
	b[5] = byte(x >> 40)
	b[6] = byte(x >> 48)
	b[7] = byte(x >> 56)
	_, _ = h.Write(b[:])
	// [0,1)
	return float64(h.Sum64()%10000) / 10000.0
}
