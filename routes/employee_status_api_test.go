package routes

import (
	"fmt"
	"net/http"
	"testing"
)

// Employees have an overall status: a verification status with status_type
// "employee". New employees start in the first active employee status of type
// pending; checks and employees each only take their own kind of status.
func TestEmployeeStatusAPI(t *testing.T) {
	a := newAPI(t)
	company := newCompany(a, "Acme")

	status := func(title, typ, statusType string) int {
		return a.createID("/api/verification-statuses", map[string]any{"title": title, "type": typ, "status_type": statusType})
	}
	checkNew := a.createID("/api/verification-statuses", map[string]any{"title": "New", "type": "pending"}) // defaults to verification
	created := status("Created", "pending", "employee")
	verified := status("Verified", "closed", "employee")

	a.get(a.path("/api/verification-statuses", checkNew)).status(http.StatusOK).expect("status_type", "verification")
	if n := a.get("/api/verification-statuses?status_type=employee").status(http.StatusOK).total(); n != 2 {
		t.Fatalf("employee statuses = %d, want 2", n)
	}
	a.post("/api/verification-statuses", map[string]any{"title": "X", "status_type": "lot"}).
		status(http.StatusUnprocessableEntity).fieldError("status_type")

	// Default status on create.
	r := a.post("/api/employees", map[string]any{"first_name": "asha", "email": "asha@user.com", "company_id": company}).status(http.StatusCreated)
	emp := r.id()
	if s := r.obj()["verification_status"].(map[string]any); s["id"] != float64(created) || s["name"] != "Created" {
		t.Fatalf("verification_status = %v, want Created", s)
	}

	// Explicit status on create, and only employee statuses are accepted.
	a.post("/api/employees", map[string]any{"first_name": "meera", "email": "meera@user.com", "company_id": company, "verification_status_id": verified}).
		status(http.StatusCreated)
	a.post("/api/employees", map[string]any{"first_name": "zed", "email": "zed@user.com", "company_id": company, "verification_status_id": checkNew}).
		status(http.StatusUnprocessableEntity).fieldError("verification_status_id")

	// Update and filter.
	a.patch(a.path("/api/employees", emp), map[string]any{"verification_status_id": verified}).status(http.StatusOK)
	a.patch(a.path("/api/employees", emp), map[string]any{"verification_status_id": checkNew}).
		status(http.StatusUnprocessableEntity).fieldError("verification_status_id")
	if n := a.get(fmt.Sprintf("/api/employees?verification_status_id=%d", verified)).status(http.StatusOK).total(); n != 2 {
		t.Fatalf("employees in Verified = %d, want 2", n)
	}

	// A check never takes an employee status.
	a.post("/api/identity-verifications", map[string]any{"employee_id": emp, "verification_status_id": verified}).
		status(http.StatusUnprocessableEntity).fieldError("verification_status_id")
	a.post("/api/identity-verifications", map[string]any{"employee_id": emp, "verification_status_id": checkNew}).
		status(http.StatusCreated)
}
