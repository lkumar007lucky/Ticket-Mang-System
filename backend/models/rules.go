package models

// Allowed values (mirrors the CHECK constraints in the database).
var (
	Categories       = []string{"IT", "HR", "FACILITY", "OTHER"}
	Priorities       = []string{"LOW", "MEDIUM", "HIGH", "CRITICAL"}
	Statuses         = []string{"OPEN", "ASSIGNED", "IN_PROGRESS", "RESOLVED", "CLOSED", "CANCELLED"}
	Roles            = []string{RoleEmployee, RoleSupport, RoleAdmin}
	FeedbackTypes    = []string{"FEEDBACK", "SUGGESTION", "COMPLAINT", "APPRECIATION"}
	FeedbackStatuses = []string{"NEW", "REVIEWED", "ACTIONED", "ARCHIVED"}
)

func In(v string, set []string) bool {
	for _, s := range set {
		if s == v {
			return true
		}
	}
	return false
}

// transitions is the single source of truth for the ticket workflow.
//
//	OPEN -> ASSIGNED -> IN_PROGRESS -> RESOLVED -> CLOSED
//	RESOLVED -> IN_PROGRESS (re-open)   OPEN/ASSIGNED -> CANCELLED
//
// CLOSED and CANCELLED are terminal.
var transitions = map[string][]string{
	"OPEN":        {"ASSIGNED", "CANCELLED"},
	"ASSIGNED":    {"IN_PROGRESS", "CANCELLED"},
	"IN_PROGRESS": {"RESOLVED"},
	"RESOLVED":    {"CLOSED", "IN_PROGRESS"},
	"CLOSED":      {},
	"CANCELLED":   {},
}

func CanTransition(from, to string) bool { return In(to, transitions[from]) }

func AllowedTransitions(from string) []string {
	return append([]string{}, transitions[from]...)
}

// CanEmployeeCancel: an employee may withdraw a ticket until work has started.
func CanEmployeeCancel(status string) bool { return status == "OPEN" || status == "ASSIGNED" }

// CanEmployeeEdit: the requester may edit content only while the ticket is OPEN.
func CanEmployeeEdit(status string) bool { return status == "OPEN" }

// CanBeAssignee: only active SUPPORT/ADMIN users can take tickets.
func CanBeAssignee(role string) bool { return role == RoleSupport || role == RoleAdmin }

// CanManageTickets: staff roles may use the admin ticket endpoints.
func CanManageTickets(role string) bool { return role == RoleSupport || role == RoleAdmin }

// CanChangeStatus: ADMIN may change any ticket; SUPPORT only tickets assigned to them.
func CanChangeStatus(actorID int64, role string, assignedTo *int64) bool {
	if role == RoleAdmin {
		return true
	}
	return role == RoleSupport && assignedTo != nil && *assignedTo == actorID
}
