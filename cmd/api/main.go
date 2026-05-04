package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/acme/tenantcore/internal/app"
	"github.com/acme/tenantcore/internal/config"
	"github.com/acme/tenantcore/internal/platform/cache"
	"github.com/acme/tenantcore/internal/platform/database"
	"github.com/acme/tenantcore/internal/platform/logger"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.New(slog.LevelInfo)
	db, err := database.NewMySQL(ctx, cfg.MySQL)
	if err != nil {
		log.Error("mysql bootstrap failed", slog.String("error", err.Error()))
		panic(err)
	}
	defer db.Close()

	redisClient, err := cache.NewRedis(ctx, cfg.Redis)
	if err != nil {
		log.Error("redis bootstrap failed", slog.String("error", err.Error()))
		panic(err)
	}
	defer redisClient.Close()

	runtime := app.NewRuntime(cfg, log, db, redisClient)
	address := fmt.Sprintf(":%s", cfg.App.HTTPPort)
	log.Info("api server starting", slog.String("address", address))
	if err := runtime.App.Listen(address); err != nil {
		log.Error("api server stopped", slog.String("error", err.Error()))
		panic(err)
	}
}
