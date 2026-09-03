package urls

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"
)

var (
	ErrIncorrectURL = errors.New("incorrect url address")
)

type URLRepository interface {
	CreateURL(ctx context.Context, address string) (URL, error)
	GetAllURLs(ctx context.Context) ([]URL, error)
	DeleteURL(ctx context.Context, URLID int64) error
}

type URLCache interface {
	GetAllURLs(ctx context.Context) ([]URL, error)
	AddURL(ctx context.Context, URL URL) error
	DeleteURL(ctx context.Context, URLID int64) error
}

type Service struct {
	repository URLRepository
	urlCache   URLCache
}

func NewService(r URLRepository, uc URLCache) *Service {
	return &Service{
		repository: r,
		urlCache:   uc,
	}
}

func (s *Service) CreateURL(ctx context.Context, address string) (URL, error) {
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return URL{}, ErrIncorrectURL
	}

	createdURL, err := s.repository.CreateURL(ctx, u.String())
	if err != nil {
		return URL{}, err
	}

	err = s.urlCache.AddURL(ctx, createdURL)
	if err != nil {
		slog.Warn("Error saving to cache new url", slog.Any("err", err))
	}

	return createdURL, nil
}

func (s *Service) GetAllURLs(ctx context.Context) ([]URL, error) {
	urls, err := s.urlCache.GetAllURLs(ctx)

	if err == nil && len(urls) > 0 {
		return urls, nil
	}

	if err != nil {
		slog.Warn("error getting urls from cache", slog.Any("err", err))
	}

	urls, err = s.repository.GetAllURLs(ctx)
	if err != nil {
		return nil, err
	}

	if len(urls) == 0 {
		return urls, nil
	}

	for _, url := range urls {
		if err := s.urlCache.AddURL(ctx, url); err != nil {
			slog.Warn(
				"error adding url to cache",
				slog.Int64("id", url.ID),
				slog.Any("err", err),
			)
		}
	}

	return urls, nil
}

func (s *Service) DeleteURL(ctx context.Context, URLID int64) error {
	err := s.repository.DeleteURL(ctx, URLID)
	if err != nil {
		return err
	}

	if err := s.urlCache.DeleteURL(ctx, URLID); err != nil {
		slog.Warn("Error deleting url cache", slog.Any("err", err))
	}

	return nil
}
