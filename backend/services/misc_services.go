package services

import (
	"context"
	"time"

	"employee-support-portal/models"
	"employee-support-portal/repositories"
	"employee-support-portal/schemas"
	"employee-support-portal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------- feedback ----------

type FeedbackService struct {
	pool *pgxpool.Pool
	repo repositories.FeedbackRepository
}

func (s *FeedbackService) Create(ctx context.Context, actor *models.User, req *schemas.CreateFeedbackRequest) (*models.Feedback, error) {
	id, err := s.repo.Create(ctx, s.pool, actor.ID, req.Type, req.Subject, req.Message)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, s.pool, id)
}

func (s *FeedbackService) List(ctx context.Context, f repositories.FeedbackFilter) ([]models.Feedback, utils.Meta, error) {
	items, total, err := s.repo.List(ctx, s.pool, f)
	return items, utils.NewMeta(f.Page, f.Limit, total), err
}

func (s *FeedbackService) Get(ctx context.Context, id int64) (*models.Feedback, error) {
	f, err := s.repo.GetByID(ctx, s.pool, id)
	return f, repositories.MapNotFound(err, "Feedback")
}

func (s *FeedbackService) SetStatus(ctx context.Context, id int64, status string) (*models.Feedback, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return nil, err
	}
	if err := s.repo.SetStatus(ctx, s.pool, id, status); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// ---------- notifications ----------

type NotificationService struct {
	pool *pgxpool.Pool
	repo repositories.NotificationRepository
}

type NotificationMeta struct {
	utils.Meta
	UnreadCount int `json:"unread_count"`
}

func (s *NotificationService) List(ctx context.Context, userID int64, unreadOnly bool, page, limit int) ([]models.Notification, NotificationMeta, error) {
	items, total, unread, err := s.repo.List(ctx, s.pool, userID, unreadOnly, page, limit)
	return items, NotificationMeta{Meta: utils.NewMeta(page, limit, total), UnreadCount: unread}, err
}

func (s *NotificationService) MarkRead(ctx context.Context, userID, id int64) error {
	ok, err := s.repo.MarkRead(ctx, s.pool, userID, id)
	if err != nil {
		return err
	}
	if !ok {
		return utils.NotFound("Notification")
	}
	return nil
}

func (s *NotificationService) MarkAllRead(ctx context.Context, userID int64) error {
	return s.repo.MarkAllRead(ctx, s.pool, userID)
}

// ---------- dashboards ----------

type DashboardService struct {
	pool    *pgxpool.Pool
	tickets repositories.TicketRepository
	dash    repositories.DashboardRepository
}

func (s *DashboardService) Employee(ctx context.Context, actor *models.User) (map[string]any, error) {
	byStatus, err := s.dash.CountBy(ctx, s.pool, "status", &actor.ID, nil)
	if err != nil {
		return nil, err
	}
	total, active := 0, 0
	for _, c := range byStatus {
		total += c.Count
		if c.Key == "OPEN" || c.Key == "ASSIGNED" || c.Key == "IN_PROGRESS" {
			active += c.Count
		}
	}
	recent, _, err := s.tickets.List(ctx, s.pool, &schemas.TicketFilter{CreatedBy: &actor.ID, Page: 1, Limit: 5, SortField: "created_at", SortDesc: true})
	if err != nil {
		return nil, err
	}
	fb, err := s.dash.FeedbackCount(ctx, s.pool, actor.ID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"total_tickets": total, "active_tickets": active, "by_status": byStatus,
		"recent_tickets": recent, "feedback_submitted": fb}, nil
}

func (s *DashboardService) Admin(ctx context.Context, actor *models.User) (map[string]any, error) {
	totals, err := s.dash.AdminTotals(ctx, s.pool, actor.ID)
	if err != nil {
		return nil, err
	}
	byStatus, err := s.dash.CountBy(ctx, s.pool, "status", nil, nil)
	if err != nil {
		return nil, err
	}
	byPriority, err := s.dash.CountBy(ctx, s.pool, "priority", nil, nil)
	if err != nil {
		return nil, err
	}
	recent, _, err := s.tickets.List(ctx, s.pool, &schemas.TicketFilter{Page: 1, Limit: 8, SortField: "created_at", SortDesc: true})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"total_tickets": totals.Total, "unassigned_active": totals.Unassigned, "assigned_to_me": totals.AssignedToMe,
		"critical_active": totals.CriticalActive, "resolved_last_7_days": totals.ResolvedLast7Days,
		"created_today": totals.CreatedToday, "avg_resolution_hours": totals.AvgResolutionHours,
		"new_feedback": totals.OpenFeedback, "by_status": byStatus, "by_priority": byPriority, "recent_tickets": recent,
	}, nil
}

// TicketStats powers the charts: days is clamped to 7..90.
func (s *DashboardService) TicketStats(ctx context.Context, days int) (map[string]any, error) {
	if days < 7 {
		days = 7
	}
	if days > 90 {
		days = 90
	}
	since := time.Now().AddDate(0, 0, -days)
	daily, err := s.dash.Daily(ctx, s.pool, days)
	if err != nil {
		return nil, err
	}
	cat, err := s.dash.CountBy(ctx, s.pool, "category", nil, &since)
	if err != nil {
		return nil, err
	}
	pri, err := s.dash.CountBy(ctx, s.pool, "priority", nil, &since)
	if err != nil {
		return nil, err
	}
	st, err := s.dash.CountBy(ctx, s.pool, "status", nil, &since)
	if err != nil {
		return nil, err
	}
	load, err := s.dash.Workload(ctx, s.pool)
	if err != nil {
		return nil, err
	}
	return map[string]any{"days": days, "daily": daily, "by_category": cat, "by_priority": pri, "by_status": st, "workload": load}, nil
}
