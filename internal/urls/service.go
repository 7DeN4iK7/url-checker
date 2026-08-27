package urls

import "context"

type URLRepository interface {
	CreateUrl(context.Context, string) (URL, error)
	GetAllUrls(context.Context) ([]URL, error)
	DeleteUrl(context.Context, int64) error
	GetChecks(context.Context, int64) ([]HealthCheck, error)
}

type Service struct {
	repository URLRepository
}

func NewService(r URLRepository) *Service {
	return &Service{repository: r}
}

func (s *Service) CreateUrl(ctx context.Context, url string) (URL, error) {
	return s.repository.CreateUrl(ctx, url)
}

func (s *Service) GetAllUrls(ctx context.Context) ([]URL, error) {
	return s.repository.GetAllUrls(ctx)
}

func (s *Service) DeleteUrl(ctx context.Context, id int64) error {
	return s.repository.DeleteUrl(ctx, id)
}

func (s *Service) GetChecks(ctx context.Context, id int64) ([]HealthCheck, error) {
	return s.repository.GetChecks(ctx, id)
}
