package routes

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

// Per-check and overall status per employee, counts per lot, and the
// check_status filter on /api/employees. Employees have no password column.
func TestVerificationSummaryAPI(t *testing.T) {
	a := newAPI(t)
	company := newCompany(a, "Acme")
	lot := a.createID("/api/lots", map[string]any{"name": "Lot A", "company_id": company})
	other := a.createID("/api/lots", map[string]any{"name": "Lot B", "company_id": company})
	emp := func(name string, lotID int) int {
		return a.createID("/api/employees", map[string]any{"first_name": name, "email": name + "@user.com", "company_id": company, "lot_id": lotID})
	}
	cleared, progress, fresh, elsewhere := emp("cleared", lot), emp("progress", lot), emp("fresh", lot), emp("elsewhere", other)

	var hasPassword bool
	if err := testPool.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'employees' AND column_name = 'password')").Scan(&hasPassword); err != nil || hasPassword {
		t.Fatalf("employees.password column exists = %v, %v; want dropped", hasPassword, err)
	}

	status := func(title, typ string) int {
		return a.createID("/api/verification-statuses", map[string]any{"title": title, "type": typ})
	}
	clear, working, minor := status("Verified Clear", "closed"), status("In Progress", "in_progress"), status("Minor Discrepancy", "closed")
	check := func(kind string, employee, st int) {
		a.post("/api/"+kind+"-verifications", map[string]any{"employee_id": employee, "verification_status_id": st}).status(http.StatusCreated)
	}
	check("identity", cleared, clear)
	check("address", cleared, clear)
	check("identity", progress, clear)
	check("address", progress, clear)
	check("address", progress, working) // second address: the worst one counts
	check("identity", elsewhere, minor)

	r := a.get(fmt.Sprintf("/api/verification-summary?lot_id=%d&employee_ids=%d,%d,%d", lot, cleared, progress, fresh)).status(http.StatusOK)
	r.expect("employees", 3).expect("overall.cleared", 1).expect("overall.in_progress", 1).
		expect("overall.not_started", 1).expect("overall.discrepancy", 0)
	items := r.obj()["items"].([]any)
	got := func(i int, key string) any { return items[i].(map[string]any)[key] }
	if got(0, "overall") != "cleared" || got(1, "overall") != "in_progress" || got(2, "overall") != "not_started" {
		t.Fatalf("overall = %v / %v / %v", got(0, "overall"), got(1, "overall"), got(2, "overall"))
	}
	if c := got(1, "checks").(map[string]any); c["identity"] != "cleared" || c["address"] != "in_progress" || len(c) != 2 {
		t.Fatalf("checks = %v", c)
	}

	a.get(fmt.Sprintf("/api/verification-summary?company_id=%d", company)).status(http.StatusOK).
		expect("employees", 4).expect("overall.discrepancy", 1).expect("items", "[]")
	a.get("/api/verification-summary?employee_ids=1,x").status(http.StatusUnprocessableEntity).fieldError("employee_ids")

	list := a.get(fmt.Sprintf("/api/employees?lot_id=%d&check_status=in_progress", lot)).status(http.StatusOK)
	if list.total() != 1 || int(list.list()[0]["id"].(float64)) != progress {
		t.Fatalf("in_progress filter = %v", list.list())
	}
	if n := a.get(fmt.Sprintf("/api/employees?lot_id=%d&check_status=not_started", lot)).total(); n != 1 {
		t.Fatalf("not_started total = %d", n)
	}
	a.get("/api/employees?check_status=done").status(http.StatusUnprocessableEntity).fieldError("check_status")
}
