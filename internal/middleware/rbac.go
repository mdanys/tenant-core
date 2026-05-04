package middleware

import (
	"github.com/gofiber/fiber/v2"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
)

func RequirePermissions(required ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		actor, ok := platformauth.ActorFromContext(c.UserContext())
		if !ok {
			return domain.Unauthorized("actor_missing", "authenticated actor is required", nil)
		}

		for _, permission := range required {
			if _, ok := actor.Permissions[permission]; !ok {
				return domain.Forbidden("permission_denied", "actor does not have enough permissions", nil)
			}
		}
		return c.Next()
	}
}
