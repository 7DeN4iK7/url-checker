package healthcheck

import "time"

type HealthCheck struct {
	ID    int64 `db:"id"`
	URLID int64 `db:"url_id"`

	StatusCode     int       `db:"status_code"`
	ResponseTimeMs int64     `db:"response_time_ms"`
	IsAvailable    bool      `db:"is_available"`
	CheckedAt      time.Time `db:"checked_at"`
}

type HealthCheckResult struct {
	StatusCode     int
	ResponseTimeMs int64
	IsAvailable    bool
	CheckedAt      time.Time
}
