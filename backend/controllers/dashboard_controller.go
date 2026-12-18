package controllers

import (
	"strconv"

	"employee-support-portal/middleware"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

type DashboardController struct{ svc *services.DashboardService }

func NewDashboardController(s *services.DashboardService) *DashboardController {
	return &DashboardController{s}
}

func (h *DashboardController) Employee(c *fiber.Ctx) error {
	d, err := h.svc.Employee(c.UserContext(), middleware.CurrentUser(c))
	if err != nil {
		return err
	}
	return utils.OK(c, d)
}

func (h *DashboardController) Admin(c *fiber.Ctx) error {
	d, err := h.svc.Admin(c.UserContext(), middleware.CurrentUser(c))
	if err != nil {
		return err
	}
	return utils.OK(c, d)
}

func (h *DashboardController) TicketStats(c *fiber.Ctx) error {
	days, _ := strconv.Atoi(c.Query("days", "30"))
	d, err := h.svc.TicketStats(c.UserContext(), days)
	if err != nil {
		return err
	}
	return utils.OK(c, d)
}
