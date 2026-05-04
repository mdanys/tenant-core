package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	platformauth "github.com/acme/tenantcore/internal/platform/auth"
	"github.com/acme/tenantcore/internal/service"
)

type AuditHandler struct {
	audit *service.AuditService
}

func NewAuditHandler(audit *service.AuditService) *AuditHandler {
	return &AuditHandler{audit: audit}
}

func (h *AuditHandler) List(c *fiber.Ctx) error {
	actor := platformauth.MustActor(c.UserContext())
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	logs, err := h.audit.List(c.UserContext(), actor.OrganizationID, limit)
	if err != nil {
		return err
	}
	return ok(c, logs)
}
