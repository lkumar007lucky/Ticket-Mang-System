package controllers

import (
	"strings"

	"employee-support-portal/middleware"
	"employee-support-portal/models"
	"employee-support-portal/repositories"
	"employee-support-portal/schemas"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

type FeedbackController struct{ svc *services.FeedbackService }

func NewFeedbackController(s *services.FeedbackService) *FeedbackController {
	return &FeedbackController{s}
}

func (h *FeedbackController) Create(c *fiber.Ctx) error {
	var req schemas.CreateFeedbackRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	f, err := h.svc.Create(c.UserContext(), middleware.CurrentUser(c), &req)
	if err != nil {
		return err
	}
	return utils.Created(c, f)
}

func (h *FeedbackController) filter(c *fiber.Ctx) (repositories.FeedbackFilter, error) {
	f := repositories.FeedbackFilter{Type: strings.ToUpper(c.Query("type")), Status: strings.ToUpper(c.Query("status")),
		Search: strings.TrimSpace(c.Query("search"))}
	f.Page, f.Limit = utils.ParsePaging(c.Query("page"), c.Query("limit"))
	e := map[string]string{}
	if f.Type != "" && !models.In(f.Type, models.FeedbackTypes) {
		e["type"] = "type must be one of: " + strings.Join(models.FeedbackTypes, ", ")
	}
	if f.Status != "" && !models.In(f.Status, models.FeedbackStatuses) {
		e["status"] = "status must be one of: " + strings.Join(models.FeedbackStatuses, ", ")
	}
	if len(e) > 0 {
		return f, utils.Validation(e)
	}
	return f, nil
}

func (h *FeedbackController) My(c *fiber.Ctx) error {
	f, err := h.filter(c)
	if err != nil {
		return err
	}
	f.CreatedBy = &middleware.CurrentUser(c).ID
	items, meta, err := h.svc.List(c.UserContext(), f)
	if err != nil {
		return err
	}
	return utils.List(c, items, meta)
}

func (h *FeedbackController) AdminList(c *fiber.Ctx) error {
	f, err := h.filter(c)
	if err != nil {
		return err
	}
	items, meta, err := h.svc.List(c.UserContext(), f)
	if err != nil {
		return err
	}
	return utils.List(c, items, meta)
}

func (h *FeedbackController) AdminGet(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	f, err := h.svc.Get(c.UserContext(), id)
	if err != nil {
		return err
	}
	return utils.OK(c, f)
}

func (h *FeedbackController) AdminSetStatus(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	var req schemas.FeedbackStatusRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	f, err := h.svc.SetStatus(c.UserContext(), id, req.Status)
	if err != nil {
		return err
	}
	return utils.OK(c, f)
}
