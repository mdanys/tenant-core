package main

import (
	"context"
	"log/slog"

	"github.com/acme/tenantcore/internal/app"
	"github.com/acme/tenantcore/internal/config"
	"github.com/acme/tenantcore/internal/platform/cache"
	"github.com/acme/tenantcore/internal/platform/database"
	"github.com/acme/tenantcore/internal/platform/email"
	"github.com/acme/tenantcore/internal/platform/logger"
	"github.com/acme/tenantcore/internal/repository"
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
	emailSender := email.NewLogSender(log)

	log.Info("worker starting")
	if err := runtime.InvitationJobs.ConsumeInvitationEmails(ctx, func(ctx context.Context, job repository.InvitationEmailJob) error {
		return emailSender.SendInvitation(ctx, job.RecipientEmail, cfg.Email.From, job.OrganizationName, job.InviterName, job.InviteURL)
	}); err != nil {
		log.Error("worker stopped", slog.String("error", err.Error()))
		panic(err)
	}
}
