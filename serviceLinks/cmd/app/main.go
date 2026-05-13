package main

import (
	"linshorterapp/pkg/api"
	"linshorterapp/pkg/cache"
	"linshorterapp/pkg/config"
	"linshorterapp/pkg/db/postgres"
	"linshorterapp/pkg/logger"
	"net/http"
)

func main() {

	cfg := config.Load()

	log := logger.New(logger.Config{
		Level:  cfg.LogLevel,
		Pretty: cfg.LogPretty,
		LogDir: cfg.LogDir,
	})

	apiLog := log.With().Str("module", "api").Logger()
	dbLog := log.With().Str("module", "postgres").Logger()
	cacheLog := log.With().Str("module", "cache").Logger()

	pgConfig := postgres.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
	}

	storage, err := postgres.New(pgConfig, dbLog)
	defer storage.Close()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Postgres")
	}

	cacheClient := cache.NewClient(cfg.CacheURL, cacheLog)

	srv := api.New(storage, cacheClient, apiLog)

	err = http.ListenAndServe(":8080", srv.Router())
	if err != nil {
		return
	}
}
