package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

func (s *Storage) Set(ctx context.Context, key, value string, ttlSeconds int) error {
	s.log.Info().Msg("redis is set")
	return s.client.Set(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Err()
}

func (s *Storage) Get(ctx context.Context, key string) (string, error) {
	val, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		s.log.Warn().Err(err).Msg("redis val is not got")
		return "", nil
	}
	s.log.Info().Str("value", val).Msg("Value is got")
	return val, err
}
