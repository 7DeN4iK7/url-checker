package healthcheck

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var ErrNoHealthCheck = errors.New("no health check")

type RedisCache struct {
	client *redis.Client
}

func NewCache(c *redis.Client) *RedisCache {
	return &RedisCache{client: c}
}

func (r *RedisCache) SaveLastCheck(ctx context.Context, res HealthCheckResult, URLID int64) error {
	key := fmt.Sprintf("url:%d:status", URLID)
	data, err := json.Marshal(res)
	if err != nil {
		return err
	}

	return r.client.Set(ctx, key, data, 0).Err()
}

func (r *RedisCache) DeleteLastCheck(ctx context.Context, URLID int64) error {
	key := fmt.Sprintf("url:%d:status", URLID)

	return r.client.Del(ctx, key).Err()
}

func (r *RedisCache) GetLastCheck(ctx context.Context, URLID int64) (HealthCheckResult, error) {
	key := fmt.Sprintf("url:%d:status", URLID)

	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return HealthCheckResult{}, ErrNoHealthCheck
		}

		return HealthCheckResult{}, err
	}

	var result HealthCheckResult

	if err := json.Unmarshal(data, &result); err != nil {
		return HealthCheckResult{}, err
	}

	return result, nil
}
