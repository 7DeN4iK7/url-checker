package urls

import "time"

type CreateURLRequest struct {
	URL string `json:"url"`
}

type URLResponse struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

type HealthCheckResponse struct {
	StatusCode     int       `json:"status_code"`
	ResponseTimeMs int64     `json:"response_time_ms"`
	IsAvailable    bool      `json:"is_available"`
	CheckedAt      time.Time `json:"checked_at"`
}
