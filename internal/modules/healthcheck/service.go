package healthcheck

import (
	"context"
)

type HealthRepository interface {
	SaveHealthCheck(context.Context, HealthCheckResult, int64) error
	GetChecks(context.Context, int64) ([]HealthCheck, error)
}

type CheckService struct {
	healthRep HealthRepository
}

func NewService(hr HealthRepository) *CheckService {
	return &CheckService{
		healthRep: hr,
	}
}

func (c *CheckService) GetChecks(ctx context.Context, id int64) ([]HealthCheck, error) {
	return c.healthRep.GetChecks(ctx, id)
}

func (c *CheckService) SaveHealthCheck(ctx context.Context, res HealthCheckResult, urlID int64) error {
	return c.healthRep.SaveHealthCheck(ctx, res, urlID)
}
