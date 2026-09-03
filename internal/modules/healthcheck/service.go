package healthcheck

import (
	"context"
	"log/slog"
)

type HealthRepository interface {
	SaveHealthCheck(ctx context.Context, res HealthCheckResult, URLID int64) error
	GetChecks(ctx context.Context, URLID int64) ([]HealthCheck, error)
}

type HealthCache interface {
	GetLastCheck(ctx context.Context, URLID int64) (HealthCheckResult, error)
	SaveLastCheck(ctx context.Context, res HealthCheckResult, URLID int64) error
	DeleteLastCheck(ctx context.Context, URLID int64) error
}

type CheckService struct {
	healthRep   HealthRepository
	healthCache HealthCache
}

func NewService(hr HealthRepository, hc HealthCache) *CheckService {
	return &CheckService{
		healthRep:   hr,
		healthCache: hc,
	}
}

func (c *CheckService) GetChecks(ctx context.Context, URLID int64) ([]HealthCheck, error) {
	return c.healthRep.GetChecks(ctx, URLID)
}

func (c *CheckService) SaveHealthCheck(ctx context.Context, res HealthCheckResult, URLID int64) error {
	if err := c.healthRep.SaveHealthCheck(ctx, res, URLID); err != nil {
		return err
	}

	if err := c.healthCache.SaveLastCheck(ctx, res, URLID); err != nil {
		slog.Warn("error saving to cache status", slog.Any("err", err))
	}

	return nil
}

func (s *CheckService) GetLastCheck(ctx context.Context, URLID int64) (HealthCheckResult, error) {
	return s.healthCache.GetLastCheck(ctx, URLID)
}

func (s *CheckService) DeleteLastCheck(ctx context.Context, URLID int64) error {
	return s.healthCache.DeleteLastCheck(ctx, URLID)
}
