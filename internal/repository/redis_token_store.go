package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/acme/tenantcore/internal/domain"
)

type RedisTokenStore struct {
	client *redis.Client
}

func NewRedisTokenStore(client *redis.Client) *RedisTokenStore {
	return &RedisTokenStore{client: client}
}

func (s *RedisTokenStore) StoreRefreshToken(ctx context.Context, record RefreshTokenRecord) error {
	key := s.key(record.JTI)
	payload, err := json.Marshal(record)
	if err != nil {
		return err
	}
	ttl := time.Until(record.ExpiresAt)
	return s.client.Set(ctx, key, payload, ttl).Err()
}

func (s *RedisTokenStore) GetRefreshToken(ctx context.Context, jti string) (*RefreshTokenRecord, error) {
	value, err := s.client.Get(ctx, s.key(jti)).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, domain.NotFound("refresh_token_not_found", "refresh token not found", err)
		}
		return nil, err
	}

	var record RefreshTokenRecord
	if err := json.Unmarshal([]byte(value), &record); err != nil {
		return nil, err
	}

	return &record, nil
}

func (s *RedisTokenStore) RevokeRefreshToken(ctx context.Context, jti string) error {
	return s.client.Del(ctx, s.key(jti)).Err()
}

func (s *RedisTokenStore) key(jti string) string {
	return fmt.Sprintf("refresh:%s", jti)
}
