package middleware

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func Recovery() fiber.Handler {
	return func(c *fiber.Ctx) (err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = fiber.NewError(fiber.StatusInternalServerError, fmt.Sprintf("panic recovered: %v", recovered))
			}
		}()
		return c.Next()
	}
}
