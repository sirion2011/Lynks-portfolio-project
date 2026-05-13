package main

import (
	"lynks/service-cache/pkg/logger"
	"net/http"

	"lynks/service-cache/pkg/api"
	"lynks/service-cache/pkg/config"
	"lynks/service-cache/pkg/storage/redis"
)

func main() {
	cfg := config.Load()

	log := logger.New(logger.Config{
		Level:  cfg.LogLevel,
		Pretty: cfg.LogPretty,
		LogDir: cfg.LogDir,
	})

	apiLog := log.With().Str("module", "api").Logger()
	storageLog := log.With().Str("module", "redis").Logger()

	redisStorage, err := redis.New(redis.Config{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}, storageLog)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Redis")
	}
	defer redisStorage.Close()

	srv := api.New(redisStorage, apiLog)

	log.Info().Str("HTTPPort", cfg.HTTPPort).Msg("Cache service started")

	if err := http.ListenAndServe(":"+cfg.HTTPPort, srv.Router()); err != nil {
		log.Fatal().Err(err).Msg("Failed to start cache")
	}
}
