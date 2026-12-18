// Package routes wires URLs to middleware and controllers.
package routes

import (
	"time"

	"employee-support-portal/config"
	"employee-support-portal/controllers"
	"employee-support-portal/middleware"
	"employee-support-portal/models"
	"employee-support-portal/services"
	"employee-support-portal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func Register(app *fiber.App, cfg *config.Config, svc *services.Services) {
	authC := controllers.NewAuthController(svc.Auth)
	userC := controllers.NewUserController(svc.Users)
	ticketC := controllers.NewTicketController(svc.Tickets)
	commentC := controllers.NewCommentController(svc.Tickets)
	attC := controllers.NewAttachmentController(svc.Attachments)
	fbC := controllers.NewFeedbackController(svc.Feedback)
	dashC := controllers.NewDashboardController(svc.Dashboard)
	notifC := controllers.NewNotificationController(svc.Notifications)

	api := app.Group("/api")
	api.Get("/health", func(c *fiber.Ctx) error { return utils.OK(c, fiber.Map{"status": "ok"}) })

	loginLimiter := limiter.New(limiter.Config{
		Max: cfg.LoginRateLimit, Expiration: time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string { return "login:" + c.IP() },
		LimitReached: func(c *fiber.Ctx) error {
			return utils.NewError(fiber.StatusTooManyRequests, "RATE_LIMITED", "Too many login attempts. Try again in a minute.")
		},
	})
	api.Post("/auth/login", loginLimiter, authC.Login)

	// Everything below requires a valid JWT.
	p := api.Group("", middleware.Auth(svc.Auth))
	p.Get("/auth/me", authC.Me)
	p.Put("/auth/change-password", authC.ChangePassword)

	p.Get("/users/profile", userC.Profile)
	p.Put("/users/profile", userC.UpdateProfile)
	p.Get("/departments", userC.Departments)

	p.Post("/tickets", ticketC.Create)
	p.Get("/tickets/my", ticketC.My) // must stay before /tickets/:id
	p.Get("/tickets/:id", ticketC.Get)
	p.Put("/tickets/:id", ticketC.Update)
	p.Put("/tickets/:id/cancel", ticketC.Cancel)
	p.Post("/tickets/:id/comments", commentC.Create)
	p.Get("/tickets/:id/comments", commentC.List)
	p.Get("/tickets/:id/history", ticketC.History)
	p.Post("/tickets/:id/attachments", attC.Upload)
	p.Get("/tickets/:id/attachments", attC.List)
	p.Get("/tickets/:id/attachments/:attachmentId/download", attC.Download)

	p.Post("/feedback", fbC.Create)
	p.Get("/feedback/my", fbC.My)
	p.Get("/dashboard", dashC.Employee)

	p.Get("/notifications", notifC.List)
	p.Put("/notifications/read-all", notifC.MarkAllRead)
	p.Put("/notifications/:id/read", notifC.MarkRead)

	// Staff (SUPPORT + ADMIN)
	staff := p.Group("/admin", middleware.RequireRoles(models.RoleSupport, models.RoleAdmin))
	staff.Get("/tickets", ticketC.AdminList)
	staff.Put("/tickets/:id/assign", ticketC.Assign)
	staff.Put("/tickets/:id/status", ticketC.Status)
	staff.Put("/tickets/:id/priority", ticketC.Priority)
	staff.Get("/assignees", userC.Assignees)
	staff.Get("/feedback", fbC.AdminList)
	staff.Get("/feedback/:id", fbC.AdminGet)
	staff.Put("/feedback/:id/status", fbC.AdminSetStatus)
	staff.Get("/dashboard", dashC.Admin)
	staff.Get("/dashboard/ticket-stats", dashC.TicketStats)

	// User management: ADMIN only
	adminOnly := middleware.RequireRoles(models.RoleAdmin)
	staff.Get("/users", adminOnly, userC.AdminList)
	staff.Post("/users", adminOnly, userC.AdminCreate)
	staff.Get("/users/:id", adminOnly, userC.AdminGet)
	staff.Put("/users/:id", adminOnly, userC.AdminUpdate)
}
