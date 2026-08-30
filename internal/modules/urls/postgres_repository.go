package urls

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNoRows        = errors.New("no rows")
	ErrAlreadyExists = errors.New("already exists")
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateUrl(ctx context.Context, url string) (URL, error) {
	var result URL

	err := r.pool.QueryRow(ctx, `
		INSERT INTO urls (url)
		VALUES ($1) RETURNING id, created_at
		`,
		url).Scan(&result.ID, &result.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return URL{}, ErrAlreadyExists
			}
		}
		return URL{}, err
	}
	result.Address = url
	return result, nil
}

func (r *PostgresRepository) GetAllUrls(ctx context.Context) ([]URL, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, url, created_at
		FROM urls
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	urls, err := pgx.CollectRows(rows, pgx.RowToStructByName[URL])
	if err != nil {
		return nil, err
	}

	return urls, nil
}

func (r *PostgresRepository) DeleteUrl(ctx context.Context, id int64) error {
	res, err := r.pool.Exec(ctx, `
		DELETE FROM urls
		WHERE id = $1
	`, id)

	if err != nil {
		return err
	}

	if res.RowsAffected() <= 0 {
		return ErrNoRows
	}

	return nil
}
