package domain

import "testing"

func TestResultSubmissionRequiresLaboratoryRole(t *testing.T) {
	tests := []struct {
		role    OperatorRole
		allowed bool
	}{
		{role: RoleFieldAgent, allowed: false},
		{role: RoleReviewer, allowed: false},
		{role: RoleLabAnalyst, allowed: true},
		{role: RoleSupervisor, allowed: true},
	}
	for _, test := range tests {
		operator := Operator{ID: "operator", Name: "Operator", Role: test.role}
		if actual := operator.CanSubmitResult(); actual != test.allowed {
			t.Fatalf("role=%s allowed=%v", test.role, actual)
		}
	}
}
