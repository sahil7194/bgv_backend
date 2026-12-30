package routes

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

// Employees have an overall status: a verification status with status_type
// "employee". Every new employee starts in "Created" (seeded by newAPI), whatever
// the body asks for, and stays there until they submit the invite form; checks
// and employees each only take their own kind of status.
func TestEmployeeStatusAPI(t *testing.T) {
	a := newAPI(t)
	company := newCompany(a, "Acme")

	status := func(title, typ, statusType string) int {
		return a.createID("/api/verification-statuses", map[string]any{"title": title, "type": typ, "status_type": statusType})
	}
	checkNew := a.createID("/api/verification-statuses", map[string]any{"title": "New", "type": "pending"}) // defaults to verification
	verified := status("Verified", "closed", "employee")
	submitted := status("Submitted", "in_progress", "employee")

	a.get(a.path("/api/verification-statuses", checkNew)).status(http.StatusOK).expect("status_type", "verification")
	if n := a.get("/api/verification-statuses?status_type=employee").status(http.StatusOK).total(); n != 3 {
		t.Fatalf("employee statuses = %d, want 3", n)
	}
	a.post("/api/verification-statuses", map[string]any{"title": "X", "status_type": "lot"}).
		status(http.StatusUnprocessableEntity).fieldError("status_type")

	isCreated := func(r *result) {
		t.Helper()
		if s := r.obj()["verification_status"].(map[string]any); s["name"] != "Created" {
			t.Fatalf("verification_status = %v, want Created", s)
		}
	}

	// Every new employee starts in Created; a status in the body is ignored.
	r := a.post("/api/employees", map[string]any{"first_name": "asha", "email": "asha@user.com", "company_id": company}).status(http.StatusCreated)
	emp := r.id()
	isCreated(r)
	isCreated(a.post("/api/employees", map[string]any{"first_name": "meera", "email": "meera@user.com", "company_id": company, "verification_status_id": verified}).
		status(http.StatusCreated))

	// Created can't be changed by hand before the invite form is submitted.
	a.patch(a.path("/api/employees", emp), map[string]any{"verification_status_id": verified}).
		status(http.StatusUnprocessableEntity).fieldError("verification_status_id")
	a.patch(a.path("/api/employees", emp), map[string]any{"first_name": "asha r"}).status(http.StatusOK)

	// After submitting (which sets Submitted), staff move it on.
	if _, err := testPool.Exec(context.Background(), "UPDATE employees SET verification_status_id = $1 WHERE id = $2", submitted, emp); err != nil {
		t.Fatal(err)
	}
	a.patch(a.path("/api/employees", emp), map[string]any{"verification_status_id": verified}).status(http.StatusOK)
	a.patch(a.path("/api/employees", emp), map[string]any{"verification_status_id": checkNew}).
		status(http.StatusUnprocessableEntity).fieldError("verification_status_id")
	if n := a.get(fmt.Sprintf("/api/employees?verification_status_id=%d", verified)).status(http.StatusOK).total(); n != 1 {
		t.Fatalf("employees in Verified = %d, want 1", n)
	}

	// Only employees still in Created are in the invite list.
	if n := a.get("/api/candidate-invites").status(http.StatusOK).total(); n != 1 {
		t.Fatalf("invite list = %d, want 1 (meera)", n)
	}

	// A check never takes an employee status.
	a.post("/api/identity-verifications", map[string]any{"employee_id": emp, "verification_status_id": verified}).
		status(http.StatusUnprocessableEntity).fieldError("verification_status_id")
	a.post("/api/identity-verifications", map[string]any{"employee_id": emp, "verification_status_id": checkNew}).
		status(http.StatusCreated)
}
