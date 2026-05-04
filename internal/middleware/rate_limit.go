package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/repository"
)

func TenantRateLimit(limiter repository.RateLimiter, limit int, window time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		actor, ok := platformauth.ActorFromContext(c.UserContext())
		if !ok {
			return domain.Unauthorized("actor_missing", "authenticated actor is required", nil)
		}

		allowed, remaining, resetAt, err := limiter.AllowTenant(c.UserContext(), actor.OrganizationID, limit, window)
		if err != nil {
			return domain.Internal("rate_limit_failed", "unable to evaluate tenant rate limit", err)
		}

		c.Set("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Set("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(resetAt.Unix(), 10))

		if !allowed {
			return fiber.NewError(fiber.StatusTooManyRequests, "tenant rate limit exceeded")
		}
		return c.Next()
	}
}
