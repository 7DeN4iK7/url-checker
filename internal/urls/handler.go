package urls

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
)

type URLService interface {
	CreateUrl(context.Context, string) (URL, error)
	GetAllUrls(context.Context) ([]URL, error)
	DeleteUrl(context.Context, int64) error
	GetChecks(context.Context, int64) ([]HealthCheck, error)
}

type Handler struct {
	service URLService
}

func NewHandler(s URLService) *Handler {
	return &Handler{service: s}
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

		url, err := h.service.CreateUrl(r.Context(), req.URL)
		if err != nil {
			//TODO errors
			slog.Error("Error creating url", slog.Any("err", err))
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		writeResponse(w, URLResponse{
			ID:        url.ID,
			URL:       url.Address,
			CreatedAt: url.CreatedAt,
		})
	}
}

func (h *Handler) GetAllUrls() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		urls, err := h.service.GetAllUrls(r.Context())
		if err != nil {
			//TODO errors
			slog.Error("Error getting urls", slog.Any("err", err))
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		responce := make([]URLResponse, len(urls))
		for i := range responce {
			responce[i] = URLResponse{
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

		if err := h.service.DeleteUrl(r.Context(), id); err != nil {
			//TODO errors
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

		checks, err := h.service.GetChecks(r.Context(), id)
		if err != nil {
			//TODO errors
			slog.Error("Error getting checks", slog.Any("err", err))
			http.Error(w, "server internal error", http.StatusInternalServerError)
			return
		}

		response := make([]HealthCheckResponce, len(checks))
		for i := range len(response) {
			response[i] = HealthCheckResponce{
				StatusCode:    checks[i].StatusCode,
				ResposeTimeMs: checks[i].ResponseTimeMs,
				CheckedAt:     checks[i].CheckedAt,
			}
		}

		writeResponse(w, response)

	}
}
