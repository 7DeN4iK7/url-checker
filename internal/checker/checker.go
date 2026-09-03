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
	SaveHealthCheck(ctx context.Context, res healthcheck.HealthCheckResult, URLID int64) error
}

type URLService interface {
	GetAllURLs(context.Context) ([]urls.URL, error)
}

type URLCache interface {
	SaveStatus(ctx context.Context, res healthcheck.HealthCheckResult, URLID int64) error
}

type Checker struct {
	client       *http.Client
	urlService   URLService
	checkService CheckService
	ticker       *time.Ticker
	wg           sync.WaitGroup
}

func NewChecker(c CheckService, us URLService, tickerTime time.Duration) *Checker {
	return &Checker{
		client:       &http.Client{Timeout: 10 * time.Second},
		checkService: c,
		urlService:   us,
		ticker:       time.NewTicker(tickerTime),
		wg:           sync.WaitGroup{},
	}
}

type CheckResult struct {
	URLID  int64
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
		slog.Info("checker graceful shutdown")
	case <-ctx.Done():
		slog.Warn("checker timeout shutdown")
	}
}

func (c *Checker) Check(ctx context.Context) {
	urls, err := c.urlService.GetAllURLs(ctx)
	if err != nil {
		slog.Warn("error getting urls", slog.Any("err", err))
		return
	}

	slog.Info("Checking urls:", slog.Any("count", len(urls)))

	in := Writer(ctx, urls)
	res := WorkerPool(ctx, in, c.checkURL, 5)

	for result := range res {
		if err := c.checkService.SaveHealthCheck(
			ctx,
			result.Result,
			result.URLID,
		); err != nil {
			slog.Error(
				"error saving health check",
				slog.Any("err", err),
			)
		}
	}
}

func (c *Checker) Start(ctx context.Context) {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		defer c.ticker.Stop()

		c.Check(ctx)

		for {
			select {
			case <-c.ticker.C:
				c.Check(ctx)

			case <-ctx.Done():
				return
			}
		}
	}()
}

func (c *Checker) checkURL(
	ctx context.Context,
	url urls.URL,
) CheckResult {
	return CheckResult{
		URLID:  url.ID,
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
