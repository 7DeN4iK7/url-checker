package urls

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/7DeN4iK7/url-checker/internal/modules/healthcheck"
)

type URLService interface {
	CreateURL(ctx context.Context, URLAdress string) (URL, error)
	GetAllURLs(ctx context.Context) ([]URL, error)
	DeleteURL(ctx context.Context, URLID int64) error
}

type CheckService interface {
	GetChecks(ctx context.Context, URLID int64) ([]healthcheck.HealthCheck, error)
	GetLastCheck(ctx context.Context, URLID int64) (healthcheck.HealthCheckResult, error)
	DeleteLastCheck(ctx context.Context, URLID int64) error
}

type Handler struct {
	checkService CheckService
	urlService   URLService
}

func NewHandler(s URLService, c CheckService) *Handler {
	return &Handler{
		urlService:   s,
		checkService: c,
	}
}

func writeResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode response", slog.Any("err", err))
	}
}

func (h *Handler) CreateURL() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateURLRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "wrong body", http.StatusBadRequest)
			return
		}

		url, err := h.urlService.CreateURL(r.Context(), req.URL)
		if err != nil {
			if errors.Is(err, ErrIncorrectURL) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if errors.Is(err, ErrAlreadyExists) {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			slog.Error("Error creating url", slog.Any("err", err))
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		writeResponse(w, http.StatusCreated, URLResponse{
			ID:        url.ID,
			URL:       url.Address,
			CreatedAt: url.CreatedAt,
		})
	}
}

func (h *Handler) GetAllURLs() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		urls, err := h.urlService.GetAllURLs(r.Context())
		if err != nil {
			slog.Error("Error getting urls", slog.Any("err", err))
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		responce := make([]URLResponse, len(urls))
		for i := range responce {
			responce[i] = URLResponse{
				ID:        urls[i].ID,
				URL:       urls[i].Address,
				CreatedAt: urls[i].CreatedAt,
			}
		}

		writeResponse(w, http.StatusOK, responce)
	}
}

func (h *Handler) DeleteURL() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "bad request: id", http.StatusBadRequest)
			return
		}

		if err := h.urlService.DeleteURL(r.Context(), id); err != nil {
			if errors.Is(err, ErrNoRows) {
				http.Error(w, "Not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if err := h.checkService.DeleteLastCheck(r.Context(), id); err != nil {
			slog.Warn("error deleting status from cache", slog.Any("err", err))
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handler) GetStatus() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "bad request: id", http.StatusBadRequest)
			return
		}

		status, err := h.checkService.GetLastCheck(r.Context(), id)
		if err != nil {
			if errors.Is(err, healthcheck.ErrNoHealthCheck) {
				http.Error(w, "no health check yet", http.StatusNotFound)
				return
			}
			slog.Error("get status error", slog.Any("err", err))
			http.Error(w, "server internal error", http.StatusInternalServerError)
			return
		}

		writeResponse(w, http.StatusOK, status)
	}
}

func (h *Handler) GetURLChecks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "bad request: id", http.StatusBadRequest)
			return
		}

		checks, err := h.checkService.GetChecks(r.Context(), id)
		if err != nil {
			if errors.Is(err, healthcheck.ErrNotFound) {
				http.Error(w, "url not found", http.StatusNotFound)
				return
			}
			slog.Error("Error getting checks", slog.Any("err", err))
			http.Error(w, "server internal error", http.StatusInternalServerError)
			return
		}

		response := make([]HealthCheckResponse, len(checks))
		for i := range len(response) {
			response[i] = HealthCheckResponse{
				StatusCode:     checks[i].StatusCode,
				ResponseTimeMs: checks[i].ResponseTimeMs,
				IsAvailable:    checks[i].IsAvailable,
				CheckedAt:      checks[i].CheckedAt,
			}
		}

		writeResponse(w, http.StatusOK, response)

	}
}
