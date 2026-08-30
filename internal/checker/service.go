package checker

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/7DeN4iK7/url-checker/internal/modules/healthcheck"
	"github.com/7DeN4iK7/url-checker/internal/modules/urls"
)

type CheckService interface {
	SaveHealthCheck(ctx context.Context, res healthcheck.HealthCheckResult, urlID int64) error
}

type UrlService interface {
	GetAllUrls(context.Context) ([]urls.URL, error)
}

type Checker struct {
	wg           *sync.WaitGroup
	client       *http.Client
	urlService   UrlService
	checkService CheckService
}

func NewChecker(c CheckService, u UrlService) *Checker {
	return &Checker{
		wg:           &sync.WaitGroup{},
		client:       &http.Client{Timeout: 10 * time.Second},
		checkService: c,
		urlService:   u}
}

type CheckResult struct {
	UrlID  int64
	Result healthcheck.HealthCheckResult
}

func (c *Checker) Shutdown(ctx context.Context) {
	done := make(chan struct{})

	go func() {
		c.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():

	}
}

func (c *Checker) Start(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)

	go func() {
		defer ticker.Stop()
	l:
		for {
			select {
			case <-ticker.C:
				urls, err := c.urlService.GetAllUrls(ctx)
				if err != nil {
					continue
				}
				slog.Info("Checking urls", slog.Any("count", len(urls)))
				c.wg.Add(1)
				go func() {
					defer c.wg.Done()
					in := Writer(ctx, urls)
					res := WorkerPool(ctx, in, c.checkURL, 5)
					for result := range res {
						if err := c.checkService.SaveHealthCheck(ctx, result.Result, result.UrlID); err != nil {
							slog.Error(
								"Error saving health check",
								slog.Any("err", err),
							)
						}
					}
				}()
			case <-ctx.Done():
				break l
			}
		}
	}()
}

func (c *Checker) checkURL(
	ctx context.Context,
	url urls.URL,
) CheckResult {
	return CheckResult{
		UrlID:  url.ID,
		Result: c.checkUrl(ctx, url.Address),
	}
}

func (c *Checker) checkUrl(ctx context.Context, url string) healthcheck.HealthCheckResult {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return healthcheck.HealthCheckResult{
			IsAvailable: false,
			CheckedAt:   time.Now()}
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return healthcheck.HealthCheckResult{
			IsAvailable: false,
			CheckedAt:   time.Now()}
	}
	defer resp.Body.Close()

	duration := time.Since(start)

	IsAvailable := resp.StatusCode >= 200 && resp.StatusCode <= 399

	return healthcheck.HealthCheckResult{
		StatusCode:     resp.StatusCode,
		ResponseTimeMs: duration.Milliseconds(),
		IsAvailable:    IsAvailable,
		CheckedAt:      time.Now(),
	}
}
