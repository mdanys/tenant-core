package http

import (
	"github.com/gofiber/fiber/v2"

	"github.com/acme/tenantcore/internal/domain"
	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/service"
)

type UserHandler struct {
	users *service.UserService
}

func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) List(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	users, err := h.users.ListByOrganization(c.UserContext(), actor.OrganizationID)
	if err != nil {
		return err
	}
	return ok(c, users)
}

func (h *UserHandler) UpdateRole(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	var request struct {
		Role domain.Role `json:"role"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if err := h.users.UpdateRole(c.UserContext(), actor.OrganizationID, c.Params("userID"), request.Role); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
