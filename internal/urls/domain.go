package urls

import "time"

type URL struct {
	ID        int64     `db:"id"`
	Address   string    `db:"url"`
	CreatedAt time.Time `db:"created_at"`
}

type HealthCheck struct {
	ID             int64     `db:"id"`
	UrlID          int64     `db:"url_id"`
	StatusCode     int       `db:"status_code"`
	ResponseTimeMs int64     `db:"response_time_ms"`
	IsAvailable    bool      `db:"is_available"`
	CheckedAt      time.Time `db:"checked_at"`
}
