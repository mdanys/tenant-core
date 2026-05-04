package http

import (
	"github.com/gofiber/fiber/v2"

	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/service"
)

type FeatureFlagHandler struct {
	flags *service.FeatureFlagService
}

func NewFeatureFlagHandler(flags *service.FeatureFlagService) *FeatureFlagHandler {
	return &FeatureFlagHandler{flags: flags}
}

func (h *FeatureFlagHandler) List(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	flags, err := h.flags.List(c.UserContext(), actor.OrganizationID)
	if err != nil {
		return err
	}
	return ok(c, flags)
}

func (h *FeatureFlagHandler) Upsert(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	var request struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if err := h.flags.Upsert(c.UserContext(), actor, c.Params("key"), request.Enabled); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
