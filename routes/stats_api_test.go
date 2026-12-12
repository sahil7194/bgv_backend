package routes

import (
	"fmt"
	"net/http"
	"testing"
)

// Company stats, lots with their employees' status counts, and records per status
// for one check type.
func TestStatsAPI(t *testing.T) {
	a := newAPI(t)
	company := newCompany(a, "Acme")
	otherCompany := newCompany(a, "Globex")
	lotA := a.createID("/api/lots", map[string]any{"name": "Lot A", "company_id": company})
	lotB := a.createID("/api/lots", map[string]any{"name": "Lot B", "company_id": company})
	lotEmpty := a.createID("/api/lots", map[string]any{"name": "Lot C", "company_id": company})
	elsewhereLot := a.createID("/api/lots", map[string]any{"name": "Other lot", "company_id": otherCompany})
	hr := a.createID("/api/contact-types", map[string]any{"name": "HR"})
	a.post("/api/contacts", map[string]any{"name": "Priya", "company_id": company, "contact_type_id": hr}).status(http.StatusCreated)

	emp := func(name string, companyID, lotID int) int {
		return a.createID("/api/employees", map[string]any{"first_name": name, "email": name + "@user.com", "company_id": companyID, "lot_id": lotID})
	}
	cleared, working, fresh := emp("cleared", company, lotA), emp("working", company, lotA), emp("fresh", company, lotA)
	flagged := emp("flagged", company, lotB)
	outsider := emp("outsider", otherCompany, elsewhereLot)
	gone := emp("gone", company, lotB)
	_ = fresh

	status := func(title, typ string) int {
		return a.createID("/api/verification-statuses", map[string]any{"title": title, "type": typ})
	}
	clear, progress, minor := status("Verified Clear", "closed"), status("In Progress", "in_progress"), status("Minor Discrepancy", "closed")
	retired := a.createID("/api/verification-statuses", map[string]any{"title": "Old status", "type": "pending", "is_active": false})
	check := func(kind string, employee, st int) {
		a.post("/api/"+kind+"-verifications", map[string]any{"employee_id": employee, "verification_status_id": st}).status(http.StatusCreated)
	}
	check("education", cleared, clear)
	check("education", working, clear)
	check("education", working, progress) // worst record counts
	check("education", working, retired)
	check("identity", flagged, minor)
	check("education", outsider, clear)
	a.delete(a.path("/api/employees", gone)).status(http.StatusOK) // deleted employees drop out

	t.Run("company stats", func(t *testing.T) {
		a.t = t
		a.get(fmt.Sprintf("/api/companies/%d/stats", company)).status(http.StatusOK).
			expect("company_id", company).expect("lots", 3).expect("contacts", 1).expect("employees", 4).
			expect("overall.cleared", 1).expect("overall.in_progress", 1).expect("overall.discrepancy", 1).
			expect("overall.not_started", 1).expect("overall.insufficient", 0)
		a.get("/api/companies/9999/stats").status(http.StatusNotFound)
		a.get("/api/companies/x/stats").status(http.StatusBadRequest)
	})

	t.Run("lot stats", func(t *testing.T) {
		a.t = t
		r := a.get(fmt.Sprintf("/api/lots/stats?company_id=%d&per_page=10", company)).status(http.StatusOK)
		if r.total() != 3 {
			t.Fatalf("total = %d, want 3", r.total())
		}
		byID := map[int]map[string]any{}
		for _, l := range r.list() {
			byID[int(l["id"].(float64))] = l
		}
		count := func(lot int, key string) float64 {
			if key == "employees" {
				return byID[lot]["employees"].(float64)
			}
			return byID[lot]["overall"].(map[string]any)[key].(float64)
		}
		if count(lotA, "employees") != 3 || count(lotA, "cleared") != 1 || count(lotA, "in_progress") != 1 || count(lotA, "not_started") != 1 {
			t.Fatalf("lot A = %v", byID[lotA])
		}
		if count(lotB, "employees") != 1 || count(lotB, "discrepancy") != 1 {
			t.Fatalf("lot B = %v", byID[lotB])
		}
		if count(lotEmpty, "employees") != 0 || count(lotEmpty, "not_started") != 0 || byID[lotEmpty]["name"] != "Lot C" {
			t.Fatalf("empty lot = %v", byID[lotEmpty])
		}
		if _, ok := byID[elsewhereLot]; ok {
			t.Fatal("lot of another company listed")
		}
		if n := a.get("/api/lots/stats?search=other").status(http.StatusOK).total(); n != 1 {
			t.Fatalf("search total = %d", n)
		}
		page := a.get(fmt.Sprintf("/api/lots/stats?company_id=%d&per_page=1&page=2", company)).status(http.StatusOK)
		if len(page.list()) != 1 || page.total() != 3 {
			t.Fatalf("page 2 = %v", page.list())
		}
		a.get("/api/lots/stats?company_id=x").status(http.StatusUnprocessableEntity).fieldError("company_id")
		// The single lot route still works next to /stats.
		a.get(a.path("/api/lots", lotA)).status(http.StatusOK).expect("name", "Lot A")
	})

	t.Run("status counts", func(t *testing.T) {
		a.t = t
		statusCount := func(r *result, id int) float64 {
			for _, s := range r.obj()["statuses"].([]any) {
				m := s.(map[string]any)
				if int(m["id"].(float64)) == id {
					return m["count"].(float64)
				}
			}
			return -1
		}
		all := a.get("/api/verifications/education/status-counts").status(http.StatusOK).
			expect("type", "education").expect("total", 5)
		if statusCount(all, clear) != 3 || statusCount(all, progress) != 1 || statusCount(all, minor) != 0 {
			t.Fatalf("statuses = %v", all.obj()["statuses"])
		}
		if statusCount(all, retired) != -1 {
			t.Fatal("inactive status listed")
		}
		if got := all.obj()["statuses"].([]any)[0].(map[string]any)["name"]; got != "In Progress" {
			t.Fatalf("first status = %v, want statuses ordered by title", got)
		}

		mine := a.get(fmt.Sprintf("/api/verifications/education/status-counts?employee_id=%d", working)).status(http.StatusOK).
			expect("total", 3)
		if statusCount(mine, clear) != 1 || statusCount(mine, progress) != 1 {
			t.Fatalf("employee statuses = %v", mine.obj()["statuses"])
		}
		a.get(fmt.Sprintf("/api/verifications/education/status-counts?company_id=%d", company)).status(http.StatusOK).expect("total", 4)
		a.get(fmt.Sprintf("/api/verifications/education/status-counts?lot_id=%d", lotB)).status(http.StatusOK).expect("total", 0)
		a.get(fmt.Sprintf("/api/verifications/identity/status-counts?lot_id=%d", lotB)).status(http.StatusOK).expect("total", 1)
		a.get("/api/verifications/salary/status-counts").status(http.StatusNotFound)
		a.get("/api/verifications/education/status-counts?employee_id=0").status(http.StatusUnprocessableEntity).fieldError("employee_id")
	})
}
