package urls

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
}

func NewCache(c *redis.Client) *Redis {
	return &Redis{client: c}
}

func (r *Redis) AddURL(ctx context.Context, URL URL) error {
	data, err := json.Marshal(URL)
	if err != nil {
		return err
	}

	return r.client.HSet(ctx, "urls", URL.ID, data).Err()
}

func (r *Redis) DeleteURL(ctx context.Context, URLID int64) error {
	return r.client.HDel(ctx, "urls", strconv.FormatInt(URLID, 64)).Err()
}

func (r *Redis) GetAllURLs(ctx context.Context) ([]URL, error) {
	res := r.client.HGetAll(ctx, "urls")
	if res.Err() != nil {
		return nil, res.Err()
	}

	values := res.Val()

	urls := make([]URL, 0, len(values))

	for _, value := range values {
		var url URL

		if err := json.Unmarshal([]byte(value), &url); err != nil {
			return nil, err
		}

		urls = append(urls, url)
	}

	sort.Slice(urls, func(i, j int) bool {
		return urls[i].ID < urls[j].ID
	})

	return urls, nil
}
