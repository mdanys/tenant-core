package http

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/acme/tenantcore/internal/domain"
	handlerhttp "github.com/acme/tenantcore/internal/handler/http"
	appmiddleware "github.com/acme/tenantcore/internal/middleware"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/repository"
)

type Handlers struct {
	Auth         *handlerhttp.AuthHandler
	Organization *handlerhttp.OrganizationHandler
	Users        *handlerhttp.UserHandler
	Invitations  *handlerhttp.InvitationHandler
	Billing      *handlerhttp.BillingHandler
	FeatureFlags *handlerhttp.FeatureFlagHandler
	Audit        *handlerhttp.AuditHandler
	Webhooks     *handlerhttp.WebhookHandler
}

func Register(
	app *fiber.App,
	handlers Handlers,
	tokenManager platformauth.TokenManager,
	limiter repository.RateLimiter,
	limit int,
	window time.Duration,
) {
	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	v1 := app.Group("/api/v1")

	v1.Post("/auth/register", handlers.Auth.RegisterOwner)
	v1.Post("/auth/login", handlers.Auth.Login)
	v1.Post("/auth/refresh", handlers.Auth.Refresh)
	v1.Post("/auth/logout", handlers.Auth.Logout)
	v1.Post("/invitations/accept", handlers.Invitations.Accept)

	protected := v1.Group("",
		appmiddleware.AuthRequired(tokenManager),
		appmiddleware.TenantRateLimit(limiter, limit, window),
	)

	protected.Get("/organizations/current",
		appmiddleware.RequirePermissions(domain.PermissionOrganizationRead),
		handlers.Organization.GetCurrent,
	)
	protected.Patch("/organizations/current",
		appmiddleware.RequirePermissions(domain.PermissionOrganizationWrite),
		handlers.Organization.UpdateCurrent,
	)

	protected.Get("/users",
		appmiddleware.RequirePermissions(domain.PermissionUsersRead),
		handlers.Users.List,
	)
	protected.Patch("/users/:userID/role",
		appmiddleware.RequirePermissions(domain.PermissionUsersWrite),
		handlers.Users.UpdateRole,
	)

	protected.Post("/invitations",
		appmiddleware.RequirePermissions(domain.PermissionInvitationsWrite),
		handlers.Invitations.Create,
	)

	protected.Get("/billing/subscription",
		appmiddleware.RequirePermissions(domain.PermissionBillingRead),
		handlers.Billing.GetSubscription,
	)
	protected.Put("/billing/subscription",
		appmiddleware.RequirePermissions(domain.PermissionBillingWrite),
		handlers.Billing.UpdateSubscription,
	)

	protected.Get("/feature-flags",
		appmiddleware.RequirePermissions(domain.PermissionFeatureFlagsRead),
		handlers.FeatureFlags.List,
	)
	protected.Put("/feature-flags/:key",
		appmiddleware.RequirePermissions(domain.PermissionFeatureFlagsWrite),
		handlers.FeatureFlags.Upsert,
	)

	protected.Get("/audit-logs",
		appmiddleware.RequirePermissions(domain.PermissionAuditLogsRead),
		handlers.Audit.List,
	)

	protected.Get("/webhooks",
		appmiddleware.RequirePermissions(domain.PermissionWebhookEndpointsRW),
		handlers.Webhooks.List,
	)
	protected.Post("/webhooks",
		appmiddleware.RequirePermissions(domain.PermissionWebhookEndpointsRW),
		handlers.Webhooks.Create,
	)
}
