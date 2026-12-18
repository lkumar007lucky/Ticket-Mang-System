// Package models holds the database entities (also used as response shapes).
package models

import "time"

const (
	RoleEmployee = "EMPLOYEE"
	RoleSupport  = "SUPPORT"
	RoleAdmin    = "ADMIN"
)

type User struct {
	ID             int64     `json:"id"`
	EmployeeID     string    `json:"employee_id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	PasswordHash   string    `json:"-"`
	DepartmentID   *int64    `json:"department_id"`
	DepartmentName *string   `json:"department_name"`
	Role           string    `json:"role"`
	IsActive       bool      `json:"is_active"`
	Phone          *string   `json:"phone"`
	Designation    *string   `json:"designation"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (u *User) IsStaff() bool { return u.Role == RoleSupport || u.Role == RoleAdmin }

type Department struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Ticket struct {
	ID             int64      `json:"id"`
	TicketNumber   string     `json:"ticket_number"`
	CreatedBy      int64      `json:"created_by"`
	CreatedByName  string     `json:"created_by_name"`
	Category       string     `json:"category"`
	Subject        string     `json:"subject"`
	Description    string     `json:"description"`
	Priority       string     `json:"priority"`
	Status         string     `json:"status"`
	AssignedTo     *int64     `json:"assigned_to"`
	AssignedToName *string    `json:"assigned_to_name"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	ResolvedAt     *time.Time `json:"resolved_at"`
}

type Comment struct {
	ID         int64     `json:"id"`
	TicketID   int64     `json:"ticket_id"`
	UserID     int64     `json:"user_id"`
	UserName   string    `json:"user_name"`
	UserRole   string    `json:"user_role"`
	Comment    string    `json:"comment"`
	IsInternal bool      `json:"is_internal"`
	CreatedAt  time.Time `json:"created_at"`
}

type History struct {
	ID            int64     `json:"id"`
	TicketID      int64     `json:"ticket_id"`
	ChangedBy     int64     `json:"changed_by"`
	ChangedByName string    `json:"changed_by_name"`
	Action        string    `json:"action"`
	OldStatus     *string   `json:"old_status"`
	NewStatus     *string   `json:"new_status"`
	OldValue      *string   `json:"old_value"`
	NewValue      *string   `json:"new_value"`
	Note          *string   `json:"note"`
	CreatedAt     time.Time `json:"created_at"`
}

type Feedback struct {
	ID            int64     `json:"id"`
	CreatedBy     int64     `json:"created_by"`
	CreatedByName string    `json:"created_by_name"`
	Type          string    `json:"type"`
	Subject       string    `json:"subject"`
	Message       string    `json:"message"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Attachment struct {
	ID           int64     `json:"id"`
	TicketID     int64     `json:"ticket_id"`
	UploadedBy   int64     `json:"uploaded_by"`
	UploadedName string    `json:"uploaded_by_name"`
	FileName     string    `json:"file_name"`
	StoredName   string    `json:"-"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
}

type Notification struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	TicketID  *int64    `json:"ticket_id"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}
