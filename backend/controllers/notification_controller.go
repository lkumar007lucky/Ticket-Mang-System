package controllers

import (
	"strconv"

	"employee-support-portal/middleware"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

type NotificationController struct{ svc *services.NotificationService }

func NewNotificationController(s *services.NotificationService) *NotificationController {
	return &NotificationController{s}
}

func (h *NotificationController) List(c *fiber.Ctx) error {
	page, limit := utils.ParsePaging(c.Query("page"), c.Query("limit"))
	unread := c.Query("unread") == "true"
	items, meta, err := h.svc.List(c.UserContext(), middleware.CurrentUser(c).ID, unread, page, limit)
	if err != nil {
		return err
	}
	return utils.List(c, items, meta)
}

func (h *NotificationController) MarkRead(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return utils.BadRequest("Invalid id")
	}
	if err := h.svc.MarkRead(c.UserContext(), middleware.CurrentUser(c).ID, id); err != nil {
		return err
	}
	return utils.OK(c, fiber.Map{"message": "Marked as read"})
}

func (h *NotificationController) MarkAllRead(c *fiber.Ctx) error {
	if err := h.svc.MarkAllRead(c.UserContext(), middleware.CurrentUser(c).ID); err != nil {
		return err
	}
	return utils.OK(c, fiber.Map{"message": "All notifications marked as read"})
}
