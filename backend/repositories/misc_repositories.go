package repositories

import (
	"context"
	"fmt"
	"strings"

	"employee-support-portal/database"
	"employee-support-portal/models"

	"github.com/jackc/pgx/v5"
)

// ---------- comments ----------

type CommentRepository struct{}

func (CommentRepository) Create(ctx context.Context, q database.Querier, ticketID, userID int64, text string, internal bool) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, `INSERT INTO comments (ticket_id,user_id,comment,is_internal) VALUES ($1,$2,$3,$4) RETURNING id`,
		ticketID, userID, text, internal).Scan(&id)
	return id, err
}

func (CommentRepository) ListByTicket(ctx context.Context, q database.Querier, ticketID int64, includeInternal bool) ([]models.Comment, error) {
	rows, err := q.Query(ctx, `SELECT c.id,c.ticket_id,c.user_id,u.name,u.role,c.comment,c.is_internal,c.created_at
		FROM comments c JOIN users u ON u.id=c.user_id
		WHERE c.ticket_id=$1 AND ($2 OR NOT c.is_internal) ORDER BY c.created_at, c.id`, ticketID, includeInternal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Comment{}
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.TicketID, &c.UserID, &c.UserName, &c.UserRole, &c.Comment, &c.IsInternal, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r CommentRepository) GetByID(ctx context.Context, q database.Querier, id int64) (*models.Comment, error) {
	var c models.Comment
	err := q.QueryRow(ctx, `SELECT c.id,c.ticket_id,c.user_id,u.name,u.role,c.comment,c.is_internal,c.created_at
		FROM comments c JOIN users u ON u.id=c.user_id WHERE c.id=$1`, id).
		Scan(&c.ID, &c.TicketID, &c.UserID, &c.UserName, &c.UserRole, &c.Comment, &c.IsInternal, &c.CreatedAt)
	return &c, noRows(err)
}

// ---------- history ----------

type HistoryRepository struct{}

type HistoryEntry struct {
	TicketID, ChangedBy      int64
	Action                   string
	OldStatus, NewStatus     *string
	OldValue, NewValue, Note *string
}

func sp(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Str converts a string to *string, mapping "" to nil.
func Str(s string) *string { return sp(s) }

func (HistoryRepository) Add(ctx context.Context, q database.Querier, h HistoryEntry) error {
	_, err := q.Exec(ctx, `INSERT INTO ticket_history (ticket_id,changed_by,action,old_status,new_status,old_value,new_value,note)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, h.TicketID, h.ChangedBy, h.Action, h.OldStatus, h.NewStatus, h.OldValue, h.NewValue, h.Note)
	return err
}

func (HistoryRepository) ListByTicket(ctx context.Context, q database.Querier, ticketID int64) ([]models.History, error) {
	rows, err := q.Query(ctx, `SELECT h.id,h.ticket_id,h.changed_by,u.name,h.action,h.old_status,h.new_status,h.old_value,h.new_value,h.note,h.created_at
		FROM ticket_history h JOIN users u ON u.id=h.changed_by WHERE h.ticket_id=$1 ORDER BY h.created_at, h.id`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.History{}
	for rows.Next() {
		var h models.History
		if err := rows.Scan(&h.ID, &h.TicketID, &h.ChangedBy, &h.ChangedByName, &h.Action, &h.OldStatus, &h.NewStatus,
			&h.OldValue, &h.NewValue, &h.Note, &h.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// ---------- feedback ----------

type FeedbackRepository struct{}

const fbCols = `f.id,f.created_by,u.name,f.type,f.subject,f.message,f.status,f.created_at,f.updated_at`

func scanFB(row pgx.Row) (*models.Feedback, error) {
	var f models.Feedback
	err := row.Scan(&f.ID, &f.CreatedBy, &f.CreatedByName, &f.Type, &f.Subject, &f.Message, &f.Status, &f.CreatedAt, &f.UpdatedAt)
	return &f, err
}

func (FeedbackRepository) Create(ctx context.Context, q database.Querier, userID int64, typ, subject, msg string) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, `INSERT INTO feedback (created_by,type,subject,message) VALUES ($1,$2,$3,$4) RETURNING id`,
		userID, typ, subject, msg).Scan(&id)
	return id, err
}

func (FeedbackRepository) GetByID(ctx context.Context, q database.Querier, id int64) (*models.Feedback, error) {
	f, err := scanFB(q.QueryRow(ctx, `SELECT `+fbCols+` FROM feedback f JOIN users u ON u.id=f.created_by WHERE f.id=$1`, id))
	return f, noRows(err)
}

func (FeedbackRepository) SetStatus(ctx context.Context, q database.Querier, id int64, status string) error {
	_, err := q.Exec(ctx, `UPDATE feedback SET status=$1, updated_at=now() WHERE id=$2`, status, id)
	return err
}

type FeedbackFilter struct {
	CreatedBy    *int64
	Type, Status string
	Search       string
	Page, Limit  int
}

func (FeedbackRepository) List(ctx context.Context, q database.Querier, fl FeedbackFilter) ([]models.Feedback, int, error) {
	where, args := []string{"TRUE"}, []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	if fl.CreatedBy != nil {
		add(`f.created_by=?`, *fl.CreatedBy)
	}
	if fl.Type != "" {
		add(`f.type=?`, fl.Type)
	}
	if fl.Status != "" {
		add(`f.status=?`, fl.Status)
	}
	if fl.Search != "" {
		add(`(f.subject ILIKE ? OR f.message ILIKE ? OR u.name ILIKE ?)`, "%"+EscapeLike(fl.Search)+"%")
	}
	w := strings.Join(where, " AND ")
	var total int
	from := ` FROM feedback f JOIN users u ON u.id=f.created_by WHERE ` + w
	if err := q.QueryRow(ctx, `SELECT count(*)`+from, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, fl.Limit, (fl.Page-1)*fl.Limit)
	rows, err := q.Query(ctx, `SELECT `+fbCols+from+fmt.Sprintf(` ORDER BY f.created_at DESC, f.id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []models.Feedback{}
	for rows.Next() {
		f, err := scanFB(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *f)
	}
	return out, total, rows.Err()
}

// ---------- attachments ----------

type AttachmentRepository struct{}

const attCols = `a.id,a.ticket_id,a.uploaded_by,u.name,a.file_name,a.stored_name,a.content_type,a.size_bytes,a.created_at`

func scanAtt(row pgx.Row) (*models.Attachment, error) {
	var a models.Attachment
	err := row.Scan(&a.ID, &a.TicketID, &a.UploadedBy, &a.UploadedName, &a.FileName, &a.StoredName, &a.ContentType, &a.SizeBytes, &a.CreatedAt)
	return &a, err
}

func (AttachmentRepository) Create(ctx context.Context, q database.Querier, a *models.Attachment) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, `INSERT INTO attachments (ticket_id,uploaded_by,file_name,stored_name,content_type,size_bytes)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, a.TicketID, a.UploadedBy, a.FileName, a.StoredName, a.ContentType, a.SizeBytes).Scan(&id)
	return id, err
}

func (AttachmentRepository) Get(ctx context.Context, q database.Querier, ticketID, id int64) (*models.Attachment, error) {
	a, err := scanAtt(q.QueryRow(ctx, `SELECT `+attCols+` FROM attachments a JOIN users u ON u.id=a.uploaded_by
		WHERE a.id=$1 AND a.ticket_id=$2`, id, ticketID))
	return a, noRows(err)
}

func (AttachmentRepository) Count(ctx context.Context, q database.Querier, ticketID int64) (int, error) {
	var n int
	err := q.QueryRow(ctx, `SELECT count(*) FROM attachments WHERE ticket_id=$1`, ticketID).Scan(&n)
	return n, err
}

func (AttachmentRepository) ListByTicket(ctx context.Context, q database.Querier, ticketID int64) ([]models.Attachment, error) {
	rows, err := q.Query(ctx, `SELECT `+attCols+` FROM attachments a JOIN users u ON u.id=a.uploaded_by
		WHERE a.ticket_id=$1 ORDER BY a.created_at, a.id`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Attachment{}
	for rows.Next() {
		a, err := scanAtt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

// ---------- notifications ----------

type NotificationRepository struct{}

func (NotificationRepository) Create(ctx context.Context, q database.Querier, userID int64, ticketID *int64, typ, msg string) error {
	_, err := q.Exec(ctx, `INSERT INTO notifications (user_id,ticket_id,type,message) VALUES ($1,$2,$3,$4)`, userID, ticketID, typ, msg)
	return err
}

func (NotificationRepository) List(ctx context.Context, q database.Querier, userID int64, unreadOnly bool, page, limit int) ([]models.Notification, int, int, error) {
	var total, unread int
	if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE $2 = FALSE OR NOT is_read), count(*) FILTER (WHERE NOT is_read)
		FROM notifications WHERE user_id=$1`, userID, unreadOnly).Scan(&total, &unread); err != nil {
		return nil, 0, 0, err
	}
	rows, err := q.Query(ctx, `SELECT id,user_id,ticket_id,type,message,is_read,created_at FROM notifications
		WHERE user_id=$1 AND ($2 = FALSE OR NOT is_read) ORDER BY created_at DESC, id DESC LIMIT $3 OFFSET $4`,
		userID, unreadOnly, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()
	out := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.TicketID, &n.Type, &n.Message, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, 0, 0, err
		}
		out = append(out, n)
	}
	return out, total, unread, rows.Err()
}

func (NotificationRepository) MarkRead(ctx context.Context, q database.Querier, userID, id int64) (bool, error) {
	tag, err := q.Exec(ctx, `UPDATE notifications SET is_read=TRUE WHERE id=$1 AND user_id=$2`, id, userID)
	return tag.RowsAffected() > 0, err
}

func (NotificationRepository) MarkAllRead(ctx context.Context, q database.Querier, userID int64) error {
	_, err := q.Exec(ctx, `UPDATE notifications SET is_read=TRUE WHERE user_id=$1 AND NOT is_read`, userID)
	return err
}
