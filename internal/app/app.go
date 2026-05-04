package app

import (
	"database/sql"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"github.com/acme/tenantcore/internal/config"
	handlerhttp "github.com/acme/tenantcore/internal/handler/http"
	appmiddleware "github.com/acme/tenantcore/internal/middleware"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/platform/billing"
	"github.com/acme/tenantcore/internal/platform/jobs"
	"github.com/acme/tenantcore/internal/repository"
	"github.com/acme/tenantcore/internal/service"
	transporthttp "github.com/acme/tenantcore/internal/transport/http"
)

type Runtime struct {
	App            *fiber.App
	InvitationJobs *jobs.Worker
}

func NewRuntime(cfg config.Config, logger *slog.Logger, db *sql.DB, redisClient *redis.Client) *Runtime {
	organizationRepo := repository.NewOrganizationMySQLRepository(db)
	userRepo := repository.NewUserMySQLRepository(db)
	membershipRepo := repository.NewMembershipMySQLRepository(db)
	invitationRepo := repository.NewInvitationMySQLRepository(db)
	subscriptionRepo := repository.NewSubscriptionMySQLRepository(db)
	auditRepo := repository.NewAuditLogMySQLRepository(db)
	featureFlagRepo := repository.NewFeatureFlagMySQLRepository(db)
	webhookRepo := repository.NewWebhookMySQLRepository(db)
	tokenStore := repository.NewRedisTokenStore(redisClient)
	rateLimiter := repository.NewRedisRateLimiter(redisClient)
	txManager := repository.NewSQLTxManager(db)
	jobPublisher := jobs.NewRedisPublisher(redisClient)
	invitationWorker := jobs.NewWorker(redisClient)

	tokenManager := platformauth.NewJWTManager(cfg.JWT)
	passwordHasher := platformauth.BcryptHasher{}

	authService := service.NewAuthService(
		txManager,
		organizationRepo,
		userRepo,
		membershipRepo,
		subscriptionRepo,
		auditRepo,
		tokenStore,
		tokenManager,
		passwordHasher,
	)
	organizationService := service.NewOrganizationService(organizationRepo, auditRepo)
	userService := service.NewUserService(userRepo, membershipRepo, auditRepo)
	invitationService := service.NewInvitationService(
		txManager,
		organizationRepo,
		userRepo,
		membershipRepo,
		invitationRepo,
		auditRepo,
		jobPublisher,
		tokenManager,
		passwordHasher,
		cfg.App.BaseURL,
		cfg.App.InviteTokenTTL,
	)
	billingService := service.NewBillingService(subscriptionRepo, auditRepo, billing.MockProvider{})
	featureFlagService := service.NewFeatureFlagService(featureFlagRepo, auditRepo)
	auditService := service.NewAuditService(auditRepo)
	webhookService := service.NewWebhookService(webhookRepo, auditRepo)

	handlers := transporthttp.Handlers{
		Auth:         handlerhttp.NewAuthHandler(authService),
		Organization: handlerhttp.NewOrganizationHandler(organizationService),
		Users:        handlerhttp.NewUserHandler(userService),
		Invitations:  handlerhttp.NewInvitationHandler(invitationService),
		Billing:      handlerhttp.NewBillingHandler(billingService),
		FeatureFlags: handlerhttp.NewFeatureFlagHandler(featureFlagService),
		Audit:        handlerhttp.NewAuditHandler(auditService),
		Webhooks:     handlerhttp.NewWebhookHandler(webhookService),
	}

	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ErrorHandler: appmiddleware.ErrorHandler,
	})
	app.Use(appmiddleware.RequestID())
	app.Use(appmiddleware.Recovery())
	app.Use(appmiddleware.Logging(logger))

	transporthttp.Register(app, handlers, tokenManager, rateLimiter, cfg.Rate.Requests, cfg.Rate.Window)

	return &Runtime{
		App:            app,
		InvitationJobs: invitationWorker,
	}
}
