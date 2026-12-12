package routes

import (
	"fmt"
	"net/http"
	"testing"
)

// Creating an employee in a lot creates the verification records the lot's
// settings ask for, in the pending ("New") status, in the same transaction.
func TestEmployeeLotChecksAPI(t *testing.T) {
	a := newAPI(t)
	company := newCompany(a, "Acme")
	newStatus := a.createID("/api/verification-statuses", map[string]any{"title": "New", "type": "pending"})
	a.createID("/api/verification-statuses", map[string]any{"title": "In Progress", "type": "in_progress"})

	lot := a.createID("/api/lots", map[string]any{"name": "Lot A", "company_id": company, "settings": map[string]any{
		"verifications": map[string]any{
			"education_verification": map[string]any{"count": 2, "price": 20},
			"identity_verification":  map[string]any{"count": 1, "price": 590},
			"Address":                map[string]any{"count": 0},
			"bank_check":             map[string]any{"count": 3}, // not a check type: skipped
		},
	}})
	emp := func(name string, lotID int) *result {
		body := map[string]any{"first_name": name, "email": name + "@user.com", "company_id": company}
		if lotID > 0 {
			body["lot_id"] = lotID
		}
		return a.post("/api/employees", body)
	}

	r := emp("asha", lot).status(http.StatusCreated)
	r.expect("verifications_created.education", 2).expect("verifications_created.identity", 1)
	if created := r.obj()["verifications_created"].(map[string]any); len(created) != 2 {
		t.Fatalf("verifications_created = %v", created)
	}
	id := r.id()

	checks := func(kind string) []map[string]any {
		return a.get(fmt.Sprintf("/api/%s-verifications?employee_id=%d", kind, id)).status(http.StatusOK).list()
	}
	edu := checks("education")
	if len(edu) != 2 {
		t.Fatalf("education checks = %d, want 2", len(edu))
	}
	for _, c := range edu {
		if dig(t, c, "verification_status.id") != newStatus || c["initiated_at"] != nil {
			t.Fatalf("new check = %v", c)
		}
	}
	if n := len(checks("identity")); n != 1 {
		t.Fatalf("identity checks = %d, want 1", n)
	}
	if n := len(checks("address")); n != 0 {
		t.Fatalf("address checks = %d, want 0", n)
	}

	// No lot, or a lot without settings: no checks.
	if hasKey(emp("nolot", 0).status(http.StatusCreated).obj(), "verifications_created") {
		t.Fatal("employee without lot got verifications_created")
	}
	plain := a.createID("/api/lots", map[string]any{"name": "Plain", "company_id": company})
	if hasKey(emp("plain", plain).status(http.StatusCreated).obj(), "verifications_created") {
		t.Fatal("lot without settings created checks")
	}

	// Lot asks for checks but no pending status exists: 422 and nothing is saved.
	a.patch(a.path("/api/verification-statuses", newStatus), map[string]any{"is_active": false}).status(http.StatusOK)
	emp("nostatus", lot).status(http.StatusUnprocessableEntity).fieldError("lot_id")
	if n := a.get("/api/employees?search=nostatus").status(http.StatusOK).total(); n != 0 {
		t.Fatalf("employee saved despite failed checks: %d", n)
	}

	// count is capped at 50.
	a.patch(a.path("/api/lots", lot), map[string]any{"settings": map[string]any{
		"verifications": map[string]any{"pcc": map[string]any{"count": 51}},
	}}).status(http.StatusUnprocessableEntity).fieldError("settings.verifications.pcc.count")
}
