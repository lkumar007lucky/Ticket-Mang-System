package models

import "testing"

func TestCanTransition(t *testing.T) {
	valid := [][2]string{
		{"OPEN", "ASSIGNED"}, {"OPEN", "CANCELLED"}, {"ASSIGNED", "IN_PROGRESS"}, {"ASSIGNED", "CANCELLED"},
		{"IN_PROGRESS", "RESOLVED"}, {"RESOLVED", "CLOSED"}, {"RESOLVED", "IN_PROGRESS"},
	}
	for _, v := range valid {
		if !CanTransition(v[0], v[1]) {
			t.Errorf("%s -> %s should be allowed", v[0], v[1])
		}
	}
	invalid := [][2]string{
		{"OPEN", "IN_PROGRESS"}, {"OPEN", "RESOLVED"}, {"OPEN", "CLOSED"}, {"ASSIGNED", "RESOLVED"},
		{"IN_PROGRESS", "CLOSED"}, {"IN_PROGRESS", "CANCELLED"}, {"IN_PROGRESS", "OPEN"}, {"RESOLVED", "CANCELLED"},
		{"CLOSED", "OPEN"}, {"CLOSED", "IN_PROGRESS"}, {"CANCELLED", "OPEN"}, {"CANCELLED", "ASSIGNED"},
		{"OPEN", "OPEN"}, {"OPEN", "BOGUS"}, {"BOGUS", "OPEN"},
	}
	for _, v := range invalid {
		if CanTransition(v[0], v[1]) {
			t.Errorf("%s -> %s should be rejected", v[0], v[1])
		}
	}
}

func TestTerminalStatesHaveNoTransitions(t *testing.T) {
	for _, s := range []string{"CLOSED", "CANCELLED"} {
		if len(AllowedTransitions(s)) != 0 {
			t.Errorf("%s must be terminal", s)
		}
	}
}

func TestEveryStatusHasTransitionEntry(t *testing.T) {
	for _, s := range Statuses {
		if _, ok := transitions[s]; !ok {
			t.Errorf("status %s missing from transitions map", s)
		}
	}
}

func TestEmployeeRules(t *testing.T) {
	if !CanEmployeeEdit("OPEN") || CanEmployeeEdit("ASSIGNED") || CanEmployeeEdit("CLOSED") {
		t.Error("employees may edit only OPEN tickets")
	}
	for s, want := range map[string]bool{"OPEN": true, "ASSIGNED": true, "IN_PROGRESS": false, "RESOLVED": false, "CLOSED": false, "CANCELLED": false} {
		if CanEmployeeCancel(s) != want {
			t.Errorf("CanEmployeeCancel(%s) = %v, want %v", s, !want, want)
		}
	}
}

func TestRoleChecks(t *testing.T) {
	if CanBeAssignee(RoleEmployee) || !CanBeAssignee(RoleSupport) || !CanBeAssignee(RoleAdmin) {
		t.Error("only SUPPORT and ADMIN can be assignees")
	}
	if CanManageTickets(RoleEmployee) || !CanManageTickets(RoleSupport) || !CanManageTickets(RoleAdmin) {
		t.Error("only staff manage tickets")
	}
	me, other := int64(5), int64(9)
	if !CanChangeStatus(1, RoleAdmin, nil) || !CanChangeStatus(1, RoleAdmin, &other) {
		t.Error("admin can change any ticket")
	}
	if !CanChangeStatus(me, RoleSupport, &me) {
		t.Error("support can change own assigned ticket")
	}
	if CanChangeStatus(me, RoleSupport, &other) || CanChangeStatus(me, RoleSupport, nil) {
		t.Error("support cannot change tickets assigned to others / unassigned")
	}
	if CanChangeStatus(me, RoleEmployee, &me) {
		t.Error("employee can never change status through staff rules")
	}
}

func TestIsStaff(t *testing.T) {
	for role, want := range map[string]bool{RoleEmployee: false, RoleSupport: true, RoleAdmin: true} {
		if (&User{Role: role}).IsStaff() != want {
			t.Errorf("IsStaff(%s) != %v", role, want)
		}
	}
}
