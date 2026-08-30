package urls

import "time"

type URL struct {
	ID        int64     `db:"id"`
	Address   string    `db:"url"`
	CreatedAt time.Time `db:"created_at"`
}
