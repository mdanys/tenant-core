package middleware

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type requestIDContextKey string

const RequestIDContextKey requestIDContextKey = "request_id"

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewString()
		}

		c.Set("X-Request-ID", requestID)
		c.Locals("request_id", requestID)
		c.SetUserContext(context.WithValue(c.UserContext(), RequestIDContextKey, requestID))

		return c.Next()
	}
}
