package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/acme/tenantcore/internal/domain"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	var appErr *domain.Error
	if errors.As(err, &appErr) {
		return c.Status(appErr.Status).JSON(fiber.Map{
			"error": fiber.Map{
				"code":    appErr.Code,
				"message": appErr.Message,
			},
		})
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(fiberErr.Code).JSON(fiber.Map{
			"error": fiber.Map{
				"code":    "request_failed",
				"message": fiberErr.Message,
			},
		})
	}

	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    "internal_error",
			"message": "internal server error",
		},
	})
}
