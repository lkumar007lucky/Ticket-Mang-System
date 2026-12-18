package controllers

import (
	"employee-support-portal/middleware"
	"employee-support-portal/schemas"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
)

type TicketController struct{ svc *services.TicketService }

func NewTicketController(s *services.TicketService) *TicketController { return &TicketController{s} }

func listQuery(c *fiber.Ctx) schemas.ListQuery {
	return schemas.ListQuery{Status: c.Query("status"), Priority: c.Query("priority"), Category: c.Query("category"),
		AssignedTo: c.Query("assigned_to"), Search: c.Query("search"), Page: c.Query("page"), Limit: c.Query("limit"), Sort: c.Query("sort")}
}

func (h *TicketController) Create(c *fiber.Ctx) error {
	var req schemas.CreateTicketRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	t, err := h.svc.Create(c.UserContext(), middleware.CurrentUser(c), &req)
	if err != nil {
		return err
	}
	return utils.Created(c, t)
}

func (h *TicketController) My(c *fiber.Ctx) error {
	u := middleware.CurrentUser(c)
	f, err := schemas.BuildTicketFilter(listQuery(c), u.ID)
	if err != nil {
		return err
	}
	items, meta, err := h.svc.ListMine(c.UserContext(), u, f)
	if err != nil {
		return err
	}
	return utils.List(c, items, meta)
}

func (h *TicketController) Get(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	t, err := h.svc.Get(c.UserContext(), middleware.CurrentUser(c), id)
	if err != nil {
		return err
	}
	return utils.OK(c, t)
}

func (h *TicketController) Update(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	var req schemas.UpdateTicketRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	t, err := h.svc.Update(c.UserContext(), middleware.CurrentUser(c), id, &req)
	if err != nil {
		return err
	}
	return utils.OK(c, t)
}

func (h *TicketController) Cancel(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	var req schemas.CancelTicketRequest
	if len(c.Body()) > 0 {
		if err := utils.BindJSON(c, &req); err != nil {
			return err
		}
	}
	t, err := h.svc.Cancel(c.UserContext(), middleware.CurrentUser(c), id, req.Reason)
	if err != nil {
		return err
	}
	return utils.OK(c, t)
}

// ---- admin / staff ----

func (h *TicketController) AdminList(c *fiber.Ctx) error {
	u := middleware.CurrentUser(c)
	f, err := schemas.BuildTicketFilter(listQuery(c), u.ID)
	if err != nil {
		return err
	}
	items, meta, err := h.svc.ListAll(c.UserContext(), f)
	if err != nil {
		return err
	}
	return utils.List(c, items, meta)
}

func (h *TicketController) Assign(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	var req schemas.AssignRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	t, err := h.svc.Assign(c.UserContext(), middleware.CurrentUser(c), id, &req)
	if err != nil {
		return err
	}
	return utils.OK(c, t)
}

func (h *TicketController) Status(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	var req schemas.StatusRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	t, err := h.svc.ChangeStatus(c.UserContext(), middleware.CurrentUser(c), id, &req)
	if err != nil {
		return err
	}
	return utils.OK(c, t)
}

func (h *TicketController) Priority(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	var req schemas.PriorityRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return err
	}
	if err := req.Validate(); err != nil {
		return err
	}
	t, err := h.svc.ChangePriority(c.UserContext(), middleware.CurrentUser(c), id, &req)
	if err != nil {
		return err
	}
	return utils.OK(c, t)
}

// History is in the ticket controller (shares the ticket access rules).
func (h *TicketController) History(c *fiber.Ctx) error {
	id, err := utils.ParamID(c, "id")
	if err != nil {
		return err
	}
	items, err := h.svc.History(c.UserContext(), middleware.CurrentUser(c), id)
	if err != nil {
		return err
	}
	return utils.OK(c, items)
}
