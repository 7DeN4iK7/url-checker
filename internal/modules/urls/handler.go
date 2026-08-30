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
	CreateUrl(context.Context, string) (URL, error)
	GetAllUrls(context.Context) ([]URL, error)
	DeleteUrl(context.Context, int64) error
}

type CheckService interface {
	GetChecks(context.Context, int64) ([]healthcheck.HealthCheck, error)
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

func writeResponse(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode response", slog.Any("err", err))
	}
}

func (h *Handler) CreateUrl() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateURLRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "wrong body", http.StatusBadRequest)
			return
		}

		url, err := h.urlService.CreateUrl(r.Context(), req.URL)
		if err != nil {
			if errors.Is(err, ErrIncorrectURL) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if errors.Is(err, ErrAlreadyExists) {
				http.Error(w, err.Error(), http.StatusConflict)
			}
			slog.Error("Error creating url", slog.Any("err", err))
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		writeResponse(w, URLResponse{
			ID:        url.ID,
			URL:       url.Address,
			CreatedAt: url.CreatedAt,
		})
	}
}

func (h *Handler) GetAllUrls() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		urls, err := h.urlService.GetAllUrls(r.Context())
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

		writeResponse(w, responce)
	}
}

func (h *Handler) DeleteUrl() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "bad request: id", http.StatusBadRequest)
			return
		}

		if err := h.urlService.DeleteUrl(r.Context(), id); err != nil {
			//TODO errors
			if errors.Is(err, ErrNoRows) {
				http.Error(w, "Not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handler) GetUrlChecks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "bad request: id", http.StatusBadRequest)
			return
		}

		checks, err := h.checkService.GetChecks(r.Context(), id)
		if err != nil {
			//TODO errors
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

		writeResponse(w, response)

	}
}
