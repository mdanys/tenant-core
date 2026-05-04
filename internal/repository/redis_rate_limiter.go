package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRateLimiter struct {
	client *redis.Client
}

func NewRedisRateLimiter(client *redis.Client) *RedisRateLimiter {
	return &RedisRateLimiter{client: client}
}

func (r *RedisRateLimiter) AllowTenant(ctx context.Context, tenantID string, limit int, window time.Duration) (bool, int64, time.Time, error) {
	now := time.Now().UTC()
	windowStart := now.Truncate(window)
	key := fmt.Sprintf("ratelimit:%s:%d", tenantID, windowStart.Unix())

	count, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return false, 0, time.Time{}, err
	}
	if count == 1 {
		if err := r.client.Expire(ctx, key, window).Err(); err != nil {
			return false, 0, time.Time{}, err
		}
	}

	resetAt := windowStart.Add(window)
	remaining := int64(limit) - count
	if remaining < 0 {
		remaining = 0
	}
	return count <= int64(limit), remaining, resetAt, nil
}
