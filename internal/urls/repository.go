package urls

import (
	"context"
	"fmt"

	"github.com/7DeN4iK7/url-checker/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(cfg config.PostgresConfig) (*Repository, error) {
	pool, err := pgxpool.New(context.Background(), fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.SSLMode))
	if err != nil {
		return nil, err
	}

	return &Repository{pool: pool}, nil
}

func (r *Repository) CreateUrl(ctx context.Context, url string) (URL, error) {
	var result URL

	err := r.pool.QueryRow(ctx, `
		INSERT INTO urls (url)
		VALUES ($1) RETURNING id, created_at
		`,
		url).Scan(&result.ID, &result.CreatedAt)
	if err != nil {
		return URL{}, err
	}
	result.Address = url
	return result, nil
}

func (r *Repository) GetAllUrls(ctx context.Context) ([]URL, error) {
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

func (r *Repository) DeleteUrl(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM urls
		WHERE id = $1
	`, id)

	return err
}

func (r *Repository) GetChecks(ctx context.Context, id int64) ([]HealthCheck, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT h.* FROM health_checks h
		JOIN urls u
			ON h.url_id = u.id
	`)

	if err != nil {
		return nil, err
	}

	result, err := pgx.CollectRows(rows, pgx.RowToStructByName[HealthCheck])
	if err != nil {
		return nil, err
	}

	return result, nil
}
