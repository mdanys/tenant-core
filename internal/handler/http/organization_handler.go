package http

import (
	"github.com/gofiber/fiber/v2"

	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/service"
)

type OrganizationHandler struct {
	organizations *service.OrganizationService
}

func NewOrganizationHandler(organizations *service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{organizations: organizations}
}

func (h *OrganizationHandler) GetCurrent(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	organization, err := h.organizations.GetCurrent(c.UserContext(), actor.OrganizationID)
	if err != nil {
		return err
	}
	return ok(c, organization)
}

func (h *OrganizationHandler) UpdateCurrent(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	var request struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	organization, err := h.organizations.UpdateCurrent(c.UserContext(), actor.OrganizationID, request.Name, request.Status)
	if err != nil {
		return err
	}
	return ok(c, organization)
}
