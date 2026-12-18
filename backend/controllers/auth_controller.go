// Package controllers parses requests, calls services and renders responses. No business rules here.
package controllers

import (
	"employee-support-portal/middleware"
	"employee-support-portal/schemas"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct{ svc *services.AuthService }

func NewAuthController(s *services.AuthService) *AuthController { return &AuthController{s} }

func (h *AuthController) Login(c *fiber.Ctx) error {
	var req schemas.LoginRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	res, err := h.svc.Login(c.UserContext(), &req)
	if err != nil {
		return err
	}
	return utils.OK(c, res)
}

func (h *AuthController) Me(c *fiber.Ctx) error {
	return utils.OK(c, middleware.CurrentUser(c))
}

func (h *AuthController) ChangePassword(c *fiber.Ctx) error {
	var req schemas.ChangePasswordRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	if err := h.svc.ChangePassword(c.UserContext(), middleware.CurrentUser(c).ID, &req); err != nil {
		return err
	}
	return utils.OK(c, fiber.Map{"message": "Password updated"})
}
