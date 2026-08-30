package urls

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

var (
	ErrIncorrectURL = errors.New("incorrect url address")
)

type URLRepository interface {
	CreateUrl(context.Context, string) (URL, error)
	GetAllUrls(context.Context) ([]URL, error)
	DeleteUrl(context.Context, int64) error
}

type Service struct {
	repository URLRepository
}

func NewService(r URLRepository) *Service {
	return &Service{repository: r}
}

func (s *Service) CreateUrl(ctx context.Context, urlAddr string) (URL, error) {

	if !strings.Contains(urlAddr, "://") {
		urlAddr = "https://" + urlAddr
	}
	u, err := url.Parse(urlAddr)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return URL{}, ErrIncorrectURL
	}
	return s.repository.CreateUrl(ctx, u.String())
}

func (s *Service) GetAllUrls(ctx context.Context) ([]URL, error) {
	return s.repository.GetAllUrls(ctx)
}

func (s *Service) DeleteUrl(ctx context.Context, id int64) error {
	return s.repository.DeleteUrl(ctx, id)
}
