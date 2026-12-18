package services

import (
	"context"
	"fmt"

	"employee-support-portal/models"
	"employee-support-portal/repositories"
	"employee-support-portal/schemas"
	"employee-support-portal/utils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TicketService struct {
	pool     *pgxpool.Pool
	users    repositories.UserRepository
	tickets  repositories.TicketRepository
	comments repositories.CommentRepository
	history  repositories.HistoryRepository
	notif    repositories.NotificationRepository
}

// load returns the ticket if the actor may see it. Employees get 404 for other people's tickets
// (so ticket existence is not revealed).
func (s *TicketService) load(ctx context.Context, q pgx.Tx, actor *models.User, id int64, lock bool) (*models.Ticket, error) {
	t, err := s.tickets.GetByID(ctx, q, id, lock)
	if err != nil {
		return nil, repositories.MapNotFound(err, "Ticket")
	}
	if !actor.IsStaff() && t.CreatedBy != actor.ID {
		return nil, utils.NotFound("Ticket")
	}
	return t, nil
}

func (s *TicketService) Get(ctx context.Context, actor *models.User, id int64) (*models.Ticket, error) {
	t, err := s.tickets.GetByID(ctx, s.pool, id, false)
	if err != nil {
		return nil, repositories.MapNotFound(err, "Ticket")
	}
	if !actor.IsStaff() && t.CreatedBy != actor.ID {
		return nil, utils.NotFound("Ticket")
	}
	return t, nil
}

func (s *TicketService) Create(ctx context.Context, actor *models.User, req *schemas.CreateTicketRequest) (*models.Ticket, error) {
	var id int64
	err := withTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if id, err = s.tickets.Create(ctx, tx, actor.ID, req.Category, req.Subject, req.Description, req.Priority); err != nil {
			return err
		}
		return s.history.Add(ctx, tx, repositories.HistoryEntry{TicketID: id, ChangedBy: actor.ID, Action: "CREATED",
			NewStatus: repositories.Str("OPEN")})
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, actor, id)
}

// ListMine is the employee's own list (same filters as admin, forced to created_by = actor).
func (s *TicketService) ListMine(ctx context.Context, actor *models.User, f *schemas.TicketFilter) ([]models.Ticket, utils.Meta, error) {
	f.CreatedBy = &actor.ID
	return s.list(ctx, f)
}

func (s *TicketService) ListAll(ctx context.Context, f *schemas.TicketFilter) ([]models.Ticket, utils.Meta, error) {
	return s.list(ctx, f)
}

func (s *TicketService) list(ctx context.Context, f *schemas.TicketFilter) ([]models.Ticket, utils.Meta, error) {
	items, total, err := s.tickets.List(ctx, s.pool, f)
	return items, utils.NewMeta(f.Page, f.Limit, total), err
}

// Update lets the requester edit content, only while the ticket is OPEN.
func (s *TicketService) Update(ctx context.Context, actor *models.User, id int64, req *schemas.UpdateTicketRequest) (*models.Ticket, error) {
	err := withTx(ctx, s.pool, func(tx pgx.Tx) error {
		t, err := s.load(ctx, tx, actor, id, true)
		if err != nil {
			return err
		}
		if t.CreatedBy != actor.ID {
			return utils.Forbidden("Only the requester can edit a ticket")
		}
		if !models.CanEmployeeEdit(t.Status) {
			return utils.Conflict("A ticket can only be edited while it is OPEN")
		}
		var changed []string
		if req.Category != nil && *req.Category != t.Category {
			t.Category = *req.Category
			changed = append(changed, "category")
		}
		if req.Subject != nil && *req.Subject != t.Subject {
			t.Subject = *req.Subject
			changed = append(changed, "subject")
		}
		if req.Description != nil && *req.Description != t.Description {
			t.Description = *req.Description
			changed = append(changed, "description")
		}
		if req.Priority != nil && *req.Priority != t.Priority {
			t.Priority = *req.Priority
			changed = append(changed, "priority")
		}
		if len(changed) == 0 {
			return nil
		}
		if err := s.tickets.UpdateContent(ctx, tx, t); err != nil {
			return err
		}
		return s.history.Add(ctx, tx, repositories.HistoryEntry{TicketID: id, ChangedBy: actor.ID, Action: "UPDATED",
			Note: repositories.Str("Edited: " + join(changed))})
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, actor, id)
}

func join(s []string) string {
	out := ""
	for i, v := range s {
		if i > 0 {
			out += ", "
		}
		out += v
	}
	return out
}

// Cancel lets the requester withdraw their own ticket while it is OPEN or ASSIGNED.
func (s *TicketService) Cancel(ctx context.Context, actor *models.User, id int64, reason string) (*models.Ticket, error) {
	err := withTx(ctx, s.pool, func(tx pgx.Tx) error {
		t, err := s.load(ctx, tx, actor, id, true)
		if err != nil {
			return err
		}
		if t.CreatedBy != actor.ID {
			return utils.Forbidden("Only the requester can cancel their ticket (staff: use the status endpoint)")
		}
		if !models.CanEmployeeCancel(t.Status) {
			return utils.Conflict(fmt.Sprintf("A %s ticket can no longer be cancelled", t.Status))
		}
		if err := s.tickets.SetStatus(ctx, tx, id, "CANCELLED"); err != nil {
			return err
		}
		if err := s.history.Add(ctx, tx, repositories.HistoryEntry{TicketID: id, ChangedBy: actor.ID, Action: "CANCELLED",
			OldStatus: &t.Status, NewStatus: repositories.Str("CANCELLED"), Note: repositories.Str(reason)}); err != nil {
			return err
		}
		if t.AssignedTo != nil {
			return s.notify(ctx, tx, *t.AssignedTo, t, "TICKET_CANCELLED", fmt.Sprintf("%s was cancelled by the requester", t.TicketNumber))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, actor, id)
}

func (s *TicketService) notify(ctx context.Context, tx pgx.Tx, userID int64, t *models.Ticket, typ, msg string) error {
	return s.notif.Create(ctx, tx, userID, &t.ID, typ, msg)
}

// Assign (re)assigns a ticket to an active SUPPORT/ADMIN user. An OPEN ticket moves to ASSIGNED.
func (s *TicketService) Assign(ctx context.Context, actor *models.User, id int64, req *schemas.AssignRequest) (*models.Ticket, error) {
	err := withTx(ctx, s.pool, func(tx pgx.Tx) error {
		t, err := s.load(ctx, tx, actor, id, true)
		if err != nil {
			return err
		}
		if t.Status != "OPEN" && t.Status != "ASSIGNED" && t.Status != "IN_PROGRESS" {
			return utils.Conflict(fmt.Sprintf("A %s ticket cannot be assigned", t.Status))
		}
		a, err := s.users.GetByID(ctx, tx, req.AssignedTo)
		if err != nil {
			return utils.Validation(map[string]string{"assigned_to": "user does not exist"})
		}
		if !a.IsActive || !models.CanBeAssignee(a.Role) {
			return utils.Validation(map[string]string{"assigned_to": "user must be an active SUPPORT or ADMIN user"})
		}
		if t.AssignedTo != nil && *t.AssignedTo == a.ID {
			return utils.Conflict("Ticket is already assigned to this user")
		}
		newStatus := t.Status
		if t.Status == "OPEN" {
			if !models.CanTransition("OPEN", "ASSIGNED") {
				return utils.Conflict("Invalid transition")
			}
			newStatus = "ASSIGNED"
		}
		if err := s.tickets.SetAssignment(ctx, tx, id, a.ID, newStatus); err != nil {
			return err
		}
		var oldName *string
		if t.AssignedToName != nil {
			oldName = t.AssignedToName
		}
		if err := s.history.Add(ctx, tx, repositories.HistoryEntry{TicketID: id, ChangedBy: actor.ID, Action: "ASSIGNED",
			OldValue: oldName, NewValue: &a.Name, Note: repositories.Str(req.Note)}); err != nil {
			return err
		}
		if newStatus != t.Status {
			if err := s.history.Add(ctx, tx, repositories.HistoryEntry{TicketID: id, ChangedBy: actor.ID, Action: "STATUS_CHANGE",
				OldStatus: &t.Status, NewStatus: &newStatus}); err != nil {
				return err
			}
		}
		if a.ID != actor.ID {
			if err := s.notify(ctx, tx, a.ID, t, "TICKET_ASSIGNED", fmt.Sprintf("%s was assigned to you: %s", t.TicketNumber, t.Subject)); err != nil {
				return err
			}
		}
		if t.CreatedBy != actor.ID {
			return s.notify(ctx, tx, t.CreatedBy, t, "TICKET_ASSIGNED", fmt.Sprintf("%s has been assigned to %s", t.TicketNumber, a.Name))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, actor, id)
}

// ChangeStatus applies a workflow transition. ASSIGNED is reached via Assign only.
func (s *TicketService) ChangeStatus(ctx context.Context, actor *models.User, id int64, req *schemas.StatusRequest) (*models.Ticket, error) {
	err := withTx(ctx, s.pool, func(tx pgx.Tx) error {
		t, err := s.load(ctx, tx, actor, id, true)
		if err != nil {
			return err
		}
		if !models.CanChangeStatus(actor.ID, actor.Role, t.AssignedTo) {
			return utils.Forbidden("Only an admin or the assigned support user can change this ticket's status")
		}
		if req.Status == "ASSIGNED" {
			return utils.Conflict("Use the assign endpoint to assign a ticket")
		}
		if !models.CanTransition(t.Status, req.Status) {
			return utils.Conflict(fmt.Sprintf("Cannot move a ticket from %s to %s (allowed: %s)",
				t.Status, req.Status, join(models.AllowedTransitions(t.Status))))
		}
		if err := s.tickets.SetStatus(ctx, tx, id, req.Status); err != nil {
			return err
		}
		action := "STATUS_CHANGE"
		if req.Status == "CANCELLED" {
			action = "CANCELLED"
		}
		if err := s.history.Add(ctx, tx, repositories.HistoryEntry{TicketID: id, ChangedBy: actor.ID, Action: action,
			OldStatus: &t.Status, NewStatus: &req.Status, Note: repositories.Str(req.Note)}); err != nil {
			return err
		}
		if t.CreatedBy != actor.ID {
			return s.notify(ctx, tx, t.CreatedBy, t, "STATUS_CHANGED", fmt.Sprintf("%s moved from %s to %s", t.TicketNumber, t.Status, req.Status))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, actor, id)
}

func (s *TicketService) ChangePriority(ctx context.Context, actor *models.User, id int64, req *schemas.PriorityRequest) (*models.Ticket, error) {
	err := withTx(ctx, s.pool, func(tx pgx.Tx) error {
		t, err := s.load(ctx, tx, actor, id, true)
		if err != nil {
			return err
		}
		if t.Status == "CLOSED" || t.Status == "CANCELLED" {
			return utils.Conflict(fmt.Sprintf("Priority of a %s ticket cannot be changed", t.Status))
		}
		if t.Priority == req.Priority {
			return utils.Conflict("Ticket already has this priority")
		}
		if err := s.tickets.SetPriority(ctx, tx, id, req.Priority); err != nil {
			return err
		}
		if err := s.history.Add(ctx, tx, repositories.HistoryEntry{TicketID: id, ChangedBy: actor.ID, Action: "PRIORITY_CHANGE",
			OldValue: &t.Priority, NewValue: &req.Priority, Note: repositories.Str(req.Note)}); err != nil {
			return err
		}
		if t.CreatedBy != actor.ID {
			return s.notify(ctx, tx, t.CreatedBy, t, "PRIORITY_CHANGED", fmt.Sprintf("%s priority changed to %s", t.TicketNumber, req.Priority))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, actor, id)
}

// ---- comments & history ----

func (s *TicketService) AddComment(ctx context.Context, actor *models.User, ticketID int64, req *schemas.CreateCommentRequest) (*models.Comment, error) {
	if req.IsInternal && !actor.IsStaff() {
		return nil, utils.Forbidden("Only staff can add internal notes")
	}
	var cid int64
	err := withTx(ctx, s.pool, func(tx pgx.Tx) error {
		t, err := s.load(ctx, tx, actor, ticketID, true)
		if err != nil {
			return err
		}
		if t.Status == "CLOSED" || t.Status == "CANCELLED" {
			return utils.Conflict(fmt.Sprintf("Comments are disabled on %s tickets", t.Status))
		}
		if cid, err = s.comments.Create(ctx, tx, ticketID, actor.ID, req.Comment, req.IsInternal); err != nil {
			return err
		}
		if err := s.tickets.Touch(ctx, tx, ticketID); err != nil {
			return err
		}
		if req.IsInternal {
			return nil
		}
		msg := fmt.Sprintf("%s commented on %s", actor.Name, t.TicketNumber)
		if actor.ID != t.CreatedBy {
			return s.notify(ctx, tx, t.CreatedBy, t, "NEW_COMMENT", msg)
		}
		if t.AssignedTo != nil {
			return s.notify(ctx, tx, *t.AssignedTo, t, "NEW_COMMENT", msg)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	c, err := s.comments.GetByID(ctx, s.pool, cid)
	return c, err
}

func (s *TicketService) ListComments(ctx context.Context, actor *models.User, ticketID int64) ([]models.Comment, error) {
	if _, err := s.Get(ctx, actor, ticketID); err != nil {
		return nil, err
	}
	return s.comments.ListByTicket(ctx, s.pool, ticketID, actor.IsStaff())
}

func (s *TicketService) History(ctx context.Context, actor *models.User, ticketID int64) ([]models.History, error) {
	if _, err := s.Get(ctx, actor, ticketID); err != nil {
		return nil, err
	}
	return s.history.ListByTicket(ctx, s.pool, ticketID)
}
