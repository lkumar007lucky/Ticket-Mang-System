package schemas

import (
	"errors"
	"strings"
	"testing"

	"employee-support-portal/utils"
)

func details(t *testing.T, err error) map[string]string {
	t.Helper()
	var ae *utils.AppError
	if !errors.As(err, &ae) {
		t.Fatalf("expected AppError, got %v", err)
	}
	if ae.Status != 422 || ae.Code != "VALIDATION_ERROR" {
		t.Fatalf("unexpected error %+v", ae)
	}
	return ae.Details
}

func TestCreateTicketValid(t *testing.T) {
	r := CreateTicketRequest{Category: "it", Subject: "Laptop WiFi not working", Description: "WiFi disconnects frequently", Priority: "medium"}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
	if r.Category != "IT" || r.Priority != "MEDIUM" {
		t.Errorf("values should be normalised, got %s/%s", r.Category, r.Priority)
	}
}

func TestCreateTicketDefaultsPriority(t *testing.T) {
	r := CreateTicketRequest{Category: "HR", Subject: "Leave balance wrong", Description: "My leave balance looks incorrect"}
	if err := r.Validate(); err != nil || r.Priority != "MEDIUM" {
		t.Fatalf("err=%v priority=%s", err, r.Priority)
	}
}

func TestCreateTicketInvalid(t *testing.T) {
	r := CreateTicketRequest{Category: "FOOD", Subject: "hi", Description: "short", Priority: "URGENT"}
	d := details(t, r.Validate())
	for _, f := range []string{"category", "priority", "subject", "description"} {
		if d[f] == "" {
			t.Errorf("expected error for %s, got %v", f, d)
		}
	}
	long := CreateTicketRequest{Category: "IT", Subject: strings.Repeat("a", 201), Description: strings.Repeat("b", 10)}
	if details(t, long.Validate())["subject"] == "" {
		t.Error("subject over 200 chars must fail")
	}
}

func TestUpdateTicketNeedsAField(t *testing.T) {
	r := UpdateTicketRequest{}
	if details(t, r.Validate())["body"] == "" {
		t.Error("empty update must be rejected")
	}
	bad := "NOPE"
	r2 := UpdateTicketRequest{Priority: &bad}
	if details(t, r2.Validate())["priority"] == "" {
		t.Error("bad priority must be rejected")
	}
}

func TestStatusPriorityAssign(t *testing.T) {
	s := StatusRequest{Status: "in_progress"}
	if err := s.Validate(); err != nil || s.Status != "IN_PROGRESS" {
		t.Errorf("status: %v %s", err, s.Status)
	}
	s2 := StatusRequest{Status: "DONE"}
	details(t, s2.Validate())
	p := PriorityRequest{Priority: "urgent"}
	details(t, p.Validate())
	a := AssignRequest{AssignedTo: 0}
	details(t, a.Validate())
}

func TestLoginAndPasswordChange(t *testing.T) {
	l := LoginRequest{}
	d := details(t, l.Validate())
	if d["email"] == "" || d["password"] == "" {
		t.Errorf("both fields required: %v", d)
	}
	c := ChangePasswordRequest{CurrentPassword: "Old@1234", NewPassword: "weak"}
	if details(t, c.Validate())["new_password"] == "" {
		t.Error("weak password must fail")
	}
	same := ChangePasswordRequest{CurrentPassword: "Same@1234", NewPassword: "Same@1234"}
	if details(t, same.Validate())["new_password"] == "" {
		t.Error("new password must differ")
	}
	ok := ChangePasswordRequest{CurrentPassword: "Old@1234", NewPassword: "Newer@1234"}
	if err := ok.Validate(); err != nil {
		t.Error(err)
	}
}

func TestCreateUser(t *testing.T) {
	r := CreateUserRequest{EmployeeID: "E", Name: "A", Email: "not-an-email", Password: "x"}
	d := details(t, r.Validate())
	for _, f := range []string{"employee_id", "name", "email", "password"} {
		if d[f] == "" {
			t.Errorf("expected %s error: %v", f, d)
		}
	}
	ok := CreateUserRequest{EmployeeID: "EMP77", Name: "Asha Rao", Email: "Asha@Company.local", Password: "Strong@123"}
	if err := ok.Validate(); err != nil || ok.Role != "EMPLOYEE" || ok.Email != "asha@company.local" {
		t.Errorf("err=%v role=%s email=%s", err, ok.Role, ok.Email)
	}
	badRole := CreateUserRequest{EmployeeID: "EMP78", Name: "Asha Rao", Email: "a@b.co", Password: "Strong@123", Role: "ROOT"}
	details(t, badRole.Validate())
}

func TestFeedbackValidation(t *testing.T) {
	r := CreateFeedbackRequest{Type: "RANT", Subject: "x", Message: "short"}
	d := details(t, r.Validate())
	if d["type"] == "" || d["subject"] == "" || d["message"] == "" {
		t.Errorf("got %v", d)
	}
	ok := CreateFeedbackRequest{Type: "suggestion", Subject: "Free coffee", Message: "Please add a coffee machine."}
	if err := ok.Validate(); err != nil || ok.Type != "SUGGESTION" {
		t.Errorf("%v %s", err, ok.Type)
	}
}

func TestBuildTicketFilter(t *testing.T) {
	f, err := BuildTicketFilter(ListQuery{Status: "open, assigned", Priority: "high", Category: "it,hr",
		AssignedTo: "me", Search: " wifi ", Page: "2", Limit: "500", Sort: "-priority"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Statuses) != 2 || f.Statuses[1] != "ASSIGNED" || len(f.Categories) != 2 {
		t.Errorf("multi-value parse wrong: %+v", f)
	}
	if f.AssignedTo == nil || *f.AssignedTo != 7 || f.Search != "wifi" || f.Page != 2 || f.Limit != 100 {
		t.Errorf("scalar parse wrong: %+v", f)
	}
	if f.SortField != "priority" || !f.SortDesc {
		t.Errorf("sort wrong: %+v", f)
	}
	u, _ := BuildTicketFilter(ListQuery{AssignedTo: "unassigned"}, 1)
	if !u.Unassigned || u.SortField != "created_at" || !u.SortDesc || u.Page != 1 || u.Limit != 20 {
		t.Errorf("defaults wrong: %+v", u)
	}
	n, _ := BuildTicketFilter(ListQuery{AssignedTo: "12"}, 1)
	if n.AssignedTo == nil || *n.AssignedTo != 12 {
		t.Error("numeric assigned_to")
	}
}

func TestBuildTicketFilterRejectsBadValues(t *testing.T) {
	cases := map[string]ListQuery{
		"status":      {Status: "DONE"},
		"priority":    {Priority: "URGENT"},
		"category":    {Category: "FOOD"},
		"assigned_to": {AssignedTo: "abc"},
		"sort":        {Sort: "subject; DROP TABLE tickets"},
	}
	for field, q := range cases {
		_, err := BuildTicketFilter(q, 1)
		if err == nil {
			t.Errorf("%s should be rejected", field)
			continue
		}
		if details(t, err)[field] == "" {
			t.Errorf("expected detail for %s", field)
		}
	}
}
