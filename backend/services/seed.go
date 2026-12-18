package services

import (
	"context"
	"log"

	"employee-support-portal/config"
	"employee-support-portal/models"
	"employee-support-portal/repositories"
	"employee-support-portal/schemas"
	"employee-support-portal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Seed creates the first admin (only when the users table is empty) and optional demo data.
func Seed(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config, svc *Services) error {
	users, depts := repositories.UserRepository{}, repositories.DepartmentRepository{}
	n, err := users.Count(ctx, pool)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	mk := func(empID, name, email, pass, role, dept string) (*models.User, error) {
		hash, err := utils.HashPassword(pass)
		if err != nil {
			return nil, err
		}
		did, _ := depts.ByName(ctx, pool, dept)
		id, err := users.Create(ctx, pool, &models.User{EmployeeID: empID, Name: name, Email: email, PasswordHash: hash, DepartmentID: did, Role: role})
		if err != nil {
			return nil, err
		}
		return users.GetByID(ctx, pool, id)
	}
	if cfg.SeedAdminEmail == "" || cfg.SeedAdminPass == "" {
		log.Println("seed: SEED_ADMIN_EMAIL / SEED_ADMIN_PASSWORD not set; no admin created")
		return nil
	}
	if p := utils.PasswordProblem(cfg.SeedAdminPass); p != "" {
		log.Printf("seed: SEED_ADMIN_PASSWORD %s; no admin created", p)
		return nil
	}
	if _, err := mk("EMP0001", "System Admin", cfg.SeedAdminEmail, cfg.SeedAdminPass, models.RoleAdmin, "Information Technology"); err != nil {
		return err
	}
	log.Printf("seed: created admin %s", cfg.SeedAdminEmail)
	if !cfg.SeedDemoData {
		return nil
	}
	support, err := mk("EMP0002", "Sita Support", "support@company.local", "Support@123", models.RoleSupport, "Information Technology")
	if err != nil {
		return err
	}
	e1, err := mk("EMP1001", "Ravi Employee", "employee@company.local", "Employee@123", models.RoleEmployee, "Finance")
	if err != nil {
		return err
	}
	if _, err := mk("EMP1002", "Anita Sharma", "anita@company.local", "Employee@123", models.RoleEmployee, "Human Resources"); err != nil {
		return err
	}
	demo := []schemas.CreateTicketRequest{
		{Category: "IT", Subject: "Laptop WiFi not working", Description: "WiFi disconnects frequently", Priority: "MEDIUM"},
		{Category: "FACILITY", Subject: "AC not cooling on 3rd floor", Description: "The AC near the finance bay has not been cooling since Monday.", Priority: "HIGH"},
		{Category: "HR", Subject: "Payslip for last month missing", Description: "I cannot find last month's payslip in the HR portal.", Priority: "LOW"},
	}
	for i := range demo {
		if _, err := svc.Tickets.Create(ctx, e1, &demo[i]); err != nil {
			return err
		}
	}
	_ = support
	log.Println("seed: created demo users and tickets (dev only)")
	return nil
}
