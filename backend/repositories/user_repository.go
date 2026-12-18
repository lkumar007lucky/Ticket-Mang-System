// Package repositories contains all SQL. Methods take a database.Querier so they can run in a transaction.
package repositories

import (
	"context"
	"fmt"
	"strings"

	"employee-support-portal/database"
	"employee-support-portal/models"

	"github.com/jackc/pgx/v5"
)

type UserRepository struct{}

const userCols = `u.id, u.employee_id, u.name, u.email, u.password_hash, u.department_id, d.name,
	u.role, u.is_active, u.phone, u.designation, u.created_at, u.updated_at`
const userFrom = ` FROM users u LEFT JOIN departments d ON d.id = u.department_id`

func scanUser(row pgx.Row) (*models.User, error) {
	var u models.User
	err := row.Scan(&u.ID, &u.EmployeeID, &u.Name, &u.Email, &u.PasswordHash, &u.DepartmentID, &u.DepartmentName,
		&u.Role, &u.IsActive, &u.Phone, &u.Designation, &u.CreatedAt, &u.UpdatedAt)
	return &u, err
}

func (UserRepository) GetByID(ctx context.Context, q database.Querier, id int64) (*models.User, error) {
	u, err := scanUser(q.QueryRow(ctx, `SELECT `+userCols+userFrom+` WHERE u.id=$1`, id))
	return u, noRows(err)
}

// GetByLogin matches email (case-insensitive) or employee_id.
func (UserRepository) GetByLogin(ctx context.Context, q database.Querier, login string) (*models.User, error) {
	u, err := scanUser(q.QueryRow(ctx, `SELECT `+userCols+userFrom+
		` WHERE lower(u.email)=lower($1) OR lower(u.employee_id)=lower($1) LIMIT 1`, login))
	return u, noRows(err)
}

func (UserRepository) Count(ctx context.Context, q database.Querier) (int, error) {
	var n int
	err := q.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n)
	return n, err
}

func (UserRepository) Create(ctx context.Context, q database.Querier, u *models.User) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, `INSERT INTO users (employee_id,name,email,password_hash,department_id,role,phone,designation)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		u.EmployeeID, u.Name, u.Email, u.PasswordHash, u.DepartmentID, u.Role, u.Phone, u.Designation).Scan(&id)
	return id, err
}

func (UserRepository) UpdatePassword(ctx context.Context, q database.Querier, id int64, hash string) error {
	_, err := q.Exec(ctx, `UPDATE users SET password_hash=$1, updated_at=now() WHERE id=$2`, hash, id)
	return err
}

func (UserRepository) UpdateProfile(ctx context.Context, q database.Querier, id int64, name, phone, designation *string) error {
	_, err := q.Exec(ctx, `UPDATE users SET name=COALESCE($1,name), phone=COALESCE($2,phone),
		designation=COALESCE($3,designation), updated_at=now() WHERE id=$4`, name, phone, designation, id)
	return err
}

type UserAdminUpdate struct {
	Name         *string
	Role         *string
	DepartmentID *int64
	IsActive     *bool
	PasswordHash *string
}

func (UserRepository) AdminUpdate(ctx context.Context, q database.Querier, id int64, in UserAdminUpdate) error {
	_, err := q.Exec(ctx, `UPDATE users SET name=COALESCE($1,name), role=COALESCE($2,role),
		department_id=COALESCE($3,department_id), is_active=COALESCE($4,is_active),
		password_hash=COALESCE($5,password_hash), updated_at=now() WHERE id=$6`,
		in.Name, in.Role, in.DepartmentID, in.IsActive, in.PasswordHash, id)
	return err
}

type UserFilter struct {
	Search, Role string
	DepartmentID *int64
	IsActive     *bool
	Page, Limit  int
}

func (UserRepository) List(ctx context.Context, q database.Querier, f UserFilter) ([]models.User, int, error) {
	where, args := []string{"TRUE"}, []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	if f.Search != "" {
		add(`(u.name ILIKE ? OR u.email ILIKE ? OR u.employee_id ILIKE ?)`, "%"+EscapeLike(f.Search)+"%")
	}
	if f.Role != "" {
		add(`u.role = ?`, f.Role)
	}
	if f.DepartmentID != nil {
		add(`u.department_id = ?`, *f.DepartmentID)
	}
	if f.IsActive != nil {
		add(`u.is_active = ?`, *f.IsActive)
	}
	w := strings.Join(where, " AND ")
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*)`+userFrom+` WHERE `+w, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.Limit, (f.Page-1)*f.Limit)
	rows, err := q.Query(ctx, `SELECT `+userCols+userFrom+` WHERE `+w+
		fmt.Sprintf(` ORDER BY u.name, u.id LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []models.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *u)
	}
	return out, total, rows.Err()
}

// ListAssignees returns active SUPPORT/ADMIN users.
func (UserRepository) ListAssignees(ctx context.Context, q database.Querier) ([]models.User, error) {
	rows, err := q.Query(ctx, `SELECT `+userCols+userFrom+
		` WHERE u.is_active AND u.role IN ('SUPPORT','ADMIN') ORDER BY u.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

type DepartmentRepository struct{}

func (DepartmentRepository) List(ctx context.Context, q database.Querier) ([]models.Department, error) {
	rows, err := q.Query(ctx, `SELECT id, name FROM departments ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Department{}
	for rows.Next() {
		var d models.Department
		if err := rows.Scan(&d.ID, &d.Name); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (DepartmentRepository) Exists(ctx context.Context, q database.Querier, id int64) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM departments WHERE id=$1)`, id).Scan(&ok)
	return ok, err
}

func (DepartmentRepository) ByName(ctx context.Context, q database.Querier, name string) (*int64, error) {
	var id int64
	err := q.QueryRow(ctx, `SELECT id FROM departments WHERE name=$1`, name).Scan(&id)
	if err != nil {
		return nil, noRows(err)
	}
	return &id, nil
}
