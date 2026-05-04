package http

import (
	"github.com/gofiber/fiber/v2"

	"github.com/acme/tenantcore/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) RegisterOwner(c *fiber.Ctx) error {
	var request service.RegisterOwnerRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	response, err := h.auth.RegisterOwner(c.UserContext(), request)
	if err != nil {
		return err
	}

	return created(c, response)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var request service.LoginRequest
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	response, err := h.auth.Login(c.UserContext(), request)
	if err != nil {
		return err
	}

	return ok(c, response)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var request struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	response, err := h.auth.Refresh(c.UserContext(), request.RefreshToken)
	if err != nil {
		return err
	}

	return ok(c, response)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var request struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if err := h.auth.Logout(c.UserContext(), request.RefreshToken); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}
