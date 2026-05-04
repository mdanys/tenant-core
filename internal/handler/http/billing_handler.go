package http

import (
	"github.com/gofiber/fiber/v2"

	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/service"
)

type BillingHandler struct {
	billing *service.BillingService
}

func NewBillingHandler(billing *service.BillingService) *BillingHandler {
	return &BillingHandler{billing: billing}
}

func (h *BillingHandler) GetSubscription(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	subscription, err := h.billing.GetSubscription(c.UserContext(), actor.OrganizationID)
	if err != nil {
		return err
	}
	return ok(c, subscription)
}

func (h *BillingHandler) UpdateSubscription(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	var request struct {
		Plan  string `json:"plan"`
		Seats int    `json:"seats"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	subscription, err := h.billing.UpdateSubscription(c.UserContext(), actor, request.Plan, request.Seats)
	if err != nil {
		return err
	}
	return ok(c, subscription)
}
