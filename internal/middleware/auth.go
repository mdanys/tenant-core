package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
)

func AuthRequired(tokenManager platformauth.TokenManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			return domain.Unauthorized("missing_bearer_token", "authorization bearer token is required", nil)
		}

		rawToken := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims, err := tokenManager.ParseAccessToken(rawToken)
		if err != nil {
			return domain.Unauthorized("invalid_access_token", "access token is invalid", err)
		}

		actor := platformauth.Actor{
			UserID:         claims.UserID,
			OrganizationID: claims.OrganizationID,
			Role:           claims.Role,
			Permissions:    domain.RolePermissions(claims.Role),
		}
		c.SetUserContext(platformauth.WithActor(c.UserContext(), actor))
		c.Locals("actor", actor)
		return c.Next()
	}
}
