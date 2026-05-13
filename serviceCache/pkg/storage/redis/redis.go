package redis

import (
	"context"
	"fmt"
	"github.com/rs/zerolog"
	"time"

	"github.com/redis/go-redis/v9"
)

type Storage struct {
	client *redis.Client
	log    zerolog.Logger
}

type Config struct {
	Addr     string
	Password string
	DB       int
}

func New(cfg Config, log zerolog.Logger) (*Storage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	log.Debug().Msg("created redis new client")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	log.Debug().Msg("context is set")
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Warn().Err(err).Msg("redis ping error")
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	log.Info().Msg("Redis connected")
	return &Storage{client: client}, nil
}

func (s *Storage) Close() error {
	s.log.Info().Msg("Redis connection is closed")
	return s.client.Close()
}
