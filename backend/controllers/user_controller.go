package controllers

import (
	"strconv"
	"strings"

	"employee-support-portal/middleware"
	"employee-support-portal/models"
	"employee-support-portal/repositories"
	"employee-support-portal/schemas"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

type UserController struct{ svc *services.UserService }

func NewUserController(s *services.UserService) *UserController { return &UserController{s} }

func (h *UserController) Profile(c *fiber.Ctx) error {
	u, err := h.svc.Get(c.UserContext(), middleware.CurrentUser(c).ID)
	if err != nil {
		return err
	}
	return utils.OK(c, u)
}

func (h *UserController) UpdateProfile(c *fiber.Ctx) error {
	var req schemas.UpdateProfileRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	u, err := h.svc.UpdateProfile(c.UserContext(), middleware.CurrentUser(c).ID, &req)
	if err != nil {
		return err
	}
	return utils.OK(c, u)
}

func (h *UserController) Departments(c *fiber.Ctx) error {
	d, err := h.svc.Departments(c.UserContext())
	if err != nil {
		return err
	}
	return utils.OK(c, d)
}

// Assignees lists active SUPPORT/ADMIN users (used by assign dropdowns; staff only).
func (h *UserController) Assignees(c *fiber.Ctx) error {
	u, err := h.svc.Assignees(c.UserContext())
	if err != nil {
		return err
	}
	return utils.OK(c, u)
}

func (h *UserController) AdminList(c *fiber.Ctx) error {
	f := repositories.UserFilter{Search: strings.TrimSpace(c.Query("search")), Role: strings.ToUpper(c.Query("role"))}
	f.Page, f.Limit = utils.ParsePaging(c.Query("page"), c.Query("limit"))
	e := map[string]string{}
	if f.Role != "" && !models.In(f.Role, models.Roles) {
		e["role"] = "role must be one of: EMPLOYEE, SUPPORT, ADMIN"
	}
	if v := c.Query("department_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			e["department_id"] = "department_id must be a number"
		} else {
			f.DepartmentID = &id
		}
	}
	if v := c.Query("is_active"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			e["is_active"] = "is_active must be true or false"
		} else {
			f.IsActive = &b
		}
	}
	if len(e) > 0 {
		return utils.Validation(e)
	}
	users, meta, err := h.svc.List(c.UserContext(), f)
	if err != nil {
		return err
	}
	return utils.List(c, users, meta)
}

func (h *UserController) AdminGet(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	u, err := h.svc.Get(c.UserContext(), id)
	if err != nil {
		return err
	}
	return utils.OK(c, u)
}

func (h *UserController) AdminCreate(c *fiber.Ctx) error {
	var req schemas.CreateUserRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	u, err := h.svc.Create(c.UserContext(), &req)
	if err != nil {
		return err
	}
	return utils.Created(c, u)
}

func (h *UserController) AdminUpdate(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	var req schemas.AdminUpdateUserRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	u, err := h.svc.AdminUpdate(c.UserContext(), middleware.CurrentUser(c), id, &req)
	if err != nil {
		return err
	}
	return utils.OK(c, u)
}
