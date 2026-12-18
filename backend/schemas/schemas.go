// Package schemas contains request/response DTOs and their validation.
package schemas

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"employee-support-portal/models"
	"employee-support-portal/utils"
)

type errs map[string]string

func (e errs) result() error {
	if len(e) == 0 {
		return nil
	}
	return utils.Validation(e)
}

func required(e errs, field, v string, min, max int) string {
	v = strings.TrimSpace(v)
	n := utf8.RuneCountInString(v)
	switch {
	case n == 0:
		e[field] = field + " is required"
	case n < min:
		e[field] = fmt.Sprintf("%s must be at least %d characters", field, min)
	case n > max:
		e[field] = fmt.Sprintf("%s must be at most %d characters", field, max)
	}
	return v
}

func oneOf(e errs, field, v string, set []string) {
	if !models.In(v, set) {
		e[field] = fmt.Sprintf("%s must be one of: %s", field, strings.Join(set, ", "))
	}
}

func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && len(s) <= 255
}

// ---- Auth ----

type LoginRequest struct {
	Email    string `json:"email"` // email address or employee ID
	Password string `json:"password"`
}

func (r *LoginRequest) Validate() error {
	e := errs{}
	r.Email = strings.TrimSpace(r.Email)
	if r.Email == "" {
		e["email"] = "email is required"
	}
	if r.Password == "" {
		e["password"] = "password is required"
	}
	return e.result()
}

type LoginResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
	User      *models.User `json:"user"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (r *ChangePasswordRequest) Validate() error {
	e := errs{}
	if r.CurrentPassword == "" {
		e["current_password"] = "current_password is required"
	}
	if p := utils.PasswordProblem(r.NewPassword); p != "" {
		e["new_password"] = "new_password " + p
	} else if r.NewPassword == r.CurrentPassword {
		e["new_password"] = "new_password must differ from the current password"
	}
	return e.result()
}

// ---- Users ----

type UpdateProfileRequest struct {
	Name        *string `json:"name"`
	Phone       *string `json:"phone"`
	Designation *string `json:"designation"`
}

func (r *UpdateProfileRequest) Validate() error {
	e := errs{}
	if r.Name != nil {
		*r.Name = required(e, "name", *r.Name, 2, 120)
	}
	if r.Phone != nil {
		*r.Phone = strings.TrimSpace(*r.Phone)
		if len(*r.Phone) > 20 {
			e["phone"] = "phone must be at most 20 characters"
		}
	}
	if r.Designation != nil {
		*r.Designation = strings.TrimSpace(*r.Designation)
		if len(*r.Designation) > 100 {
			e["designation"] = "designation must be at most 100 characters"
		}
	}
	if r.Name == nil && r.Phone == nil && r.Designation == nil {
		e["body"] = "provide at least one of name, phone, designation"
	}
	return e.result()
}

type CreateUserRequest struct {
	EmployeeID   string  `json:"employee_id"`
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	Password     string  `json:"password"`
	Role         string  `json:"role"`
	DepartmentID *int64  `json:"department_id"`
	Phone        *string `json:"phone"`
	Designation  *string `json:"designation"`
}

func (r *CreateUserRequest) Validate() error {
	e := errs{}
	r.EmployeeID = required(e, "employee_id", r.EmployeeID, 2, 30)
	r.Name = required(e, "name", r.Name, 2, 120)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	if !validEmail(r.Email) {
		e["email"] = "email must be a valid email address"
	}
	if p := utils.PasswordProblem(r.Password); p != "" {
		e["password"] = "password " + p
	}
	if r.Role == "" {
		r.Role = models.RoleEmployee
	}
	oneOf(e, "role", r.Role, models.Roles)
	return e.result()
}

type AdminUpdateUserRequest struct {
	Name         *string `json:"name"`
	Role         *string `json:"role"`
	DepartmentID *int64  `json:"department_id"`
	IsActive     *bool   `json:"is_active"`
	Password     *string `json:"password"` // optional admin reset
}

func (r *AdminUpdateUserRequest) Validate() error {
	e := errs{}
	if r.Name != nil {
		*r.Name = required(e, "name", *r.Name, 2, 120)
	}
	if r.Role != nil {
		oneOf(e, "role", *r.Role, models.Roles)
	}
	if r.Password != nil {
		if p := utils.PasswordProblem(*r.Password); p != "" {
			e["password"] = "password " + p
		}
	}
	if r.Name == nil && r.Role == nil && r.DepartmentID == nil && r.IsActive == nil && r.Password == nil {
		e["body"] = "provide at least one field to update"
	}
	return e.result()
}

// ---- Tickets ----

type CreateTicketRequest struct {
	Category    string `json:"category"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}

func (r *CreateTicketRequest) Validate() error {
	e := errs{}
	r.Category = strings.ToUpper(strings.TrimSpace(r.Category))
	r.Priority = strings.ToUpper(strings.TrimSpace(r.Priority))
	if r.Priority == "" {
		r.Priority = "MEDIUM"
	}
	oneOf(e, "category", r.Category, models.Categories)
	oneOf(e, "priority", r.Priority, models.Priorities)
	r.Subject = required(e, "subject", r.Subject, 5, 200)
	r.Description = required(e, "description", r.Description, 10, 5000)
	return e.result()
}

// UpdateTicketRequest lists the ONLY fields a requester may change (and only while OPEN).
type UpdateTicketRequest struct {
	Category    *string `json:"category"`
	Subject     *string `json:"subject"`
	Description *string `json:"description"`
	Priority    *string `json:"priority"`
}

func (r *UpdateTicketRequest) Validate() error {
	e := errs{}
	if r.Category != nil {
		*r.Category = strings.ToUpper(strings.TrimSpace(*r.Category))
		oneOf(e, "category", *r.Category, models.Categories)
	}
	if r.Priority != nil {
		*r.Priority = strings.ToUpper(strings.TrimSpace(*r.Priority))
		oneOf(e, "priority", *r.Priority, models.Priorities)
	}
	if r.Subject != nil {
		*r.Subject = required(e, "subject", *r.Subject, 5, 200)
	}
	if r.Description != nil {
		*r.Description = required(e, "description", *r.Description, 10, 5000)
	}
	if r.Category == nil && r.Subject == nil && r.Description == nil && r.Priority == nil {
		e["body"] = "provide at least one of category, subject, description, priority"
	}
	return e.result()
}

type CancelTicketRequest struct {
	Reason string `json:"reason"`
}

type AssignRequest struct {
	AssignedTo int64  `json:"assigned_to"`
	Note       string `json:"note"`
}

func (r *AssignRequest) Validate() error {
	e := errs{}
	if r.AssignedTo <= 0 {
		e["assigned_to"] = "assigned_to must be a valid user id"
	}
	if len(r.Note) > 1000 {
		e["note"] = "note must be at most 1000 characters"
	}
	return e.result()
}

type StatusRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

func (r *StatusRequest) Validate() error {
	e := errs{}
	r.Status = strings.ToUpper(strings.TrimSpace(r.Status))
	oneOf(e, "status", r.Status, models.Statuses)
	if len(r.Note) > 1000 {
		e["note"] = "note must be at most 1000 characters"
	}
	return e.result()
}

type PriorityRequest struct {
	Priority string `json:"priority"`
	Note     string `json:"note"`
}

func (r *PriorityRequest) Validate() error {
	e := errs{}
	r.Priority = strings.ToUpper(strings.TrimSpace(r.Priority))
	oneOf(e, "priority", r.Priority, models.Priorities)
	if len(r.Note) > 1000 {
		e["note"] = "note must be at most 1000 characters"
	}
	return e.result()
}

// ---- Comments ----

type CreateCommentRequest struct {
	Comment    string `json:"comment"`
	IsInternal bool   `json:"is_internal"`
}

func (r *CreateCommentRequest) Validate() error {
	e := errs{}
	r.Comment = required(e, "comment", r.Comment, 1, 3000)
	return e.result()
}

// ---- Feedback ----

type CreateFeedbackRequest struct {
	Type    string `json:"type"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (r *CreateFeedbackRequest) Validate() error {
	e := errs{}
	r.Type = strings.ToUpper(strings.TrimSpace(r.Type))
	oneOf(e, "type", r.Type, models.FeedbackTypes)
	r.Subject = required(e, "subject", r.Subject, 3, 200)
	r.Message = required(e, "message", r.Message, 10, 5000)
	return e.result()
}

type FeedbackStatusRequest struct {
	Status string `json:"status"`
}

func (r *FeedbackStatusRequest) Validate() error {
	e := errs{}
	r.Status = strings.ToUpper(strings.TrimSpace(r.Status))
	oneOf(e, "status", r.Status, models.FeedbackStatuses)
	return e.result()
}

// ---- Query filters ----

type TicketFilter struct {
	Statuses   []string
	Priorities []string
	Categories []string
	AssignedTo *int64 // nil = any
	Unassigned bool
	CreatedBy  *int64
	Search     string
	Page       int
	Limit      int
	SortField  string // whitelisted column key
	SortDesc   bool
}

type ListQuery struct {
	Status, Priority, Category, AssignedTo, Search, Page, Limit, Sort string
}

var sortFields = map[string]bool{"created_at": true, "updated_at": true, "priority": true, "status": true, "ticket_number": true}

func splitUpper(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.ToUpper(strings.TrimSpace(p)); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// BuildTicketFilter validates the query parameters of the single ticket listing endpoint.
// assigned_to accepts a user id, "me" (resolved with meID) or "unassigned". sort accepts
// "field" (ascending) or "-field" (descending); default is -created_at.
func BuildTicketFilter(q ListQuery, meID int64) (*TicketFilter, error) {
	e := errs{}
	f := &TicketFilter{Search: strings.TrimSpace(q.Search), SortField: "created_at", SortDesc: true}
	f.Page, f.Limit = utils.ParsePaging(q.Page, q.Limit)
	f.Statuses = splitUpper(q.Status)
	for _, s := range f.Statuses {
		if !models.In(s, models.Statuses) {
			e["status"] = "status must be one or more of: " + strings.Join(models.Statuses, ", ")
		}
	}
	f.Priorities = splitUpper(q.Priority)
	for _, s := range f.Priorities {
		if !models.In(s, models.Priorities) {
			e["priority"] = "priority must be one or more of: " + strings.Join(models.Priorities, ", ")
		}
	}
	f.Categories = splitUpper(q.Category)
	for _, s := range f.Categories {
		if !models.In(s, models.Categories) {
			e["category"] = "category must be one or more of: " + strings.Join(models.Categories, ", ")
		}
	}
	switch a := strings.ToLower(strings.TrimSpace(q.AssignedTo)); a {
	case "":
	case "unassigned":
		f.Unassigned = true
	case "me":
		f.AssignedTo = &meID
	default:
		var id int64
		if _, err := fmt.Sscanf(a, "%d", &id); err != nil || id <= 0 || fmt.Sprint(id) != a {
			e["assigned_to"] = "assigned_to must be a user id, 'me' or 'unassigned'"
		} else {
			f.AssignedTo = &id
		}
	}
	if len(f.Search) > 100 {
		e["search"] = "search must be at most 100 characters"
	}
	if s := strings.TrimSpace(q.Sort); s != "" {
		desc := strings.HasPrefix(s, "-")
		name := strings.TrimPrefix(strings.TrimPrefix(s, "-"), "+")
		if !sortFields[name] {
			e["sort"] = "sort must be one of created_at, updated_at, priority, status, ticket_number (prefix with - for descending)"
		} else {
			f.SortField, f.SortDesc = name, desc
		}
	}
	return f, e.result()
}
