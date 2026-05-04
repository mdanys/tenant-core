package http

import (
	"github.com/gofiber/fiber/v2"

	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/service"
)

type WebhookHandler struct {
	webhooks *service.WebhookService
}

func NewWebhookHandler(webhooks *service.WebhookService) *WebhookHandler {
	return &WebhookHandler{webhooks: webhooks}
}

func (h *WebhookHandler) List(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	endpoints, err := h.webhooks.List(c.UserContext(), actor.OrganizationID)
	if err != nil {
		return err
	}
	return ok(c, endpoints)
}

func (h *WebhookHandler) Create(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	var request struct {
		URL    string   `json:"url"`
		Events []string `json:"events"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	endpoint, err := h.webhooks.Create(c.UserContext(), actor, request.URL, request.Events)
	if err != nil {
		return err
	}
	return created(c, endpoint)
}
