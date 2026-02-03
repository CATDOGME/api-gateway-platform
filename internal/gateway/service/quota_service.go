package service

import "context"

type QuotaInput struct {
	TenantID int64
	KeyID    int64
	RouteID  int64
	Window   string // daily/hourly
	Cost     int64  // 通常=1
}

type QuotaResult struct {
	Allowed      bool
	Remaining    int64
	ResetAfterMS int64
}

type QuotaService interface {
	Consume(ctx context.Context, in QuotaInput) (bool, *QuotaResult, error)
}

// QuotaWindow：适配 internal/cache 的 Lua quota（避免硬依赖）。
type QuotaWindow interface {
	Consume(ctx context.Context, tenantID, routeID, keyID int64, window string, limit int64, count int64) (allowed bool, remaining int64, resetAfterMS int64, err error)
}

type DefaultQuotaService struct {
	quota QuotaWindow

	defaultDaily int64
	window       string
	degradeOpen  bool
}

func NewQuotaService(quota QuotaWindow, defaultDaily int64, window string, degradeOpen bool) *DefaultQuotaService {
	if defaultDaily <= 0 {
		defaultDaily = 100000
	}
	if window == "" {
		window = "daily"
	}
	return &DefaultQuotaService{
		quota:        quota,
		defaultDaily: defaultDaily,
		window:       window,
		degradeOpen:  degradeOpen,
	}
}

func (s *DefaultQuotaService) Consume(ctx context.Context, in QuotaInput) (bool, *QuotaResult, error) {
	if s == nil || s.quota == nil {
		return true, &QuotaResult{Allowed: true}, nil
	}

	win := in.Window
	if win == "" {
		win = s.window
	}

	allowed, remaining, resetAfterMS, err := s.quota.Consume(ctx, in.TenantID, in.RouteID, in.KeyID, win, s.defaultDaily, in.Cost)
	if err != nil {
		if s.degradeOpen {
			return true, &QuotaResult{Allowed: true}, nil
		}
		return false, nil, err
	}

	return allowed, &QuotaResult{
		Allowed:      allowed,
		Remaining:    remaining,
		ResetAfterMS: resetAfterMS,
	}, nil
}
