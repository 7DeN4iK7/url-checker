package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/7DeN4iK7/url-checker/internal/config"
	"github.com/7DeN4iK7/url-checker/internal/urls"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		slog.Error("Error loading config", slog.Any("err", err))
		os.Exit(1)
	}

	rep, err := urls.NewRepository(cfg.PostgresCfg)
	if err != nil {
		slog.Error("Error creating repository")
		os.Exit(1)
	}

	handler := urls.NewHandler(urls.NewService(rep))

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
	}

	slog.Info("Server stopped")

}
