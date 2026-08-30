package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/7DeN4iK7/url-checker/internal/checker"
	"github.com/7DeN4iK7/url-checker/internal/config"
	"github.com/7DeN4iK7/url-checker/internal/database"
	"github.com/7DeN4iK7/url-checker/internal/modules/healthcheck"
	"github.com/7DeN4iK7/url-checker/internal/modules/urls"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		slog.Error("Error loading config", slog.Any("err", err))
		os.Exit(1)
	}

	pool, err := database.NewPostgresPool(cfg.PostgresCfg)
	if err != nil {
		slog.Error("Error creating repository")
		os.Exit(1)
	}

	defer pool.Close()

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	urlService := urls.NewService(urls.NewPostgresRepository(pool))
	checkService := healthcheck.NewService(healthcheck.NewPostgresRepository(pool))

	healthChecker := checker.NewChecker(checkService, urlService)
	healthChecker.Start(ctx)

	handler := urls.NewHandler(urlService, checkService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /urls", handler.CreateUrl())
	mux.HandleFunc("GET /urls", handler.GetAllUrls())
	mux.HandleFunc("DELETE /urls/{id}", handler.DeleteUrl())
	mux.HandleFunc("GET /urls/{id}/checks", handler.GetUrlChecks())

	server := http.Server{
		Addr:              cfg.ServerCfg.Addr,
		Handler:           mux,
		ReadTimeout:       cfg.ServerCfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ServerCfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.ServerCfg.WriteTimeout,
		IdleTimeout:       cfg.ServerCfg.IdleTimeout,
	}

	serverErr := make(chan error)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server error", slog.Any("err", err))
		}
	case <-ctx.Done():
		slog.Info("Server shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	healthChecker.Shutdown(shutdownCtx)

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", slog.Any("err", err))
	}

	slog.Info("Server stopped")
}
