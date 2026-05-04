package http

import (
	"github.com/gofiber/fiber/v2"

	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/service"
)

type InvitationHandler struct {
	invitations *service.InvitationService
}

func NewInvitationHandler(invitations *service.InvitationService) *InvitationHandler {
	return &InvitationHandler{invitations: invitations}
}

func (h *InvitationHandler) Create(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	var request service.CreateInvitationRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	invitation, rawToken, err := h.invitations.Create(c.UserContext(), actor, request)
	if err != nil {
		return err
	}

	return created(c, fiber.Map{
		"invitation":  invitation,
		"debug_token": rawToken,
	})
}

func (h *InvitationHandler) Accept(c *fiber.Ctx) error {
	var request service.AcceptInvitationRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if err := h.invitations.Accept(c.UserContext(), request); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}
