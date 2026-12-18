package repositories

import (
	"context"
	"fmt"
	"strings"

	"employee-support-portal/database"
	"employee-support-portal/models"
	"employee-support-portal/schemas"

	"github.com/jackc/pgx/v5"
)

type TicketRepository struct{}

const ticketCols = `t.id, t.ticket_number, t.created_by, cu.name, t.category, t.subject, t.description,
	t.priority, t.status, t.assigned_to, au.name, t.created_at, t.updated_at, t.resolved_at`
const ticketFrom = ` FROM tickets t JOIN users cu ON cu.id=t.created_by LEFT JOIN users au ON au.id=t.assigned_to`

func scanTicket(row pgx.Row) (*models.Ticket, error) {
	var t models.Ticket
	err := row.Scan(&t.ID, &t.TicketNumber, &t.CreatedBy, &t.CreatedByName, &t.Category, &t.Subject, &t.Description,
		&t.Priority, &t.Status, &t.AssignedTo, &t.AssignedToName, &t.CreatedAt, &t.UpdatedAt, &t.ResolvedAt)
	return &t, err
}

func (TicketRepository) Create(ctx context.Context, q database.Querier, createdBy int64, category, subject, desc, priority string) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, `INSERT INTO tickets (created_by,category,subject,description,priority)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`, createdBy, category, subject, desc, priority).Scan(&id)
	return id, err
}

// GetByID with forUpdate=true locks the row (use inside a transaction before changing state).
func (TicketRepository) GetByID(ctx context.Context, q database.Querier, id int64, forUpdate bool) (*models.Ticket, error) {
	sql := `SELECT ` + ticketCols + ticketFrom + ` WHERE t.id=$1`
	if forUpdate {
		sql += ` FOR UPDATE OF t`
	}
	t, err := scanTicket(q.QueryRow(ctx, sql, id))
	return t, noRows(err)
}

func (TicketRepository) UpdateContent(ctx context.Context, q database.Querier, t *models.Ticket) error {
	_, err := q.Exec(ctx, `UPDATE tickets SET category=$1, subject=$2, description=$3, priority=$4, updated_at=now() WHERE id=$5`,
		t.Category, t.Subject, t.Description, t.Priority, t.ID)
	return err
}

func (TicketRepository) SetAssignment(ctx context.Context, q database.Querier, id, assignee int64, status string) error {
	_, err := q.Exec(ctx, `UPDATE tickets SET assigned_to=$1, status=$2, updated_at=now() WHERE id=$3`, assignee, status, id)
	return err
}

func (TicketRepository) SetStatus(ctx context.Context, q database.Querier, id int64, status string) error {
	// resolved_at is set on RESOLVED and cleared again if the ticket is re-opened (IN_PROGRESS).
	_, err := q.Exec(ctx, `UPDATE tickets SET status=$1::varchar,
		resolved_at = CASE WHEN $1::varchar = 'RESOLVED' THEN now() WHEN $1::varchar = 'IN_PROGRESS' THEN NULL ELSE resolved_at END,
		updated_at=now() WHERE id=$2`, status, id)
	return err
}

func (TicketRepository) SetPriority(ctx context.Context, q database.Querier, id int64, priority string) error {
	_, err := q.Exec(ctx, `UPDATE tickets SET priority=$1, updated_at=now() WHERE id=$2`, priority, id)
	return err
}

// Touch bumps updated_at (e.g. when a comment is added).
func (TicketRepository) Touch(ctx context.Context, q database.Querier, id int64) error {
	_, err := q.Exec(ctx, `UPDATE tickets SET updated_at=now() WHERE id=$1`, id)
	return err
}

var sortExpr = map[string]string{
	"created_at":    "t.created_at",
	"updated_at":    "t.updated_at",
	"status":        "t.status",
	"ticket_number": "t.ticket_number",
	"priority":      "CASE t.priority WHEN 'CRITICAL' THEN 4 WHEN 'HIGH' THEN 3 WHEN 'MEDIUM' THEN 2 ELSE 1 END",
}

// List implements the single filterable/sortable/paginated ticket listing used by both employee and admin views.
func (TicketRepository) List(ctx context.Context, q database.Querier, f *schemas.TicketFilter) ([]models.Ticket, int, error) {
	where, args := []string{"TRUE"}, []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	if len(f.Statuses) > 0 {
		add(`t.status = ANY(?)`, f.Statuses)
	}
	if len(f.Priorities) > 0 {
		add(`t.priority = ANY(?)`, f.Priorities)
	}
	if len(f.Categories) > 0 {
		add(`t.category = ANY(?)`, f.Categories)
	}
	if f.CreatedBy != nil {
		add(`t.created_by = ?`, *f.CreatedBy)
	}
	if f.AssignedTo != nil {
		add(`t.assigned_to = ?`, *f.AssignedTo)
	}
	if f.Unassigned {
		where = append(where, `t.assigned_to IS NULL`)
	}
	if f.Search != "" {
		add(`(t.subject ILIKE ? OR t.description ILIKE ? OR t.ticket_number ILIKE ? OR cu.name ILIKE ?)`, "%"+EscapeLike(f.Search)+"%")
	}
	w := strings.Join(where, " AND ")
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*)`+ticketFrom+` WHERE `+w, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	dir := "ASC"
	if f.SortDesc {
		dir = "DESC"
	}
	args = append(args, f.Limit, (f.Page-1)*f.Limit)
	rows, err := q.Query(ctx, `SELECT `+ticketCols+ticketFrom+` WHERE `+w+
		fmt.Sprintf(` ORDER BY %s %s, t.id DESC LIMIT $%d OFFSET $%d`, sortExpr[f.SortField], dir, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []models.Ticket{}
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *t)
	}
	return out, total, rows.Err()
}
