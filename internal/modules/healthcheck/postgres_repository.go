package healthcheck

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) GetChecks(ctx context.Context, URLID int64) ([]HealthCheck, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT
            h.id,
            h.url_id,
            h.status_code,
            h.response_time_ms,
            h.is_available,
            h.checked_at
        FROM urls u
        LEFT JOIN health_checks h ON h.url_id = u.id
        WHERE u.id = $1
        ORDER BY h.checked_at DESC
    `, URLID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result, err := pgx.CollectRows(rows, pgx.RowToStructByName[HealthCheck])
	if err != nil {
		return nil, err
	}

	if len(result) == 0 {
		return nil, ErrNotFound
	}

	if result[0].ID == 0 {
		return []HealthCheck{}, nil
	}

	return result, nil
}

func (r *PostgresRepository) SaveHealthCheck(ctx context.Context, res HealthCheckResult, URLID int64) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO health_checks (
			url_id,
			status_code,
			response_time_ms,
			is_available,
			checked_at
		) VALUES ($1, $2, $3, $4, $5)
	`,
		URLID,
		res.StatusCode,
		res.ResponseTimeMs,
		res.IsAvailable,
		res.CheckedAt,
	)
	return err
}
