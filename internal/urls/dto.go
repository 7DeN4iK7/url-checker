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

type HealthCheckResponce struct {
	StatusCode    int       `json:"status_code"`
	ResposeTimeMs int64     `json:"response_time_ms"`
	CheckedAt     time.Time `json:"checked_at"`
}
