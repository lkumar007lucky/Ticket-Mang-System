package controllers

import (
	"fmt"
	"os"

	"employee-support-portal/middleware"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

type AttachmentController struct{ svc *services.AttachmentService }

func NewAttachmentController(s *services.AttachmentService) *AttachmentController {
	return &AttachmentController{s}
}

func (h *AttachmentController) Upload(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	fh, err := c.FormFile("file")
	if err != nil {
		return utils.Validation(map[string]string{"file": "multipart form field 'file' is required"})
	}
	a, err := h.svc.Save(c.UserContext(), middleware.CurrentUser(c), id, fh)
	if err != nil {
		return err
	}
	return utils.Created(c, a)
}

func (h *AttachmentController) List(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	items, err := h.svc.List(c.UserContext(), middleware.CurrentUser(c), id)
	if err != nil {
		return err
	}
	return utils.OK(c, items)
}

func (h *AttachmentController) Download(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	aid, err := utils.ParamID(c, "attachmentId")
	if err != nil {
		return err
	}
	a, path, err := h.svc.Open(c.UserContext(), middleware.CurrentUser(c), id, aid)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err != nil {
		return utils.NotFound("Attachment file")
	}
	c.Set("Content-Type", a.ContentType)
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", a.FileName))
	c.Set("X-Content-Type-Options", "nosniff")
	return c.SendFile(path, false)
}
