package healthcheck

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) GetChecks(ctx context.Context, id int64) ([]HealthCheck, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, url_id, status_code, response_time_ms, is_available, checked_at
		FROM health_checks
		WHERE url_id = $1
		ORDER BY checked_at DESC
	`, id)

	if err != nil {
		return nil, err
	}

	result, err := pgx.CollectRows(rows, pgx.RowToStructByName[HealthCheck])
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *PostgresRepository) SaveHealthCheck(ctx context.Context, res HealthCheckResult, urlID int64) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO health_checks (
			url_id,
			status_code,
			response_time_ms,
			is_available,
			checked_at
		) VALUES ($1, $2, $3, $4, $5)
	`,
		urlID,
		res.StatusCode,
		res.ResponseTimeMs,
		res.IsAvailable,
		res.CheckedAt,
	)
	return err
}
