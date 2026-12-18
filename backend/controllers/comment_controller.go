package controllers

import (
	"employee-support-portal/middleware"
	"employee-support-portal/schemas"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

type CommentController struct{ svc *services.TicketService }

func NewCommentController(s *services.TicketService) *CommentController { return &CommentController{s} }

func (h *CommentController) Create(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	var req schemas.CreateCommentRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	cm, err := h.svc.AddComment(c.UserContext(), middleware.CurrentUser(c), id, &req)
	if err != nil {
		return err
	}
	return utils.Created(c, cm)
}

func (h *CommentController) List(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	items, err := h.svc.ListComments(c.UserContext(), middleware.CurrentUser(c), id)
	if err != nil {
		return err
	}
	return utils.OK(c, items)
}
