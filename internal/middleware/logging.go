package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"

	platformauth "github.com/acme/tenantcore/internal/platform/auth"
)

func Logging(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		startedAt := time.Now()
		err := c.Next()

		attrs := []any{
			slog.String("request_id", c.GetRespHeader("X-Request-ID")),
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status", c.Response().StatusCode()),
			slog.Duration("latency", time.Since(startedAt)),
			slog.String("ip", c.IP()),
		}

		if actor, ok := platformauth.ActorFromContext(c.UserContext()); ok {
			attrs = append(attrs,
				slog.String("organization_id", actor.OrganizationID),
				slog.String("user_id", actor.UserID),
				slog.String("role", string(actor.Role)),
			)
		}

		if err != nil {
			logger.ErrorContext(c.UserContext(), "http request failed", append(attrs, slog.String("error", err.Error()))...)
			return err
		}

		logger.InfoContext(c.UserContext(), "http request completed", attrs...)
		return nil
	}
}
