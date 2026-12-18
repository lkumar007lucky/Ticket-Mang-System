// Package services holds business rules. Controllers call services; services call repositories.
package services

import (
	"context"

	"employee-support-portal/config"
	"employee-support-portal/repositories"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Services bundles every service so routes can wire them once.
type Services struct {
	Auth          *AuthService
	Users         *UserService
	Tickets       *TicketService
	Attachments   *AttachmentService
	Feedback      *FeedbackService
	Dashboard     *DashboardService
	Notifications *NotificationService
}

func New(pool *pgxpool.Pool, cfg *config.Config) *Services {
	users := repositories.UserRepository{}
	notif := repositories.NotificationRepository{}
	tickets := &TicketService{pool: pool, users: users, tickets: repositories.TicketRepository{},
		comments: repositories.CommentRepository{}, history: repositories.HistoryRepository{}, notif: notif}
	return &Services{
		Auth:    &AuthService{pool: pool, users: users, secret: cfg.JWTSecret, ttlHours: cfg.JWTExpiryHours},
		Users:   &UserService{pool: pool, users: users, depts: repositories.DepartmentRepository{}},
		Tickets: tickets,
		Attachments: &AttachmentService{pool: pool, tickets: tickets, atts: repositories.AttachmentRepository{},
			notif: notif, dir: cfg.UploadDir, maxBytes: int64(cfg.MaxUploadMB) << 20},
		Feedback:      &FeedbackService{pool: pool, repo: repositories.FeedbackRepository{}},
		Dashboard:     &DashboardService{pool: pool, tickets: repositories.TicketRepository{}, dash: repositories.DashboardRepository{}},
		Notifications: &NotificationService{pool: pool, repo: notif},
	}
}

// withTx runs fn in a transaction, committing on success and rolling back on any error.
func withTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}
