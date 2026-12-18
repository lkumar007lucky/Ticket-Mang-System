package services

import (
	"context"
	"errors"
	"time"

	"employee-support-portal/models"
	"employee-support-portal/repositories"
	"employee-support-portal/schemas"
	"employee-support-portal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthService struct {
	pool     *pgxpool.Pool
	users    repositories.UserRepository
	secret   string
	ttlHours int
}

// dummyHash lets Login spend the same time for unknown users, so response timing doesn't reveal valid accounts.
var dummyHash, _ = utils.HashPassword("dummy-password-for-timing")

func (s *AuthService) Login(ctx context.Context, req *schemas.LoginRequest) (*schemas.LoginResponse, error) {
	u, err := s.users.GetByLogin(ctx, s.pool, req.Email)
	if errors.Is(err, repositories.ErrNotFound) {
		utils.CheckPassword(dummyHash, req.Password)
		return nil, utils.Unauthorized("Invalid email/employee ID or password")
	} else if err != nil {
		return nil, err
	}
	if !utils.CheckPassword(u.PasswordHash, req.Password) {
		return nil, utils.Unauthorized("Invalid email/employee ID or password")
	}
	if !u.IsActive {
		return nil, utils.Forbidden("This account has been deactivated. Contact an administrator.")
	}
	token, exp, err := utils.SignToken(s.secret, u.ID, u.Role, time.Duration(s.ttlHours)*time.Hour)
	if err != nil {
		return nil, err
	}
	return &schemas.LoginResponse{Token: token, ExpiresAt: exp, User: u}, nil
}

// Authenticate validates a bearer token and loads the current user (so deactivation/role changes apply immediately).
func (s *AuthService) Authenticate(ctx context.Context, token string) (*models.User, error) {
	claims, err := utils.ParseToken(s.secret, token)
	if err != nil {
		return nil, utils.Unauthorized("Invalid or expired token")
	}
	u, err := s.users.GetByID(ctx, s.pool, claims.UserID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, utils.Unauthorized("Invalid or expired token")
		}
		return nil, err
	}
	if !u.IsActive {
		return nil, utils.Unauthorized("Account is deactivated")
	}
	return u, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID int64, req *schemas.ChangePasswordRequest) error {
	u, err := s.users.GetByID(ctx, s.pool, userID)
	if err != nil {
		return err
	}
	if !utils.CheckPassword(u.PasswordHash, req.CurrentPassword) {
		return utils.Validation(map[string]string{"current_password": "current password is incorrect"})
	}
	hash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	return s.users.UpdatePassword(ctx, s.pool, userID, hash)
}
