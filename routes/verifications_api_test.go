package routes

import (
	"fmt"
	"net/http"
	"testing"
)

var verificationKinds = []string{"identity", "education", "address", "pcc", "employment", "reference", "icr", "document"}

func TestVerificationsAPI(t *testing.T) {
	for _, kind := range verificationKinds {
		t.Run(kind, func(t *testing.T) { testVerificationCRUD(t, "/api/"+kind+"-verifications") })
	}
}

func testVerificationCRUD(t *testing.T, p string) {
	a := newAPI(t)
	company := newCompany(a, "Acme")
	employee := a.createID("/api/employees", map[string]any{
		"first_name": "Asha", "last_name": "Rao", "email": "asha@user.com", "password": "asha@1234", "company_id": company,
	})
	employee2 := a.createID("/api/employees", map[string]any{
		"first_name": "Ravi", "email": "ravi@user.com", "password": "ravi@1234", "company_id": company,
	})
	pending := a.createID("/api/verification-statuses", map[string]any{"title": "Pending"})
	clear := a.createID("/api/verification-statuses", map[string]any{"title": "Clear"})
	var id int

	t.Run("create with contract payload", func(t *testing.T) {
		a.t = t
		r := a.post(p, map[string]any{
			"verification_status_id": pending, "employee_id": employee,
			"clinet_review": "vnsjbnkjcvkbwk", "initiated_at": "2026-11-02T09:17:24",
		}).status(http.StatusCreated)
		r.expect("verification_status.name", "Pending").expect("employee.name", "Asha Rao").
			expect("client_review", "vnsjbnkjcvkbwk").expect("initiated_at", "2026-11-02T09:17:24")
		id = r.id()
		a.post(p, map[string]any{"verification_status_id": clear, "employee_id": employee2, "client_review": "ok"}).
			status(http.StatusCreated).expect("initiated_at", nil).expect("employee.name", "Ravi").expect("client_review", "ok")
	})

	t.Run("create validation", func(t *testing.T) {
		a.t = t
		a.post(p, map[string]any{"employee_id": employee}).status(http.StatusUnprocessableEntity).fieldError("verification_status_id")
		a.post(p, map[string]any{"verification_status_id": pending}).status(http.StatusUnprocessableEntity).fieldError("employee_id")
		a.post(p, map[string]any{"verification_status_id": pending, "employee_id": employee, "initiated_at": "02-11-2026"}).
			status(http.StatusUnprocessableEntity).fieldError("initiated_at")
		a.post(p, map[string]any{"verification_status_id": pending, "employee_id": 9999}).
			status(http.StatusUnprocessableEntity).fieldError("employee_id")
		a.post(p, map[string]any{"verification_status_id": 9999, "employee_id": employee}).
			status(http.StatusUnprocessableEntity).fieldError("verification_status_id")
	})

	t.Run("list and filter", func(t *testing.T) {
		a.t = t
		if got := a.get(p).status(http.StatusOK).total(); got != 2 {
			t.Fatalf("total = %d, want 2", got)
		}
		if got := a.get(fmt.Sprintf("%s?employee_id=%d", p, employee)).total(); got != 1 {
			t.Fatalf("employee filter = %d, want 1", got)
		}
		if got := a.get(fmt.Sprintf("%s?verification_status_id=%d", p, clear)).total(); got != 1 {
			t.Fatalf("status filter = %d, want 1", got)
		}
		if got := a.get(p + "?is_initiated=true").total(); got != 1 {
			t.Fatalf("is_initiated filter = %d, want 1", got)
		}
	})

	t.Run("show and update", func(t *testing.T) {
		a.t = t
		a.get(a.path(p, id)).status(http.StatusOK).expect("employee.id", employee)
		a.patch(a.path(p, id), map[string]any{"verification_status_id": clear, "client_review": "verified"}).status(http.StatusOK).
			expect("verification_status.name", "Clear").expect("client_review", "verified").expect("initiated_at", "2026-11-02T09:17:24")
		a.patch(a.path(p, id), map[string]any{"employee_id": 9999}).status(http.StatusUnprocessableEntity).fieldError("employee_id")
		a.get(p + "/9999").status(http.StatusNotFound)
	})

	t.Run("referenced employee and status cannot be deleted", func(t *testing.T) {
		a.t = t
		a.delete(a.path("/api/employees", employee)).status(http.StatusConflict)
		a.delete(a.path("/api/verification-statuses", clear)).status(http.StatusConflict)
	})

	t.Run("delete", func(t *testing.T) {
		a.t = t
		a.delete(a.path(p, id)).status(http.StatusOK)
		a.get(a.path(p, id)).status(http.StatusNotFound)
		a.delete(a.path(p, id)).status(http.StatusNotFound)
		a.delete(a.path("/api/employees", employee)).status(http.StatusOK)
	})
}
