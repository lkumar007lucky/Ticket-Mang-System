package services

import (
	"context"

	"employee-support-portal/models"
	"employee-support-portal/repositories"
	"employee-support-portal/schemas"
	"employee-support-portal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserService struct {
	pool  *pgxpool.Pool
	users repositories.UserRepository
	depts repositories.DepartmentRepository
}

func (s *UserService) Get(ctx context.Context, id int64) (*models.User, error) {
	u, err := s.users.GetByID(ctx, s.pool, id)
	return u, repositories.MapNotFound(err, "User")
}

func (s *UserService) UpdateProfile(ctx context.Context, id int64, req *schemas.UpdateProfileRequest) (*models.User, error) {
	if err := s.users.UpdateProfile(ctx, s.pool, id, req.Name, req.Phone, req.Designation); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *UserService) Departments(ctx context.Context) ([]models.Department, error) {
	return s.depts.List(ctx, s.pool)
}

func (s *UserService) Assignees(ctx context.Context) ([]models.User, error) {
	return s.users.ListAssignees(ctx, s.pool)
}

func (s *UserService) List(ctx context.Context, f repositories.UserFilter) ([]models.User, utils.Meta, error) {
	users, total, err := s.users.List(ctx, s.pool, f)
	return users, utils.NewMeta(f.Page, f.Limit, total), err
}

func (s *UserService) checkDept(ctx context.Context, id *int64) error {
	if id == nil {
		return nil
	}
	ok, err := s.depts.Exists(ctx, s.pool, *id)
	if err != nil {
		return err
	}
	if !ok {
		return utils.Validation(map[string]string{"department_id": "department does not exist"})
	}
	return nil
}

func (s *UserService) Create(ctx context.Context, req *schemas.CreateUserRequest) (*models.User, error) {
	if err := s.checkDept(ctx, req.DepartmentID); err != nil {
		return nil, err
	}
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	id, err := s.users.Create(ctx, s.pool, &models.User{EmployeeID: req.EmployeeID, Name: req.Name, Email: req.Email,
		PasswordHash: hash, DepartmentID: req.DepartmentID, Role: req.Role, Phone: req.Phone, Designation: req.Designation})
	if err != nil {
		if repositories.IsUniqueViolation(err) {
			return nil, utils.Conflict("A user with this email or employee ID already exists")
		}
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *UserService) AdminUpdate(ctx context.Context, actor *models.User, id int64, req *schemas.AdminUpdateUserRequest) (*models.User, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return nil, err
	}
	if id == actor.ID {
		if req.IsActive != nil && !*req.IsActive {
			return nil, utils.Conflict("You cannot deactivate your own account")
		}
		if req.Role != nil && *req.Role != actor.Role {
			return nil, utils.Conflict("You cannot change your own role")
		}
	}
	if err := s.checkDept(ctx, req.DepartmentID); err != nil {
		return nil, err
	}
	up := repositories.UserAdminUpdate{Name: req.Name, Role: req.Role, DepartmentID: req.DepartmentID, IsActive: req.IsActive}
	if req.Password != nil {
		h, err := utils.HashPassword(*req.Password)
		if err != nil {
			return nil, err
		}
		up.PasswordHash = &h
	}
	if err := s.users.AdminUpdate(ctx, s.pool, id, up); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}
